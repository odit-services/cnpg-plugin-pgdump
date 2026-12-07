//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

// e2eSem caps how many tests run concurrently. Size 1 means serial.
var e2eSem chan struct{}

// Shared setup results, computed once in TestMain.
var (
	testRuntime     string
	testPluginImage string
	testVersions    []string
)

func TestMain(m *testing.M) {
	testVersions = parseVersions(*postgresVersionsFlag)
	if len(testVersions) == 0 {
		fmt.Fprintln(os.Stderr, "no PostgreSQL versions configured")
		os.Exit(2)
	}
	parallelism := *e2eParallelismFlag
	if parallelism < 1 {
		parallelism = 1
	}
	e2eSem = make(chan struct{}, parallelism)

	ctx := context.Background()
	if err := globalSetup(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "e2e setup:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// globalSetup provisions the shared infrastructure once: kind cluster, image
// registry, CNPG, S3 target and the plugin build. Per-test CNPG clusters are
// created and removed by the tests themselves.
func globalSetup(ctx context.Context) error {
	runtime, err := detectContainerRuntime(ctx)
	if err != nil {
		return err
	}
	testRuntime = runtime

	tag := *pluginImageTag
	if tag == "" {
		tag = fmt.Sprintf("e2e-%d", time.Now().Unix())
	}
	testPluginImage = pluginImageBase + ":" + tag

	if err := ensureKindCluster(ctx); err != nil {
		return err
	}
	if err := ensureLocalRegistry(ctx, testRuntime); err != nil {
		return err
	}
	if err := installCloudNativePG(ctx); err != nil {
		return err
	}
	if err := deployRustFS(ctx); err != nil {
		return err
	}
	return deployPlugin(ctx)
}

// e2eSlot gates test execution on the shared semaphore. Size 1 serializes.
func e2eSlot(t *testing.T) {
	t.Helper()
	t.Parallel()
	e2eSem <- struct{}{}
	t.Cleanup(func() { <-e2eSem })
}

func newTestState(t *testing.T, tag string) *suiteState {
	t.Helper()
	s := &suiteState{
		postgresVersions:   testVersions,
		verifiedVersions:   map[string]bool{},
		compressedDumps:    map[string]string{},
		restoreTestEnabled: *e2eRestoreTestFlag,
		tag:                tag,
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		s.cleanupTestResources(ctx)
	})
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestLogicalBackup(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "basic")
	ctx := context.Background()

	must(t, s.iRunLogicalBackupsForTheConfiguredPostgreSQLVersions(ctx))
	must(t, s.everyPostgreSQLVersionShouldHaveUploadedDumpsToRustFS())
	must(t, s.thePostgresPodsShouldContainTheBackupSidecar(ctx))
}

func TestCompressedBackups(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "compr")
	ctx := context.Background()

	must(t, s.iRunCompressedLogicalBackupsForTheConfiguredPostgreSQLVersions(ctx))
	must(t, s.everyDumpShouldUseTheRequestedCompressionAndRestore(ctx))
	must(t, s.aBackupWithAnInvalidCompressionShouldFail(ctx))
	must(t, s.aBackupWithACompressionMethodShouldFailBeforePostgreSQL16(ctx))
}

func TestAdHocBackup(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "adhoc")
	ctx := context.Background()

	must(t, s.iRunAnAdHocLogicalBackup(ctx))
	must(t, s.theAdHocBackupShouldCompleteAndUploadDumpsToRustFS(ctx))
}

func TestCustomObjectKeyTemplate(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "tmpl")
	ctx := context.Background()

	must(t, s.iRunALogicalBackupWithACustomObjectKeyTemplate(ctx))
	must(t, s.theDumpsShouldFollowTheCustomObjectKeyTemplate(ctx))
	must(t, s.aBackupWithAnInvalidObjectKeyTemplateShouldFail(ctx))
}

func TestRetention(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "ret")
	ctx := context.Background()

	must(t, s.iRunALogicalBackupWithRetentionEnabled(ctx))
	must(t, s.expiredDumpsAndTheirSidecarsShouldBeDeleted(ctx))
}

func TestAppUserBackup(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "appu")
	ctx := context.Background()

	must(t, s.iRunALogicalBackupAsTheAppUser(ctx))
	must(t, s.theAppUserBackupShouldCompleteAndUploadDumpsToRustFS(ctx))
}

func TestLargeBackup(t *testing.T) {
	e2eSlot(t)
	s := newTestState(t, "large")
	ctx := context.Background()

	must(t, s.iRunALargeLogicalBackupBeyondThe30sTimeout(ctx))
	must(t, s.theLargeBackupShouldCompleteAndUploadDumpsToRustFS(ctx))
	must(t, s.theLargeBackupShouldHaveTakenLongerThan30Seconds(ctx))
	must(t, s.thePostgresPodsShouldContainTheBackupSidecar(ctx))
}

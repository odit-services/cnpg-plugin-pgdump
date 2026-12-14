//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
)

const (
	compressedBackupPath = "compressed"
	// invalidCompressionBackupPath keeps the failing backups away from the dumps
	// the success scenario verifies, as cleanup deletes the whole S3 prefix.
	invalidCompressionBackupPath = "compressed-bad"
)

// compressionForVersion returns the compression exercised on a PostgreSQL
// major: a method on 16+, a gzip level on 15, which only accepts a level.
func compressionForVersion(version string) (compression, header string) {
	if major, err := strconv.Atoi(version); err == nil && major >= 16 {
		return "zstd:1", "Compression: zstd"
	}
	return "0", "Compression: 0"
}

func (s *suiteState) iRunCompressedLogicalBackupsForTheConfiguredPostgreSQLVersions(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	for _, version := range s.postgresVersions {
		if err := s.runCompressedBackupForVersion(ctx, version); err != nil {
			return err
		}
	}
	return nil
}

// ensureSampleCluster creates and seeds the cluster with the given name,
// reusing it when an earlier step left it behind.
func ensureSampleCluster(ctx context.Context, cluster, version string) error {
	if _, err := kubectlApply(ctx, cnpgClusterManifest(cluster, version)); err != nil {
		return fmt.Errorf("PostgreSQL %s cluster apply: %w", version, err)
	}
	if err := waitForClusterReady(ctx, cluster); err != nil {
		return fmt.Errorf("PostgreSQL %s cluster ready: %w", version, err)
	}
	if err := createSecondDatabase(ctx, cluster); err != nil {
		return fmt.Errorf("PostgreSQL %s create extra database: %w", version, err)
	}
	if err := seedSampleData(ctx, cluster); err != nil {
		return fmt.Errorf("PostgreSQL %s seed data: %w", version, err)
	}
	// CNPG 1.31+ revokes PUBLIC CONNECT on bootstrapped databases: backups
	// running as the app role need an explicit grant for discovery, which
	// connects to the postgres maintenance database. Harmless elsewhere.
	if err := execInPod(ctx, cluster+"-1", "postgres",
		`GRANT CONNECT ON DATABASE postgres TO app`); err != nil {
		return fmt.Errorf("PostgreSQL %s grant connect: %w", version, err)
	}
	return nil
}

func (s *suiteState) runCompressedBackupForVersion(ctx context.Context, version string) error {
	compression, _ := compressionForVersion(version)
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	scheduledBackupName := "compressed-" + cluster
	prefix := fmt.Sprintf("%s/%s/%s/", compressedBackupPath, e2eNamespace, cluster)
	s.trackScheduledBackup(scheduledBackupName)
	s.trackPrefix(prefix)

	if err := s.cleanBackupArtifacts(ctx, cluster, scheduledBackupName, prefix); err != nil {
		return fmt.Errorf("PostgreSQL %s cleanup: %w", version, err)
	}
	manifest := scheduledBackupManifestWith(scheduledBackupName, cluster, compressedBackupPath, compression)
	if _, err := kubectlApply(ctx, manifest); err != nil {
		return fmt.Errorf("PostgreSQL %s compressed scheduled backup apply: %w", version, err)
	}
	if err := s.waitForBackupWithTimeout(ctx, cluster, 2*time.Minute); err != nil {
		return fmt.Errorf("PostgreSQL %s wait for compressed backup: %w", version, err)
	}
	if err := s.waitForS3Objects(ctx, prefix, 3); err != nil {
		return fmt.Errorf("PostgreSQL %s wait for compressed dumps: %w", version, err)
	}

	keys, err := runInAWSPodOutput(ctx,
		"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "list-objects-v2",
		"--bucket", rustFSBucket, "--prefix", prefix,
		"--query", "Contents[?ends_with(Key, '.dump')].Key", "--output", "text",
	)
	if err != nil {
		return fmt.Errorf("PostgreSQL %s list compressed dumps: %w", version, err)
	}
	for _, key := range s3ObjectKeys(keys) {
		if strings.Contains(key, "/app/") {
			s.mu.Lock()
			s.compressedDumps[version] = key
			s.clusters = append(s.clusters, cluster)
			s.mu.Unlock()
			return nil
		}
	}
	return fmt.Errorf("PostgreSQL %s: no app dump among %q", version, keys)
}

// everyDumpShouldUseTheRequestedCompressionAndRestore reads the dump header with
// pg_restore -l, then restores the whole dump to /dev/null so every data block
// is decompressed.
func (s *suiteState) everyDumpShouldUseTheRequestedCompressionAndRestore(ctx context.Context) error {
	for _, version := range s.postgresVersions {
		_, header := compressionForVersion(version)
		s.mu.Lock()
		key := s.compressedDumps[version]
		s.mu.Unlock()
		if key == "" {
			return fmt.Errorf("PostgreSQL %s has no compressed dump", version)
		}
		dump, err := s.downloadDump(ctx, key)
		if err != nil {
			return err
		}
		pod := s.clusterName(version) + "-1"

		toc, err := pgRestoreFromStdin(ctx, pod, dump, "-l")
		if err != nil {
			return fmt.Errorf("PostgreSQL %s pg_restore -l: %w", version, err)
		}
		if !strings.Contains(toc, header) {
			return fmt.Errorf("PostgreSQL %s dump header lacks %q:\n%s", version, header, toc)
		}
		if _, err := pgRestoreFromStdin(ctx, pod, dump, "-f", "/dev/null"); err != nil {
			return fmt.Errorf("PostgreSQL %s restore of compressed dump: %w", version, err)
		}
	}
	return nil
}

func pgRestoreFromStdin(ctx context.Context, pod, dump string, args ...string) (string, error) {
	cmdArgs := append([]string{"-n", e2eNamespace, "exec", "-i", pod, "-c", "postgres", "--", "pg_restore"}, args...)
	cmd := exec.CommandContext(ctx, "kubectl", cmdArgs...)
	cmd.Stdin = strings.NewReader(dump)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w\nstderr: %s", err, stderr.String())
	}
	return stdout.String(), nil
}

func (s *suiteState) aBackupWithAnInvalidCompressionShouldFail(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	return s.expectCompressionFailure(ctx, s.postgresVersions[0], "ztsd:1", "invalid parameter compression: ztsd:1")
}

// aBackupWithACompressionMethodShouldFailBeforePostgreSQL16 runs only on the
// configured versions below 16, and passes when none is configured.
func (s *suiteState) aBackupWithACompressionMethodShouldFailBeforePostgreSQL16(ctx context.Context) error {
	for _, version := range s.postgresVersions {
		if major, err := strconv.Atoi(version); err != nil || major >= 16 {
			continue
		}
		if err := s.expectCompressionFailure(ctx, version, "zstd:1", "requires PostgreSQL >= 16"); err != nil {
			return err
		}
	}
	return nil
}

func (s *suiteState) expectCompressionFailure(ctx context.Context, version, compression, want string) error {
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	scheduledBackupName := "bad-compression-" + cluster
	prefix := fmt.Sprintf("%s/%s/%s/", invalidCompressionBackupPath, e2eNamespace, cluster)
	s.trackScheduledBackup(scheduledBackupName)
	s.trackPrefix(prefix)
	if err := s.cleanBackupArtifacts(ctx, cluster, scheduledBackupName, prefix); err != nil {
		return fmt.Errorf("PostgreSQL %s cleanup: %w", version, err)
	}
	manifest := scheduledBackupManifestWith(scheduledBackupName, cluster, invalidCompressionBackupPath, compression)
	if _, err := kubectlApply(ctx, manifest); err != nil {
		return fmt.Errorf("PostgreSQL %s scheduled backup apply: %w", version, err)
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
		defer cancel()
		_ = s.cleanBackupArtifacts(cleanupCtx, cluster, scheduledBackupName, prefix)
	}()
	return waitFor(ctx, 2*time.Minute, func(ctx context.Context) error {
		out, err := command(ctx, "kubectl", "-n", e2eNamespace, "get", "backup", "-l", "cnpg.io/cluster="+cluster,
			"-o", `jsonpath={range .items[*]}{.status.phase}{"|"}{.status.error}{"\n"}{end}`)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			phase, message, _ := strings.Cut(line, "|")
			if phase == string(cnpgv1.BackupPhaseCompleted) {
				return fmt.Errorf("PostgreSQL %s backup with compression %q completed, want a failure", version, compression)
			}
			if phase == string(cnpgv1.BackupPhaseFailed) && strings.Contains(message, want) {
				return nil
			}
		}
		return fmt.Errorf("PostgreSQL %s backup with compression %q: %q, want failed with %q",
			version, compression, out, want)
	})
}

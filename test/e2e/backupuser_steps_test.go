//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

const appUserBackupPath = "app-user"

func (s *suiteState) iRunALogicalBackupAsTheAppUser(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	version := s.postgresVersions[0]
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	scheduledBackupName := "app-user-" + cluster
	prefix := fmt.Sprintf("%s/%s/%s/", appUserBackupPath, e2eNamespace, cluster)
	s.trackScheduledBackup(scheduledBackupName)
	s.trackPrefix(prefix)

	if err := s.cleanBackupArtifacts(ctx, cluster, scheduledBackupName, prefix); err != nil {
		return fmt.Errorf("app user backup cleanup: %w", err)
	}
	manifest := scheduledBackupManifestFull(scheduledBackupName, cluster, "app",
		appUserBackupPath, "", "30", "")
	if _, err := kubectlApply(ctx, manifest); err != nil {
		return fmt.Errorf("app user scheduled backup apply: %w", err)
	}
	if err := s.waitForBackupWithTimeout(ctx, cluster, 2*time.Minute); err != nil {
		return fmt.Errorf("wait for app user backup: %w", err)
	}
	if err := s.waitForS3Objects(ctx, prefix, 3); err != nil {
		return fmt.Errorf("wait for app user dumps: %w", err)
	}

	keys, err := runInAWSPodOutput(ctx,
		"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "list-objects-v2",
		"--bucket", rustFSBucket, "--prefix", prefix,
		"--query", "Contents[?ends_with(Key, '.dump')].Key", "--output", "text",
	)
	if err != nil {
		return fmt.Errorf("list app user dumps: %w", err)
	}
	for _, key := range s3ObjectKeys(keys) {
		if strings.Contains(key, "/app/") {
			s.mu.Lock()
			s.appUserCluster = cluster
			s.appUserAppDump = key
			s.clusters = append(s.clusters, cluster)
			s.mu.Unlock()
			return nil
		}
	}
	return fmt.Errorf("no app dump among %q", keys)
}

// theAppUserBackupShouldCompleteAndUploadDumpsToRustFS proves the dump taken
// with the default app role is usable by restoring it to /dev/null.
func (s *suiteState) theAppUserBackupShouldCompleteAndUploadDumpsToRustFS(ctx context.Context) error {
	s.mu.Lock()
	cluster, key := s.appUserCluster, s.appUserAppDump
	s.mu.Unlock()
	if key == "" {
		return errors.New("no app user backup was run")
	}
	dump, err := s.downloadDump(ctx, key)
	if err != nil {
		return err
	}
	if _, err := pgRestoreFromStdin(ctx, cluster+"-1", dump, "-f", "/dev/null"); err != nil {
		return fmt.Errorf("restore of app user dump: %w", err)
	}
	return nil
}

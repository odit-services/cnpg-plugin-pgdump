//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

const retentionBackupPath = "retention"

// staleDumpName carries a 2020 timestamp in backup-ID format, so retention
// always treats it as expired.
const staleDumpName = "stale-20200101T000000Z"

func (s *suiteState) iRunALogicalBackupWithRetentionEnabled(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	version := s.postgresVersions[0]
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	firstBackupName := "retention-" + cluster
	secondBackupName := "retention-second-" + cluster
	prefix := fmt.Sprintf("%s/", retentionBackupPath)
	s.trackScheduledBackup(firstBackupName)
	s.trackScheduledBackup(secondBackupName)
	s.trackPrefix(prefix)

	if err := s.cleanBackupArtifacts(ctx, cluster, firstBackupName, prefix); err != nil {
		return fmt.Errorf("retention cleanup: %w", err)
	}
	// A rerun may have left the second ScheduledBackup behind.
	_, _ = command(ctx, "kubectl", "-n", e2eNamespace, "delete", "scheduledbackup",
		secondBackupName, "--ignore-not-found", "--timeout=120s")

	manifest := scheduledBackupManifestFull(firstBackupName, cluster, "postgres",
		retentionBackupPath, "", "30", "")
	if _, err := kubectlApply(ctx, manifest); err != nil {
		return fmt.Errorf("retention scheduled backup apply: %w", err)
	}
	if err := s.waitForBackupWithTimeout(ctx, cluster, 2*time.Minute); err != nil {
		return fmt.Errorf("wait for retention backup: %w", err)
	}
	if err := s.waitForS3Objects(ctx, prefix, 3); err != nil {
		return fmt.Errorf("wait for retention dumps: %w", err)
	}

	// Copy a fresh dump and its sidecar to stale keys, so the next backup has
	// expired objects to collect. copy-object is server-side: no body needed.
	appDump, err := s.appDumpKey(ctx, prefix)
	if err != nil {
		return err
	}
	staleDump := fmt.Sprintf("%s%s/%s/app/%s.dump", prefix, e2eNamespace, cluster, staleDumpName)
	for _, pair := range [][2]string{
		{appDump, staleDump},
		{appDump + ".sha256", staleDump + ".sha256"},
	} {
		if _, err := runInAWSPodOutput(ctx,
			"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "copy-object",
			"--copy-source", rustFSBucket+"/"+pair[0], "--bucket", rustFSBucket, "--key", pair[1],
		); err != nil {
			return fmt.Errorf("seed stale object %s: %w", pair[1], err)
		}
	}

	// Drop the Backup resources (S3 objects stay) so the wait below observes
	// the second backup instead of the first.
	if _, err := command(ctx, "kubectl", "-n", e2eNamespace, "delete", "backup",
		"-l", "cnpg.io/cluster="+cluster, "--ignore-not-found", "--timeout=120s"); err != nil {
		return fmt.Errorf("delete backup resources: %w", err)
	}
	secondManifest := scheduledBackupManifestFull(secondBackupName, cluster, "postgres",
		retentionBackupPath, "", "30", "")
	if _, err := kubectlApply(ctx, secondManifest); err != nil {
		return fmt.Errorf("second retention scheduled backup apply: %w", err)
	}
	if err := s.waitForBackupWithTimeout(ctx, cluster, 2*time.Minute); err != nil {
		return fmt.Errorf("wait for second retention backup: %w", err)
	}
	if err := s.waitForS3Objects(ctx, prefix, 6); err != nil {
		return fmt.Errorf("wait for second retention dumps: %w", err)
	}

	s.mu.Lock()
	s.retentionCluster = cluster
	s.clusters = append(s.clusters, cluster)
	s.mu.Unlock()
	return nil
}

// appDumpKey returns the key of the app database dump under prefix.
func (s *suiteState) appDumpKey(ctx context.Context, prefix string) (string, error) {
	keys, err := runInAWSPodOutput(ctx,
		"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "list-objects-v2",
		"--bucket", rustFSBucket, "--prefix", prefix,
		"--query", "Contents[?ends_with(Key, '.dump')].Key", "--output", "text",
	)
	if err != nil {
		return "", fmt.Errorf("list dumps: %w", err)
	}
	for _, key := range s3ObjectKeys(keys) {
		if strings.Contains(key, "/app/") {
			return key, nil
		}
	}
	return "", fmt.Errorf("no app dump among %q", keys)
}

// expiredDumpsAndTheirSidecarsShouldBeDeleted checks the seeded 2020 objects
// are gone while both backups' dumps (and sidecars) survived.
func (s *suiteState) expiredDumpsAndTheirSidecarsShouldBeDeleted(ctx context.Context) error {
	s.mu.Lock()
	cluster := s.retentionCluster
	s.mu.Unlock()
	if cluster == "" {
		return errors.New("no retention backup was run")
	}
	out, err := runInAWSPodOutput(ctx,
		"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "list-objects-v2",
		"--bucket", rustFSBucket, "--prefix", retentionBackupPath+"/",
		"--query", "Contents[].Key", "--output", "text",
	)
	if err != nil {
		return fmt.Errorf("list retention objects: %w", err)
	}
	keys := strings.Fields(out)
	for _, key := range keys {
		if strings.Contains(key, staleDumpName) {
			return fmt.Errorf("expired object %q was not deleted", key)
		}
	}
	var dumps []string
	sidecars := map[string]bool{}
	for _, key := range keys {
		if strings.HasSuffix(key, ".dump") {
			dumps = append(dumps, key)
		} else if strings.HasSuffix(key, ".dump.sha256") {
			sidecars[strings.TrimSuffix(key, ".sha256")] = true
		}
	}
	// Two full backups with three databases each; the stale pair is gone.
	if len(dumps) != 6 {
		return fmt.Errorf("found %d dumps under %s, want 6: %v",
			len(dumps), retentionBackupPath, dumps)
	}
	for _, database := range []string{"app", "postgres", "extra"} {
		found := false
		for _, dump := range dumps {
			if strings.Contains(dump, "/"+database+"/") {
				found = true
				if !sidecars[dump] {
					return fmt.Errorf("dump %q lost its sidecar", dump)
				}
				break
			}
		}
		if !found {
			return fmt.Errorf("no dump for database %q among %v", database, dumps)
		}
	}
	// Downloading verifies a fresh sidecar checksum end to end.
	for _, dump := range dumps {
		if strings.Contains(dump, "/app/") {
			if _, err := s.downloadDump(ctx, dump); err != nil {
				return fmt.Errorf("verify fresh app dump: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("no app dump among %v", dumps)
}

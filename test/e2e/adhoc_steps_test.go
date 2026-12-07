//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
)

const adhocBackupPath = "adhoc"

// adHocBackupManifest returns an on-demand CNPG Backup (no schedule) using
// the same plugin parameters as the scheduled manifests.
func adHocBackupManifest(name, cluster string) string {
	return fmt.Sprintf(`
apiVersion: postgresql.cnpg.io/v1
kind: Backup
metadata:
  name: %[1]s
  namespace: %[2]s
spec:
  method: plugin
  pluginConfiguration:
    name: pgdump-backup.cloudnative-pg.io
    parameters:
      target_type: s3
      backup_user: postgres
      bucket_secret_name: backup-s3-credentials
      bucket_secret_key: bucket
      path: %[4]s
      object_key_template: "{namespace}/{cluster}/{database}/{backup_id}.dump"
      retention_days: "30"
      endpoint_url_secret_name: backup-s3-credentials
      endpoint_url_secret_key: endpoint
      region_secret_name: backup-s3-credentials
      region_secret_key: region
      access_key_id_secret_name: backup-s3-credentials
      access_key_id_secret_key: access-key-id
      secret_access_key_secret_name: backup-s3-credentials
      secret_access_key_secret_key: secret-access-key
  cluster:
    name: %[3]s
`, name, e2eNamespace, cluster, adhocBackupPath)
}

func (s *suiteState) iRunAnAdHocLogicalBackup(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	version := s.postgresVersions[0]
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	backupName := "adhoc-" + cluster
	prefix := fmt.Sprintf("%s/%s/%s/", adhocBackupPath, e2eNamespace, cluster)
	s.trackNamedBackup(backupName)
	s.trackPrefix(prefix)

	if err := s.cleanBackupArtifacts(ctx, cluster, backupName, prefix); err != nil {
		return fmt.Errorf("ad-hoc backup cleanup: %w", err)
	}
	// Ad-hoc Backups carry no cnpg.io/cluster label, so the cleanup above
	// does not remove a previous run's Backup resource. Delete it by name,
	// otherwise apply is a no-op on the completed resource and the wait below
	// observes a stale completion with no dumps behind it.
	if _, err := command(ctx, "kubectl", "-n", e2eNamespace, "delete", "backup",
		backupName, "--ignore-not-found", "--timeout=120s"); err != nil {
		return fmt.Errorf("delete previous ad-hoc backup: %w", err)
	}
	if _, err := kubectlApply(ctx, adHocBackupManifest(backupName, cluster)); err != nil {
		return fmt.Errorf("ad-hoc backup apply: %w", err)
	}
	// Ad-hoc Backups carry no cnpg.io/cluster label, so poll the Backup
	// resource by name instead of waitForBackupWithTimeout.
	if err := waitForNamedBackup(ctx, backupName, 2*time.Minute); err != nil {
		return fmt.Errorf("wait for ad-hoc backup: %w", err)
	}
	if err := s.waitForS3Objects(ctx, prefix, 3); err != nil {
		return fmt.Errorf("wait for ad-hoc dumps: %w", err)
	}

	keys, err := runInAWSPodOutput(ctx,
		"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "list-objects-v2",
		"--bucket", rustFSBucket, "--prefix", prefix,
		"--query", "Contents[?ends_with(Key, '.dump')].Key", "--output", "text",
	)
	if err != nil {
		return fmt.Errorf("list ad-hoc dumps: %w", err)
	}
	for _, key := range s3ObjectKeys(keys) {
		if strings.Contains(key, "/app/") {
			s.mu.Lock()
			s.adHocCluster = cluster
			s.adHocAppDump = key
			s.clusters = append(s.clusters, cluster)
			s.mu.Unlock()
			return nil
		}
	}
	return fmt.Errorf("no app dump among %q", keys)
}

// waitForNamedBackup polls a single Backup resource until it completes,
// as ad-hoc Backups carry no cnpg.io/cluster label for the label selector.
func waitForNamedBackup(ctx context.Context, backupName string, timeout time.Duration) error {
	return waitFor(ctx, timeout, func(ctx context.Context) error {
		out, err := command(ctx, "kubectl", "-n", e2eNamespace, "get", "backup", backupName,
			"-o", `jsonpath={.status.phase}{"|"}{.status.error}`)
		if err != nil {
			return err
		}
		phase, message, _ := strings.Cut(strings.TrimSpace(out), "|")
		switch phase {
		case string(cnpgv1.BackupPhaseCompleted):
			return nil
		case string(cnpgv1.BackupPhaseFailed):
			return fmt.Errorf("backup %s failed: %s", backupName, message)
		default:
			return fmt.Errorf("backup %s phase %q, want %q",
				backupName, phase, string(cnpgv1.BackupPhaseCompleted))
		}
	})
}

// theAdHocBackupShouldCompleteAndUploadDumpsToRustFS proves the uploaded dump
// is usable by restoring it to /dev/null, which decompresses every data block.
func (s *suiteState) theAdHocBackupShouldCompleteAndUploadDumpsToRustFS(ctx context.Context) error {
	s.mu.Lock()
	cluster, key := s.adHocCluster, s.adHocAppDump
	s.mu.Unlock()
	if key == "" {
		return errors.New("no ad-hoc backup was run")
	}
	dump, err := s.downloadDump(ctx, key)
	if err != nil {
		return err
	}
	if _, err := pgRestoreFromStdin(ctx, cluster+"-1", dump, "-f", "/dev/null"); err != nil {
		return fmt.Errorf("restore of ad-hoc dump: %w", err)
	}
	return nil
}

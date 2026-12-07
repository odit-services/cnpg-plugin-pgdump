//go:build e2e

package e2e

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
)

const (
	customTemplateBackupPath = "custom-template"
	// invalidTemplateBackupPath keeps the failing backup away from the dumps
	// the success scenario verifies, as cleanup deletes the whole S3 prefix.
	invalidTemplateBackupPath = "custom-template-bad"
	customObjectKeyTemplate   = "{cluster}/{database}/{timestamp}/{backup_id}.dump"
	invalidObjectKeyTemplate  = "{cluster}/{backup_id}.dump"
)

// scheduledBackupManifestFull returns a ScheduledBackup with every plugin
// parameter settable. An empty template falls back to the default layout.
func scheduledBackupManifestFull(name, cluster, backupUser, backupPath, template, retention, compression string) string {
	if template == "" {
		template = "{namespace}/{cluster}/{database}/{backup_id}.dump"
	}
	// Either a full "compression: ..." parameter line or an empty line, which
	// YAML ignores.
	compressionParameter := ""
	if compression != "" {
		compressionParameter = fmt.Sprintf("compression: %q", compression)
	}
	return fmt.Sprintf(`
apiVersion: postgresql.cnpg.io/v1
kind: ScheduledBackup
metadata:
  name: %[1]s
  namespace: %[2]s
spec:
  schedule: "0 0 23 31 12 *"
  immediate: true
  method: plugin
  pluginConfiguration:
    name: pgdump-backup.cloudnative-pg.io
    parameters:
      target_type: s3
      backup_user: %[6]s
      bucket_secret_name: backup-s3-credentials
      bucket_secret_key: bucket
      path: %[4]s
      %[7]s
      object_key_template: %[5]q
      retention_days: %[8]q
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
`, name, e2eNamespace, cluster, backupPath, template, backupUser, compressionParameter, retention)
}

func (s *suiteState) iRunALogicalBackupWithACustomObjectKeyTemplate(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	version := s.postgresVersions[0]
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	scheduledBackupName := "custom-template-" + cluster
	prefix := fmt.Sprintf("%s/", customTemplateBackupPath)
	s.trackScheduledBackup(scheduledBackupName)
	s.trackPrefix(prefix)

	if err := s.cleanBackupArtifacts(ctx, cluster, scheduledBackupName, prefix); err != nil {
		return fmt.Errorf("custom template cleanup: %w", err)
	}
	manifest := scheduledBackupManifestFull(scheduledBackupName, cluster, "postgres",
		customTemplateBackupPath, customObjectKeyTemplate, "30", "")
	if _, err := kubectlApply(ctx, manifest); err != nil {
		return fmt.Errorf("custom template scheduled backup apply: %w", err)
	}
	if err := s.waitForBackupWithTimeout(ctx, cluster, 2*time.Minute); err != nil {
		return fmt.Errorf("wait for custom template backup: %w", err)
	}
	if err := s.waitForS3Objects(ctx, prefix, 3); err != nil {
		return fmt.Errorf("wait for custom template dumps: %w", err)
	}

	s.mu.Lock()
	s.templateCluster = cluster
	s.clusters = append(s.clusters, cluster)
	s.mu.Unlock()
	return nil
}

// theDumpsShouldFollowTheCustomObjectKeyTemplate checks every uploaded dump
// renders as <path>/<cluster>/<database>/<timestamp>/<backup_id>.dump.
func (s *suiteState) theDumpsShouldFollowTheCustomObjectKeyTemplate(ctx context.Context) error {
	s.mu.Lock()
	cluster := s.templateCluster
	s.mu.Unlock()
	if cluster == "" {
		return errors.New("no custom template backup was run")
	}
	keys, err := runInAWSPodOutput(ctx,
		"aws", "--endpoint-url", "http://rustfs:9000", "s3api", "list-objects-v2",
		"--bucket", rustFSBucket, "--prefix", customTemplateBackupPath+"/",
		"--query", "Contents[?ends_with(Key, '.dump')].Key", "--output", "text",
	)
	if err != nil {
		return fmt.Errorf("list custom template dumps: %w", err)
	}
	dumps := s3ObjectKeys(keys)
	if len(dumps) < 3 {
		return fmt.Errorf("found %d dumps under %s, want at least 3: %v",
			len(dumps), customTemplateBackupPath, dumps)
	}
	pattern := regexp.MustCompile(fmt.Sprintf(`^%s/%s/[^/]+/\d{8}T\d{6}Z/[^/]+\.dump$`,
		regexp.QuoteMeta(customTemplateBackupPath), regexp.QuoteMeta(cluster)))
	for _, dump := range dumps {
		if !pattern.MatchString(dump) {
			return fmt.Errorf("dump key %q does not match the custom template layout", dump)
		}
	}
	for _, database := range []string{"app", "postgres", "extra"} {
		found := false
		for _, dump := range dumps {
			if strings.Contains(dump, "/"+database+"/") {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("no dump for database %q among %v", database, dumps)
		}
	}
	return nil
}

func (s *suiteState) aBackupWithAnInvalidObjectKeyTemplateShouldFail(ctx context.Context) error {
	if len(s.postgresVersions) == 0 {
		return errors.New("no PostgreSQL versions configured")
	}
	version := s.postgresVersions[0]
	cluster := s.clusterName(version)
	if err := ensureSampleCluster(ctx, cluster, version); err != nil {
		return err
	}
	scheduledBackupName := "bad-template-" + cluster
	prefix := fmt.Sprintf("%s/", invalidTemplateBackupPath)
	s.trackScheduledBackup(scheduledBackupName)
	s.trackPrefix(prefix)
	manifest := scheduledBackupManifestFull(scheduledBackupName, cluster, "postgres",
		invalidTemplateBackupPath, invalidObjectKeyTemplate, "30", "")
	return s.expectBackupFailure(ctx, cluster, scheduledBackupName, prefix, manifest,
		"invalid parameter object_key_template")
}

// expectBackupFailure applies a manifest that must fail and waits for a Failed
// backup carrying want in its error message.
func (s *suiteState) expectBackupFailure(ctx context.Context, cluster, scheduledBackupName, prefix, manifest, want string) error {
	if err := s.cleanBackupArtifacts(ctx, cluster, scheduledBackupName, prefix); err != nil {
		return fmt.Errorf("failure case cleanup: %w", err)
	}
	if _, err := kubectlApply(ctx, manifest); err != nil {
		return fmt.Errorf("failure case scheduled backup apply: %w", err)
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
				return fmt.Errorf("backup should have failed, but completed: %q", out)
			}
			if phase == string(cnpgv1.BackupPhaseFailed) && strings.Contains(message, want) {
				return nil
			}
		}
		return fmt.Errorf("backup: %q, want failed with %q", out, want)
	})
}

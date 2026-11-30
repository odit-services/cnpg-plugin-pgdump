package backup

import (
	"reflect"
	"testing"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMetadataRoundTrip(t *testing.T) {
	want := Result{
		BackupID:          "id",
		LastBackupSize:    42,
		DatabasesBackedUp: []string{"app", "we,ird"},
		Objects:           []string{"s3://bucket/a,b.dump"},
	}
	backup := cnpgv1.Backup{
		Status: cnpgv1.BackupStatus{
			BackupID:       want.BackupID,
			PluginMetadata: want.Metadata(),
		},
	}
	got := ResultFromBackup(backup)
	if got.BackupID != want.BackupID || got.LastBackupSize != want.LastBackupSize {
		t.Fatalf("id/size = %q/%d, want %q/%d", got.BackupID, got.LastBackupSize, want.BackupID, want.LastBackupSize)
	}
	if !reflect.DeepEqual(got.DatabasesBackedUp, want.DatabasesBackedUp) {
		t.Fatalf("databases = %q, want %q", got.DatabasesBackedUp, want.DatabasesBackedUp)
	}
	if !reflect.DeepEqual(got.Objects, want.Objects) {
		t.Fatalf("objects = %q, want %q", got.Objects, want.Objects)
	}
}

func TestResultFromBackupLegacyFormat(t *testing.T) {
	backup := cnpgv1.Backup{
		Status: cnpgv1.BackupStatus{
			PluginMetadata: map[string]string{
				MetadataDatabases: "app,other",
				MetadataSize:      "not-a-number",
				MetadataObjects:   "s3://bucket/a.dump",
			},
			StoppedAt: &metav1.Time{},
		},
	}
	got := ResultFromBackup(backup)
	if !reflect.DeepEqual(got.DatabasesBackedUp, []string{"app", "other"}) {
		t.Fatalf("legacy databases = %q", got.DatabasesBackedUp)
	}
	if got.LastBackupSize != 0 {
		t.Fatalf("invalid size should fall back to 0, got %d", got.LastBackupSize)
	}
}

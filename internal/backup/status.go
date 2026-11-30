package backup

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	cnpgv1 "github.com/cloudnative-pg/api/pkg/api/v1"
)

// Keys of the backup result metadata, stored by CNPG in the Backup status (pluginMetadata).
const (
	MetadataDatabases = "databases"
	MetadataSize      = "size"
	MetadataObjects   = "objects"
)

type Result struct {
	BackupID          string    `json:"backup_id"`
	StartedAt         time.Time `json:"started_at"`
	StoppedAt         time.Time `json:"stopped_at"`
	LastBackupSize    int64     `json:"last_backup_size"`
	DatabasesBackedUp []string  `json:"databases_backed_up"`
	Objects           []string  `json:"objects"`
	ErrorMessage      string    `json:"error_message,omitempty"`
}

// Metadata returns the result fields that CNPG keeps in the Backup status.
// Lists are JSON-encoded so names containing commas survive the round-trip.
func (r Result) Metadata() map[string]string {
	return map[string]string{
		MetadataDatabases: encodeList(r.DatabasesBackedUp),
		MetadataSize:      strconv.FormatInt(r.LastBackupSize, 10),
		MetadataObjects:   encodeList(r.Objects),
	}
}

// ResultFromBackup rebuilds the result of a finished Backup from its status.
func ResultFromBackup(backup cnpgv1.Backup) Result {
	result := Result{
		BackupID:          backup.Status.BackupID,
		DatabasesBackedUp: decodeList(backup.Status.PluginMetadata[MetadataDatabases]),
		Objects:           decodeList(backup.Status.PluginMetadata[MetadataObjects]),
		ErrorMessage:      backup.Status.Error,
	}
	if size, err := strconv.ParseInt(backup.Status.PluginMetadata[MetadataSize], 10, 64); err == nil {
		result.LastBackupSize = size
	}
	if backup.Status.StartedAt != nil {
		result.StartedAt = backup.Status.StartedAt.Time
	}
	if backup.Status.StoppedAt != nil {
		result.StoppedAt = backup.Status.StoppedAt.Time
	}
	return result
}

func encodeList(values []string) string {
	if len(values) == 0 {
		return ""
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return strings.Join(values, ",")
	}
	return string(raw)
}

// decodeList reads lists written by Metadata, falling back to the legacy
// comma-separated format of earlier releases.
func decodeList(value string) []string {
	if value == "" {
		return nil
	}
	var values []string
	if err := json.Unmarshal([]byte(value), &values); err == nil {
		return values
	}
	return strings.Split(value, ",")
}

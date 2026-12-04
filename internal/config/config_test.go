package config

import "testing"

func TestParseBackupConfigDefaults(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{"bucket": "team-backups"}, Config{})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.TargetType != "s3" {
		t.Fatalf("target type %q", cfg.TargetType)
	}
	if cfg.RetentionDays != 30 {
		t.Fatalf("retention %d", cfg.RetentionDays)
	}
	if cfg.Region != "us-east-1" {
		t.Fatalf("region %q", cfg.Region)
	}
	if cfg.ObjectKeyTemplate != DefaultObjectKeyTemplate {
		t.Fatalf("object key template %q", cfg.ObjectKeyTemplate)
	}
	if cfg.BackupUser != DefaultBackupUser {
		t.Fatalf("backup user %q", cfg.BackupUser)
	}
	if cfg.SkipInaccessible != DefaultSkipInaccessible {
		t.Fatalf("skip inaccessible %v", cfg.SkipInaccessible)
	}
	if !cfg.VerifyLocalCRC {
		t.Fatal("verify local crc disabled by default")
	}
}

func TestParseBackupConfigBackupUserParameter(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{"bucket": "team-backups", "backup_user": "postgres"}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BackupUser != "postgres" {
		t.Fatalf("backup user %q", cfg.BackupUser)
	}
}

func TestParseBackupConfigCompressionParameter(t *testing.T) {
	for _, value := range []string{
		"", "0", "9", "none", "gzip", "gzip:9", "gzip:level=6", "lz4", "lz4:3", "zstd", "zstd:1", "zstd:-5",
		"zstd:level=3,long", "zstd:long=ON",
		// pg_dump checks the detail itself, so the plugin passes these through.
		"gzip:10", "zstd:abc",
	} {
		cfg, err := ParseBackupConfig(map[string]string{"bucket": "team-backups", "compression": value}, Config{})
		if err != nil {
			t.Fatalf("compression %q: %v", value, err)
		}
		if cfg.Compression != value {
			t.Fatalf("compression %q, want %q", cfg.Compression, value)
		}
	}
}

func TestParseBackupConfigCompressionDefaultsToUnset(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{"bucket": "team-backups"}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Compression != "" {
		t.Fatalf("compression %q, want unset", cfg.Compression)
	}
}

func TestParseBackupConfigRejectsInvalidCompression(t *testing.T) {
	for _, value := range []string{
		"10", "-1", "zstd1", "ztsd:1", "brotli", "ZSTD", "gzip:", " 0", "lz4 ", "zstd: 1", "zstd:1 ",
		"none:1", "none:0", "none:level=0",
	} {
		params := map[string]string{"bucket": "team-backups", "compression": value}
		if _, err := ParseBackupConfig(params, Config{}); err == nil {
			t.Fatalf("compression %q accepted", value)
		}
	}
}

func TestCheckCompressionForMajor(t *testing.T) {
	tests := []struct {
		value, major string
		ok           bool
	}{
		{"", "15", true},
		{"0", "15", true},
		{"9", "15", true},
		{"zstd:1", "15", false},
		{"lz4", "15", false},
		{"gzip", "15", false},
		{"none", "15", false},
		{"zstd:1", "16", true},
		{"lz4", "17", true},
		{"none", "18", true},
		{"0", "", true},
		{"zstd:1", "", false},
		{"zstd:1", "abc", false},
		{"zstd:1", "16.4", false},
	}
	for _, test := range tests {
		err := CheckCompressionForMajor(test.value, test.major)
		if (err == nil) != test.ok {
			t.Fatalf("compression %q on PostgreSQL %s: err %v, want ok=%v", test.value, test.major, err, test.ok)
		}
	}
}

func TestParseBackupConfigSkipInaccessibleDatabasesParameter(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{
		"bucket": "team-backups", "skip_inaccessible_databases": "true",
	}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SkipInaccessible {
		t.Fatal("expected skip inaccessible databases")
	}
}

func TestParseBackupConfigValidatesSkipInaccessibleDatabasesParameter(t *testing.T) {
	if _, err := ParseBackupConfig(map[string]string{
		"bucket": "team-backups", "skip_inaccessible_databases": "sometimes",
	}, Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseBackupConfigVerifyLocalCRCParameter(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{
		"bucket": "team-backups", "verify_local_crc": "false",
	}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.VerifyLocalCRC {
		t.Fatal("expected local crc verification disabled")
	}
}

func TestParseBackupConfigValidatesVerifyLocalCRCParameter(t *testing.T) {
	if _, err := ParseBackupConfig(map[string]string{
		"bucket": "team-backups", "verify_local_crc": "sometimes",
	}, Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseBackupConfigRegionParameter(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{"bucket": "team-backups", "region": "eu-central-1"}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Region != "eu-central-1" {
		t.Fatalf("region %q", cfg.Region)
	}
}

func TestParseBackupConfigRequiresBucket(t *testing.T) {
	if _, err := ParseBackupConfig(nil, Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseBackupConfigValidatesObjectKeyTemplate(t *testing.T) {
	for _, template := range []string{"{cluster}/{backup_id}.dump", "{cluster}/{database}.dump"} {
		if _, err := ParseBackupConfig(map[string]string{
			"bucket":              "team-backups",
			"object_key_template": template,
		}, Config{}); err == nil {
			t.Fatalf("expected error for template %q", template)
		}
	}
}

func TestParseBackupConfigAcceptsBucketSecretRef(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{
		"bucket_secret_name": "s3-credentials",
		"bucket_secret_key":  "my-bucket",
	}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BucketSecret.Name != "s3-credentials" || cfg.BucketSecret.Key != "my-bucket" {
		t.Fatalf("bucket secret ref %#v", cfg.BucketSecret)
	}
}

func TestParseBackupConfigBucketSecretRefDefaultKey(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{
		"bucket_secret_name": "s3-credentials",
	}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BucketSecret.Key != "bucket" {
		t.Fatalf("bucket secret key %q", cfg.BucketSecret.Key)
	}
}

func TestParseBackupConfigRequiresBucketOrSecretRef(t *testing.T) {
	if _, err := ParseBackupConfig(nil, Config{}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := ParseBackupConfig(map[string]string{}, Config{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseBackupConfigSecretRefs(t *testing.T) {
	cfg, err := ParseBackupConfig(map[string]string{
		"bucket":                        "team-backups",
		"access_key_id_secret_name":     "backup-s3-credentials",
		"secret_access_key_secret_name": "backup-s3-credentials",
		"endpoint_url_secret_name":      "backup-s3-credentials",
		"endpoint_url_secret_key":       "custom-endpoint",
		"region_secret_name":            "backup-s3-credentials",
	}, Config{})
	if err != nil {
		t.Fatal(err)
	}

	if cfg.AccessKeyIDSecret.Name != "backup-s3-credentials" || cfg.AccessKeyIDSecret.Key != "access-key-id" {
		t.Fatalf("access key secret ref %#v", cfg.AccessKeyIDSecret)
	}
	if cfg.SecretAccessKeySecret.Name != "backup-s3-credentials" || cfg.SecretAccessKeySecret.Key != "secret-access-key" {
		t.Fatalf("secret key secret ref %#v", cfg.SecretAccessKeySecret)
	}
	if cfg.EndpointURLSecret.Name != "backup-s3-credentials" || cfg.EndpointURLSecret.Key != "custom-endpoint" {
		t.Fatalf("endpoint secret ref %#v", cfg.EndpointURLSecret)
	}
	if cfg.RegionSecret.Name != "backup-s3-credentials" || cfg.RegionSecret.Key != "region" {
		t.Fatalf("region secret ref %#v", cfg.RegionSecret)
	}
}

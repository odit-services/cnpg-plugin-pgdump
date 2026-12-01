package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeFileSHA256Hex(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dump")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, size, err := ComputeFileSHA256Hex(path)
	if err != nil {
		t.Fatal(err)
	}
	// echo -n hello | sha256sum
	want := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got != want {
		t.Fatalf("sha256 %q, want %q", got, want)
	}
	if size != 5 {
		t.Fatalf("size %d, want 5", size)
	}
}

func TestSidecarRoundTrip(t *testing.T) {
	key := "logical/ns/cluster/app/backup-20260626T120000Z.dump"
	sidecar := SidecarKey(key)
	if sidecar != key+".sha256" {
		t.Fatalf("sidecar %q", sidecar)
	}
	if !IsSidecarKey(sidecar) || IsSidecarKey(key) {
		t.Fatal("IsSidecarKey mismatch")
	}
	dump, ok := DumpKeyFromSidecar(sidecar)
	if !ok || dump != key {
		t.Fatalf("DumpKeyFromSidecar %q %v", dump, ok)
	}

	body := FormatSidecar("abc123"+strings.Repeat("0", 58), key)
	parsed, err := ParseSidecar(body)
	if err != nil {
		t.Fatal(err)
	}
	if parsed != "abc123"+strings.Repeat("0", 58) {
		t.Fatalf("parsed %q", parsed)
	}

	if _, err := ParseSidecar([]byte("not-hex")); err == nil {
		t.Fatal("expected error for invalid sidecar")
	}
	if _, err := ParseSidecar([]byte("")); err == nil {
		t.Fatal("expected error for empty sidecar")
	}
}

func TestComputeFileChecksumsCRC64NVME(t *testing.T) {
	path := filepath.Join(t.TempDir(), "check")
	if err := os.WriteFile(path, []byte("123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, crc, _, err := ComputeFileChecksums(path)
	if err != nil {
		t.Fatal(err)
	}
	if crc != "rosUhgp5mIg=" { // CRC-64/NVME check value 0xae8b14860a799888
		t.Fatalf("crc64nvme %q", crc)
	}
}

package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

// SHA256MetadataKey is the S3 object metadata key (sent as
// x-amz-meta-sha256) holding the hex-encoded SHA-256 of the dump.
const SHA256MetadataKey = "sha256"

// SidecarSuffix is appended to a dump object key to form the key of the
// checksum sidecar object holding the dump's SHA-256.
const SidecarSuffix = ".sha256"

// SidecarKey returns the sidecar object key for a dump object key.
func SidecarKey(key string) string {
	return key + SidecarSuffix
}

// IsSidecarKey reports whether key is a checksum sidecar key.
func IsSidecarKey(key string) bool {
	return strings.HasSuffix(key, SidecarSuffix)
}

// DumpKeyFromSidecar strips the sidecar suffix. It returns ok=false when key
// is not a sidecar key.
func DumpKeyFromSidecar(key string) (dumpKey string, ok bool) {
	if !IsSidecarKey(key) {
		return "", false
	}
	return strings.TrimSuffix(key, SidecarSuffix), true
}

// ComputeFileSHA256Hex streams the file at localPath and returns its
// hex-encoded SHA-256 and its size in bytes.
func ComputeFileSHA256Hex(localPath string) (hexDigest string, size int64, err error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = file.Close() }()

	hash := sha256.New()
	written, err := io.Copy(hash, file)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), written, nil
}

// HashReaderSHA256Hex streams r and returns its hex-encoded SHA-256 and the
// number of bytes read.
func HashReaderSHA256Hex(r io.Reader) (string, int64, error) {
	hash := sha256.New()
	written, err := io.Copy(hash, r)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), written, nil
}

// FormatSidecar renders the sidecar object body for a dump. The format matches
// `sha256sum` output ("<hex>  <basename>\n") so `sha256sum -c` works when the
// sidecar sits next to the dump.
func FormatSidecar(sha256Hex, objectKey string) []byte {
	return []byte(sha256Hex + "  " + path.Base(objectKey) + "\n")
}

// ParseSidecar extracts the hex-encoded SHA-256 from a sidecar body. It
// accepts both `sha256sum`-style ("<hex>  <name>") and bare-hex bodies.
func ParseSidecar(data []byte) (string, error) {
	fields := strings.Fields(strings.TrimSpace(string(data)))
	if len(fields) == 0 {
		return "", fmt.Errorf("empty sha256 sidecar")
	}
	digest := strings.ToLower(fields[0])
	if len(digest) != 64 {
		return "", fmt.Errorf("invalid sha256 sidecar: want 64 hex chars, got %d", len(digest))
	}
	if _, err := hex.DecodeString(digest); err != nil {
		return "", fmt.Errorf("invalid sha256 sidecar: %w", err)
	}
	return digest, nil
}

// hashCopy copies src to dst while computing the hex-encoded SHA-256 of the
// transferred bytes.
func hashCopy(dst io.Writer, src io.Reader) (string, int64, error) {
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(dst, hash), src)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hash.Sum(nil)), written, nil
}

package config

import (
	"fmt"
	"regexp"
	"strconv"
)

// MinCompressionMethodMajor is the first PostgreSQL major whose pg_dump accepts a
// compression method (gzip, lz4, zstd, none) and not only a gzip level.
const MinCompressionMethodMajor = 16

var (
	compressionLevel = regexp.MustCompile(`^[0-9]$`)
	// compressionMethod allows a detail only after gzip, lz4 or zstd: pg_dump
	// rejects one after none. pg_dump itself checks the detail (level range,
	// options), so the plugin does not duplicate rules that change between releases.
	compressionMethod = regexp.MustCompile(`^(none|(gzip|lz4|zstd)(:\S+)?)$`)
)

// ValidateCompression checks the syntax of the compression parameter: a gzip level
// 0-9, a bare none, or gzip, lz4 or zstd with an optional ":detail" (e.g. zstd:1).
func ValidateCompression(value string) error {
	if value == "" || compressionLevel.MatchString(value) || compressionMethod.MatchString(value) {
		return nil
	}
	return parameterError("invalid parameter compression: " + value +
		": want a gzip level 0-9, none, or gzip, lz4 or zstd with an optional :<detail>")
}

// CheckCompressionForMajor rejects a compression method for a PostgreSQL major whose
// pg_dump only accepts a gzip level (15), or whose major cannot be parsed.
func CheckCompressionForMajor(value, major string) error {
	if value == "" || compressionLevel.MatchString(value) {
		return nil
	}
	parsed, err := strconv.Atoi(major)
	if err != nil {
		return fmt.Errorf("invalid parameter compression: %s: cannot determine PostgreSQL major version %q",
			value, major)
	}
	if parsed >= MinCompressionMethodMajor {
		return nil
	}
	return fmt.Errorf("invalid parameter compression: %s requires PostgreSQL >= %d, server is %s; use a gzip level 0-9",
		value, MinCompressionMethodMajor, major)
}

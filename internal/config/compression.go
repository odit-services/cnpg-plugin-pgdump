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
	compressionLevel  = regexp.MustCompile(`^[0-9]$`)
	compressionMethod = regexp.MustCompile(`^(none|gzip|lz4|zstd)(:[a-z0-9=,-]+)?$`)
)

// ValidateCompression checks the syntax of the compression parameter: a gzip level
// 0-9, or a method none, gzip, lz4 or zstd with an optional ":detail" (e.g. zstd:1).
func ValidateCompression(value string) error {
	if value == "" || compressionLevel.MatchString(value) || compressionMethod.MatchString(value) {
		return nil
	}
	return errInvalidParameter("compression", value)
}

// CheckCompressionForMajor rejects a compression method for a PostgreSQL major whose
// pg_dump only accepts a gzip level (14 and 15).
func CheckCompressionForMajor(value, major string) error {
	if value == "" || compressionLevel.MatchString(value) {
		return nil
	}
	parsed, err := strconv.Atoi(major)
	if err != nil || parsed >= MinCompressionMethodMajor {
		return nil
	}
	return fmt.Errorf("invalid parameter compression: %s requires PostgreSQL >= %d, server is %s; use a gzip level 0-9",
		value, MinCompressionMethodMajor, major)
}

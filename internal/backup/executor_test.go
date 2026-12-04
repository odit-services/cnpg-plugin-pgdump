package backup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListDatabasesQueryDoesNotSkipInaccessibleByDefault(t *testing.T) {
	if strings.Contains(listDatabasesQuery, "has_database_privilege") {
		t.Fatalf("default database discovery query should not skip inaccessible databases: %s", listDatabasesQuery)
	}
}

func TestListAccessibleDatabasesQueryRequiresConnectPrivilege(t *testing.T) {
	if !strings.Contains(listAccessibleDatabasesQuery, "has_database_privilege(datname, 'CONNECT')") {
		t.Fatalf("accessible database discovery query does not require CONNECT privilege: %s", listAccessibleDatabasesQuery)
	}
}

func TestBinaryForConnectionUsesServerMajor(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "pg_dump-17")
	if err := createExecutable(binary); err != nil {
		t.Fatal(err)
	}

	executor := &PGDumpExecutor{BinaryTemplate: filepath.Join(dir, "pg_dump-%s"), Timeout: time.Minute}
	got, err := executor.binaryForConnection(context.Background(), Connection{Major: "17"})
	if err != nil {
		t.Fatal(err)
	}
	if got != binary {
		t.Fatalf("binary %q", got)
	}
}

func TestBinaryForConnectionRejectsUnavailableMajor(t *testing.T) {
	executor := &PGDumpExecutor{BinaryTemplate: filepath.Join(t.TempDir(), "pg_dump-%s"), Timeout: time.Minute}
	if _, err := executor.binaryForConnection(context.Background(), Connection{Major: "19"}); err == nil {
		t.Fatal("expected error")
	}
}

func createExecutable(path string) error {
	return os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755)
}

func TestPGDumpArgsWithoutCompression(t *testing.T) {
	args := pgDumpArgs(Connection{Host: "db", Port: 5432, User: "app"}, "app", "/tmp/a.dump", "")
	for _, arg := range args {
		if strings.HasPrefix(arg, "--compress") {
			t.Fatalf("unexpected %s in %v", arg, args)
		}
	}
}

func TestPGDumpArgsWithCompression(t *testing.T) {
	args := pgDumpArgs(Connection{Host: "db", Port: 5432, User: "app"}, "app", "/tmp/a.dump", "zstd:1")
	if got := args[len(args)-1]; got != "--compress=zstd:1" {
		t.Fatalf("last arg %q in %v", got, args)
	}
}

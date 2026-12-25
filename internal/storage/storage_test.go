package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReadRevision(t *testing.T) {
	root := t.TempDir()
	first := []byte("{\"schemaVersion\":1}\n")
	if err := WriteProjectFile(root, first); err != nil {
		t.Fatalf("write: %v", err)
	}
	read, err := ReadProjectFile(ProjectPath(root))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(read, first) {
		t.Fatalf("read bytes differ: %q", read)
	}
	rev := Revision(first)
	if rev != Revision(append([]byte(nil), first...)) {
		t.Fatalf("revision is not deterministic")
	}
	if !strings.HasPrefix(rev, "sha256:") || len(rev) != len("sha256:")+64 {
		t.Fatalf("unexpected revision format %q", rev)
	}

	second := []byte("{\"schemaVersion\":1,\"name\":\"updated\"}\n")
	if err := WriteProjectFile(root, second); err != nil {
		t.Fatalf("replace: %v", err)
	}
	read, err = ReadProjectFile(ProjectPath(root))
	if err != nil {
		t.Fatalf("read replaced: %v", err)
	}
	if !bytes.Equal(read, second) {
		t.Fatalf("replacement was not applied: %q", read)
	}
	if Revision(second) == rev {
		t.Fatalf("revision did not change after replacement")
	}
	assertNoTempFiles(t, root)
}

func TestWriteFailureCleansTempAndKeepsPreviousFile(t *testing.T) {
	root := t.TempDir()
	first := []byte("{\"schemaVersion\":1}\n")
	if err := WriteProjectFile(root, first); err != nil {
		t.Fatalf("write: %v", err)
	}

	// Force the replacement step to fail by making the target a directory.
	if err := os.Remove(ProjectPath(root)); err != nil {
		t.Fatalf("remove target: %v", err)
	}
	if err := os.Mkdir(ProjectPath(root), 0o755); err != nil {
		t.Fatalf("mkdir target: %v", err)
	}
	if err := WriteProjectFile(root, []byte("{\"name\":\"replacement\"}\n")); err == nil {
		t.Fatal("expected replacement to fail when target is a directory")
	}
	assertNoTempFiles(t, root)
	info, err := os.Stat(ProjectPath(root))
	if err != nil || !info.IsDir() {
		t.Fatalf("failed write should leave the existing target untouched: %v", err)
	}
}

func TestPrepareNewProjectDir(t *testing.T) {
	parent := t.TempDir()
	fresh := filepath.Join(parent, "new-project")
	if err := PrepareNewProjectDir(fresh); err != nil {
		t.Fatalf("prepare new folder: %v", err)
	}
	info, err := os.Stat(fresh)
	if err != nil || !info.IsDir() {
		t.Fatalf("expected new folder to exist: %v", err)
	}
	// Empty existing folder is accepted.
	if err := PrepareNewProjectDir(fresh); err != nil {
		t.Fatalf("prepare empty folder: %v", err)
	}
	// Non-empty folder is rejected.
	if err := os.WriteFile(filepath.Join(fresh, "existing.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := PrepareNewProjectDir(fresh); !errors.Is(err, ErrDestinationNotEmpty) {
		t.Fatalf("expected ErrDestinationNotEmpty, got %v", err)
	}
	// A file path is rejected.
	filePath := filepath.Join(parent, "plain.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0o644); err != nil {
		t.Fatalf("write plain file: %v", err)
	}
	if err := PrepareNewProjectDir(filePath); err == nil {
		t.Fatal("expected error for file destination")
	}
}

func TestReadProjectFileMissing(t *testing.T) {
	if _, err := ReadProjectFile(filepath.Join(t.TempDir(), "missing.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected not-exist error, got %v", err)
	}
}

func assertNoTempFiles(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".project-") && strings.HasSuffix(entry.Name(), ".tmp") {
			t.Fatalf("temporary file was not cleaned up: %s", entry.Name())
		}
	}
}

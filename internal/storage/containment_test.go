package storage

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveExistingFileRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "assets", "images")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	file := filepath.Join(nested, "pic.png")
	if err := os.WriteFile(file, []byte("png"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	resolved, err := ResolveExistingFile(root, "assets/images/pic.png")
	if err != nil {
		t.Fatalf("resolve valid file: %v", err)
	}
	if !strings.EqualFold(resolved, file) {
		t.Fatalf("unexpected resolution %q", resolved)
	}

	sibling := root + "-sibling"
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatalf("mkdir sibling: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sibling, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatalf("write secret: %v", err)
	}
	cases := []string{
		"../" + filepath.Base(sibling) + "/secret.txt",
		"assets/images/../../outside.txt",
		"assets\\images\\pic.png",
		"/etc/passwd",
		"C:/Windows/System32/drivers/etc/hosts",
		"assets/images/CON.png",
		"assets/images/pic.png:stream",
		"assets/images/.",
		"",
	}
	for _, rel := range cases {
		if _, err := ResolveExistingFile(root, rel); err == nil {
			t.Fatalf("expected rejection for %q", rel)
		}
	}

	// A directory is not a regular file.
	if _, err := ResolveExistingFile(root, "assets/images"); err == nil {
		t.Fatal("expected directory rejection")
	}
}

func TestResolveExistingFileRejectsSymlinksAndJunctions(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatalf("write secret: %v", err)
	}

	linkDir := filepath.Join(root, "assets", "images")
	if err := os.MkdirAll(filepath.Dir(linkDir), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	linked := false
	if err := os.Symlink(outside, linkDir); err == nil {
		linked = true
	} else if err := exec.Command("cmd", "/c", "mklink", "/J", linkDir, outside).Run(); err == nil {
		linked = true
	}
	if !linked {
		t.Skip("symlink and junction creation are unavailable in this environment")
	}
	if _, err := ResolveExistingFile(root, "assets/images/secret.txt"); !errors.Is(err, ErrReparsePoint) {
		t.Fatalf("expected ErrReparsePoint, got %v", err)
	}
	if _, err := PrepareWithinRoot(root, "assets/images/new.txt"); !errors.Is(err, ErrReparsePoint) {
		t.Fatalf("expected ErrReparsePoint when writing through a link, got %v", err)
	}
}

func TestPrepareWithinRootAndLayout(t *testing.T) {
	root := t.TempDir()
	dest, err := PrepareWithinRoot(root, "assets/fonts/new.ttf")
	if err != nil {
		t.Fatalf("prepare destination: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(dest)); err != nil {
		t.Fatalf("parent directory was not created: %v", err)
	}
	if err := os.WriteFile(dest, []byte("font"), 0o644); err != nil {
		t.Fatalf("write destination: %v", err)
	}
	if _, err := PrepareWithinRoot(root, "assets/fonts/new.ttf"); err == nil {
		t.Fatal("expected existing destination to be rejected")
	}

	layoutRoot := t.TempDir()
	if err := EnsureProjectLayout(layoutRoot); err != nil {
		t.Fatalf("ensure layout: %v", err)
	}
	for _, rel := range []string{"assets/images", "assets/audio", "assets/video", "assets/fonts", ".scenekit/recovery", ".scenekit/backups", ".scenekit/conflicts"} {
		info, err := os.Stat(filepath.Join(layoutRoot, filepath.FromSlash(rel)))
		if err != nil || !info.IsDir() {
			t.Fatalf("expected layout directory %s: %v", rel, err)
		}
	}
}

func TestWriteConflictCopy(t *testing.T) {
	root := t.TempDir()
	data := []byte(`{"schemaVersion":1}`)
	rel, err := WriteConflictCopy(root, data)
	if err != nil {
		t.Fatalf("write conflict copy: %v", err)
	}
	if !strings.HasPrefix(rel, ".scenekit/conflicts/") {
		t.Fatalf("unexpected conflict path %q", rel)
	}
	read, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read conflict copy: %v", err)
	}
	if !bytes.Equal(read, data) {
		t.Fatalf("conflict copy differs")
	}
	rel2, err := WriteConflictCopy(root, []byte(`{"schemaVersion":1,"n":2}`))
	if err != nil {
		t.Fatalf("second conflict copy: %v", err)
	}
	if rel2 == rel {
		t.Fatalf("conflict copies must be unique")
	}
}

func TestWriteFileAtomicAndCopyExclusive(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "export.json")
	if err := WriteFileAtomic(dest, []byte("first")); err != nil {
		t.Fatalf("write atomic: %v", err)
	}
	if err := WriteFileAtomic(dest, []byte("second")); err != nil {
		t.Fatalf("replace atomic: %v", err)
	}
	read, _ := os.ReadFile(dest)
	if string(read) != "second" {
		t.Fatalf("unexpected content %q", read)
	}

	source := filepath.Join(dir, "source.bin")
	if err := os.WriteFile(source, []byte("payload"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	target := filepath.Join(dir, "copy.bin")
	size, err := CopyFileExclusive(source, target, 100)
	if err != nil || size != 7 {
		t.Fatalf("copy: size=%d err=%v", size, err)
	}
	if _, err := CopyFileExclusive(source, target, 100); err == nil {
		t.Fatal("copy must not overwrite an existing destination")
	}
	tooSmall := filepath.Join(dir, "small.bin")
	if _, err := CopyFileExclusive(source, tooSmall, 3); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
	if _, err := os.Stat(tooSmall); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial copy should be removed")
	}
}

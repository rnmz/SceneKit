// Package storage owns reliable project file reads and writes below an
// authorized project root.
package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"scenekit/internal/project"
)

// ProjectFileName is the canonical project document inside a project folder.
const ProjectFileName = "project.json"

var (
	// ErrDestinationNotEmpty means a new project was requested in a folder that
	// already contains files.
	ErrDestinationNotEmpty = errors.New("destination folder is not empty")
	// ErrProjectTooLarge means the project file exceeds the supported input bound.
	ErrProjectTooLarge = errors.New("project file exceeds the size limit")
	// ErrDestinationNotFolder means the selected destination is an existing file.
	ErrDestinationNotFolder = errors.New("destination is not a folder")
)

// ProjectPath returns the canonical document path for a project root.
func ProjectPath(root string) string {
	return filepath.Join(root, ProjectFileName)
}

// Revision returns a stable content revision for canonical file bytes.
func Revision(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ReadProjectFile reads a project document with a bounded input size.
func ReadProjectFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, project.MaxProjectBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > project.MaxProjectBytes {
		return nil, ErrProjectTooLarge
	}
	return data, nil
}

// PrepareNewProjectDir creates a missing destination folder or verifies that an
// existing folder is empty. It fails safely on collisions.
func PrepareNewProjectDir(path string) error {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return os.MkdirAll(path, 0o755)
	case err != nil:
		return err
	case !info.IsDir():
		return ErrDestinationNotFolder
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return ErrDestinationNotEmpty
	}
	return nil
}

// ErrFileTooLarge means a copied source grew past its bounded size.
var ErrFileTooLarge = errors.New("source file exceeds the size limit")

// CopyFileExclusive copies a regular source file to a new destination file. It
// never overwrites an existing destination and removes a partial copy on error.
func CopyFileExclusive(source, destination string, maxBytes int64) (int64, error) {
	info, err := os.Lstat(source)
	if err != nil {
		return 0, err
	}
	if isReparseOrSymlink(info) || !info.Mode().IsRegular() {
		return 0, fmt.Errorf("source is not a regular file")
	}
	src, err := os.Open(source)
	if err != nil {
		return 0, err
	}
	defer src.Close()
	dst, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return 0, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(destination)
		}
	}()
	written, err := io.Copy(dst, io.LimitReader(src, maxBytes+1))
	if err != nil {
		_ = dst.Close()
		return 0, err
	}
	if written > maxBytes {
		_ = dst.Close()
		return 0, ErrFileTooLarge
	}
	if err := dst.Sync(); err != nil {
		_ = dst.Close()
		return 0, err
	}
	if err := dst.Close(); err != nil {
		return 0, err
	}
	cleanup = false
	return written, nil
}

// WriteProjectFile writes the canonical document through a uniquely created
// sibling temporary file, flushes it, and replaces project.json. On failure the
// previous document is left in place and the temporary file is removed.
func WriteProjectFile(root string, data []byte) error {
	target := ProjectPath(root)
	tmp, err := os.CreateTemp(root, ".project-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

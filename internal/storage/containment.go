package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"scenekit/internal/project"
)

var (
	// ErrOutsideRoot means a project-relative path escapes the authorized root.
	ErrOutsideRoot = errors.New("path is outside the project root")
	// ErrReparsePoint means a path component is a symlink, junction or reparse point.
	ErrReparsePoint = errors.New("path contains a symlink or reparse point")
)

// ResolveExistingFile resolves a project-relative path to an existing regular
// file contained by root. Every component below root is checked so symlink,
// junction and reparse-point escapes fail closed.
func ResolveExistingFile(root, relPath string) (string, error) {
	root = filepath.Clean(root)
	if err := project.ValidateRelativePath(relPath); err != nil {
		return "", fmt.Errorf("%w: %v", ErrOutsideRoot, err)
	}
	parts := strings.Split(relPath, "/")
	current := root
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			return "", err
		}
		if isReparseOrSymlink(info) {
			return "", ErrReparsePoint
		}
		if i < len(parts)-1 {
			if !info.IsDir() {
				return "", fmt.Errorf("path component is not a directory")
			}
		} else if !info.Mode().IsRegular() {
			return "", fmt.Errorf("path is not a regular file")
		}
	}
	if !withinRoot(root, current) {
		return "", ErrOutsideRoot
	}
	return current, nil
}

// PrepareWithinRoot resolves a project-relative destination path, creating
// missing parent directories only after verifying each existing component is a
// real directory inside root. The final file must not exist yet.
func PrepareWithinRoot(root, relPath string) (string, error) {
	root = filepath.Clean(root)
	if err := project.ValidateRelativePath(relPath); err != nil {
		return "", fmt.Errorf("%w: %v", ErrOutsideRoot, err)
	}
	parts := strings.Split(relPath, "/")
	current := root
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if i == len(parts)-1 {
				break
			}
			if err := os.Mkdir(current, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if err != nil {
			return "", err
		}
		if isReparseOrSymlink(info) {
			return "", ErrReparsePoint
		}
		if i < len(parts)-1 {
			if !info.IsDir() {
				return "", fmt.Errorf("path component is not a directory")
			}
			continue
		}
		return "", fmt.Errorf("destination already exists")
	}
	if !withinRoot(root, current) {
		return "", ErrOutsideRoot
	}
	return current, nil
}

// EnsureProjectLayout creates the standard project-owned directories. Existing
// components must be real directories; reparse points fail closed.
func EnsureProjectLayout(root string) error {
	dirs := []string{
		"assets/images",
		"assets/audio",
		"assets/video",
		"assets/fonts",
		".scenekit/recovery",
		".scenekit/backups",
		".scenekit/conflicts",
	}
	for _, rel := range dirs {
		if _, err := PrepareDirectory(root, rel); err != nil {
			return err
		}
	}
	return nil
}

// PrepareDirectory resolves a project-relative directory, creating it and its
// parents when missing and rejecting reparse points.
func PrepareDirectory(root, relPath string) (string, error) {
	root = filepath.Clean(root)
	if err := project.ValidateRelativePath(relPath); err != nil {
		return "", fmt.Errorf("%w: %v", ErrOutsideRoot, err)
	}
	current := root
	for _, part := range strings.Split(relPath, "/") {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(current, 0o755); err != nil {
				return "", err
			}
			continue
		}
		if err != nil {
			return "", err
		}
		if isReparseOrSymlink(info) {
			return "", ErrReparsePoint
		}
		if !info.IsDir() {
			return "", fmt.Errorf("path component is not a directory")
		}
	}
	if !withinRoot(root, current) {
		return "", ErrOutsideRoot
	}
	return current, nil
}

// WriteConflictCopy stores an attempted in-memory snapshot under
// .scenekit/conflicts and returns its project-relative path. The canonical
// document is never touched.
func WriteConflictCopy(root string, data []byte) (string, error) {
	dir, err := PrepareDirectory(root, ".scenekit/conflicts")
	if err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "conflict-*.json")
	if err != nil {
		return "", err
	}
	name := file.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(name)
		}
	}()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	cleanup = false
	return ".scenekit/conflicts/" + filepath.Base(name), nil
}

// WriteFileAtomic writes data to a destination path through a uniquely created
// sibling temporary file. It is used for explicit JSON export destinations.
func WriteFileAtomic(destination string, data []byte) error {
	dir := filepath.Dir(destination)
	tmp, err := os.CreateTemp(dir, ".scenekit-export-*.tmp")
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
	if err := os.Rename(tmpName, destination); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func withinRoot(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

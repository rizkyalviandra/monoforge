// Package fsutil provides cross-OS filesystem helpers for monoforge:
// path validation that is safe on Linux, macOS and Windows, target directory
// inspection, and staged (atomic) commits of generated output.
package fsutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Errors returned by this package. Use errors.Is to match them.
var (
	ErrInvalidPath    = errors.New("invalid path")
	ErrNotDir         = errors.New("target exists and is not a directory")
	ErrTargetNotEmpty = errors.New("target directory is not empty (use --force to overwrite conflicting files)")
	ErrConflict       = errors.New("file/directory type conflict in target")
)

// State describes a target directory before generation.
type State int

// Target directory states.
const (
	StateMissing State = iota + 1
	StateEmpty
	StateNonEmpty
)

func (s State) String() string {
	switch s {
	case StateMissing:
		return "missing"
	case StateEmpty:
		return "empty"
	case StateNonEmpty:
		return "non-empty"
	}
	return "unknown"
}

const (
	dirPerm     = 0o755
	filePerm    = 0o644
	stagingGlob = ".monoforge-staging-*"
)

// windowsReserved are device names Windows refuses as a file name, with or
// without an extension.
var windowsReserved = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// ValidateComponent checks a single path element for names that are illegal
// on any supported OS: empty names, < > : " / \ | ? *, control characters,
// a trailing dot or space, and Windows reserved device names.
// "." and ".." are allowed.
func ValidateComponent(name string) error {
	if name == "." || name == ".." {
		return nil
	}
	if name == "" {
		return fmt.Errorf("%w: empty path element", ErrInvalidPath)
	}
	for _, r := range name {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return fmt.Errorf("%w: %q contains illegal character %q", ErrInvalidPath, name, r)
		}
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return fmt.Errorf("%w: %q must not end with a dot or space", ErrInvalidPath, name)
	}
	base, _, _ := strings.Cut(name, ".")
	if windowsReserved[strings.ToLower(base)] {
		return fmt.Errorf("%w: %q is a reserved name on Windows", ErrInvalidPath, name)
	}
	return nil
}

// ValidatePath checks every element of an OS path with ValidateComponent.
// The volume name (e.g. "C:" on Windows) is not checked.
func ValidatePath(p string) error {
	if p == "" {
		return fmt.Errorf("%w: empty path", ErrInvalidPath)
	}
	rest := p[len(filepath.VolumeName(p)):]
	parts := strings.FieldsFunc(rest, func(r rune) bool { return r == '/' || r == filepath.Separator })
	for _, part := range parts {
		if err := ValidateComponent(part); err != nil {
			return err
		}
	}
	return nil
}

// Inspect validates dir and reports whether it is missing, empty or non-empty.
func Inspect(dir string) (State, error) {
	if err := ValidatePath(dir); err != nil {
		return 0, err
	}
	fi, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return StateMissing, nil
	}
	if err != nil {
		return 0, err
	}
	if !fi.IsDir() {
		return 0, fmt.Errorf("%w: %s", ErrNotDir, dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	if len(entries) == 0 {
		return StateEmpty, nil
	}
	return StateNonEmpty, nil
}

// NewStaging creates a fresh staging directory next to target (same parent,
// so the final os.Rename stays on one filesystem and is atomic). The parent is
// created if needed. Callers must remove the staging dir on failure.
func NewStaging(target string) (string, error) {
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, dirPerm); err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, stagingGlob)
}

// WriteFile writes data to root/rel, creating parent directories. rel is a
// slash-separated relative path (as produced from an io/fs tree); it must not
// be absolute, escape root, or contain illegal path elements.
func WriteFile(root, rel string, data []byte) error {
	clean := path.Clean(rel)
	if rel == "" || path.IsAbs(rel) || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("%w: %q must be a relative path inside the output", ErrInvalidPath, rel)
	}
	for _, part := range strings.Split(clean, "/") {
		if err := ValidateComponent(part); err != nil {
			return err
		}
	}
	dst := filepath.Join(root, filepath.FromSlash(clean))
	if err := os.MkdirAll(filepath.Dir(dst), dirPerm); err != nil {
		return err
	}
	return os.WriteFile(dst, data, filePerm)
}

// Commit moves a fully rendered staging dir into target.
//
//   - target missing: a single atomic os.Rename.
//   - target empty: the empty dir is removed, then renamed into place.
//   - target non-empty: ErrTargetNotEmpty unless force. With force, files are
//     moved one by one, overwriting conflicting files and leaving every other
//     file in target untouched. Type conflicts (file vs directory) are
//     detected before anything is moved. Atomicity is per file, not per tree.
//
// On success the staging dir no longer exists. On failure the caller owns
// cleanup of staging.
func Commit(staging, target string, force bool) error {
	if _, err := os.Stat(staging); err != nil {
		return fmt.Errorf("staging dir: %w", err)
	}
	state, err := Inspect(target)
	if err != nil {
		return err
	}
	switch state {
	case StateMissing:
		return os.Rename(staging, target)
	case StateEmpty:
		if err := os.Remove(target); err != nil {
			return err
		}
		return os.Rename(staging, target)
	default:
		if !force {
			return fmt.Errorf("%w: %s", ErrTargetNotEmpty, target)
		}
		if err := mergeTree(staging, target); err != nil {
			return err
		}
		return os.RemoveAll(staging)
	}
}

// mergeTree moves every file under src into the same relative path under dst.
// It first scans for file/dir type conflicts so that a conflicting tree leaves
// dst untouched.
func mergeTree(src, dst string) error {
	if err := walk(src, dst, checkConflict); err != nil {
		return err
	}
	return walk(src, dst, moveEntry)
}

func walk(src, dst string, fn func(from, to string, isDir bool) error) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil || rel == "." {
			return err
		}
		return fn(p, filepath.Join(dst, rel), d.IsDir())
	})
}

func checkConflict(_, to string, isDir bool) error {
	fi, err := os.Lstat(to)
	if err != nil {
		return nil //nolint:nilerr // missing destination is not a conflict
	}
	if fi.IsDir() != isDir {
		return fmt.Errorf("%w: %s", ErrConflict, to)
	}
	return nil
}

func moveEntry(from, to string, isDir bool) error {
	if isDir {
		return os.MkdirAll(to, dirPerm)
	}
	return os.Rename(from, to)
}

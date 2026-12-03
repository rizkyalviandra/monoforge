package fsutil_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rizkyalviandra/monoforge/internal/fsutil"
)

func TestValidateComponent(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"plain", "app", false},
		{"dotfile", ".env.example", false},
		{"dot", ".", false},
		{"dotdot", "..", false},
		{"unicode", "aplikasi-ü", false},
		{"empty", "", true},
		{"lt", "a<b", true},
		{"gt", "a>b", true},
		{"colon", "a:b", true},
		{"quote", `a"b`, true},
		{"slash", "a/b", true},
		{"backslash", `a\b`, true},
		{"pipe", "a|b", true},
		{"question", "a?b", true},
		{"star", "a*b", true},
		{"control char", "a\x01b", true},
		{"trailing dot", "app.", true},
		{"trailing space", "app ", true},
		{"reserved CON", "CON", true},
		{"reserved nul with ext", "nul.txt", true},
		{"reserved com1 mixed case", "Com1.tar.gz", true},
		{"reserved-like ok", "console", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fsutil.ValidateComponent(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateComponent(%q) = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, fsutil.ErrInvalidPath) {
				t.Fatalf("expected ErrInvalidPath, got %v", err)
			}
		})
	}
}

func TestValidatePath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"relative", filepath.Join("out", "my-app"), false},
		{"dot relative", filepath.Join(".", "my-app"), false},
		{"parent relative", filepath.Join("..", "my-app"), false},
		{"temp dir absolute", t.TempDir(), false},
		{"empty", "", true},
		{"illegal component", filepath.Join("out", "a*b"), true},
		{"trailing dot component", filepath.Join("out.", "x"), true},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests,
			struct {
				name    string
				input   string
				wantErr bool
			}{"windows volume", `C:\work\my-app`, false},
			struct {
				name    string
				input   string
				wantErr bool
			}{"windows forward slash", `C:/work/my-app`, false},
		)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fsutil.ValidatePath(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidatePath(%q) = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestInspect(t *testing.T) {
	root := t.TempDir()
	empty := filepath.Join(root, "empty")
	mustMkdir(t, empty)
	full := filepath.Join(root, "full")
	mustWrite(t, filepath.Join(full, "a.txt"), "a")
	file := filepath.Join(root, "file")
	mustWrite(t, file, "x")

	tests := []struct {
		name    string
		path    string
		want    fsutil.State
		wantErr error
	}{
		{"missing", filepath.Join(root, "nope"), fsutil.StateMissing, nil},
		{"empty", empty, fsutil.StateEmpty, nil},
		{"non-empty", full, fsutil.StateNonEmpty, nil},
		{"is a file", file, 0, fsutil.ErrNotDir},
		{"invalid path", filepath.Join(root, "a|b"), 0, fsutil.ErrInvalidPath},
		{"parent is file", filepath.Join(file, "child"), 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fsutil.Inspect(tt.path)
			if tt.name == "parent is file" {
				if runtime.GOOS == "windows" {
					t.Skip("Windows reports a missing path, not ENOTDIR")
				}
				if err == nil {
					t.Fatal("expected error when parent is a file")
				}
				return
			}
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("state = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInspectUnreadable(t *testing.T) {
	skipIfNoPermissionModel(t)
	dir := filepath.Join(t.TempDir(), "locked")
	mustWrite(t, filepath.Join(dir, "a"), "a")
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if _, err := fsutil.Inspect(dir); err == nil {
		t.Fatal("expected error reading unreadable dir")
	}
}

func TestStateString(t *testing.T) {
	tests := map[fsutil.State]string{
		fsutil.StateMissing:  "missing",
		fsutil.StateEmpty:    "empty",
		fsutil.StateNonEmpty: "non-empty",
		fsutil.State(99):     "unknown",
	}
	for s, want := range tests {
		if got := s.String(); got != want {
			t.Errorf("State(%d).String() = %q, want %q", int(s), got, want)
		}
	}
}

func TestNewStaging(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "nested", "my-app")
	staging, err := fsutil.NewStaging(target)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(staging) != filepath.Dir(target) {
		t.Fatalf("staging %q not a sibling of target %q", staging, target)
	}
	if !strings.HasPrefix(filepath.Base(staging), ".monoforge-staging-") {
		t.Fatalf("unexpected staging name %q", staging)
	}
	if fi, err := os.Stat(staging); err != nil || !fi.IsDir() {
		t.Fatalf("staging not created: %v", err)
	}

	file := filepath.Join(root, "file")
	mustWrite(t, file, "x")
	if _, err := fsutil.NewStaging(filepath.Join(file, "app")); err == nil {
		t.Fatal("expected error when parent is a file")
	}
}

func TestWriteFile(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "blocker"), "x")

	tests := []struct {
		name    string
		rel     string
		wantErr bool
	}{
		{"top level", "README.md", false},
		{"nested slash path", "apps/api/cmd/api/main.go", false},
		{"dotfile", "infra/.env.example", false},
		{"empty", "", true},
		{"absolute", "/etc/passwd", true},
		{"escape", "../outside.txt", true},
		{"escape nested", "a/../../outside.txt", true},
		{"illegal char", "apps/a:b/x", true},
		{"backslash", `apps\api\x`, true},
		{"parent is file", "blocker/x.txt", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fsutil.WriteFile(root, tt.rel, []byte("data"))
			if (err != nil) != tt.wantErr {
				t.Fatalf("WriteFile(%q) = %v, wantErr %v", tt.rel, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(tt.rel)))
			if err != nil || string(got) != "data" {
				t.Fatalf("content = %q, err = %v", got, err)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "outside.txt")); err == nil {
		t.Fatal("file escaped root")
	}
}

func TestWriteFileOverwriteDir(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "dir"))
	if err := fsutil.WriteFile(root, "dir", []byte("x")); err == nil {
		t.Fatal("expected error writing over a directory")
	}
}

func TestCommit(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T, target string) // prepare target
		force     bool
		wantErr   error
		wantFiles map[string]string // rel -> content after commit
	}{
		{
			name:      "missing target",
			setup:     func(*testing.T, string) {},
			wantFiles: map[string]string{"a.txt": "new-a", "sub/b.txt": "new-b"},
		},
		{
			name:      "empty target",
			setup:     func(t *testing.T, target string) { mustMkdir(t, target) },
			wantFiles: map[string]string{"a.txt": "new-a", "sub/b.txt": "new-b"},
		},
		{
			name:    "non-empty without force",
			setup:   func(t *testing.T, target string) { mustWrite(t, filepath.Join(target, "keep.txt"), "old") },
			wantErr: fsutil.ErrTargetNotEmpty,
			wantFiles: map[string]string{
				"keep.txt": "old",
			},
		},
		{
			name: "non-empty with force overwrites conflicts only",
			setup: func(t *testing.T, target string) {
				mustWrite(t, filepath.Join(target, "keep.txt"), "old")
				mustWrite(t, filepath.Join(target, "a.txt"), "old-a")
				mustWrite(t, filepath.Join(target, "sub", "other.txt"), "old-other")
			},
			force: true,
			wantFiles: map[string]string{
				"keep.txt":      "old",
				"a.txt":         "new-a",
				"sub/b.txt":     "new-b",
				"sub/other.txt": "old-other",
			},
		},
		{
			name: "force: target has dir where staging has file",
			setup: func(t *testing.T, target string) {
				mustWrite(t, filepath.Join(target, "a.txt", "inner"), "x")
			},
			force:   true,
			wantErr: fsutil.ErrConflict,
		},
		{
			name: "force: target has file where staging has dir",
			setup: func(t *testing.T, target string) {
				mustWrite(t, filepath.Join(target, "sub"), "x")
			},
			force:   true,
			wantErr: fsutil.ErrConflict,
		},
		{
			name:    "target is a file",
			setup:   func(t *testing.T, target string) { mustWrite(t, target, "x") },
			wantErr: fsutil.ErrNotDir,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "my-app")
			tt.setup(t, target)
			staging, err := fsutil.NewStaging(target)
			if err != nil {
				t.Fatal(err)
			}
			mustWrite(t, filepath.Join(staging, "a.txt"), "new-a")
			mustWrite(t, filepath.Join(staging, "sub", "b.txt"), "new-b")

			err = fsutil.Commit(staging, target, tt.force)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			} else if _, statErr := os.Stat(staging); !os.IsNotExist(statErr) {
				t.Fatalf("staging dir should be gone after commit, stat err = %v", statErr)
			}
			for rel, want := range tt.wantFiles {
				got, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(rel)))
				if err != nil {
					t.Fatalf("read %s: %v", rel, err)
				}
				if string(got) != want {
					t.Fatalf("%s = %q, want %q", rel, got, want)
				}
			}
		})
	}
}

func TestCommitMissingStaging(t *testing.T) {
	root := t.TempDir()
	tests := []struct {
		name  string
		setup func(target string)
		force bool
	}{
		{"missing target", func(string) {}, false},
		{"empty target", func(target string) { mustMkdir(t, target) }, false},
		{"force merge", func(target string) { mustWrite(t, filepath.Join(target, "x"), "x") }, true},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := filepath.Join(root, "t"+string(rune('a'+i)))
			tt.setup(target)
			if err := fsutil.Commit(filepath.Join(root, "no-staging"), target, tt.force); err == nil {
				t.Fatal("expected error for missing staging dir")
			}
		})
	}
}

func skipIfNoPermissionModel(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions not enforced on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores permission bits")
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

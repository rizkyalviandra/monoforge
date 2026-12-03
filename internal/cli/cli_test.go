package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/charmbracelet/huh"

	"github.com/rizkyalviandra/monoforge/internal/domain"
	"github.com/rizkyalviandra/monoforge/templates"
)

type harness struct {
	env        Env
	out, err   *bytes.Buffer
	prompted   *Missing
	gitDirs    []string
	promptFunc PromptFunc
	gitErr     error
}

func newHarness(interactive bool) *harness {
	h := &harness{out: &bytes.Buffer{}, err: &bytes.Buffer{}}
	h.env = Env{
		Stdin:       strings.NewReader(""),
		Stdout:      h.out,
		Stderr:      h.err,
		Interactive: interactive,
		Templates:   templates.FS,
		Prompt: func(cfg *domain.Config, m Missing) error {
			h.prompted = &m
			if h.promptFunc != nil {
				return h.promptFunc(cfg, m)
			}
			return nil
		},
		RunGit: func(dir string) error {
			h.gitDirs = append(h.gitDirs, dir)
			return h.gitErr
		},
	}
	return h
}

func (h *harness) run(args ...string) int { return Run(args, h.env, "1.2.3") }

func TestRunNonInteractive(t *testing.T) {
	tests := []struct {
		name       string
		args       func(dir string) []string
		wantCode   int
		wantOut    []string
		wantErr    []string
		wantFiles  []string
		wantAbsent []string
	}{
		{
			name:       "full flags",
			args:       func(d string) []string { return []string{"new", "my-app", "--dir", d, "--api", "go", "--web", "react"} },
			wantOut:    []string{"Created my-app", "apps/api", "apps/web", "infra", "cd " + "", "task dev"},
			wantFiles:  []string{"README.md", "apps/api/README.md", "apps/web/README.md", "infra/docker-compose.yml", "packages/contracts/openapi.yaml"},
			wantAbsent: []string{"apps/mobile"},
		},
		{
			name: "name flag and no-infra",
			args: func(d string) []string {
				return []string{"new", "--name", "shop", "--dir", d, "--mobile", "flutter", "--no-infra"}
			},
			wantFiles:  []string{"apps/mobile/README.md"},
			wantAbsent: []string{"infra", "apps/api", "apps/web"},
		},
		{
			name:      "same name as arg and flag",
			args:      func(d string) []string { return []string{"new", "shop", "--name", "shop", "--dir", d, "--web", "vue"} },
			wantFiles: []string{"apps/web/README.md"},
		},
		{
			name:     "name conflict",
			args:     func(d string) []string { return []string{"new", "shop", "--name", "other", "--dir", d, "--web", "vue"} },
			wantCode: ExitError,
			wantErr:  []string{"different values", "Example:", "monoforge new my-app --api go --web react"},
		},
		{
			name:     "missing name",
			args:     func(d string) []string { return []string{"new", "--dir", d, "--api", "go"} },
			wantCode: ExitError,
			wantErr:  []string{"project name is required", "Example:"},
		},
		{
			name:     "invalid slot",
			args:     func(d string) []string { return []string{"new", "my-app", "--dir", d, "--api", "php"} },
			wantCode: ExitError,
			wantErr:  []string{`--api "php"`, "go, rails, rust, ts, dotnet, none"},
		},
		{
			name:     "no active slot",
			args:     func(d string) []string { return []string{"new", "my-app", "--dir", d} },
			wantCode: ExitError,
			wantErr:  []string{"at least one of"},
		},
		{
			name:     "too many args",
			args:     func(string) []string { return []string{"new", "a", "b"} },
			wantCode: ExitError,
			wantErr:  []string{"accepts at most 1 arg"},
		},
		{
			name:     "unknown flag",
			args:     func(string) []string { return []string{"new", "a", "--nope"} },
			wantCode: ExitError,
			wantErr:  []string{"unknown flag"},
		},
		{
			name:    "version",
			args:    func(string) []string { return []string{"--version"} },
			wantOut: []string{"1.2.3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "proj")
			h := newHarness(false)
			code := h.run(tt.args(dir)...)
			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstderr: %s", code, tt.wantCode, h.err)
			}
			for _, s := range tt.wantOut {
				if !strings.Contains(h.out.String(), s) {
					t.Errorf("stdout missing %q:\n%s", s, h.out)
				}
			}
			for _, s := range tt.wantErr {
				if !strings.Contains(h.err.String(), s) {
					t.Errorf("stderr missing %q:\n%s", s, h.err)
				}
			}
			for _, f := range tt.wantFiles {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
					t.Errorf("missing %s: %v", f, err)
				}
			}
			for _, f := range tt.wantAbsent {
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err == nil {
					t.Errorf("%s should not exist", f)
				}
			}
			if h.prompted != nil {
				t.Error("non-interactive run must not prompt")
			}
		})
	}
}

func TestRunForce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newHarness(false)
	if code := h.run("new", "my-app", "--dir", dir, "--api", "go"); code != ExitError {
		t.Fatalf("expected failure on non-empty dir, got %d", code)
	}
	if !strings.Contains(h.err.String(), "--force") {
		t.Fatalf("error should mention --force: %s", h.err)
	}
	h = newHarness(false)
	if code := h.run("new", "my-app", "--dir", dir, "--api", "go", "--force"); code != ExitOK {
		t.Fatalf("force run failed: %s", h.err)
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil {
		t.Fatal("unrelated file must survive --force")
	}
}

func TestRunInteractive(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		prompt      PromptFunc
		wantPrompt  *Missing
		wantCode    int
		wantStderr  string
		wantGitRuns int
		gitErr      error
	}{
		{
			name: "prompts only missing fields",
			args: []string{"new", "my-app", "--api", "go", "--git=false"},
			prompt: func(cfg *domain.Config, _ Missing) error {
				cfg.Web = domain.WebSvelte
				return nil
			},
			wantPrompt: &Missing{Dir: true, Web: true, Mobile: true},
		},
		{
			name: "prompt supplies everything",
			args: []string{"new"},
			prompt: func(cfg *domain.Config, _ Missing) error {
				cfg.Name, cfg.API, cfg.Git = "from-prompt", domain.APIRust, true
				return nil
			},
			wantPrompt:  &Missing{Name: true, Dir: true, API: true, Web: true, Mobile: true, Git: true},
			wantGitRuns: 1,
		},
		{
			name:       "--yes skips prompt",
			args:       []string{"new", "my-app", "--api", "go", "--yes"},
			wantPrompt: nil,
		},
		{
			name:       "nothing missing skips prompt",
			args:       []string{"new", "my-app", "--api", "go", "--web", "none", "--mobile", "none", "--git=false"},
			wantPrompt: nil,
		},
		{
			name:       "abort",
			args:       []string{"new"},
			prompt:     func(*domain.Config, Missing) error { return ErrAborted },
			wantPrompt: &Missing{Name: true, Dir: true, API: true, Web: true, Mobile: true, Git: true},
			wantCode:   ExitAborted,
			wantStderr: "Aborted.",
		},
		{
			name:       "prompt error",
			args:       []string{"new"},
			prompt:     func(*domain.Config, Missing) error { return errors.New("tty gone") },
			wantPrompt: &Missing{Name: true, Dir: true, API: true, Web: true, Mobile: true, Git: true},
			wantCode:   ExitError,
			wantStderr: "tty gone",
		},
		{
			name:        "git failure is a warning",
			args:        []string{"new", "my-app", "--api", "go", "--git", "--yes"},
			gitErr:      ErrGitNotFound,
			wantGitRuns: 1,
			wantStderr:  "Warning: git init skipped: git not found",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "proj")
			h := newHarness(true)
			h.gitErr = tt.gitErr
			h.promptFunc = func(cfg *domain.Config, m Missing) error {
				if !m.Dir {
					return nil
				}
				cfg.Dir = dir
				if tt.prompt != nil {
					return tt.prompt(cfg, m)
				}
				return nil
			}
			args := tt.args
			if tt.wantPrompt == nil || !tt.wantPrompt.Dir {
				args = append(args, "--dir", dir)
			}
			code := h.run(args...)
			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstderr: %s", code, tt.wantCode, h.err)
			}
			switch {
			case tt.wantPrompt == nil && h.prompted != nil:
				t.Fatalf("unexpected prompt with %+v", *h.prompted)
			case tt.wantPrompt != nil && h.prompted == nil:
				t.Fatal("expected prompt")
			case tt.wantPrompt != nil && *h.prompted != *tt.wantPrompt:
				t.Fatalf("missing = %+v, want %+v", *h.prompted, *tt.wantPrompt)
			}
			if len(h.gitDirs) != tt.wantGitRuns {
				t.Fatalf("git runs = %d, want %d", len(h.gitDirs), tt.wantGitRuns)
			}
			if tt.wantGitRuns > 0 && h.gitDirs[0] != dir {
				t.Fatalf("git ran in %q, want %q", h.gitDirs[0], dir)
			}
			if tt.wantStderr != "" && !strings.Contains(h.err.String(), tt.wantStderr) {
				t.Fatalf("stderr missing %q:\n%s", tt.wantStderr, h.err)
			}
		})
	}
}

func TestHuhPromptAccessible(t *testing.T) {
	tests := []struct {
		name    string
		missing Missing
		input   string
		want    domain.Config
	}{
		{
			name:    "all fields, invalid name retried",
			missing: Missing{Name: true, Dir: true, API: true, Web: true, Mobile: true, Git: true},
			input:   "Bad Name\nmy-app\nout\n1\n7\n2\ny\n",
			want:    domain.Config{Name: "my-app", Dir: "out", API: domain.APIGo, Web: domain.WebNone, Mobile: domain.MobileReactNative, Git: true},
		},
		{
			name:    "only web",
			missing: Missing{Web: true},
			input:   "6\n",
			want:    domain.Config{Name: "keep", Web: domain.WebSvelteKit},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := domain.Config{}
			if !tt.missing.Name {
				cfg.Name = "keep"
			}
			in := iotest.OneByteReader(strings.NewReader(tt.input))
			if err := HuhPrompt(in, &bytes.Buffer{}, true)(&cfg, tt.missing); err != nil {
				t.Fatal(err)
			}
			if cfg != tt.want {
				t.Fatalf("cfg = %+v, want %+v", cfg, tt.want)
			}
		})
	}
}

func TestHuhPromptErrors(t *testing.T) {
	orig := runForm
	t.Cleanup(func() { runForm = orig })
	tests := []struct {
		name    string
		formErr error
		want    error
	}{
		{"user abort", huh.ErrUserAborted, ErrAborted},
		{"other error", errors.New("boom"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runForm = func(*huh.Form) error { return tt.formErr }
			err := HuhPrompt(strings.NewReader(""), &bytes.Buffer{}, false)(&domain.Config{}, Missing{API: true})
			if err == nil {
				t.Fatal("expected error")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want == nil && errors.Is(err, ErrAborted) {
				t.Fatal("non-abort error must not map to ErrAborted")
			}
		})
	}
}

func TestGitInit(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		t.Setenv("PATH", "")
		if err := GitInit(t.TempDir()); !errors.Is(err, ErrGitNotFound) {
			t.Fatalf("err = %v, want ErrGitNotFound", err)
		}
	})
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Run("success", func(t *testing.T) {
		dir := t.TempDir()
		if err := GitInit(dir); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			t.Fatal(".git not created")
		}
	})
	t.Run("failure", func(t *testing.T) {
		if err := GitInit(filepath.Join(t.TempDir(), "missing")); err == nil {
			t.Fatal("expected error for missing dir")
		}
	})
}

func TestDefaultEnvAndMain(t *testing.T) {
	env := DefaultEnv()
	if env.Stdout == nil || env.Stderr == nil || env.Stdin == nil || env.Templates == nil || env.Prompt == nil || env.RunGit == nil {
		t.Fatalf("DefaultEnv has nil fields: %+v", env)
	}
	if env.Interactive {
		t.Log("running tests in a terminal")
	}
	orig := os.Args
	t.Cleanup(func() { os.Args = orig })
	os.Args = []string{"monoforge", "--help"}
	if code := Main("test"); code != ExitOK {
		t.Fatalf("Main(--help) = %d", code)
	}
}

package generator_test

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rizkyalviandra/monoforge/internal/domain"
	"github.com/rizkyalviandra/monoforge/internal/fsutil"
	"github.com/rizkyalviandra/monoforge/internal/generator"
)

// fakeTemplates builds a minimal template tree covering every layer/stack.
func fakeTemplates() fstest.MapFS {
	m := fstest.MapFS{
		"base/README.md.tmpl":         {Data: []byte("# [[ .Name ]]\n")},
		"base/.editorconfig":          {Data: []byte("root = true\n")},
		"base/Taskfile.yml.tmpl":      {Data: []byte("includes:[[ range .Slots ]]\n  [[ .Layer ]]: ./[[ .OutputDir ]][[ end ]]\n")},
		"base/raw-brackets.txt":       {Data: []byte("[[bin]] stays raw\n")},
		"contracts/openapi.yaml.tmpl": {Data: []byte("title: [[ .Name | pascal ]][[ if .HasWeb ]]\nweb: true[[ end ]]\n")},
		"infra/docker-compose.yml":    {Data: []byte("services: {}\n")},
	}
	for _, l := range domain.Layers() {
		for _, s := range domain.Stacks(l) {
			if s == domain.None {
				continue
			}
			dir := string(l) + "/" + string(s)
			m[dir+"/README.md.tmpl"] = &fstest.MapFile{Data: []byte("[[ .Name | snake ]] " + string(s) + "\n")}
			m[dir+"/src/"+string(s)+".txt"] = &fstest.MapFile{Data: []byte(string(s))}
		}
	}
	for _, c := range domain.Clouds() {
		if c != domain.CloudNone {
			m[c.TemplateDir()+"/main.tf.tmpl"] = &fstest.MapFile{Data: []byte("# [[ .Name ]] on [[ .Cloud ]]\n")}
		}
	}
	m["base/cloud.txt.tmpl"] = &fstest.MapFile{Data: []byte("[[ if .HasCloud ]]cloud=[[ .Cloud ]][[ end ]]\n")}
	m["api/go/go.mod.tmpl"] = &fstest.MapFile{Data: []byte("module [[ .Module ]]\n")}
	return m
}

func TestSources(t *testing.T) {
	tests := []struct {
		name string
		cfg  domain.Config
		want []generator.Source
	}{
		{
			name: "all slots with infra",
			cfg:  domain.Config{API: domain.APIGo, Web: domain.WebReact, Mobile: domain.MobileFlutter},
			want: []generator.Source{
				{From: "base", To: ""},
				{From: "contracts", To: "packages/contracts"},
				{From: "infra", To: "infra"},
				{From: "api/go", To: "apps/api"},
				{From: "web/react", To: "apps/web"},
				{From: "mobile/flutter", To: "apps/mobile"},
			},
		},
		{
			name: "cloud renders terraform after infra",
			cfg:  domain.Config{API: domain.APIGo, Cloud: domain.CloudAWS},
			want: []generator.Source{
				{From: "base", To: ""},
				{From: "contracts", To: "packages/contracts"},
				{From: "infra", To: "infra"},
				{From: "terraform/aws", To: "infra/terraform"},
				{From: "api/go", To: "apps/api"},
			},
		},
		{
			name: "cloud none adds nothing",
			cfg:  domain.Config{API: domain.APIGo, Cloud: domain.CloudNone},
			want: []generator.Source{
				{From: "base", To: ""},
				{From: "contracts", To: "packages/contracts"},
				{From: "infra", To: "infra"},
				{From: "api/go", To: "apps/api"},
			},
		},
		{
			name: "web only without infra",
			cfg:  domain.Config{Web: domain.WebSvelteKit, NoInfra: true},
			want: []generator.Source{
				{From: "base", To: ""},
				{From: "contracts", To: "packages/contracts"},
				{From: "web/sveltekit", To: "apps/web"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generator.Sources(tt.cfg)
			if len(got) != len(tt.want) {
				t.Fatalf("Sources() = %v, want %v", got, tt.want)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("Sources()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestFuncs(t *testing.T) {
	tests := []struct {
		fn, in, want string
	}{
		{"snake", "my-cool-app", "my_cool_app"},
		{"snake", "app", "app"},
		{"pascal", "my-cool-app", "MyCoolApp"},
		{"pascal", "app2-x", "App2X"},
		{"camel", "my-cool-app", "myCoolApp"},
		{"camel", "app", "app"},
		{"camel", "", ""},
	}
	funcs := generator.Funcs()
	for _, tt := range tests {
		t.Run(tt.fn+"/"+tt.in, func(t *testing.T) {
			f, ok := funcs[tt.fn].(func(string) string)
			if !ok {
				t.Fatalf("func %q missing or wrong type", tt.fn)
			}
			if got := f(tt.in); got != tt.want {
				t.Fatalf("%s(%q) = %q, want %q", tt.fn, tt.in, got, tt.want)
			}
		})
	}
}

// TestRenderAllCombinations generates every valid slot combination (125)
// and checks structure plus absence of leftover placeholders.
func TestRenderAllCombinations(t *testing.T) {
	g := generator.New(fakeTemplates())
	combos := domain.AllCombinations("my-app")
	if len(combos) != 125 {
		t.Fatalf("expected 125 combinations, got %d", len(combos))
	}
	for _, cfg := range combos {
		cfg := cfg.WithDefaults()
		name := string(cfg.API) + "_" + string(cfg.Web) + "_" + string(cfg.Mobile)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out := t.TempDir()
			files, err := g.Render(cfg, out)
			if err != nil {
				t.Fatal(err)
			}
			mustExist(t, out, "README.md", ".editorconfig", "Taskfile.yml", "packages/contracts/openapi.yaml", "infra/docker-compose.yml")
			for _, l := range domain.Layers() {
				appDir := filepath.Join(out, "apps", string(l))
				_, statErr := os.Stat(appDir)
				if cfg.Has(l) != (statErr == nil) {
					t.Fatalf("layer %s: active=%v but dir exists=%v", l, cfg.Has(l), statErr == nil)
				}
			}
			for _, rel := range files {
				if strings.HasSuffix(rel, ".tmpl") {
					t.Fatalf(".tmpl suffix not stripped: %s", rel)
				}
				b, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(rel)))
				if err != nil {
					t.Fatal(err)
				}
				if rel != "raw-brackets.txt" && strings.Contains(string(b), "[[") {
					t.Fatalf("leftover placeholder in %s: %q", rel, b)
				}
			}
		})
	}
}

func TestRenderContent(t *testing.T) {
	g := generator.New(fakeTemplates())
	cfg := domain.Config{Name: "my-app", API: domain.APIGo, Web: domain.WebNext, NoInfra: true}.WithDefaults()
	out := t.TempDir()
	if _, err := g.Render(cfg, out); err != nil {
		t.Fatal(err)
	}
	tests := map[string]string{
		"README.md":                       "# my-app\n",
		"raw-brackets.txt":                "[[bin]] stays raw\n",
		"Taskfile.yml":                    "includes:\n  api: ./apps/api\n  web: ./apps/web\n",
		"packages/contracts/openapi.yaml": "title: MyApp\nweb: true\n",
		"apps/api/go.mod":                 "module example.com/my-app/apps/api\n",
		"apps/api/README.md":              "my_app go\n",
		"apps/web/src/next.txt":           "next",
	}
	for rel, want := range tests {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", rel, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "infra")); !os.IsNotExist(err) {
		t.Fatal("infra should be skipped with NoInfra")
	}
}

// TestRenderSkipsBlankTemplates covers conditional files: a .tmpl that
// renders to whitespace only is not written, so templates can opt out with
// [[ if ... ]] around the whole file.
func TestRenderSkipsBlankTemplates(t *testing.T) {
	m := fakeTemplates()
	m["base/web-only.md.tmpl"] = &fstest.MapFile{Data: []byte("[[ if .HasWeb ]]web agent[[ end ]]\n  \n")}
	m["base/.gitkeep"] = &fstest.MapFile{Data: []byte("")}
	tests := []struct {
		name    string
		cfg     domain.Config
		wantWeb bool
	}{
		{"web active", domain.Config{Name: "my-app", Web: domain.WebVue}, true},
		{"web inactive", domain.Config{Name: "my-app", API: domain.APIGo}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := t.TempDir()
			files, err := generator.New(m).Render(tt.cfg.WithDefaults(), out)
			if err != nil {
				t.Fatal(err)
			}
			_, statErr := os.Stat(filepath.Join(out, "web-only.md"))
			if (statErr == nil) != tt.wantWeb {
				t.Fatalf("web-only.md exists=%v, want %v", statErr == nil, tt.wantWeb)
			}
			listed := false
			for _, f := range files {
				listed = listed || f == "web-only.md"
			}
			if listed != tt.wantWeb {
				t.Fatalf("web-only.md listed=%v, want %v", listed, tt.wantWeb)
			}
			mustExist(t, out, ".gitkeep") // empty non-template files are still copied
		})
	}
}

func TestRenderErrors(t *testing.T) {
	cfg := domain.Config{Name: "my-app", API: domain.APIGo}.WithDefaults()
	tests := []struct {
		name    string
		mutate  func(m fstest.MapFS)
		wantErr error
	}{
		{"missing slot template", func(m fstest.MapFS) {
			for k := range m {
				if strings.HasPrefix(k, "api/go/") {
					delete(m, k)
				}
			}
		}, generator.ErrTemplateNotFound},
		{"parse error", func(m fstest.MapFS) {
			m["base/bad.txt.tmpl"] = &fstest.MapFile{Data: []byte("[[ if ]]")}
		}, nil},
		{"exec error unknown field", func(m fstest.MapFS) {
			m["base/bad.txt.tmpl"] = &fstest.MapFile{Data: []byte("[[ .Nope ]]")}
		}, nil},
		{"duplicate output", func(m fstest.MapFS) {
			m["base/apps/api/README.md"] = &fstest.MapFile{Data: []byte("dup")}
		}, generator.ErrDuplicateOutput},
		{"illegal output name", func(m fstest.MapFS) {
			m["base/a:b.txt"] = &fstest.MapFile{Data: []byte("x")}
		}, fsutil.ErrInvalidPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := fakeTemplates()
			tt.mutate(m)
			_, err := generator.New(m).Render(cfg, t.TempDir())
			if err == nil {
				t.Fatal("expected error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRenderReadError(t *testing.T) {
	g := generator.New(errFS{fakeTemplates()})
	cfg := domain.Config{Name: "my-app", API: domain.APIGo}.WithDefaults()
	if _, err := g.Render(cfg, t.TempDir()); err == nil {
		t.Fatal("expected read error")
	}
}

func TestGenerate(t *testing.T) {
	g := generator.New(fakeTemplates())

	t.Run("new directory", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "my-app")
		res, err := g.Generate(domain.Config{Name: "my-app", Dir: target, API: domain.APIRust})
		if err != nil {
			t.Fatal(err)
		}
		if res.Dir != target || len(res.Files) == 0 {
			t.Fatalf("unexpected result %+v", res)
		}
		mustExist(t, target, "README.md", "apps/api/README.md", "infra/docker-compose.yml")
		assertNoStaging(t, filepath.Dir(target))
	})

	t.Run("non-empty without force is rejected and untouched", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "my-app")
		writeFile(t, filepath.Join(target, "README.md"), "mine")
		_, err := g.Generate(domain.Config{Name: "my-app", Dir: target, Web: domain.WebVue})
		if !errors.Is(err, fsutil.ErrTargetNotEmpty) {
			t.Fatalf("err = %v, want ErrTargetNotEmpty", err)
		}
		assertContent(t, filepath.Join(target, "README.md"), "mine")
		assertNoStaging(t, filepath.Dir(target))
	})

	t.Run("non-empty with force overwrites conflicts only", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "my-app")
		writeFile(t, filepath.Join(target, "README.md"), "mine")
		writeFile(t, filepath.Join(target, "notes.txt"), "keep")
		_, err := g.Generate(domain.Config{Name: "my-app", Dir: target, Web: domain.WebVue, Force: true})
		if err != nil {
			t.Fatal(err)
		}
		assertContent(t, filepath.Join(target, "README.md"), "# my-app\n")
		assertContent(t, filepath.Join(target, "notes.txt"), "keep")
		assertNoStaging(t, filepath.Dir(target))
	})

	t.Run("invalid config", func(t *testing.T) {
		_, err := g.Generate(domain.Config{Name: "my-app", Dir: t.TempDir()})
		if !errors.Is(err, domain.ErrNoActiveSlot) {
			t.Fatalf("err = %v, want ErrNoActiveSlot", err)
		}
	})

	t.Run("invalid dir", func(t *testing.T) {
		_, err := g.Generate(domain.Config{Name: "my-app", Dir: filepath.Join(t.TempDir(), "a|b"), API: domain.APIGo})
		if !errors.Is(err, fsutil.ErrInvalidPath) {
			t.Fatalf("err = %v, want ErrInvalidPath", err)
		}
	})

	t.Run("staging cannot be created", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "file"), "x")
		_, err := g.Generate(domain.Config{Name: "my-app", Dir: filepath.Join(root, "file", "sub", "app"), API: domain.APIGo})
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("render failure leaves target and parent clean", func(t *testing.T) {
		m := fakeTemplates()
		m["base/bad.txt.tmpl"] = &fstest.MapFile{Data: []byte("[[ .Nope ]]")}
		parent := t.TempDir()
		target := filepath.Join(parent, "my-app")
		_, err := generator.New(m).Generate(domain.Config{Name: "my-app", Dir: target, API: domain.APIGo})
		if err == nil {
			t.Fatal("expected error")
		}
		if _, err := os.Stat(target); !os.IsNotExist(err) {
			t.Fatal("target must not exist after failed render")
		}
		assertNoStaging(t, parent)
	})

	t.Run("commit failure cleans staging", func(t *testing.T) {
		parent := t.TempDir()
		target := filepath.Join(parent, "my-app")

		// target has a directory where the template has a file -> type conflict on force merge
		writeFile(t, filepath.Join(target, "README.md", "inner"), "x")
		_, err := g.Generate(domain.Config{Name: "my-app", Dir: target, API: domain.APIGo, Force: true})
		if !errors.Is(err, fsutil.ErrConflict) {
			t.Fatalf("err = %v, want ErrConflict", err)
		}
		assertNoStaging(t, parent)
	})
}

// errFS fails every file read while still allowing directory walks.
type errFS struct{ fstest.MapFS }

func (e errFS) Open(name string) (fs.File, error) {
	f, err := e.MapFS.Open(name)
	if err != nil {
		return nil, err
	}
	if fi, _ := f.Stat(); fi != nil && !fi.IsDir() {
		_ = f.Close()
		return nil, errors.New("boom")
	}
	return f, nil
}

func (e errFS) ReadFile(string) ([]byte, error) { return nil, errors.New("boom") }

func mustExist(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("expected %s: %v", path.Clean(rel), err)
		}
	}
}

func assertContent(t *testing.T, p, want string) {
	t.Helper()
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", p, got, want)
	}
}

func assertNoStaging(t *testing.T, parent string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(parent, ".monoforge-staging-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) > 0 {
		t.Fatalf("staging dirs left behind: %v", matches)
	}
}

func writeFile(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRenderCloud(t *testing.T) {
	tests := []struct {
		name      string
		cloud     domain.Cloud
		wantTF    string // infra/terraform/main.tf content; empty means absent
		wantCloud string // cloud.txt content; empty means absent
	}{
		{"aws", domain.CloudAWS, "# my-app on aws\n", "cloud=aws\n"},
		{"digitalocean", domain.CloudDigitalOcean, "# my-app on digitalocean\n", "cloud=digitalocean\n"},
		{"none", domain.CloudNone, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := domain.Config{Name: "my-app", API: domain.APIGo, Cloud: tt.cloud}.WithDefaults()
			out := t.TempDir()
			if _, err := generator.New(fakeTemplates()).Render(cfg, out); err != nil {
				t.Fatal(err)
			}
			for rel, want := range map[string]string{"infra/terraform/main.tf": tt.wantTF, "cloud.txt": tt.wantCloud} {
				got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(rel)))
				if want == "" {
					if !os.IsNotExist(err) {
						t.Fatalf("%s should not exist (err=%v, content=%q)", rel, err, got)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%s: %v", rel, err)
				}
				if string(got) != want {
					t.Errorf("%s = %q, want %q", rel, got, want)
				}
			}
			entries, err := os.ReadDir(filepath.Join(out, "infra", "terraform"))
			if tt.wantTF != "" && (err != nil || len(entries) != 1) {
				t.Fatalf("infra/terraform must hold only the chosen cloud: %v %v", entries, err)
			}
		})
	}
}

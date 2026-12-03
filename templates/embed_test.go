package templates_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rizkyalviandra/monoforge/internal/domain"
	"github.com/rizkyalviandra/monoforge/internal/generator"
	"github.com/rizkyalviandra/monoforge/templates"
)

func TestEverySlotHasTemplate(t *testing.T) {
	dirs := []string{"base", "contracts", "infra"}
	for _, l := range domain.Layers() {
		for _, s := range domain.Stacks(l) {
			if s != domain.None {
				dirs = append(dirs, domain.Slot{Layer: l, Stack: s}.TemplateDir())
			}
		}
	}
	for _, d := range dirs {
		fi, err := fs.Stat(templates.FS, d)
		if err != nil || !fi.IsDir() {
			t.Errorf("missing template dir %q: %v", d, err)
		}
	}
}

// TestAIFilesFollowActiveSlots renders every combination with the real
// templates and checks that only the agents and skills for active slots
// are generated, and that no file points at an agent that wasn't copied.
func TestAIFilesFollowActiveSlots(t *testing.T) {
	g := generator.New(templates.FS)
	for _, cfg := range domain.AllCombinations("my-app") {
		cfg := cfg.WithDefaults()
		t.Run(string(cfg.API)+"_"+string(cfg.Web)+"_"+string(cfg.Mobile), func(t *testing.T) {
			t.Parallel()
			out := t.TempDir()
			if _, err := g.Render(cfg, out); err != nil {
				t.Fatal(err)
			}
			hasWeb, hasMobile := cfg.Has(domain.LayerWeb), cfg.Has(domain.LayerMobile)
			agents := map[string]bool{
				"pm": true, "ux-writer": true, "qa-tdd": true, "devsecops": true,
				"backend":        cfg.Has(domain.LayerAPI),
				"frontend":       hasWeb,
				"mobile":         hasMobile,
				"ui-ux-designer": hasWeb || hasMobile,
			}
			var all strings.Builder
			for _, f := range []string{"AGENTS.md", "CLAUDE.md"} {
				all.WriteString(read(t, filepath.Join(out, f)))
			}
			for name, want := range agents {
				p := filepath.Join(out, ".claude", "agents", name+".md")
				_, err := os.Stat(p)
				if (err == nil) != want {
					t.Fatalf("agent %s exists=%v, want %v", name, err == nil, want)
				}
				if !want {
					continue
				}
				body := read(t, p)
				if !strings.HasPrefix(body, "---\nname: "+name+"\n") {
					t.Fatalf("agent %s has broken frontmatter: %q", name, body[:min(len(body), 40)])
				}
				all.WriteString(body)
			}
			text := all.String()
			if strings.Contains(text, "[[") || strings.Contains(text, "]]") {
				t.Fatal("leftover template delimiters in AI files")
			}
			if strings.Contains(text, "\n\n\n") {
				t.Fatal("AI files contain runs of blank lines left by conditionals")
			}
			for name, want := range agents {
				for _, ref := range []string{"**" + name + "**", "`" + name + "`"} {
					if !want && strings.Contains(text, ref) {
						t.Fatalf("reference %s to an agent that was not generated", ref)
					}
				}
			}
			reactish := cfg.Web == domain.WebReact || cfg.Web == domain.WebNext
			skills := map[string]bool{
				"vercel:react-best-practices": reactish,
				"vercel:client-side-security": hasWeb,
				"figma:figma-design-to-code":  hasWeb || hasMobile,
				"figma:figma-generate-design": hasWeb || hasMobile,
				"Very Good AI Flutter Plugin": cfg.Mobile == domain.MobileFlutter,
				"Dart and Flutter":            cfg.Mobile == domain.MobileFlutter,
				"react-native-best-practices": cfg.Mobile == domain.MobileReactNative,
				"`expo-router`":               cfg.Mobile == domain.MobileReactNative,
				"Mobile Release Check":        hasMobile,
				"Mobile App Design (iOS)":     hasMobile,
				"`security-review`":           true,
				"`ux-copy`":                   true,
			}
			for skill, want := range skills {
				if got := strings.Contains(text, skill); got != want {
					t.Errorf("skill %q present=%v, want %v", skill, got, want)
				}
			}
		})
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestNoLeftoverDelimiters checks every file rendered from a *.tmpl, for every
// combination, for unrendered template actions. Actions in this repo always
// open with "[[ " or "[[-"; TOML array tables ("[[bin]]", "[[package]]") never
// have a space or dash there, so they are not reported.
func TestNoLeftoverDelimiters(t *testing.T) {
	g := generator.New(templates.FS)
	for _, cfg := range domain.AllCombinations("my-app") {
		cfg := cfg.WithDefaults()
		t.Run(string(cfg.API)+"_"+string(cfg.Web)+"_"+string(cfg.Mobile), func(t *testing.T) {
			t.Parallel()
			out := t.TempDir()
			if _, err := g.Render(cfg, out); err != nil {
				t.Fatal(err)
			}
			for _, src := range generator.Sources(cfg) {
				err := fs.WalkDir(templates.FS, src.From, func(p string, d fs.DirEntry, err error) error {
					if err != nil || d.IsDir() || !strings.HasSuffix(p, ".tmpl") {
						return err
					}
					rel := strings.TrimSuffix(strings.TrimPrefix(p, src.From+"/"), ".tmpl")
					b, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(src.To), filepath.FromSlash(rel)))
					if errors.Is(err, fs.ErrNotExist) {
						return nil // conditional template that opted out
					}
					if err != nil {
						return err
					}
					if strings.Contains(string(b), "[[ ") || strings.Contains(string(b), "[[-") {
						t.Errorf("%s: leftover [[ placeholder", p)
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

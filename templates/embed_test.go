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
// Clouds rotate across combinations so terraform/<cloud> templates are
// checked too.
func TestNoLeftoverDelimiters(t *testing.T) {
	g := generator.New(templates.FS)
	clouds := domain.Clouds()
	for i, cfg := range domain.AllCombinations("my-app") {
		cfg.Cloud = clouds[i%len(clouds)]
		cfg := cfg.WithDefaults()
		t.Run(string(cfg.API)+"_"+string(cfg.Web)+"_"+string(cfg.Mobile)+"_"+string(cfg.Cloud), func(t *testing.T) {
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

// lintConfigs lists the lint and format config files each stack ships in its
// app directory.
var lintConfigs = map[domain.Stack][]string{
	domain.APIGo:             {".golangci.yml"},
	domain.APIRails:          {".rubocop.yml"},
	domain.APIRust:           {"rustfmt.toml", "deny.toml"},
	domain.APITS:             {"eslint.config.mjs", ".prettierrc.json", "tsconfig.json"},
	domain.APIDotnet:         {".editorconfig", "Directory.Build.props", "global.json"},
	domain.WebReact:          {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
	domain.WebNext:           {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
	domain.WebVue:            {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
	domain.WebNuxt:           {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
	domain.WebSvelte:         {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
	domain.WebSvelteKit:      {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
	domain.MobileFlutter:     {"analysis_options.yaml"},
	domain.MobileReactNative: {"eslint.config.js", ".prettierrc.json", "tsconfig.json"},
}

// TestLintConfigsFollowActiveSlots renders every combination and checks that
// each active slot gets exactly its own stack's lint configs, inactive slots
// get no app directory, and the root Taskfile and lefthook only lint active
// layers.
func TestLintConfigsFollowActiveSlots(t *testing.T) {
	known := map[string]bool{}
	for _, files := range lintConfigs {
		for _, f := range files {
			known[f] = true
		}
	}
	g := generator.New(templates.FS)
	for _, cfg := range domain.AllCombinations("my-app") {
		cfg := cfg.WithDefaults()
		t.Run(string(cfg.API)+"_"+string(cfg.Web)+"_"+string(cfg.Mobile), func(t *testing.T) {
			t.Parallel()
			out := t.TempDir()
			if _, err := g.Render(cfg, out); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(out, "packages", "contracts", ".spectral.yaml")); err != nil {
				t.Errorf("contracts lint config: %v", err)
			}
			taskfile := read(t, filepath.Join(out, "Taskfile.yml"))
			lefthook := read(t, filepath.Join(out, "lefthook.yml"))
			stacks := map[domain.Layer]domain.Stack{
				domain.LayerAPI: cfg.API, domain.LayerWeb: cfg.Web, domain.LayerMobile: cfg.Mobile,
			}
			for _, l := range domain.Layers() {
				slot := domain.Slot{Layer: l, Stack: stacks[l]}
				dir := filepath.Join(out, filepath.FromSlash(slot.OutputDir()))
				lintTask := "task: " + string(l) + ":lint"
				hookRun := "run: task " + string(l) + ":lint"
				if !cfg.Has(l) {
					if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
						t.Errorf("inactive %s: %s exists (err=%v)", l, slot.OutputDir(), err)
					}
					if strings.Contains(taskfile, lintTask) || strings.Contains(lefthook, hookRun) {
						t.Errorf("inactive %s is still linted by Taskfile.yml or lefthook.yml", l)
					}
					continue
				}
				if !strings.Contains(taskfile, lintTask) {
					t.Errorf("Taskfile.yml lint does not run %s", lintTask)
				}
				if !strings.Contains(lefthook, hookRun) || !strings.Contains(lefthook, `glob: "`+slot.OutputDir()+`/**/*"`) {
					t.Errorf("lefthook.yml has no %s job for %s", l, slot.OutputDir())
				}
				want := map[string]bool{}
				for _, f := range lintConfigs[slot.Stack] {
					want[f] = true
				}
				for f := range known {
					_, err := os.Stat(filepath.Join(dir, f))
					if got := err == nil; got != want[f] {
						t.Errorf("%s/%s: present=%v, want %v", slot.OutputDir(), f, got, want[f])
					}
				}
			}
		})
	}
}

// prerequisites lists a marker each stack's toolchain line must contain in
// the generated root README. Stacks without extra toolchains map to "".
var prerequisites = map[domain.Stack]string{
	domain.APIGo:             "golangci-lint",
	domain.APIRails:          "Ruby 3.4",
	domain.APIRust:           "Rust stable",
	domain.APITS:             "",
	domain.APIDotnet:         ".NET 10 SDK",
	domain.WebReact:          "",
	domain.WebNext:           "",
	domain.WebVue:            "",
	domain.WebNuxt:           "",
	domain.WebSvelte:         "",
	domain.WebSvelteKit:      "",
	domain.MobileFlutter:     "Flutter 3.47",
	domain.MobileReactNative: "Expo Go",
}

// TestReadmePrerequisitesFollowActiveSlots checks that the generated README
// names the toolchain of every active stack and of no inactive one, and
// Terraform only when a cloud is set (clouds rotate across combinations).
func TestReadmePrerequisitesFollowActiveSlots(t *testing.T) {
	g := generator.New(templates.FS)
	clouds := domain.Clouds()
	for i, cfg := range domain.AllCombinations("my-app") {
		cfg.Cloud = clouds[i%len(clouds)]
		cfg := cfg.WithDefaults()
		t.Run(string(cfg.API)+"_"+string(cfg.Web)+"_"+string(cfg.Mobile)+"_"+string(cfg.Cloud), func(t *testing.T) {
			t.Parallel()
			out := t.TempDir()
			if _, err := g.Render(cfg, out); err != nil {
				t.Fatal(err)
			}
			readme := read(t, filepath.Join(out, "README.md"))
			active := map[domain.Stack]bool{cfg.API: true, cfg.Web: true, cfg.Mobile: true}
			for stack, marker := range prerequisites {
				if marker == "" {
					continue
				}
				if got := strings.Contains(readme, marker); got != active[stack] {
					t.Errorf("README mentions %q (%s): %v, want %v", marker, stack, got, active[stack])
				}
			}
			if strings.Contains(readme, "Docker") == cfg.NoInfra {
				t.Errorf("README Docker prerequisite does not match noInfra=%v", cfg.NoInfra)
			}
			if strings.Contains(readme, "Terraform") != cfg.HasCloud() {
				t.Errorf("README Terraform prerequisite does not match cloud=%s", cfg.Cloud)
			}
			if strings.Contains(readme, "\n\n\n") {
				t.Error("README contains runs of blank lines left by conditionals")
			}
			if !strings.Contains(readme, "docs/guide.md") {
				t.Error("README does not link the monoforge user guide")
			}
		})
	}
}

// terraformFiles lists what every cloud renders into infra/terraform.
var terraformFiles = []string{
	"README.md", "main.tf", "outputs.tf", "terraform.tfvars.example", "variables.tf", "versions.tf",
}

// TestTerraformFollowsCloud renders each cloud and checks that infra/terraform
// holds exactly that cloud's files, and that the root Taskfile, .gitignore and
// README mention Terraform only when a cloud is set.
func TestTerraformFollowsCloud(t *testing.T) {
	providers := map[domain.Cloud]string{
		domain.CloudAWS:          `source  = "hashicorp/aws"`,
		domain.CloudDigitalOcean: `source  = "digitalocean/digitalocean"`,
		domain.CloudGCP:          `source  = "hashicorp/google"`,
		domain.CloudAzure:        `source  = "hashicorp/azurerm"`,
	}
	tests := []struct {
		cloud domain.Cloud
		files []string
	}{
		{domain.CloudAWS, terraformFiles},
		{domain.CloudDigitalOcean, terraformFiles},
		{domain.CloudGCP, terraformFiles},
		{domain.CloudAzure, terraformFiles},
		{domain.CloudNone, nil},
	}
	g := generator.New(templates.FS)
	for _, tt := range tests {
		t.Run(string(tt.cloud), func(t *testing.T) {
			t.Parallel()
			cfg := domain.Config{Name: "my-app", API: domain.APIGo, Web: domain.WebReact, Mobile: domain.None, Cloud: tt.cloud}.WithDefaults()
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			out := t.TempDir()
			if _, err := g.Render(cfg, out); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(out, "infra", "terraform")
			var got []string
			err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				rel, err := filepath.Rel(dir, p)
				if err != nil {
					return err
				}
				got = append(got, filepath.ToSlash(rel))
				body := read(t, p)
				// HCL indexing ("ports[p[0]]") is not a template action.
				for _, delim := range []string{"[[ ", "[[-", " ]]", "-]]"} {
					if strings.Contains(body, delim) {
						t.Errorf("%s: leftover template delimiter %q", rel, delim)
					}
				}
				for other, marker := range providers {
					if want := other == tt.cloud; !want && strings.Contains(body, marker) {
						t.Errorf("%s: contains %s provider", rel, other)
					}
				}
				return nil
			})
			if tt.files == nil {
				if !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("cloud=none: infra/terraform exists (err=%v)", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, ",") != strings.Join(tt.files, ",") {
				t.Errorf("infra/terraform files = %v, want %v", got, tt.files)
			}
			if tt.files != nil {
				versions := read(t, filepath.Join(dir, "versions.tf"))
				if !strings.Contains(versions, providers[tt.cloud]) {
					t.Errorf("versions.tf does not pin the %s provider", tt.cloud)
				}
				if !strings.Contains(read(t, filepath.Join(dir, "variables.tf")), `default     = "my-app"`) {
					t.Error("variables.tf project does not default to the project name")
				}
			}
			has := cfg.HasCloud()
			checks := []struct{ file, marker string }{
				{"Taskfile.yml", "terraform -chdir=infra/terraform init"},
				{"Taskfile.yml", "terraform -chdir=infra/terraform plan"},
				{"Taskfile.yml", "terraform -chdir=infra/terraform apply"},
				{".gitignore", "\n*.tfstate\n"},
				{".gitignore", "\n*.tfvars\n!*.tfvars.example\n"},
				{".gitignore", "\n.terraform/\n"},
				{"README.md", "## Cloud infrastructure"},
			}
			for _, c := range checks {
				if got := strings.Contains(read(t, filepath.Join(out, c.file)), c.marker); got != has {
					t.Errorf("%s contains %q: %v, want %v", c.file, c.marker, got, has)
				}
			}
			// The root README names the chosen cloud, and only that one.
			names := map[domain.Cloud]string{
				domain.CloudAWS:          "on AWS",
				domain.CloudDigitalOcean: "on DigitalOcean",
				domain.CloudGCP:          "on Google Cloud",
				domain.CloudAzure:        "on Azure",
			}
			readme := read(t, filepath.Join(out, "README.md"))
			for c, name := range names {
				if got, want := strings.Contains(readme, name), c == tt.cloud; got != want {
					t.Errorf("README.md contains %q: %v, want %v", name, got, want)
				}
			}
			if taskfile := read(t, filepath.Join(out, "Taskfile.yml")); !strings.Contains(taskfile, "infra:up:") {
				t.Error("Taskfile.yml lost the local infra tasks")
			}
		})
	}
}

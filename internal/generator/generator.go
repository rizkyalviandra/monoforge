// Package generator turns a domain.Config into a monorepo on disk. It selects
// template directories from an fs.FS, renders *.tmpl files with text/template
// (delimiters [[ ]]), copies all other files verbatim, and commits the result
// through a staging directory so a failed run never leaves partial output.
package generator

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"text/template"

	"github.com/rizkyalviandra/monoforge/internal/domain"
	"github.com/rizkyalviandra/monoforge/internal/fsutil"
)

// Errors returned by the generator. Use errors.Is to match them.
var (
	ErrTemplateNotFound = errors.New("template directory not found")
	ErrDuplicateOutput  = errors.New("two templates produce the same output file")
)

const (
	tmplSuffix = ".tmpl"
	leftDelim  = "[["
	rightDelim = "]]"
)

// Source maps a template directory (slash path inside the template FS) to an
// output directory (slash path relative to the project root; "" = root).
type Source struct {
	From string
	To   string
}

// Sources returns the template directories used for cfg, in render order:
// base, contracts, infra (unless NoInfra), terraform/<cloud> into
// infra/terraform (when a cloud is set), then each active slot.
func Sources(cfg domain.Config) []Source {
	out := []Source{
		{From: "base", To: ""},
		{From: "contracts", To: "packages/contracts"},
	}
	if !cfg.NoInfra {
		out = append(out, Source{From: "infra", To: "infra"})
	}
	if cfg.HasCloud() {
		out = append(out, Source{From: cfg.Cloud.TemplateDir(), To: "infra/terraform"})
	}
	for _, s := range cfg.ActiveSlots() {
		out = append(out, Source{From: s.TemplateDir(), To: s.OutputDir()})
	}
	return out
}

// Data is the value passed to every template.
type Data struct {
	Name      string // kebab-case project name
	Module    string // Go module path for apps/api
	API       domain.Stack
	Web       domain.Stack
	Mobile    domain.Stack
	Infra     bool
	Cloud     domain.Cloud // Terraform target; "none" when unset
	HasCloud  bool
	HasAPI    bool
	HasWeb    bool
	HasMobile bool
	Slots     []domain.Slot // active slots in canonical order
}

// NewData builds template data from a defaulted config.
func NewData(cfg domain.Config) Data {
	return Data{
		Name:      cfg.Name,
		Module:    cfg.Module,
		API:       cfg.API,
		Web:       cfg.Web,
		Mobile:    cfg.Mobile,
		Infra:     !cfg.NoInfra,
		Cloud:     cfg.Cloud,
		HasCloud:  cfg.HasCloud(),
		HasAPI:    cfg.Has(domain.LayerAPI),
		HasWeb:    cfg.Has(domain.LayerWeb),
		HasMobile: cfg.Has(domain.LayerMobile),
		Slots:     cfg.ActiveSlots(),
	}
}

// Funcs returns the template helper functions. Inputs are kebab-case names.
//
//	snake  my-app -> my_app   (Dart, Rust, Ruby)
//	pascal my-app -> MyApp    (Rails modules, types)
//	camel  my-app -> myApp
func Funcs() template.FuncMap {
	return template.FuncMap{
		"snake":  func(s string) string { return strings.ReplaceAll(s, "-", "_") },
		"pascal": pascal,
		"camel": func(s string) string {
			p := pascal(s)
			if p == "" {
				return ""
			}
			return strings.ToLower(p[:1]) + p[1:]
		},
	}
}

func pascal(s string) string {
	var b strings.Builder
	for _, part := range strings.Split(s, "-") {
		if part != "" {
			b.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return b.String()
}

// Generator renders projects from a template filesystem laid out as
// base/, contracts/, infra/, terraform/<cloud>/, <layer>/<stack>/.
type Generator struct {
	templates fs.FS
}

// New returns a Generator reading templates from fsys.
func New(fsys fs.FS) *Generator { return &Generator{templates: fsys} }

// Result describes a successful generation.
type Result struct {
	Dir   string   // project directory (as given in Config.Dir)
	Files []string // slash-separated paths written, relative to Dir
}

// Generate validates cfg, renders into a staging dir next to cfg.Dir and
// commits it into place. On any error the target is left as it was (except
// for --force merges; see fsutil.Commit) and no staging dir remains.
func (g *Generator) Generate(cfg domain.Config) (res Result, err error) {
	cfg = cfg.WithDefaults()
	if err := cfg.Validate(); err != nil {
		return Result{}, err
	}
	state, err := fsutil.Inspect(cfg.Dir)
	if err != nil {
		return Result{}, err
	}
	if state == fsutil.StateNonEmpty && !cfg.Force {
		return Result{}, fmt.Errorf("%w: %s", fsutil.ErrTargetNotEmpty, cfg.Dir)
	}
	staging, err := fsutil.NewStaging(cfg.Dir)
	if err != nil {
		return Result{}, err
	}
	defer func() {
		if rmErr := os.RemoveAll(staging); rmErr != nil && err == nil {
			err = rmErr
		}
	}()
	files, err := g.Render(cfg, staging)
	if err != nil {
		return Result{}, err
	}
	if err := fsutil.Commit(staging, cfg.Dir, cfg.Force); err != nil {
		return Result{}, err
	}
	return Result{Dir: cfg.Dir, Files: files}, nil
}

// Render writes every output file for cfg (already defaulted) into the
// existing directory dir and returns their slash-separated relative paths.
// A *.tmpl file that renders to whitespace only is skipped, so a template can
// make itself conditional by wrapping its whole body in [[ if ... ]].
func (g *Generator) Render(cfg domain.Config, dir string) ([]string, error) {
	data := NewData(cfg)
	seen := map[string]string{}
	var files []string
	for _, src := range Sources(cfg) {
		if fi, err := fs.Stat(g.templates, src.From); err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("%w: %s", ErrTemplateNotFound, src.From)
		}
		err := fs.WalkDir(g.templates, src.From, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel := path.Join(src.To, strings.TrimPrefix(p, src.From+"/"))
			content, err := fs.ReadFile(g.templates, p)
			if err != nil {
				return err
			}
			if strings.HasSuffix(rel, tmplSuffix) {
				rel = strings.TrimSuffix(rel, tmplSuffix)
				if content, err = render(p, content, data); err != nil {
					return err
				}
				if len(bytes.TrimSpace(content)) == 0 {
					return nil // conditional template opted out
				}
			}
			if prev, dup := seen[rel]; dup {
				return fmt.Errorf("%w: %s (from %s and %s)", ErrDuplicateOutput, rel, prev, p)
			}
			seen[rel] = p
			if err := fsutil.WriteFile(dir, rel, content); err != nil {
				return fmt.Errorf("write %s: %w", rel, err)
			}
			files = append(files, rel)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

func render(name string, content []byte, data Data) ([]byte, error) {
	t, err := template.New(name).
		Delims(leftDelim, rightDelim).
		Option("missingkey=error").
		Funcs(Funcs()).
		Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render template: %w", err)
	}
	return buf.Bytes(), nil
}

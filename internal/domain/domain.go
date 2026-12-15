// Package domain defines the monoforge generation contract: the Config a user
// supplies, the slot (layer × stack) model, and the validation rules for both.
// It performs no I/O.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Layer is a monorepo application layer. Each layer has exactly one active
// slot (or none) per generated project.
type Layer string

// Supported layers, in canonical generation order.
const (
	LayerAPI    Layer = "api"
	LayerWeb    Layer = "web"
	LayerMobile Layer = "mobile"
)

// Stack is a technology choice for a layer. Its value maps 1:1 to the
// template directory templates/<layer>/<stack>.
type Stack string

// None disables a layer. An empty Stack is treated the same as None.
const None Stack = "none"

// API stacks.
const (
	APIGo     Stack = "go"
	APIRails  Stack = "rails"
	APIRust   Stack = "rust"
	APITS     Stack = "ts"
	APIDotnet Stack = "dotnet"
	APINone         = None
)

// Web stacks.
const (
	WebReact     Stack = "react"
	WebNext      Stack = "next"
	WebVue       Stack = "vue"
	WebNuxt      Stack = "nuxt"
	WebSvelte    Stack = "svelte"
	WebSvelteKit Stack = "sveltekit"
	WebNone            = None
)

// Mobile stacks.
const (
	MobileFlutter     Stack = "flutter"
	MobileReactNative Stack = "react-native"
	MobileNone              = None
)

// Cloud is the target provider for the generated Terraform configuration.
// Its value maps 1:1 to the template directory templates/terraform/<cloud>; the output is infra/terraform.
// It provisions managed equivalents of the local infra services (Postgres and
// Redis) only, not compute for the apps.
type Cloud string

// Supported clouds. CloudNone (or empty) generates no Terraform.
const (
	CloudAWS          Cloud = "aws"
	CloudAzure        Cloud = "azure"
	CloudDigitalOcean Cloud = "digitalocean"
	CloudGCP          Cloud = "gcp"
	CloudNone         Cloud = "none"
)

var clouds = []Cloud{CloudAWS, CloudAzure, CloudDigitalOcean, CloudGCP, CloudNone}

// Clouds returns the allowed clouds, including CloudNone.
func Clouds() []Cloud { return append([]Cloud(nil), clouds...) }

// TemplateDir is the slash-separated template source directory, e.g.
// "terraform/aws".
func (c Cloud) TemplateDir() string { return "terraform/" + string(c) }

// Validation errors. Use errors.Is to match them.
var (
	ErrInvalidName   = errors.New("invalid project name")
	ErrInvalidModule = errors.New("invalid go module path")
	ErrInvalidSlot   = errors.New("invalid slot")
	ErrNoActiveSlot  = errors.New("at least one of --api, --web, --mobile must be set (not none)")
	ErrInvalidCloud  = errors.New("invalid cloud")
	// ErrCloudWithoutInfra rejects --cloud together with --no-infra: the
	// Terraform configuration lives in infra/ and mirrors its services.
	ErrCloudWithoutInfra = errors.New("--cloud cannot be combined with --no-infra")
)

var stacks = map[Layer][]Stack{
	LayerAPI:    {APIGo, APIRails, APIRust, APITS, APIDotnet, None},
	LayerWeb:    {WebReact, WebNext, WebVue, WebNuxt, WebSvelte, WebSvelteKit, None},
	LayerMobile: {MobileFlutter, MobileReactNative, None},
}

// Layers returns all layers in canonical order (api, web, mobile).
func Layers() []Layer { return []Layer{LayerAPI, LayerWeb, LayerMobile} }

// Stacks returns the allowed stacks for a layer, including None.
// It returns nil for an unknown layer.
func Stacks(l Layer) []Stack {
	s, ok := stacks[l]
	if !ok {
		return nil
	}
	return append([]Stack(nil), s...)
}

// Slot is one active (layer, stack) pair.
type Slot struct {
	Layer Layer
	Stack Stack
}

// TemplateDir is the slash-separated template source directory, e.g. "api/go".
func (s Slot) TemplateDir() string { return string(s.Layer) + "/" + string(s.Stack) }

// OutputDir is the slash-separated destination directory, e.g. "apps/api".
func (s Slot) OutputDir() string { return "apps/" + string(s.Layer) }

// Config is the complete, user-supplied description of a project to generate.
type Config struct {
	Name    string // kebab-case project name
	Dir     string // output directory (OS path); defaults to Name
	Module  string // Go module path for apps/api; defaults to example.com/<Name>/apps/api
	API     Stack
	Web     Stack
	Mobile  Stack
	NoInfra bool  // skip infra/ (docker-compose)
	Cloud   Cloud // Terraform target in infra/terraform; none skips it
	Git     bool  // run `git init` after generation
	Force   bool  // allow writing into a non-empty Dir, overwriting conflicting files
}

// WithDefaults returns a copy of c with empty optional fields filled in.
func (c Config) WithDefaults() Config {
	if c.Dir == "" {
		c.Dir = c.Name
	}
	if c.Module == "" {
		// A dotted first element keeps gofumpt/goimports from treating the
		// module like a standard-library path.
		c.Module = "example.com/" + c.Name + "/apps/api"
	}
	for _, p := range []*Stack{&c.API, &c.Web, &c.Mobile} {
		if *p == "" {
			*p = None
		}
	}
	if c.Cloud == "" {
		c.Cloud = CloudNone
	}
	return c
}

// Validate checks c against all domain rules. Empty slots count as None and
// an empty Module is allowed (it is defaulted). Path validity of Dir is an
// OS concern and is checked by fsutil.
func (c Config) Validate() error {
	if err := ValidateName(c.Name); err != nil {
		return err
	}
	if c.Module != "" {
		if err := ValidateModule(c.Module); err != nil {
			return err
		}
	}
	for _, l := range Layers() {
		s := c.stack(l)
		if s != "" && !slices.Contains(stacks[l], s) {
			return fmt.Errorf("%w: --%s %q (allowed: %s)", ErrInvalidSlot, l, s, joinStacks(stacks[l]))
		}
	}
	if len(c.ActiveSlots()) == 0 {
		return ErrNoActiveSlot
	}
	if c.Cloud != "" && !slices.Contains(clouds, c.Cloud) {
		parts := make([]string, len(clouds))
		for i, cl := range clouds {
			parts[i] = string(cl)
		}
		return fmt.Errorf("%w: --cloud %q (allowed: %s)", ErrInvalidCloud, c.Cloud, strings.Join(parts, ", "))
	}
	if c.NoInfra && c.HasCloud() {
		return ErrCloudWithoutInfra
	}
	return nil
}

// HasCloud reports whether a Terraform target is set (not none).
func (c Config) HasCloud() bool { return c.Cloud != "" && c.Cloud != CloudNone }

// Has reports whether layer l has an active (non-none) slot.
func (c Config) Has(l Layer) bool {
	s := c.stack(l)
	return s != "" && s != None
}

// ActiveSlots returns the non-none slots in canonical layer order.
func (c Config) ActiveSlots() []Slot {
	var out []Slot
	for _, l := range Layers() {
		if c.Has(l) {
			out = append(out, Slot{Layer: l, Stack: c.stack(l)})
		}
	}
	return out
}

func (c Config) stack(l Layer) Stack {
	switch l {
	case LayerAPI:
		return c.API
	case LayerWeb:
		return c.Web
	case LayerMobile:
		return c.Mobile
	}
	return ""
}

// AllCombinations returns every valid slot combination for the given project
// name (125 in v1). Intended for exhaustive tests.
func AllCombinations(name string) []Config {
	var out []Config
	for _, a := range stacks[LayerAPI] {
		for _, w := range stacks[LayerWeb] {
			for _, m := range stacks[LayerMobile] {
				c := Config{Name: name, API: a, Web: w, Mobile: m}
				if len(c.ActiveSlots()) > 0 {
					out = append(out, c)
				}
			}
		}
	}
	return out
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// windowsReserved are device names Windows refuses as file or directory names.
var windowsReserved = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// ValidateName checks that name is kebab-case, starts with a letter, is at
// most 64 characters, and is not a Windows reserved device name.
func ValidateName(name string) error {
	switch {
	case name == "" || len(name) > 64:
		return fmt.Errorf("%w: %q must be 1-64 characters", ErrInvalidName, name)
	case !nameRe.MatchString(name):
		return fmt.Errorf("%w: %q must be kebab-case (e.g. my-app)", ErrInvalidName, name)
	case windowsReserved[name]:
		return fmt.Errorf("%w: %q is a reserved name on Windows", ErrInvalidName, name)
	}
	return nil
}

var moduleElemRe = regexp.MustCompile(`^[A-Za-z0-9_~-][A-Za-z0-9._~-]*$`)

// ValidateModule checks a Go module path: slash-separated, non-empty
// elements of [A-Za-z0-9._~-], not starting or ending with a dot.
func ValidateModule(mod string) error {
	if mod == "" {
		return fmt.Errorf("%w: empty", ErrInvalidModule)
	}
	for _, elem := range strings.Split(mod, "/") {
		if !moduleElemRe.MatchString(elem) || strings.HasSuffix(elem, ".") {
			return fmt.Errorf("%w: %q has invalid element %q", ErrInvalidModule, mod, elem)
		}
	}
	return nil
}

func joinStacks(list []Stack) string {
	parts := make([]string, len(list))
	for i, s := range list {
		parts[i] = string(s)
	}
	return strings.Join(parts, ", ")
}

package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/charmbracelet/huh"

	"github.com/rizkyalviandra/monoforge/internal/domain"
)

// runForm is replaceable in tests; huh's abort path needs a real TTY.
var runForm = (*huh.Form).Run

// HuhPrompt returns a PromptFunc backed by a charmbracelet/huh form that only
// asks for the missing fields. accessible switches to line-based prompts
// (screen readers, ACCESSIBLE=1, and tests).
func HuhPrompt(in io.Reader, out io.Writer, accessible bool) PromptFunc {
	return func(cfg *domain.Config, m Missing) error {
		form := huh.NewForm(groups(cfg, m)...).
			WithInput(in).
			WithOutput(out).
			WithAccessible(accessible)
		if err := runForm(form); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				return ErrAborted
			}
			return err
		}
		return nil
	}
}

// groups puts each question in its own group, so the form shows one question
// per screen (like create-next-app); shift+tab goes back to the previous one.
func groups(cfg *domain.Config, m Missing) []*huh.Group {
	fs := fields(cfg, m)
	gs := make([]*huh.Group, len(fs))
	for i, f := range fs {
		gs[i] = huh.NewGroup(f)
	}
	return gs
}

// fields builds one huh field per missing value, bound directly to cfg.
func fields(cfg *domain.Config, m Missing) []huh.Field {
	var fs []huh.Field
	if m.Name {
		fs = append(fs, huh.NewInput().
			Title("Project name").
			Description("kebab-case, e.g. my-app").
			Value(&cfg.Name).
			Validate(domain.ValidateName))
	}
	if m.Dir {
		fs = append(fs, huh.NewInput().
			Title("Output directory").
			Description("leave empty for ./<project name>").
			Value(&cfg.Dir))
	}
	if m.API {
		fs = append(fs, slotSelect("API (apps/api)", domain.LayerAPI, &cfg.API))
	}
	if m.Web {
		fs = append(fs, slotSelect("Web (apps/web)", domain.LayerWeb, &cfg.Web))
	}
	if m.Mobile {
		fs = append(fs, slotSelect("Mobile (apps/mobile)", domain.LayerMobile, &cfg.Mobile))
	}
	if m.Git {
		fs = append(fs, huh.NewConfirm().
			Title("Initialize a git repository?").
			Value(&cfg.Git))
	}
	if m.Cloud {
		fs = append(fs, cloudSelect(&cfg.Cloud))
	}
	return fs
}

// slotSelect offers every stack of layer l; an unset value starts on none.
func slotSelect(title string, l domain.Layer, v *domain.Stack) *huh.Select[domain.Stack] {
	if *v == "" {
		*v = domain.None
	}
	opts := make([]huh.Option[domain.Stack], 0, len(domain.Stacks(l)))
	for _, s := range domain.Stacks(l) {
		opts = append(opts, huh.NewOption(stackLabel(l, s), s))
	}
	return huh.NewSelect[domain.Stack]().Title(title).Options(opts...).Value(v)
}

// cloudSelect offers every Terraform target; an unset value starts on none.
func cloudSelect(v *domain.Cloud) *huh.Select[domain.Cloud] {
	if *v == "" {
		*v = domain.CloudNone
	}
	opts := make([]huh.Option[domain.Cloud], 0, len(domain.Clouds()))
	for _, c := range domain.Clouds() {
		opts = append(opts, huh.NewOption(cloudLabel(c), c))
	}
	return huh.NewSelect[domain.Cloud]().
		Title("Cloud (infra/terraform)").
		Description("Terraform for managed Postgres + Redis; none skips it").
		Options(opts...).
		Value(v)
}

// Option descriptions. The label starts with the flag value, so the prompt
// also teaches the flags (--api go, --cloud gcp, ...).
var (
	stackDescriptions = map[domain.Layer]map[domain.Stack]string{
		domain.LayerAPI: {
			domain.APIGo:     "Go with chi",
			domain.APIRails:  "Ruby on Rails, API only",
			domain.APIRust:   "Rust with Axum",
			domain.APITS:     "TypeScript with NestJS",
			domain.APIDotnet: ".NET 10 with ASP.NET Core Minimal APIs",
			domain.None:      "no API",
		},
		domain.LayerWeb: {
			domain.WebReact:     "React SPA with Vite",
			domain.WebNext:      "Next.js",
			domain.WebVue:       "Vue SPA with Vite",
			domain.WebNuxt:      "Nuxt",
			domain.WebSvelte:    "Svelte SPA with Vite",
			domain.WebSvelteKit: "SvelteKit",
			domain.None:         "no web app",
		},
		domain.LayerMobile: {
			domain.MobileFlutter:     "Flutter with bloc",
			domain.MobileReactNative: "React Native with Expo",
			domain.None:              "no mobile app",
		},
	}
	cloudDescriptions = map[domain.Cloud]string{
		domain.CloudAWS:          "AWS: RDS PostgreSQL + ElastiCache for Valkey",
		domain.CloudAzure:        "Azure: PostgreSQL flexible server + Azure Managed Redis",
		domain.CloudDigitalOcean: "DigitalOcean: Managed PostgreSQL + Managed Valkey",
		domain.CloudGCP:          "Google Cloud: Cloud SQL + Memorystore for Valkey",
		domain.CloudNone:         "no Terraform, local Docker only",
	}
)

func stackLabel(l domain.Layer, s domain.Stack) string {
	return label(string(s), stackDescriptions[l][s])
}

func cloudLabel(c domain.Cloud) string {
	return label(string(c), cloudDescriptions[c])
}

// label pads the value so the descriptions line up in the list.
func label(value, desc string) string {
	if desc == "" {
		return value
	}
	return fmt.Sprintf("%-13s %s", value, desc)
}

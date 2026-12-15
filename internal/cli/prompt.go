package cli

import (
	"errors"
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
		form := huh.NewForm(huh.NewGroup(fields(cfg, m)...)).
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
		opts = append(opts, huh.NewOption(string(s), s))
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
		opts = append(opts, huh.NewOption(string(c), c))
	}
	return huh.NewSelect[domain.Cloud]().
		Title("Cloud (infra/terraform)").
		Description("Terraform for managed Postgres + Redis; none skips it").
		Options(opts...).
		Value(v)
}

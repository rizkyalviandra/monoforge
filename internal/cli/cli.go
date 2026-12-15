// Package cli is the terminal layer of monoforge: cobra commands, flag
// handling, the interactive prompt, post-generation hooks and output.
package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/rizkyalviandra/monoforge/internal/domain"
	"github.com/rizkyalviandra/monoforge/internal/generator"
	"github.com/rizkyalviandra/monoforge/templates"
)

// Errors surfaced by the CLI layer.
var (
	ErrNameRequired = errors.New("project name is required")
	ErrNameConflict = errors.New("project name given both as argument and --name with different values")
	ErrAborted      = errors.New("aborted")
	ErrGitNotFound  = errors.New("git not found in PATH")
)

// Exit codes.
const (
	ExitOK      = 0
	ExitError   = 1
	ExitAborted = 130
)

const (
	exampleCmd      = "monoforge new my-app --api go --web react"
	exampleCloudCmd = "monoforge new my-app --api go --cloud aws"
)

// Missing lists the fields the user did not supply via flags or arguments.
type Missing struct {
	Name, Dir, API, Web, Mobile, Git, Cloud bool
}

// Any reports whether at least one field is missing.
func (m Missing) Any() bool {
	return m.Name || m.Dir || m.API || m.Web || m.Mobile || m.Git || m.Cloud
}

// PromptFunc asks the user for the missing fields and writes them into cfg.
// It returns ErrAborted if the user cancels.
type PromptFunc func(cfg *domain.Config, m Missing) error

// Env holds every external dependency of the CLI so tests can replace them.
type Env struct {
	Stdin       io.Reader
	Stdout      io.Writer
	Stderr      io.Writer
	Interactive bool // stdin and stdout are terminals
	Templates   fs.FS
	Prompt      PromptFunc
	RunGit      func(dir string) error
}

// DefaultEnv wires the real terminal, embedded templates, huh prompt and git.
func DefaultEnv() Env {
	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	return Env{
		Stdin:       os.Stdin,
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Interactive: interactive,
		Templates:   templates.FS,
		Prompt:      HuhPrompt(os.Stdin, os.Stdout, os.Getenv("ACCESSIBLE") != ""),
		RunGit:      GitInit,
	}
}

// Main runs monoforge with the process arguments and returns the exit code.
func Main(version string) int { return Run(os.Args[1:], DefaultEnv(), version) }

// Run executes the CLI with args and env and returns the exit code.
// Errors are printed to env.Stderr together with a valid example command.
func Run(args []string, env Env, version string) int {
	root := NewRootCmd(env, version)
	root.SetArgs(args)
	err := root.Execute()
	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, ErrAborted):
		fmt.Fprintln(env.Stderr, "Aborted.")
		return ExitAborted
	default:
		fmt.Fprintf(env.Stderr, "Error: %v\n\nExample:\n  %s\n\nRun 'monoforge new --help' for all flags.\n", err, exampleFor(err))
		return ExitError
	}
}

// exampleFor picks the example command shown under err.
func exampleFor(err error) string {
	if errors.Is(err, domain.ErrInvalidCloud) || errors.Is(err, domain.ErrCloudWithoutInfra) {
		return exampleCloudCmd
	}
	return exampleCmd
}

// NewRootCmd builds the monoforge command tree.
func NewRootCmd(env Env, version string) *cobra.Command {
	root := &cobra.Command{
		Use:           "monoforge",
		Short:         "Generate a polyglot monorepo with one slot per layer (api, web, mobile)",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetIn(env.Stdin)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stderr)
	root.AddCommand(newNewCmd(env))
	return root
}

type newFlags struct {
	name, dir, module, api, web, mobile, cloud string
	git, noInfra, force, yes                   bool
}

func newNewCmd(env Env) *cobra.Command {
	var f newFlags
	cmd := &cobra.Command{
		Use:   "new [name]",
		Short: "Create a new monorepo",
		Long: "Create a new monorepo with at most one stack per layer.\n\n" +
			"In a terminal, any value not given as a flag is asked interactively.\n" +
			"Without a terminal (or with --yes), unset slots default to none.",
		Example: "  monoforge new\n" +
			"  " + exampleCmd + "\n" +
			"  monoforge new shop --api rails --mobile flutter --git\n" +
			"  " + exampleCloudCmd + "\n" +
			"  monoforge new shop --web next --no-infra --yes",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNew(cmd, args, &f, env)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&f.name, "name", "", "project name (kebab-case), same as the [name] argument")
	fl.StringVar(&f.dir, "dir", "", "output directory (default: ./<name>)")
	fl.StringVar(&f.module, "module", "", "Go module path for apps/api (default: example.com/<name>/apps/api)")
	fl.StringVar(&f.api, "api", "", "API slot: "+stackList(domain.LayerAPI))
	fl.StringVar(&f.web, "web", "", "Web slot: "+stackList(domain.LayerWeb))
	fl.StringVar(&f.mobile, "mobile", "", "Mobile slot: "+stackList(domain.LayerMobile))
	fl.StringVar(&f.cloud, "cloud", "", "Terraform for managed Postgres + Redis in infra/terraform: "+cloudList()+" (default none)")
	fl.BoolVar(&f.git, "git", false, "run git init after generation")
	fl.BoolVar(&f.noInfra, "no-infra", false, "skip infra/ (docker-compose with Postgres + Redis)")
	fl.BoolVar(&f.force, "force", false, "write into a non-empty directory, overwriting conflicting files")
	fl.BoolVarP(&f.yes, "yes", "y", false, "never prompt; unset slots become none")
	return cmd
}

func runNew(cmd *cobra.Command, args []string, f *newFlags, env Env) error {
	name := f.name
	if len(args) == 1 {
		if name != "" && name != args[0] {
			return fmt.Errorf("%w: %q vs %q", ErrNameConflict, args[0], name)
		}
		name = args[0]
	}
	cfg := domain.Config{
		Name:    name,
		Dir:     f.dir,
		Module:  f.module,
		API:     domain.Stack(f.api),
		Web:     domain.Stack(f.web),
		Mobile:  domain.Stack(f.mobile),
		Git:     f.git,
		NoInfra: f.noInfra,
		Cloud:   domain.Cloud(f.cloud),
		Force:   f.force,
	}
	changed := cmd.Flags().Changed
	missing := Missing{
		Name:   cfg.Name == "",
		Dir:    !changed("dir"),
		API:    !changed("api"),
		Web:    !changed("web"),
		Mobile: !changed("mobile"),
		Git:    !changed("git"),
		// Terraform lives in infra/, so there is nothing to ask without it.
		Cloud: !changed("cloud") && !cfg.NoInfra,
	}

	if env.Interactive && !f.yes && missing.Any() {
		if err := env.Prompt(&cfg, missing); err != nil {
			return err
		}
	}
	if cfg.Name == "" {
		return ErrNameRequired
	}

	res, err := generator.New(env.Templates).Generate(cfg)
	if err != nil {
		return err
	}
	cfg = cfg.WithDefaults()
	if cfg.Git {
		if err := env.RunGit(res.Dir); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: git init skipped: %v\n", err)
		}
	}
	printSummary(cmd.OutOrStdout(), &cfg, res)
	return nil
}

func printSummary(w io.Writer, cfg *domain.Config, res generator.Result) {
	fmt.Fprintf(w, "Created %s (%d files) in %s\n\n", cfg.Name, len(res.Files), res.Dir)
	for _, s := range cfg.ActiveSlots() {
		fmt.Fprintf(w, "  %-20s %s\n", s.OutputDir(), s.Stack)
	}
	fmt.Fprintf(w, "  %-20s %s\n", "packages/contracts", "openapi")
	if !cfg.NoInfra {
		fmt.Fprintf(w, "  %-20s %s\n", "infra", "postgres + redis")
	}
	if cfg.HasCloud() {
		fmt.Fprintf(w, "  %-20s %s\n", "infra/terraform", string(cfg.Cloud)+" (managed postgres + redis)")
	}
	fmt.Fprintf(w, "\nNext steps:\n  cd %s\n  task setup\n  task dev\n", res.Dir)
	if cfg.HasCloud() {
		fmt.Fprintf(w, "\nTerraform (%s, needs the terraform CLI and cloud credentials):\n"+
			"  task infra:init\n  task infra:plan\n  task infra:apply   # creates billable resources\n", cfg.Cloud)
	}
}

// GitInit runs `git init` in dir. It returns ErrGitNotFound if git is not
// installed; callers treat any error as a warning.
func GitInit(dir string) error {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return ErrGitNotFound
	}
	c := exec.Command(gitPath, "init", "--quiet") //nolint:gosec // G204: binary from LookPath, fixed args
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func cloudList() string {
	c := domain.Clouds()
	parts := make([]string, len(c))
	for i, v := range c {
		parts[i] = string(v)
	}
	return strings.Join(parts, " | ")
}

func stackList(l domain.Layer) string {
	s := domain.Stacks(l)
	parts := make([]string, len(s))
	for i, v := range s {
		parts[i] = string(v)
	}
	return strings.Join(parts, " | ")
}

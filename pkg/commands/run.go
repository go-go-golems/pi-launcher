package commands

import (
	"fmt"
	"io"

	"github.com/go-go-golems/pi-launcher/pkg/launch"
	"github.com/go-go-golems/pi-launcher/pkg/profile"
	"github.com/spf13/cobra"
)

type RunOptions struct {
	DryRun  bool
	Verbose bool
	Pi      string
	Cwd     string
}

func NewRunCobraCommand() *cobra.Command {
	var options RunOptions

	cmd := &cobra.Command{
		Use:   "run <profile.yaml> [prompt...]",
		Short: "Launch pi from a local YAML profile",
		Long: `Launch pi from a single local pi-launcher YAML profile.

The command parses and validates the profile, compiles it into deterministic pi
arguments, and either prints the launch plan (--dry-run) or executes pi with
inherited terminal stdio.

Examples:
  pi-launcher run ./examples/review.yaml --dry-run
  pi-launcher run ./examples/review.yaml "review this repo"
  pi-launcher run ./examples/review.yaml --pi /path/to/pi -- "prompt text"
`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			profilePath := args[0]
			promptArgs := args[1:]

			plan, report, err := BuildLaunchPlan(profilePath, promptArgs, options)
			if err != nil {
				return err
			}
			if len(report.Findings) > 0 {
				_ = PrintFindings(cmd.ErrOrStderr(), report.Findings)
			}
			if report.HasErrors() {
				return fmt.Errorf("profile validation failed: %d error(s)", CountSeverity(report.Findings, profile.SeverityError))
			}

			if options.DryRun {
				return launch.PrintDryRun(cmd.OutOrStdout(), plan, options.Verbose)
			}

			return launch.ExecuteLaunchPlan(cmd.Context(), plan)
		},
	}

	cmd.Flags().BoolVarP(&options.DryRun, "dry-run", "d", false, "Print the generated pi command without executing it")
	cmd.Flags().BoolVarP(&options.Verbose, "verbose", "v", false, "Show verbose dry-run details")
	cmd.Flags().StringVar(&options.Pi, "pi", "pi", "pi executable to run")
	cmd.Flags().StringVar(&options.Cwd, "cwd", "", "Working directory for the pi process (defaults to the profile directory)")

	return cmd
}

func BuildLaunchPlan(profilePath string, promptArgs []string, options RunOptions) (*launch.LaunchPlan, profile.ValidationReport, error) {
	p, err := profile.ParseProfile(profilePath)
	if err != nil {
		return nil, profile.ValidationReport{}, err
	}
	resolved, err := profile.ResolveProfile(profilePath, p)
	if err != nil {
		return nil, profile.ValidationReport{}, err
	}
	report := profile.ValidateResolvedProfile(resolved)
	plan := launch.GenerateLaunchPlan(resolved, promptArgs, launch.Options{
		Executable: options.Pi,
		Cwd:        options.Cwd,
	})
	return plan, report, nil
}

func PrintFindings(w io.Writer, findings []profile.Finding) error {
	for _, finding := range findings {
		if _, err := fmt.Fprintf(w, "%s %s", finding.Severity, finding.Code); err != nil {
			return err
		}
		if finding.Field != "" {
			if _, err := fmt.Fprintf(w, " %s", finding.Field); err != nil {
				return err
			}
		}
		if finding.Path != "" {
			if _, err := fmt.Fprintf(w, "\n  %s", finding.Path); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "\n  %s\n", finding.Message); err != nil {
			return err
		}
	}
	return nil
}

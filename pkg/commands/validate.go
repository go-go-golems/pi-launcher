package commands

import (
	"context"
	"fmt"

	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/schema"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/settings"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/pi-launcher/pkg/profile"
)

type ValidateCommand struct {
	*cmds.CommandDescription
}

type ValidateSettings struct {
	Profile string `glazed:"profile"`
	Strict  bool   `glazed:"strict"`
}

func NewValidateCommand() (*ValidateCommand, error) {
	glazedSection, err := settings.NewGlazedSchema()
	if err != nil {
		return nil, err
	}

	commandSettingsSection, err := cli.NewCommandSettingsSection()
	if err != nil {
		return nil, err
	}

	cmdDesc := cmds.NewCommandDescription(
		"validate",
		cmds.WithShort("Validate a local pi-launcher YAML profile"),
		cmds.WithLong(`Validate a single local pi-launcher YAML profile.

The command parses the YAML with strict field checking, resolves profile-relative
paths, validates enum values and conflicts, and emits one structured row per
finding. If the profile is valid, it emits a single ok row.

Examples:
  pi-launcher validate ./examples/review.yaml
  pi-launcher validate ./examples/review.yaml --output json
  pi-launcher validate ./examples/review.yaml --strict
`),
		cmds.WithArguments(
			fields.New(
				"profile",
				fields.TypeString,
				fields.WithHelp("Local YAML profile path"),
				fields.WithIsArgument(true),
			),
		),
		cmds.WithFlags(
			fields.New(
				"strict",
				fields.TypeBool,
				fields.WithDefault(false),
				fields.WithHelp("Treat warnings as errors"),
			),
		),
		cmds.WithSections(glazedSection, commandSettingsSection),
	)

	return &ValidateCommand{CommandDescription: cmdDesc}, nil
}

func (c *ValidateCommand) RunIntoGlazeProcessor(
	ctx context.Context,
	vals *values.Values,
	gp middlewares.Processor,
) error {
	settings := &ValidateSettings{}
	if err := vals.DecodeSectionInto(schema.DefaultSlug, settings); err != nil {
		return err
	}

	report, err := BuildValidationReport(settings.Profile)
	if err != nil {
		return err
	}

	findings := report.Findings
	if len(findings) == 0 {
		findings = []profile.Finding{report.OKFinding()}
	}

	for _, finding := range findings {
		if err := gp.AddRow(ctx, FindingRow(finding)); err != nil {
			return err
		}
	}

	if report.HasErrors() {
		return fmt.Errorf("profile validation failed: %d error(s)", CountSeverity(report.Findings, profile.SeverityError))
	}
	if settings.Strict && report.HasWarnings() {
		return fmt.Errorf("profile validation failed in strict mode: %d warning(s)", CountSeverity(report.Findings, profile.SeverityWarning))
	}
	return nil
}

func BuildValidationReport(profilePath string) (profile.ValidationReport, error) {
	p, err := profile.ParseProfile(profilePath)
	if err != nil {
		return profile.ValidationReport{}, err
	}
	resolved, err := profile.ResolveProfile(profilePath, p)
	if err != nil {
		return profile.ValidationReport{}, err
	}
	return profile.ValidateResolvedProfile(resolved), nil
}

func FindingRow(finding profile.Finding) types.Row {
	return types.NewRow(
		types.MRP("severity", string(finding.Severity)),
		types.MRP("code", finding.Code),
		types.MRP("field", finding.Field),
		types.MRP("path", finding.Path),
		types.MRP("message", finding.Message),
	)
}

func CountSeverity(findings []profile.Finding, severity profile.Severity) int {
	count := 0
	for _, finding := range findings {
		if finding.Severity == severity {
			count++
		}
	}
	return count
}

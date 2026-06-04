package app

import (
	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/go-go-golems/glazed/pkg/help"
	help_cmd "github.com/go-go-golems/glazed/pkg/help/cmd"
	"github.com/go-go-golems/pi-launcher/pkg/commands"
	"github.com/go-go-golems/pi-launcher/pkg/doc"
	"github.com/spf13/cobra"
)

var version = "dev"

// NewRootCommand constructs the pi-launcher root command.
func NewRootCommand() (*cobra.Command, error) {
	rootCmd := &cobra.Command{
		Use:     "pi-launcher",
		Short:   "Launch pi from a local YAML profile",
		Version: version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return logging.InitLoggerFromCobra(cmd)
		},
	}

	if err := logging.AddLoggingSectionToRootCommand(rootCmd, "pi-launcher"); err != nil {
		return nil, err
	}

	helpSystem := help.NewHelpSystem()
	if err := doc.AddDocToHelpSystem(helpSystem); err != nil {
		return nil, err
	}
	help_cmd.SetupCobraRootCommand(helpSystem, rootCmd)

	validateCmd, err := commands.NewValidateCommand()
	if err != nil {
		return nil, err
	}
	validateCobraCmd, err := cli.BuildCobraCommandFromCommand(validateCmd,
		cli.WithParserConfig(cli.CobraParserConfig{AppName: "pi-launcher"}),
	)
	if err != nil {
		return nil, err
	}
	rootCmd.AddCommand(validateCobraCmd)
	rootCmd.AddCommand(commands.NewRunCobraCommand())

	return rootCmd, nil
}

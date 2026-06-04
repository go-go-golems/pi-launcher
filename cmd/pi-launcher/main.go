package main

import (
	"github.com/go-go-golems/pi-launcher/pkg/app"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd, err := app.NewRootCommand()
	cobra.CheckErr(err)
	cobra.CheckErr(rootCmd.Execute())
}

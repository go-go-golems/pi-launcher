package launch

import (
	"fmt"
	"io"
	"strings"
)

// ShellCommand renders a shell-escaped one-line representation of the plan.
func ShellCommand(plan *LaunchPlan) string {
	parts := make([]string, 0, 1+len(plan.Args))
	parts = append(parts, shellQuote(plan.Executable))
	for _, arg := range plan.Args {
		parts = append(parts, shellQuote(arg))
	}
	return strings.Join(parts, " ")
}

// PrintDryRun writes a human-readable dry-run report.
func PrintDryRun(w io.Writer, plan *LaunchPlan, verbose bool) error {
	if _, err := fmt.Fprintf(w, "Executable: %s\n", plan.Executable); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Working dir: %s\n", plan.Cwd); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "\nArguments:"); err != nil {
		return err
	}
	for _, arg := range plan.Args {
		if _, err := fmt.Fprintf(w, "  %s\n", arg); err != nil {
			return err
		}
	}
	if verbose {
		if _, err := fmt.Fprintf(w, "\nEnvironment entries: %d\n", len(plan.Env)); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "\nShell:\n  %s\n", ShellCommand(plan))
	return err
}

func shellQuote(value string) string {
	if value == "" {
		return "''"
	}
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("_./:=,@-", r) {
			continue
		}
		return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
	}
	return value
}

package launch

import (
	"context"
	"os"
	"os/exec"
)

// ExecuteLaunchPlan runs the launch plan with inherited terminal stdio.
func ExecuteLaunchPlan(ctx context.Context, plan *LaunchPlan) error {
	cmd := exec.CommandContext(ctx, plan.Executable, plan.Args...)
	cmd.Dir = plan.Cwd
	cmd.Env = plan.Env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

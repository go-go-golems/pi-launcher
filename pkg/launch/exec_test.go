package launch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecuteLaunchPlanWithMockExecutable(t *testing.T) {
	dir := t.TempDir()
	mockPi := filepath.Join(dir, "pi")
	argvPath := filepath.Join(dir, "argv.txt")
	script := `#!/bin/sh
{
  echo "cwd=$(pwd)"
  echo "argc=$#"
  i=0
  for arg in "$@"; do
    i=$((i+1))
    printf 'arg%d=%s\n' "$i" "$arg"
  done
} > "$PI_LAUNCHER_TEST_ARGV"
`
	if err := os.WriteFile(mockPi, []byte(script), 0o755); err != nil {
		t.Fatalf("write mock pi: %v", err)
	}
	workDir := filepath.Join(dir, "work")
	if err := os.Mkdir(workDir, 0o755); err != nil {
		t.Fatalf("mkdir work: %v", err)
	}

	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+oldPath)
	plan := &LaunchPlan{
		Executable: "pi",
		Cwd:        workDir,
		Args:       []string{"--model", "claude-sonnet-4", "hello world"},
		Env: append(os.Environ(),
			"PATH="+dir+string(os.PathListSeparator)+oldPath,
			"PI_LAUNCHER_TEST_ARGV="+argvPath,
		),
	}

	if err := ExecuteLaunchPlan(context.Background(), plan); err != nil {
		t.Fatalf("ExecuteLaunchPlan: %v", err)
	}
	outBytes, err := os.ReadFile(argvPath)
	if err != nil {
		t.Fatalf("read argv: %v", err)
	}
	out := string(outBytes)
	for _, expected := range []string{
		"cwd=" + workDir,
		"argc=3",
		"arg1=--model",
		"arg2=claude-sonnet-4",
		"arg3=hello world",
	} {
		if !strings.Contains(out, expected) {
			t.Fatalf("expected %q in output %q", expected, out)
		}
	}
}

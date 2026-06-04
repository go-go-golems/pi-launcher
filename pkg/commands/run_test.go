package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/pi-launcher/pkg/profile"
)

func TestBuildLaunchPlanValidProfile(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profile.yaml")
	if err := os.WriteFile(profilePath, []byte(`provider: anthropic
model: claude-sonnet-4
mode: print
extraArgs:
  - --verbose
`), 0o644); err != nil {
		t.Fatalf("write profile: %v", err)
	}

	plan, report, err := BuildLaunchPlan(profilePath, []string{"hello"}, RunOptions{Pi: "pi-test", Cwd: "/work"})
	if err != nil {
		t.Fatalf("BuildLaunchPlan: %v", err)
	}
	if report.HasErrors() {
		t.Fatalf("unexpected validation errors: %#v", report.Findings)
	}
	if plan.Executable != "pi-test" || plan.Cwd != "/work" {
		t.Fatalf("unexpected plan: %#v", plan)
	}
	joined := strings.Join(plan.Args, " ")
	for _, expected := range []string{"--provider anthropic", "--model claude-sonnet-4", "--print", "--verbose", "hello"} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("expected %q in args %q", expected, joined)
		}
	}
}

func TestBuildLaunchPlanValidationFindings(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profile.yaml")
	if err := os.WriteFile(profilePath, []byte(`extensions:
  paths:
    - ./missing.ts
`), 0o644); err != nil {
		t.Fatalf("write profile: %v", err)
	}

	_, report, err := BuildLaunchPlan(profilePath, nil, RunOptions{Pi: "pi-test"})
	if err != nil {
		t.Fatalf("BuildLaunchPlan: %v", err)
	}
	if !report.HasErrors() {
		t.Fatalf("expected validation errors")
	}
}

func TestPrintFindings(t *testing.T) {
	var b bytes.Buffer
	err := PrintFindings(&b, []profile.Finding{{
		Severity: profile.SeverityError,
		Code:     "path_not_found",
		Field:    "extensions.paths[0]",
		Path:     "/tmp/missing.ts",
		Message:  "extension path does not exist",
	}})
	if err != nil {
		t.Fatalf("PrintFindings: %v", err)
	}
	out := b.String()
	for _, expected := range []string{"error path_not_found extensions.paths[0]", "/tmp/missing.ts", "extension path does not exist"} {
		if !strings.Contains(out, expected) {
			t.Fatalf("expected %q in output %q", expected, out)
		}
	}
}

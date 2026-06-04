package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/pi-launcher/pkg/profile"
)

func TestBuildValidationReportValidProfile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "extensions"), 0o755); err != nil {
		t.Fatalf("mkdir extensions: %v", err)
	}
	extPath := filepath.Join(dir, "extensions", "review.ts")
	if err := os.WriteFile(extPath, []byte("export default function() {}"), 0o644); err != nil {
		t.Fatalf("write ext: %v", err)
	}
	profilePath := filepath.Join(dir, "profile.yaml")
	if err := os.WriteFile(profilePath, []byte(`model: claude-sonnet-4
extensions:
  discovery: false
  sources:
    - ./extensions/review.ts
mode: print
`), 0o644); err != nil {
		t.Fatalf("write profile: %v", err)
	}

	report, err := BuildValidationReport(profilePath)
	if err != nil {
		t.Fatalf("BuildValidationReport: %v", err)
	}
	if report.HasErrors() || len(report.Findings) != 0 {
		t.Fatalf("expected no findings, got %#v", report.Findings)
	}
}

func TestBuildValidationReportMissingSource(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profile.yaml")
	if err := os.WriteFile(profilePath, []byte(`extensions:
  sources:
    - ./missing.ts
`), 0o644); err != nil {
		t.Fatalf("write profile: %v", err)
	}

	report, err := BuildValidationReport(profilePath)
	if err != nil {
		t.Fatalf("BuildValidationReport: %v", err)
	}
	if !report.HasErrors() {
		t.Fatalf("expected errors, got %#v", report.Findings)
	}
	if report.Findings[0].Code != "source_not_found" {
		t.Fatalf("expected source_not_found, got %#v", report.Findings[0])
	}
}

func TestFindingRowAndCountSeverity(t *testing.T) {
	findings := []profile.Finding{
		{Severity: profile.SeverityError, Code: "one"},
		{Severity: profile.SeverityWarning, Code: "two"},
		{Severity: profile.SeverityError, Code: "three"},
	}
	if CountSeverity(findings, profile.SeverityError) != 2 {
		t.Fatalf("expected two errors")
	}
	row := FindingRow(profile.Finding{Severity: profile.SeverityError, Code: "path_not_found", Field: "skills.paths[0]", Path: "/tmp/skill", Message: "missing"})
	severity, ok := row.Get("severity")
	if !ok || severity != "error" {
		t.Fatalf("unexpected severity row value: %#v", row)
	}
	code, ok := row.Get("code")
	if !ok || code != "path_not_found" {
		t.Fatalf("unexpected code row value: %#v", row)
	}
}

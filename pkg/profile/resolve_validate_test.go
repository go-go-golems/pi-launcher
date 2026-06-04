package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func boolPtr(v bool) *bool { return &v }

func TestResolveProfilePathsAreRelativeToProfileDir(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profiles", "review.yaml")
	if err := os.MkdirAll(filepath.Dir(profilePath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	p := &Profile{
		Extensions: &ResourceBlock{Paths: []string{"../extensions/review.ts"}},
		Skills:     &ResourceBlock{Paths: []string{"../skills/review"}},
		Session:    &SessionBlock{Dir: "../sessions"},
	}

	r, err := ResolveProfile(profilePath, p)
	if err != nil {
		t.Fatalf("ResolveProfile: %v", err)
	}

	wantExt := filepath.Join(dir, "extensions", "review.ts")
	if r.ExtensionPaths[0] != wantExt {
		t.Fatalf("expected extension path %q, got %q", wantExt, r.ExtensionPaths[0])
	}
	wantSkill := filepath.Join(dir, "skills", "review")
	if r.SkillPaths[0] != wantSkill {
		t.Fatalf("expected skill path %q, got %q", wantSkill, r.SkillPaths[0])
	}
	wantSession := filepath.Join(dir, "sessions")
	if r.SessionDir != wantSession {
		t.Fatalf("expected session dir %q, got %q", wantSession, r.SessionDir)
	}
}

func TestResolveProfileExtensionSources(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profile.yaml")
	p := &Profile{Extensions: &ResourceBlock{Sources: []string{"npm:pi-provider-umans", "./local-package"}}}

	r, err := ResolveProfile(profilePath, p)
	if err != nil {
		t.Fatalf("ResolveProfile: %v", err)
	}
	if len(r.ExtensionSources) != 2 {
		t.Fatalf("expected 2 sources, got %#v", r.ExtensionSources)
	}
	if r.ExtensionSources[0] != "npm:pi-provider-umans" {
		t.Fatalf("expected npm source to pass through, got %q", r.ExtensionSources[0])
	}
	wantLocal := filepath.Join(dir, "local-package")
	if r.ExtensionSources[1] != wantLocal {
		t.Fatalf("expected local source %q, got %q", wantLocal, r.ExtensionSources[1])
	}
}

func TestResolveProfileReadsMarkdownPrompts(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profile.yaml")
	systemPath := filepath.Join(dir, "system.md")
	appendPath := filepath.Join(dir, "append.md")
	if err := os.WriteFile(systemPath, []byte("system prompt"), 0o644); err != nil {
		t.Fatalf("write system: %v", err)
	}
	if err := os.WriteFile(appendPath, []byte("append prompt"), 0o644); err != nil {
		t.Fatalf("write append: %v", err)
	}

	p := &Profile{
		SystemPrompt:       "system.md",
		AppendSystemPrompt: []string{"append.md", "literal append"},
	}
	r, err := ResolveProfile(profilePath, p)
	if err != nil {
		t.Fatalf("ResolveProfile: %v", err)
	}
	if r.SystemPromptText != "system prompt" {
		t.Fatalf("expected system prompt text, got %q", r.SystemPromptText)
	}
	if len(r.AppendSystemPrompts) != 2 || r.AppendSystemPrompts[0] != "append prompt" || r.AppendSystemPrompts[1] != "literal append" {
		t.Fatalf("unexpected append prompts: %#v", r.AppendSystemPrompts)
	}
}

func TestResolveProfileMissingMarkdownPromptCreatesFinding(t *testing.T) {
	dir := t.TempDir()
	profilePath := filepath.Join(dir, "profile.yaml")
	p := &Profile{SystemPrompt: "missing.md"}

	r, err := ResolveProfile(profilePath, p)
	if err != nil {
		t.Fatalf("ResolveProfile: %v", err)
	}
	if len(r.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(r.Findings))
	}
	if r.Findings[0].Code != "prompt_file_unreadable" || r.Findings[0].Field != "systemPrompt" {
		t.Fatalf("unexpected finding: %#v", r.Findings[0])
	}
}

func TestValidateResolvedProfileEnumsAndConflicts(t *testing.T) {
	r := &ResolvedProfile{
		Raw: &Profile{
			Mode:           "batch",
			Thinking:       "maximum",
			NoTools:        true,
			NoBuiltinTools: true,
			Tools:          []string{"read"},
		},
		ProfilePath: "profile.yaml",
	}

	report := ValidateResolvedProfile(r)
	if !report.HasErrors() {
		t.Fatal("expected validation errors")
	}
	if !report.HasWarnings() {
		t.Fatal("expected validation warning for redundant noBuiltinTools")
	}
	codes := map[string]bool{}
	for _, finding := range report.Findings {
		codes[finding.Code] = true
	}
	for _, code := range []string{"invalid_mode", "invalid_thinking", "conflicting_tools", "no_tools_dominates"} {
		if !codes[code] {
			t.Fatalf("missing finding code %q in %#v", code, report.Findings)
		}
	}
}

func TestValidateResolvedProfileMissingResourcePath(t *testing.T) {
	dir := t.TempDir()
	r := &ResolvedProfile{
		Raw:                 &Profile{},
		ProfilePath:         filepath.Join(dir, "profile.yaml"),
		ExtensionPaths:      []string{filepath.Join(dir, "missing.ts")},
		PromptTemplatePaths: []string{filepath.Join(dir, "missing-prompt.md")},
	}

	report := ValidateResolvedProfile(r)
	if !report.HasErrors() {
		t.Fatal("expected validation errors")
	}
	if len(report.Findings) != 2 {
		t.Fatalf("expected 2 findings, got %d: %#v", len(report.Findings), report.Findings)
	}
}

func TestValidateResolvedProfileExtensionSources(t *testing.T) {
	dir := t.TempDir()
	localSource := filepath.Join(dir, "local-package")
	if err := os.Mkdir(localSource, 0o755); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	r := &ResolvedProfile{
		Raw:              &Profile{},
		ProfilePath:      filepath.Join(dir, "profile.yaml"),
		ExtensionSources: []string{"npm:pi-provider-umans", localSource, filepath.Join(dir, "missing-package")},
	}

	report := ValidateResolvedProfile(r)
	if !report.HasErrors() {
		t.Fatal("expected missing local source error")
	}
	if len(report.Findings) != 1 || report.Findings[0].Code != "source_not_found" {
		t.Fatalf("unexpected findings: %#v", report.Findings)
	}
}

func TestValidateResolvedProfileRejectsSourcesOutsideExtensions(t *testing.T) {
	r := &ResolvedProfile{
		Raw: &Profile{
			Skills: &ResourceBlock{Sources: []string{"npm:skill-package"}},
		},
		ProfilePath: "profile.yaml",
	}

	report := ValidateResolvedProfile(r)
	if !report.HasErrors() {
		t.Fatal("expected unsupported sources error")
	}
	if report.Findings[0].Code != "unsupported_sources_field" {
		t.Fatalf("unexpected finding: %#v", report.Findings[0])
	}
}

func TestResourceBlockDisableDiscoveryRequiresExplicitFalse(t *testing.T) {
	if (&ResourceBlock{}).DisableDiscovery() {
		t.Fatal("omitted discovery should not disable discovery")
	}
	if !(&ResourceBlock{Discovery: boolPtr(false)}).DisableDiscovery() {
		t.Fatal("explicit discovery=false should disable discovery")
	}
	if (&ResourceBlock{Discovery: boolPtr(true)}).DisableDiscovery() {
		t.Fatal("explicit discovery=true should keep discovery enabled")
	}
}

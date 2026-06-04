package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeProfile(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write profile: %v", err)
	}
	return path
}

func TestParseProfileMinimal(t *testing.T) {
	path := writeProfile(t, `name: minimal
model: claude-sonnet-4
mode: print
`)

	p, err := ParseProfile(path)
	if err != nil {
		t.Fatalf("ParseProfile returned error: %v", err)
	}
	if p.Name != "minimal" {
		t.Fatalf("expected name minimal, got %q", p.Name)
	}
	if p.Model != "claude-sonnet-4" {
		t.Fatalf("expected model claude-sonnet-4, got %q", p.Model)
	}
	if p.Mode != "print" {
		t.Fatalf("expected mode print, got %q", p.Mode)
	}
}

func TestParseProfileFull(t *testing.T) {
	path := writeProfile(t, `name: reviewer
provider: anthropic
model: claude-sonnet-4-20250514
thinking: medium
scopedModels:
  - anthropic/claude-sonnet-4
  - gpt-4o
tools:
  - read
  - grep
excludeTools:
  - ask_question
noTools: false
noBuiltinTools: false
extensions:
  discovery: false
  sources:
    - ./extensions/review-gate.ts
    - npm:example-pi-package
skills:
  discovery: false
  paths:
    - ./skills/code-review
promptTemplates:
  discovery: false
  paths:
    - ./prompts/review.md
themes:
  discovery: true
  paths: []
contextFiles: false
systemPrompt: ./prompts/system.md
appendSystemPrompt:
  - ./prompts/guidelines.md
  - Use type-safe patterns.
mode: print
session:
  noSession: true
  name: code-review
  dir: ./.pi/sessions
extraArgs:
  - --verbose
`)

	p, err := ParseProfile(path)
	if err != nil {
		t.Fatalf("ParseProfile returned error: %v", err)
	}
	if p.Provider != "anthropic" || p.Model != "claude-sonnet-4-20250514" || p.Thinking != "medium" {
		t.Fatalf("unexpected model fields: provider=%q model=%q thinking=%q", p.Provider, p.Model, p.Thinking)
	}
	if len(p.ScopedModels) != 2 {
		t.Fatalf("expected 2 scoped models, got %d", len(p.ScopedModels))
	}
	if p.Extensions == nil || p.Extensions.Discovery == nil || *p.Extensions.Discovery || len(p.Extensions.Sources) != 2 {
		t.Fatalf("unexpected extensions block: %#v", p.Extensions)
	}
	if p.ContextFiles == nil || *p.ContextFiles {
		t.Fatalf("expected contextFiles=false, got %#v", p.ContextFiles)
	}
	if p.Session == nil || !p.Session.NoSession || p.Session.Name != "code-review" {
		t.Fatalf("unexpected session block: %#v", p.Session)
	}
}

func TestParseProfileUnknownField(t *testing.T) {
	path := writeProfile(t, `name: invalid
settings:
  theme: dark
`)

	_, err := ParseProfile(path)
	if err == nil {
		t.Fatal("expected unknown field error")
	}
	if !strings.Contains(err.Error(), "field settings not found") {
		t.Fatalf("expected unknown settings field in error, got: %v", err)
	}
}

func TestParseProfileRejectsExtensionPaths(t *testing.T) {
	path := writeProfile(t, `extensions:
  paths:
    - ./extensions/review.ts
`)

	_, err := ParseProfile(path)
	if err == nil {
		t.Fatal("expected extensions.paths to be rejected")
	}
	if !strings.Contains(err.Error(), "field paths not found") {
		t.Fatalf("expected unknown paths field in error, got: %v", err)
	}
}

func TestParseProfileUnknownNestedField(t *testing.T) {
	path := writeProfile(t, `extensions:
  discovery: false
  url: https://example.com/ext.ts
`)

	_, err := ParseProfile(path)
	if err == nil {
		t.Fatal("expected unknown nested field error")
	}
	if !strings.Contains(err.Error(), "field url not found") {
		t.Fatalf("expected unknown url field in error, got: %v", err)
	}
}

func TestParseProfileInvalidYAML(t *testing.T) {
	path := writeProfile(t, "name: [unterminated\n")

	_, err := ParseProfile(path)
	if err == nil {
		t.Fatal("expected invalid YAML error")
	}
	if !strings.Contains(err.Error(), "parse profile") {
		t.Fatalf("expected profile path context, got: %v", err)
	}
}

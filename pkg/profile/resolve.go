package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ResolvedProfile is the profile after path resolution and prompt-file loading.
type ResolvedProfile struct {
	Raw                 *Profile
	ProfilePath         string
	ProfileDir          string
	ExtensionPaths      []string
	ExtensionSources    []string
	SkillPaths          []string
	PromptTemplatePaths []string
	ThemePaths          []string
	SessionDir          string
	SystemPromptText    string
	AppendSystemPrompts []string
	Findings            []Finding
}

// ResolveProfile resolves profile-relative paths and reads markdown prompt files.
func ResolveProfile(profilePath string, p *Profile) (*ResolvedProfile, error) {
	absProfilePath, err := filepath.Abs(profilePath)
	if err != nil {
		return nil, fmt.Errorf("resolve profile path %q: %w", profilePath, err)
	}

	r := &ResolvedProfile{
		Raw:         p,
		ProfilePath: absProfilePath,
		ProfileDir:  filepath.Dir(absProfilePath),
	}

	r.ExtensionPaths = resolveResourcePaths(r.ProfileDir, p.Extensions)
	r.ExtensionSources = resolveExtensionSources(r.ProfileDir, p.Extensions)
	r.SkillPaths = resolveResourcePaths(r.ProfileDir, p.Skills)
	r.PromptTemplatePaths = resolveResourcePaths(r.ProfileDir, p.PromptTemplates)
	r.ThemePaths = resolveResourcePaths(r.ProfileDir, p.Themes)

	if p.Session != nil && p.Session.Dir != "" {
		r.SessionDir = ResolvePath(r.ProfileDir, p.Session.Dir)
	}

	if p.SystemPrompt != "" {
		text, findings := resolvePromptValue(r.ProfileDir, "systemPrompt", p.SystemPrompt)
		r.SystemPromptText = text
		r.Findings = append(r.Findings, findings...)
	}

	for i, value := range p.AppendSystemPrompt {
		field := fmt.Sprintf("appendSystemPrompt[%d]", i)
		text, findings := resolvePromptValue(r.ProfileDir, field, value)
		r.AppendSystemPrompts = append(r.AppendSystemPrompts, text)
		r.Findings = append(r.Findings, findings...)
	}

	return r, nil
}

// ResolvePath resolves a local profile path against the profile directory.
func ResolvePath(profileDir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	abs, err := filepath.Abs(filepath.Join(profileDir, path))
	if err != nil {
		return filepath.Clean(filepath.Join(profileDir, path))
	}
	return abs
}

// IsMarkdownPath reports whether a prompt value should be interpreted as a file path.
func IsMarkdownPath(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown")
}

func resolveResourcePaths(profileDir string, block *ResourceBlock) []string {
	if block == nil {
		return nil
	}
	paths := make([]string, 0, len(block.Paths))
	for _, path := range block.Paths {
		paths = append(paths, ResolvePath(profileDir, path))
	}
	return paths
}

func resolveExtensionSources(profileDir string, block *ResourceBlock) []string {
	if block == nil {
		return nil
	}
	sources := make([]string, 0, len(block.Sources))
	for _, source := range block.Sources {
		if IsPackageSource(source) {
			sources = append(sources, source)
			continue
		}
		sources = append(sources, ResolvePath(profileDir, source))
	}
	return sources
}

// IsPackageSource reports whether source is a pi package source that should be
// passed through without filesystem resolution.
func IsPackageSource(source string) bool {
	trimmed := strings.TrimSpace(source)
	return strings.HasPrefix(trimmed, "npm:") ||
		strings.HasPrefix(trimmed, "git:") ||
		strings.HasPrefix(trimmed, "https://") ||
		strings.HasPrefix(trimmed, "http://") ||
		strings.HasPrefix(trimmed, "ssh://") ||
		strings.HasPrefix(trimmed, "git://")
}

func resolvePromptValue(profileDir, field, value string) (string, []Finding) {
	if !IsMarkdownPath(value) {
		return value, nil
	}

	path := ResolvePath(profileDir, value)
	b, err := os.ReadFile(path)
	if err != nil {
		return "", []Finding{{
			Severity: SeverityError,
			Code:     "prompt_file_unreadable",
			Field:    field,
			Path:     path,
			Message:  fmt.Sprintf("prompt markdown file could not be read: %v", err),
		}}
	}

	return string(b), nil
}

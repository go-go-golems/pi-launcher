package profile

import (
	"fmt"
	"os"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityOK      Severity = "ok"
)

type Finding struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code"`
	Field    string   `json:"field,omitempty"`
	Path     string   `json:"path,omitempty"`
	Message  string   `json:"message"`
}

type ValidationReport struct {
	ProfilePath string    `json:"profile_path"`
	Findings    []Finding `json:"findings"`
}

func (r ValidationReport) HasErrors() bool {
	for _, finding := range r.Findings {
		if finding.Severity == SeverityError {
			return true
		}
	}
	return false
}

func (r ValidationReport) HasWarnings() bool {
	for _, finding := range r.Findings {
		if finding.Severity == SeverityWarning {
			return true
		}
	}
	return false
}

func (r ValidationReport) OKFinding() Finding {
	return Finding{Severity: SeverityOK, Code: "valid", Message: "profile is valid"}
}

var validModes = map[string]bool{
	"":            true,
	"interactive": true,
	"print":       true,
	"json":        true,
	"rpc":         true,
}

var validThinkingLevels = map[string]bool{
	"":        true,
	"off":     true,
	"minimal": true,
	"low":     true,
	"medium":  true,
	"high":    true,
	"xhigh":   true,
}

func ValidateResolvedProfile(r *ResolvedProfile) ValidationReport {
	report := ValidationReport{
		ProfilePath: r.ProfilePath,
		Findings:    append([]Finding{}, r.Findings...),
	}
	p := r.Raw

	if !validModes[p.Mode] {
		report.addError("invalid_mode", "mode", "", fmt.Sprintf("expected one of interactive, print, json, rpc; got %q", p.Mode))
	}
	if !validThinkingLevels[p.Thinking] {
		report.addError("invalid_thinking", "thinking", "", fmt.Sprintf("expected one of off, minimal, low, medium, high, xhigh; got %q", p.Thinking))
	}
	if p.NoTools && len(p.Tools) > 0 {
		report.addError("conflicting_tools", "tools", "", "tools cannot be set when noTools is true")
	}
	if p.NoTools && p.NoBuiltinTools {
		report.addWarning("no_tools_dominates", "noBuiltinTools", "", "noTools disables all tools, so noBuiltinTools is redundant")
	}

	report.checkPaths("extensions.paths", r.ExtensionPaths, "extension path does not exist")
	report.checkExtensionSources(r.ExtensionSources)
	report.checkUnsupportedSources("skills.sources", p.Skills)
	report.checkUnsupportedSources("promptTemplates.sources", p.PromptTemplates)
	report.checkUnsupportedSources("themes.sources", p.Themes)
	report.checkPaths("skills.paths", r.SkillPaths, "skill path does not exist")
	report.checkPaths("promptTemplates.paths", r.PromptTemplatePaths, "prompt template path does not exist")
	report.checkPaths("themes.paths", r.ThemePaths, "theme path does not exist")

	return report
}

func (r *ValidationReport) addError(code, field, path, message string) {
	r.Findings = append(r.Findings, Finding{Severity: SeverityError, Code: code, Field: field, Path: path, Message: message})
}

func (r *ValidationReport) addWarning(code, field, path, message string) {
	r.Findings = append(r.Findings, Finding{Severity: SeverityWarning, Code: code, Field: field, Path: path, Message: message})
}

func (r *ValidationReport) checkPaths(field string, paths []string, message string) {
	for i, path := range paths {
		if _, err := os.Stat(path); err != nil {
			r.addError("path_not_found", fmt.Sprintf("%s[%d]", field, i), path, message)
		}
	}
}

func (r *ValidationReport) checkExtensionSources(sources []string) {
	for i, source := range sources {
		if IsPackageSource(source) {
			continue
		}
		if _, err := os.Stat(source); err != nil {
			r.addError("source_not_found", fmt.Sprintf("extensions.sources[%d]", i), source, "local extension source does not exist")
		}
	}
}

func (r *ValidationReport) checkUnsupportedSources(field string, block *ResourceBlock) {
	if block == nil || len(block.Sources) == 0 {
		return
	}
	for i, source := range block.Sources {
		r.addError("unsupported_sources_field", fmt.Sprintf("%s[%d]", field, i), source, "sources are only supported under extensions; use paths for local skills, prompt templates, and themes")
	}
}

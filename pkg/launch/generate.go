package launch

import (
	"os"
	"strings"

	"github.com/go-go-golems/pi-launcher/pkg/profile"
)

// GenerateLaunchPlan converts a resolved profile into deterministic pi argv.
func GenerateLaunchPlan(r *profile.ResolvedProfile, promptArgs []string, options Options) *LaunchPlan {
	executable := options.Executable
	if executable == "" {
		executable = "pi"
	}
	cwd := options.Cwd
	if cwd == "" {
		cwd = r.ProfileDir
	}
	env := options.Env
	if env == nil {
		env = os.Environ()
	}

	p := r.Raw
	args := make([]string, 0)

	if p.Provider != "" {
		args = append(args, "--provider", p.Provider)
	}
	if p.Model != "" {
		args = append(args, "--model", p.Model)
	}
	if p.Thinking != "" {
		args = append(args, "--thinking", p.Thinking)
	}
	if len(p.ScopedModels) > 0 {
		args = append(args, "--models", strings.Join(p.ScopedModels, ","))
	}

	if p.NoTools {
		args = append(args, "--no-tools")
	} else {
		if p.NoBuiltinTools {
			args = append(args, "--no-builtin-tools")
		}
		if len(p.Tools) > 0 {
			args = append(args, "--tools", strings.Join(p.Tools, ","))
		}
		if len(p.ExcludeTools) > 0 {
			args = append(args, "--exclude-tools", strings.Join(p.ExcludeTools, ","))
		}
	}

	appendExtensionArgs(&args, p.Extensions, r.ExtensionSources)
	appendResourceArgs(&args, p.Skills, r.SkillPaths, "--no-skills", "--skill")
	appendResourceArgs(&args, p.PromptTemplates, r.PromptTemplatePaths, "--no-prompt-templates", "--prompt-template")
	appendResourceArgs(&args, p.Themes, r.ThemePaths, "--no-themes", "--theme")

	if p.ContextFiles != nil && !*p.ContextFiles {
		args = append(args, "--no-context-files")
	}

	if r.SystemPromptText != "" {
		args = append(args, "--system-prompt", r.SystemPromptText)
	}
	for _, appendPrompt := range r.AppendSystemPrompts {
		args = append(args, "--append-system-prompt", appendPrompt)
	}

	switch p.Mode {
	case "print":
		args = append(args, "--print")
	case "json", "rpc":
		args = append(args, "--mode", p.Mode)
	}

	if p.Session != nil {
		if p.Session.NoSession {
			args = append(args, "--no-session")
		}
		if p.Session.Name != "" {
			args = append(args, "--name", p.Session.Name)
		}
		if r.SessionDir != "" {
			args = append(args, "--session-dir", r.SessionDir)
		}
	}

	args = append(args, p.ExtraArgs...)
	args = append(args, promptArgs...)

	return &LaunchPlan{
		Executable: executable,
		Cwd:        cwd,
		Args:       args,
		Env:        env,
	}
}

func appendExtensionArgs(args *[]string, block *profile.ExtensionBlock, sources []string) {
	if block == nil {
		return
	}
	if block.DisableDiscovery() {
		*args = append(*args, "--no-extensions")
	}
	for _, source := range sources {
		*args = append(*args, "--extension", source)
	}
}

func appendResourceArgs(args *[]string, block *profile.ResourceBlock, paths []string, disableFlag string, pathFlag string) {
	if block == nil {
		return
	}
	if block.DisableDiscovery() {
		*args = append(*args, disableFlag)
	}
	for _, path := range paths {
		*args = append(*args, pathFlag, path)
	}
}

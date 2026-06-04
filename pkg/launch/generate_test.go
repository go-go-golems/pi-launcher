package launch

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/go-go-golems/pi-launcher/pkg/profile"
)

func ptrBool(v bool) *bool { return &v }

func TestGenerateLaunchPlanDeterministicArgs(t *testing.T) {
	dir := t.TempDir()
	r := &profile.ResolvedProfile{
		Raw: &profile.Profile{
			Provider:        "anthropic",
			Model:           "claude-sonnet-4",
			Thinking:        "medium",
			ScopedModels:    []string{"anthropic/claude-sonnet-4", "gpt-4o"},
			Tools:           []string{"read", "grep"},
			ExcludeTools:    []string{"ask_question"},
			Extensions:      &profile.ResourceBlock{Discovery: ptrBool(false), Paths: []string{"./ext.ts"}},
			Skills:          &profile.ResourceBlock{Discovery: ptrBool(false), Paths: []string{"./skill"}},
			PromptTemplates: &profile.ResourceBlock{Discovery: ptrBool(false), Paths: []string{"./prompt.md"}},
			Themes:          &profile.ResourceBlock{Discovery: ptrBool(true), Paths: []string{"./theme.json"}},
			ContextFiles:    ptrBool(false),
			Mode:            "print",
			Session:         &profile.SessionBlock{NoSession: true, Name: "review", Dir: "./sessions"},
			ExtraArgs:       []string{"--verbose"},
		},
		ProfileDir:          dir,
		ExtensionPaths:      []string{filepath.Join(dir, "ext.ts")},
		ExtensionSources:    []string{"npm:pi-provider-umans"},
		SkillPaths:          []string{filepath.Join(dir, "skill")},
		PromptTemplatePaths: []string{filepath.Join(dir, "prompt.md")},
		ThemePaths:          []string{filepath.Join(dir, "theme.json")},
		SessionDir:          filepath.Join(dir, "sessions"),
		SystemPromptText:    "system text",
		AppendSystemPrompts: []string{"append text"},
	}

	plan := GenerateLaunchPlan(r, []string{"review this"}, Options{Executable: "pi-test", Cwd: "/work", Env: []string{"A=B"}})
	want := []string{
		"--provider", "anthropic",
		"--model", "claude-sonnet-4",
		"--thinking", "medium",
		"--models", "anthropic/claude-sonnet-4,gpt-4o",
		"--tools", "read,grep",
		"--exclude-tools", "ask_question",
		"--no-extensions", "--extension", filepath.Join(dir, "ext.ts"), "--extension", "npm:pi-provider-umans",
		"--no-skills", "--skill", filepath.Join(dir, "skill"),
		"--no-prompt-templates", "--prompt-template", filepath.Join(dir, "prompt.md"),
		"--theme", filepath.Join(dir, "theme.json"),
		"--no-context-files",
		"--system-prompt", "system text",
		"--append-system-prompt", "append text",
		"--print",
		"--no-session",
		"--name", "review",
		"--session-dir", filepath.Join(dir, "sessions"),
		"--verbose",
		"review this",
	}

	if plan.Executable != "pi-test" || plan.Cwd != "/work" {
		t.Fatalf("unexpected plan executable/cwd: %#v", plan)
	}
	if !reflect.DeepEqual(plan.Args, want) {
		t.Fatalf("unexpected args\nwant: %#v\n got: %#v", want, plan.Args)
	}
}

func TestGenerateLaunchPlanNoToolsDominates(t *testing.T) {
	r := &profile.ResolvedProfile{Raw: &profile.Profile{NoTools: true, NoBuiltinTools: true, Tools: []string{"read"}}}
	plan := GenerateLaunchPlan(r, nil, Options{Env: []string{}})
	want := []string{"--no-tools"}
	if !reflect.DeepEqual(plan.Args, want) {
		t.Fatalf("expected noTools to dominate, got %#v", plan.Args)
	}
}

func TestGenerateLaunchPlanModeJSONRPCInteractive(t *testing.T) {
	cases := []struct {
		mode string
		want []string
	}{
		{mode: "interactive", want: nil},
		{mode: "", want: nil},
		{mode: "json", want: []string{"--mode", "json"}},
		{mode: "rpc", want: []string{"--mode", "rpc"}},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			plan := GenerateLaunchPlan(&profile.ResolvedProfile{Raw: &profile.Profile{Mode: tc.mode}}, nil, Options{Env: []string{}})
			if len(tc.want) == 0 && len(plan.Args) == 0 {
				return
			}
			if !reflect.DeepEqual(plan.Args, tc.want) {
				t.Fatalf("want %#v got %#v", tc.want, plan.Args)
			}
		})
	}
}

func TestShellCommandQuotesUnsafeArgs(t *testing.T) {
	cmd := ShellCommand(&LaunchPlan{Executable: "pi", Args: []string{"--system-prompt", "hello world", "it's fine"}})
	if !strings.Contains(cmd, "'hello world'") {
		t.Fatalf("expected space-containing arg to be quoted: %s", cmd)
	}
	if !strings.Contains(cmd, "'it'\\''s fine'") {
		t.Fatalf("expected single quote to be escaped: %s", cmd)
	}
}

---
Title: ""
Ticket: ""
Status: ""
Topics: []
DocType: ""
Intent: ""
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../.pi/agent/skills/glazed-command-authoring/SKILL.md
      Note: Glazed command authoring guidance used for CLI design
    - Path: ../../../../../../../glazed/cmd/glaze/main.go
      Note: Reference Glazed root command wiring pattern
    - Path: Makefile
      Note: Current template build/install targets that still reference XXX
    - Path: cmd/XXX/main.go
      Note: Current empty template entrypoint that must be renamed and wired
    - Path: go.mod
      Note: Current template module path and dependencies
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# MVP Plan Review and Implementation Guide

## Executive Summary

The previous MVP plan got the most important strategic correction right: **pi-launcher should begin as a small YAML-to-`pi`-CLI adapter**, not as a second configuration system, package manager, SDK embedding layer, or profile registry. That is the right product instinct for an MVP.

However, the plan still reads like a task checklist produced before someone sat down and designed the program. It names files and subtasks, but it does not explain the invariants that make the launcher safe, testable, and easy to extend. It also uses some ambiguous schema shapes, conflates fields that belong to pi with fields that belong to the launcher, and does not define error behavior carefully enough. A new intern following it would likely produce a working prototype, but not a clean implementation.

This document does three things:

1. Reviews the existing plan: what is good, what is weak, and what should have been known better.
2. Reframes the MVP around a sharper core abstraction: **a local, explicit YAML launch descriptor that compiles into a deterministic `pi` argv vector**.
3. Provides a clear implementation guide with package layout, data model, validation rules, pseudocode, Glazed command wiring, tests, and review instructions.

The implementation target is intentionally narrow:

```text
pi-launcher run ./profile.yaml [prompt...]
pi-launcher validate ./profile.yaml
```

No profile inheritance. No includes. No named profiles. No npm/git/URL resource resolution. No settings.json generation. No SDK embedding. No dynamic YAML tags.

---

## Current Repository State

The repository is currently still a generated Go template, not an application.

Observed files:

| Path | Current state | Implication |
|------|---------------|-------------|
| `/home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/cmd/XXX/main.go` | Empty `main()` | Application binary has not been renamed or wired |
| `/home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/go.mod` | `module github.com/go-go-golems/XXX` | Module path must be renamed before implementation |
| `/home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/Makefile` | Template targets still reference `XXX` | Build/install/logcopter targets need rename |
| `/home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/...` | Ticket docs exist | Design artifacts are in place, implementation not started |

The first implementation step is not "add a command". It is **finish de-templatizing the repository**:

```text
XXX -> pi-launcher
module github.com/go-go-golems/pi-launcher
cmd/XXX -> cmd/pi-launcher
Makefile binary/install/logcopter names -> pi-launcher
```

---

## Review of the Existing MVP Plan

### What is good

#### 1. The MVP scope is finally small enough

The corrected plan removes the most dangerous sources of scope creep:

- no `extends`
- no includes
- no named profiles
- no remote profile loading
- no npm/git/URL resource resolution
- no dynamic YAML tags
- no settings.json override
- no SDK embedding

That is exactly the right move. The first version should prove that a YAML file can reliably compile into a `pi` command line.

#### 2. `run` and `validate` are the correct first verbs

The minimum useful CLI is:

```bash
pi-launcher validate ./profile.yaml
pi-launcher run ./profile.yaml --dry-run
pi-launcher run ./profile.yaml "review this repo"
```

These two verbs establish the core workflow:

1. Write profile.
2. Validate profile.
3. Dry-run profile.
4. Launch pi.

Everything else (`list`, `init`, profile directories, templates) depends on that core being correct.

#### 3. Local resource paths are the right first constraint

Local-only paths make validation meaningful. If an extension path does not exist, the launcher can fail before spawning pi. Remote resources invert that: validation becomes network-dependent, caching-dependent, and time-dependent.

A local-only MVP has a stable contract:

```text
If validate passes, every referenced local file or directory exists.
```

#### 4. Removing settings.json was the right call

This is the most important design correction. Pi already has global and project settings files. The launcher should not generate, merge, or shadow them.

The launcher's job is not "configure pi globally". Its job is "invoke pi for this task".

---

### What is bad

#### 1. The task plan lists files before it defines concepts

The plan says to create:

```text
pkg/profile/profile.go
pkg/profile/parse.go
pkg/profile/validate.go
pkg/args/generate.go
pkg/cmd/run.go
pkg/cmd/validate.go
```

That is plausible, but it is file-first, not concept-first. A better plan first identifies the domain objects:

- `Profile`: parsed YAML model
- `ResolvedProfile`: profile plus absolute paths and loaded prompt text
- `ValidationReport`: warnings/errors from validation
- `LaunchPlan`: deterministic command, argv, cwd, env
- `Runner`: component that either dry-runs or executes the launch plan

Once those concepts are clear, the file layout follows naturally.

#### 2. The schema is still too ambiguous around model fields

The plan mixes:

```yaml
model:
  provider: anthropic
  id: claude-sonnet-4-20250514
  thinking: medium
thinking: medium
```

This creates two places for thinking level. It also creates ambiguity about whether `provider + id` should compile to:

```bash
pi --provider anthropic --model claude-sonnet-4-20250514
```

or:

```bash
pi --model anthropic/claude-sonnet-4-20250514
```

Both are valid pi patterns in practice, but the launcher needs a single deterministic rule.

#### 3. The plan has no error taxonomy

A CLI that wraps another CLI should have very clear failure classes:

- profile file not found
- YAML parse error
- unknown field
- invalid enum value
- local path not found
- conflicting options
- pi executable not found
- pi process exits non-zero

Without explicit error categories, tests become ad hoc and user messages become inconsistent.

#### 4. The plan under-specifies dry-run

`--dry-run` is not just "print a shell command". It is the main debugging interface. It should show at least:

- pi executable path
- working directory
- generated argv vector
- shell-escaped one-line command
- resource paths after resolution
- prompt files read, with byte counts

For Glazed output, dry-run should also support structured output (`--output json`, `--output yaml`) so other tools can consume it.

#### 5. The plan does not decide whether `run` is a Glazed row-emitting command

A command that executes an interactive process is not a normal table-output command. If we implement `run` as a `RunIntoGlazeProcessor` command and then spawn pi with inherited stdio, we risk mixing Glazed output behavior with an interactive subprocess.

The correct split is:

- `validate`: Glazed row output command.
- `run --dry-run`: Glazed row output command is useful.
- `run` without dry-run: probably a custom Cobra command or a Glazed command whose output is minimal and whose execution hands off stdio to pi.

The implementation guide below resolves this.

#### 6. The plan says strict YAML parsing but does not define the mechanism

In Go, `gopkg.in/yaml.v3` does not magically reject unknown fields unless configured carefully. The implementation should use:

```go
decoder := yaml.NewDecoder(reader)
decoder.KnownFields(true)
```

or an equivalent node-based validation pass.

#### 7. The plan does not specify path semantics precisely enough

Resource paths are the easiest place to create surprising behavior. The correct invariant is:

```text
All profile-local resource paths resolve relative to the YAML file's directory, not process cwd.
```

This must apply to:

- extensions
- skills
- prompt templates
- themes
- system prompt markdown file
- appended system prompt markdown files
- session directory, if relative

---

### What they should have known better

#### 1. A launcher is a compiler

The clean mental model is:

```text
YAML profile -> AST/Profile -> ResolvedProfile -> LaunchPlan -> exec(pi, argv)
```

Treating it as a compiler makes the design better:

- parsing is separate from validation
- validation is separate from code generation
- command execution is separate from argument generation
- dry-run prints the generated program
- tests can target each stage independently

#### 2. `settings.json` was a false requirement

The previous plan spent time on temporary `.pi/settings.json` generation. That was a design smell.

Pi settings are persistent defaults. Profiles are launch descriptors. Mixing them would make the launcher responsible for a second configuration precedence system.

The MVP should explicitly say:

```text
If pi does not expose a setting as a CLI flag, pi-launcher v1 cannot control it.
```

That is not a bug. It is a boundary.

#### 3. Interactive subprocesses and table-producing commands have different needs

Glazed is excellent for structured output commands. But `pi-launcher run ./profile.yaml` will usually hand control to an interactive TUI. This is not the same as `validate` emitting rows.

The implementation should not force every command into `RunIntoGlazeProcessor` if doing so makes the interactive handoff awkward.

#### 4. Validation should produce a report, not just an error

Even for MVP, validation should produce structured findings:

```text
severity: error | warning
code: unknown_field | invalid_mode | path_not_found | conflict
target: profile field or file path
message: human-readable detail
```

This lets `validate --output json` become useful for CI.

---

## Reframed Product Definition

### One-sentence definition

`pi-launcher` is a small Go CLI that reads one local YAML file and compiles it into a deterministic invocation of the `pi` coding agent.

### Non-goals

The MVP is not:

- a package manager
- a profile registry
- a settings.json editor
- a pi SDK wrapper
- a remote profile downloader
- a secure policy system
- a replacement for pi's project/global settings

### Core invariant

For a given profile file and working directory, `pi-launcher` must produce the same `LaunchPlan` every time unless the files referenced by the profile change.

### Execution model

```text
                ┌────────────────────┐
                │  profile.yaml       │
                └─────────┬──────────┘
                          │ parse
                          ▼
                ┌────────────────────┐
                │  Profile           │  raw YAML-shaped struct
                └─────────┬──────────┘
                          │ resolve local paths + load prompt files
                          ▼
                ┌────────────────────┐
                │  ResolvedProfile   │  absolute paths, prompt text
                └─────────┬──────────┘
                          │ validate
                          ▼
                ┌────────────────────┐
                │  ValidationReport  │  findings, warnings, errors
                └─────────┬──────────┘
                          │ generate argv
                          ▼
                ┌────────────────────┐
                │  LaunchPlan        │  executable, cwd, argv, env
                └─────────┬──────────┘
                          │ execute or dry-run
                          ▼
                ┌────────────────────┐
                │  pi process        │
                └────────────────────┘
```

---

## Recommended MVP Schema

### Principles

1. Field names should match pi concepts, not arbitrary internal names.
2. A field should have exactly one responsibility.
3. If a value maps to a CLI flag, the schema should make that mapping obvious.
4. Omitted fields mean "let pi decide".
5. False booleans should only matter where false maps to a real flag, such as `contextFiles: false`.

### Proposed YAML

```yaml
name: reviewer

provider: anthropic
model: claude-sonnet-4-20250514
thinking: medium

scopedModels:
  - anthropic/claude-sonnet-4
  - gpt-4o

tools:
  - read
  - grep
  - find
  - ls

excludeTools:
  - ask_question

noTools: false
noBuiltinTools: false

extensions:
  discovery: false
  paths:
    - ./extensions/review-gate.ts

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

systemPrompt: ./prompts/reviewer-system.md
appendSystemPrompt:
  - ./prompts/team-guidelines.md
  - "Always explain risky assumptions before changing code."

mode: print

session:
  noSession: false
  name: code-review
  dir: ./.pi/sessions

extraArgs:
  - --verbose
```

### Why this shape is better than the previous one

- `provider`, `model`, and `thinking` are top-level because they map directly to top-level pi flags.
- `thinking` is not duplicated inside `model`.
- `promptTemplates` uses the same term as the pi flag (`--prompt-template`) instead of shortening to `prompts`, which could be confused with system prompts.
- `session.noSession` mirrors the CLI flag more clearly than `session.ephemeral`.
- `extraArgs` is clearer than `args`, because profile fields also compile into args.

### CLI mapping table

| YAML field | Pi flag(s) | Notes |
|------------|------------|-------|
| `provider` | `--provider` | Optional |
| `model` | `--model` | Optional pattern or ID |
| `thinking` | `--thinking` | Must be valid pi thinking level |
| `scopedModels` | `--models a,b,c` | Comma-joined strings |
| `tools` | `--tools a,b,c` | Conflict if `noTools: true` |
| `excludeTools` | `--exclude-tools a,b,c` | Allowed with `tools` |
| `noTools` | `--no-tools` | Conflict with `tools` |
| `noBuiltinTools` | `--no-builtin-tools` | Conflict with `noTools` |
| `extensions.discovery: false` | `--no-extensions` | Paths still loaded explicitly |
| `extensions.paths[]` | `--extension <path>` | Local files/directories only |
| `skills.discovery: false` | `--no-skills` | Paths still loaded explicitly |
| `skills.paths[]` | `--skill <path>` | Local files/directories only |
| `promptTemplates.discovery: false` | `--no-prompt-templates` | Paths still loaded explicitly |
| `promptTemplates.paths[]` | `--prompt-template <path>` | Local files only |
| `themes.discovery: false` | `--no-themes` | Paths still loaded explicitly |
| `themes.paths[]` | `--theme <path>` | Local files only |
| `contextFiles: false` | `--no-context-files` | Omitted means pi default |
| `systemPrompt` | `--system-prompt <text>` | `.md` path is read; otherwise literal |
| `appendSystemPrompt[]` | repeated `--append-system-prompt <text>` | `.md` paths read |
| `mode: print` | `--print` | `interactive` emits no mode flag |
| `mode: json` | `--mode json` | |
| `mode: rpc` | `--mode rpc` | |
| `session.noSession` | `--no-session` | |
| `session.name` | `--name` | |
| `session.dir` | `--session-dir` | Path resolved relative to profile file |
| `extraArgs[]` | appended verbatim | Escape hatch |

---

## Go Package Design

### Recommended layout

```text
pi-launcher/
├── cmd/
│   └── pi-launcher/
│       └── main.go
├── pkg/
│   ├── app/
│   │   └── root.go              # root cobra/glazed wiring
│   ├── commands/
│   │   ├── run.go               # run command
│   │   └── validate.go          # validate command
│   ├── profile/
│   │   ├── types.go             # raw profile structs
│   │   ├── parse.go             # strict YAML load
│   │   ├── resolve.go           # path resolution + prompt text loading
│   │   └── validate.go          # validation report
│   ├── launch/
│   │   ├── plan.go              # LaunchPlan type
│   │   ├── generate.go          # ResolvedProfile -> LaunchPlan
│   │   ├── dryrun.go            # shell rendering
│   │   └── exec.go              # process execution
│   └── errors/
│       └── findings.go          # Finding / ValidationReport types
└── doc/
    └── topics/                  # embedded Glazed help docs
```

### Why this layout

- `profile` owns YAML semantics.
- `launch` owns pi argv generation and execution.
- `commands` owns Glazed/Cobra CLI behavior.
- `app` owns root command wiring, logging, help, and global options.

Do not put subprocess execution into `profile`. Do not put YAML parsing into `commands`. Keep each layer boring.

---

## Data Model

### Raw profile

```go
type Profile struct {
    Name               string           `yaml:"name"`
    Provider           string           `yaml:"provider"`
    Model              string           `yaml:"model"`
    Thinking           string           `yaml:"thinking"`
    ScopedModels       []string         `yaml:"scopedModels"`
    Tools              []string         `yaml:"tools"`
    ExcludeTools       []string         `yaml:"excludeTools"`
    NoTools            bool             `yaml:"noTools"`
    NoBuiltinTools     bool             `yaml:"noBuiltinTools"`
    Extensions         *ResourceBlock   `yaml:"extensions"`
    Skills             *ResourceBlock   `yaml:"skills"`
    PromptTemplates    *ResourceBlock   `yaml:"promptTemplates"`
    Themes             *ResourceBlock   `yaml:"themes"`
    ContextFiles       *bool            `yaml:"contextFiles"`
    SystemPrompt       string           `yaml:"systemPrompt"`
    AppendSystemPrompt []string         `yaml:"appendSystemPrompt"`
    Mode               string           `yaml:"mode"`
    Session            *SessionBlock    `yaml:"session"`
    ExtraArgs          []string         `yaml:"extraArgs"`
}

type ResourceBlock struct {
    Discovery bool     `yaml:"discovery"`
    Paths     []string `yaml:"paths"`
}

type SessionBlock struct {
    NoSession bool   `yaml:"noSession"`
    Name      string `yaml:"name"`
    Dir       string `yaml:"dir"`
}
```

### Resolved profile

```go
type ResolvedProfile struct {
    Raw                 *Profile
    ProfilePath          string
    ProfileDir           string
    ExtensionPaths       []string
    SkillPaths           []string
    PromptTemplatePaths  []string
    ThemePaths           []string
    SessionDir           string
    SystemPromptText     string
    AppendSystemPrompts  []string
    Findings             []Finding
}
```

### Launch plan

```go
type LaunchPlan struct {
    Executable string   // usually "pi"
    Cwd        string   // process cwd for pi
    Args       []string // argv excluding executable
    Env        []string // optional env overrides; MVP can inherit os.Environ()
}
```

### Finding / validation report

```go
type Severity string

const (
    SeverityError   Severity = "error"
    SeverityWarning Severity = "warning"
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
```

---

## Parsing and Resolution

### Strict YAML parsing

Use `yaml.Decoder.KnownFields(true)` so typos fail early.

```go
func ParseProfile(path string) (*Profile, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, fmt.Errorf("open profile %s: %w", path, err)
    }
    defer f.Close()

    dec := yaml.NewDecoder(f)
    dec.KnownFields(true)

    var p Profile
    if err := dec.Decode(&p); err != nil {
        return nil, fmt.Errorf("parse profile %s: %w", path, err)
    }
    return &p, nil
}
```

### Path resolution rule

Every relative path resolves against the profile file's directory:

```go
func ResolvePath(profileDir, p string) (string, error) {
    if p == "" {
        return "", nil
    }
    if filepath.IsAbs(p) {
        return filepath.Clean(p), nil
    }
    return filepath.Abs(filepath.Join(profileDir, p))
}
```

### Markdown-or-literal rule

For `systemPrompt` and `appendSystemPrompt`:

- If the string ends in `.md` or `.markdown`, treat it as a path and read the file.
- Otherwise treat it as a literal prompt string.

This is simple but imperfect. A literal sentence ending in `.md` would be treated as a path. That is acceptable for MVP because users can avoid such literals.

```go
func IsMarkdownPath(s string) bool {
    lower := strings.ToLower(strings.TrimSpace(s))
    return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown")
}
```

---

## Validation Rules

Validation should run after parsing and path resolution.

### Required checks

1. Profile path exists and is readable.
2. YAML contains only known fields.
3. `mode` is empty, `interactive`, `print`, `json`, or `rpc`.
4. `thinking` is empty, `off`, `minimal`, `low`, `medium`, `high`, or `xhigh`.
5. `noTools: true` conflicts with non-empty `tools`.
6. `noTools: true` conflicts with `noBuiltinTools: true` only as a warning, not an error. `--no-tools` dominates.
7. All extension paths exist.
8. All skill paths exist.
9. All prompt template paths exist.
10. All theme paths exist.
11. Markdown system prompt path exists.
12. Markdown append system prompt paths exist.
13. Session dir parent exists or is creatable (warning if missing; pi may create it).

### Example validation output

For human output:

```text
ERROR path_not_found extensions.paths[0]
  ./extensions/review-gate.ts -> /repo/profiles/extensions/review-gate.ts does not exist

ERROR invalid_mode mode
  expected one of interactive, print, json, rpc; got "batch"
```

For JSON output via Glazed:

```json
{
  "severity": "error",
  "code": "path_not_found",
  "field": "extensions.paths[0]",
  "path": "/repo/profiles/extensions/review-gate.ts",
  "message": "extension path does not exist"
}
```

---

## Launch Plan Generation

### Deterministic argument ordering

Argument order should be fixed. Do not preserve YAML field order. Use this order:

1. provider/model/thinking/scoped models
2. tool flags
3. resource discovery flags and resource paths
4. context-files flag
5. system prompt flags
6. mode
7. session flags
8. extra args
9. prompt/message arguments from CLI

This matters for tests and dry-run output.

### Pseudocode

```go
func GenerateLaunchPlan(r *ResolvedProfile, promptArgs []string, piExecutable string, cwd string) (*LaunchPlan, error) {
    p := r.Raw
    args := []string{}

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

    appendResourceArgs(&args, "extensions", p.Extensions, r.ExtensionPaths, "--no-extensions", "--extension")
    appendResourceArgs(&args, "skills", p.Skills, r.SkillPaths, "--no-skills", "--skill")
    appendResourceArgs(&args, "promptTemplates", p.PromptTemplates, r.PromptTemplatePaths, "--no-prompt-templates", "--prompt-template")
    appendResourceArgs(&args, "themes", p.Themes, r.ThemePaths, "--no-themes", "--theme")

    if p.ContextFiles != nil && !*p.ContextFiles {
        args = append(args, "--no-context-files")
    }

    if r.SystemPromptText != "" {
        args = append(args, "--system-prompt", r.SystemPromptText)
    }
    for _, s := range r.AppendSystemPrompts {
        args = append(args, "--append-system-prompt", s)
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
        Executable: piExecutable,
        Cwd: cwd,
        Args: args,
        Env: os.Environ(),
    }, nil
}
```

---

## Glazed / Cobra Command Design

### Root command

Follow the Glazed root wiring pattern from:

`/home/manuel/workspaces/2026-06-04/pi-launcher/glazed/cmd/glaze/main.go`

Important APIs:

```go
logging.AddLoggingSectionToRootCommand(rootCmd, "pi-launcher")
logging.InitLoggerFromCobra(cmd)
help.NewHelpSystem()
help_cmd.SetupCobraRootCommand(helpSystem, rootCmd)
cli.BuildCobraCommandFromCommand(...)
```

Root skeleton:

```go
var rootCmd = &cobra.Command{
    Use:   "pi-launcher",
    Short: "Launch pi from a local YAML profile",
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        return logging.InitLoggerFromCobra(cmd)
    },
}

func NewRootCommand() (*cobra.Command, error) {
    if err := logging.AddLoggingSectionToRootCommand(rootCmd, "pi-launcher"); err != nil {
        return nil, err
    }

    helpSystem := help.NewHelpSystem()
    // Load embedded docs when the doc package exists.
    help_cmd.SetupCobraRootCommand(helpSystem, rootCmd)

    validateCmd, err := commands.NewValidateCommand()
    if err != nil { return nil, err }
    validateCobra, err := cli.BuildCobraCommandFromCommand(validateCmd,
        cli.WithParserConfig(cli.CobraParserConfig{AppName: "pi-launcher"}),
    )
    if err != nil { return nil, err }
    rootCmd.AddCommand(validateCobra)

    rootCmd.AddCommand(commands.NewRunCobraCommand())

    return rootCmd, nil
}
```

### `validate` as a Glazed command

`validate` should emit findings as rows. This makes `--output json` and `--output table` useful.

Settings:

```go
type ValidateSettings struct {
    Profile string `glazed:"profile"`
    Strict  bool   `glazed:"strict"`
}
```

Rows:

```go
types.NewRow(
    types.MRP("severity", finding.Severity),
    types.MRP("code", finding.Code),
    types.MRP("field", finding.Field),
    types.MRP("path", finding.Path),
    types.MRP("message", finding.Message),
)
```

If there are no findings, emit one row:

```text
severity=ok code=valid message="profile is valid"
```

### `run` as a custom Cobra command

`run` should not be forced into a normal Glazed row-emitting command because it usually hands the terminal to `pi`.

Use Cobra directly for `run`, but keep behavior clean:

```go
runCmd := &cobra.Command{
    Use:   "run <profile.yaml> [prompt...]",
    Short: "Launch pi from a local YAML profile",
    Args:  cobra.MinimumNArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        profilePath := args[0]
        promptArgs := args[1:]
        dryRun, _ := cmd.Flags().GetBool("dry-run")
        verbose, _ := cmd.Flags().GetBool("verbose")

        plan, report, err := BuildLaunchPlan(profilePath, promptArgs, Options{...})
        if err != nil { return err }
        if report.HasErrors() { return report.AsError() }

        if dryRun {
            return PrintDryRun(cmd.OutOrStdout(), plan, verbose)
        }
        return ExecuteLaunchPlan(cmd.Context(), plan)
    },
}
```

This is a deliberate exception to "everything must be a Glazed command." Interactive subprocess handoff is different.

---

## Dry-run Output

Dry-run should have two modes.

### Human mode

```text
Executable: pi
Working dir: /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher

Arguments:
  --provider anthropic
  --model claude-sonnet-4-20250514
  --thinking medium
  --tools read,grep,find,ls
  --no-context-files
  --system-prompt <1820 bytes from /repo/prompts/reviewer-system.md>

Shell:
  pi --provider anthropic --model claude-sonnet-4-20250514 ...
```

### JSON mode (future or via Glazed output)

```json
{
  "executable": "pi",
  "cwd": "/repo",
  "args": ["--provider", "anthropic", "--model", "claude-sonnet-4-20250514"],
  "resolved_paths": {
    "extensions": ["/repo/extensions/review-gate.ts"]
  }
}
```

If we keep `run` as custom Cobra, JSON dry-run can wait until post-MVP. For MVP, human dry-run is sufficient.

---

## Tests

### Unit tests

#### Parse tests

- valid minimal profile
- valid full profile
- unknown field fails
- invalid YAML fails

#### Resolve tests

- relative extension path resolves relative to profile dir
- absolute path stays absolute
- missing path creates `path_not_found` finding
- `.md` system prompt is read
- literal system prompt is not treated as path

#### Validate tests

- invalid mode
- invalid thinking level
- `noTools` plus `tools` conflict
- missing extension path
- missing append system prompt path

#### Generate tests

Table-driven test cases:

```go
{
  name: "model provider tools print",
  profile: Profile{
    Provider: "anthropic",
    Model: "claude-sonnet-4",
    Thinking: "medium",
    Tools: []string{"read", "grep"},
    Mode: "print",
  },
  wantArgs: []string{
    "--provider", "anthropic",
    "--model", "claude-sonnet-4",
    "--thinking", "medium",
    "--tools", "read,grep",
    "--print",
  },
}
```

### Integration tests

Create a temporary executable named `pi` earlier in `PATH`:

```bash
#!/bin/sh
printf '%s\n' "$@" > "$PI_LAUNCHER_TEST_ARGV"
```

Then run:

```bash
pi-launcher run ./profile.yaml "hello"
```

Assert captured argv.

---

## Intern Implementation Checklist

### Before coding

- [ ] Rename module from `github.com/go-go-golems/XXX` to `github.com/go-go-golems/pi-launcher`
- [ ] Rename `cmd/XXX` to `cmd/pi-launcher`
- [ ] Update Makefile targets from `XXX` to `pi-launcher`
- [ ] Add Glazed and yaml dependencies
- [ ] Read the Glazed command authoring notes for root setup and imports

### Build order

1. Implement `Profile` structs.
2. Implement strict parser.
3. Implement path resolver and markdown reader.
4. Implement validation report.
5. Implement launch plan generator.
6. Implement dry-run renderer.
7. Implement process executor.
8. Wire `validate` as Glazed output command.
9. Wire `run` as custom Cobra command.
10. Add tests.
11. Add README examples.

### Acceptance criteria

The MVP is done when these commands work:

```bash
pi-launcher validate ./examples/review.yaml
pi-launcher run ./examples/review.yaml --dry-run
pi-launcher run ./examples/review.yaml -p "summarize this repository"
```

And these tests pass:

```bash
gofmt -w ./cmd ./pkg
go test ./...
make build
```

---

## Final Recommendation

The implementation should stay almost boring. Do not build a profile ecosystem. Do not build a settings system. Do not build remote resolution. Do not embed pi. Do not add magic YAML tags.

Build the compiler:

```text
local yaml -> validated local paths -> deterministic argv -> pi process
```

If that is solid, every future feature has a natural place to attach. If that core is sloppy, every future feature will amplify the sloppiness.

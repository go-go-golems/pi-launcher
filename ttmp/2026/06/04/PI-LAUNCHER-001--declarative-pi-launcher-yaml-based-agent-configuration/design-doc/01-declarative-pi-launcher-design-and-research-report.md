---
Title: ""
Ticket: ""
Status: ""
Topics: []
DocType: ""
Intent: ""
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/README.md
      Note: Canonical pi documentation
    - Path: ../../../../../../../../../../.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/docs/extensions.md
      Note: Extension API
    - Path: ../../../../../../../../../../.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/docs/sdk.md
      Note: SDK documentation
    - Path: ../../../../../../../../../../.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/docs/settings.md
      Note: Settings.json reference
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/sources/openclaw-pi-integration.md
      Note: Non-coding use case
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/sources/pi-agent-profile-index.ts
      Note: Prior art implementation
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Declarative Pi Launcher: Design and Research Report

## Executive Summary

This document presents the research and design for **pi-launcher**, a declarative configuration tool for the [pi.dev](https://pi.dev) coding agent. Pi is a minimal terminal coding harness that is aggressively extensible through TypeScript extensions, skills, prompt templates, themes, and packages. Today, configuring pi for a specific task requires passing a battery of CLI flags or maintaining project-level `.pi/settings.json` files. This mixes the general-purpose agent with task-specific setup, making it hard to share, version, and reproduce configurations.

The proposed solution is a **YAML-based profile format** consumed by a Go CLI built with the [Glazed](https://github.com/go-go-golems/glazed) framework. A profile declaratively specifies everything pi needs: model, provider, thinking level, tools, extensions, skills, system prompts, scoped models, settings overrides, and more. The CLI provides verbs like `run`, `validate`, `list`, and `init` to work with profiles.

This report covers:
1. Pi's full configuration surface (CLI, settings, SDK, extensions)
2. Prior art (pi-agent-profile, pi-profiles)
3. Non-coding use cases (OpenClaw, custom backends)
4. Proposed YAML schema and CLI design
5. Implementation phases
6. Risks and open questions

## Problem Statement and Scope

### The Problem

Pi is designed as a general-purpose agent loop. However, using it for different tasks requires different setups:

- **Code review**: read-only tools, specific system prompt, no extensions
- **Backend agent** (like OpenClaw): custom tools, dynamic system prompt, SDK embedding
- **Personal assistant**: web extensions, subagents, custom themes
- **CI/CD automation**: print mode, no session, specific model

Today, users handle this by:
- Passing many CLI flags every time (`pi --tools read,grep,find --no-extensions --system-prompt ...`)
- Maintaining `.pi/settings.json` per project (pollutes project directories)
- Writing shell aliases or wrapper scripts (not shareable, not versioned)

These approaches are error-prone, not portable, and conflate the agent runtime with task configuration.

### Scope

**In scope:**
- A YAML profile format covering all CLI-configurable pi options
- A Go CLI with glazed commands: `run`, `validate`, `list`, `init`
- Profile resolution: explicit local file paths only (no named profiles, no URLs, no inheritance)
- Resource resolution: local file paths only — extensions, skills, prompts, themes must be paths on disk
- Dry-run mode showing the generated pi command
- Validation of profiles against the schema

**MVP constraints (v1):**
- Single explicit YAML file per invocation — no `extends`, no composition, no named profiles
- Resources must be local file paths — no npm/git/URL resolution, no downloading
- No `settings.json` override — profiles only control CLI flags, not persistent settings
- No `!cmd` / `!file` dynamic values — values are static strings
- Only the `run` and `validate` verbs for v1; `list` and `init` can come later

**Out of scope (for v1):**
- Embedding pi via SDK (we spawn the `pi` CLI)
- Custom tool definitions in YAML (tools must be provided by extensions)
- Profile inheritance (`extends`)
- Named profiles (`--name` lookup in a profiles directory)
- Remote profile loading (HTTP/HTTPS URLs)
- npm/git/URL resource resolution
- Dynamic YAML tags (`!cmd`, `!file`)
- Settings.json override or merge
- GUI or web interface
- Profile marketplace or registry

### Why settings.json is NOT needed in the launcher

Pi already has a perfectly good persistent configuration system: `~/.pi/agent/settings.json` (global) and `.pi/settings.json` (project-local). These are merged automatically. The launcher's job is **not** to replace or shadow this system — it is to solve a different problem: **how do I launch pi with different configurations for different tasks?**

All the settings.json values have three sources of truth:
1. The built-in default inside pi
2. The user's global settings (what they always want)
3. The project's settings (what that repo always wants)

There is **no gap** here that a YAML profile should fill. A profile that overrides `compaction.reserveTokens` for one launch but not another does not need to mutate files on disk — it just needs to not exist. What the user actually wants is a configuration that controls the **invocation**: which model, which tools, which extensions, what system prompt. Every one of these is a CLI flag.

The design doc previously proposed writing a temporary `.pi/settings.json` and changing the working directory. This is complex, fragile, and fights against pi's own configuration hierarchy. If a user wants a project to always use `compaction.reserveTokens: 8192`, they should put that in `.pi/settings.json`. If they want it only for one launch, CLI flags don't exist for every setting, but that is a limitation of pi's CLI surface, not something the launcher should fix by file manipulation.

**Decision for MVP: the YAML schema has NO `settings` section. Period.**

## Current-State Architecture: Pi Configuration Surface

To design a declarative format, we must first map every way pi can be configured. Pi has four configuration layers, from most transient to most persistent:

```
CLI flags        (most specific, overrides everything)
  ↓
Environment vars  (PI_OFFLINE, ANTHROPIC_API_KEY, etc.)
  ↓
Project settings  (.pi/settings.json)
  ↓
Global settings   (~/.pi/agent/settings.json)
  ↓
Built-in defaults (least specific)
```

### CLI Flags

Pi's CLI (`pi [options] [@files...] [messages...]`) exposes approximately 30 flags across these categories:

**Model Options:**
| Flag | Example | Description |
|------|---------|-------------|
| `--provider` | `--provider anthropic` | LLM provider |
| `--model` | `--model claude-sonnet-4` | Model pattern or ID |
| `--api-key` | `--api-key sk-ant-...` | API key override |
| `--thinking` | `--thinking high` | Thinking level |
| `--models` | `--models "claude-*,gpt-4o"` | Scoped models for Ctrl+P |
| `--list-models` | `--list-models` | List available models |

**Session Options:**
| Flag | Example | Description |
|------|---------|-------------|
| `-c, --continue` | | Continue most recent session |
| `-r, --resume` | | Browse past sessions |
| `--session` | `--session <id>` | Use specific session |
| `--fork` | `--fork <id>` | Fork from session |
| `--session-dir` | `--session-dir ./sessions` | Custom session directory |
| `--no-session` | | Ephemeral mode |
| `--name` | `--name "audit"` | Session display name |

**Tool Options:**
| Flag | Example | Description |
|------|---------|-------------|
| `--tools, -t` | `--tools read,grep,find` | Allowlist tools |
| `--exclude-tools, -xt` | `--exclude-tools ask_question` | Block specific tools |
| `--no-builtin-tools, -nbt` | | Disable built-in tools |
| `--no-tools, -nt` | | Disable all tools |

**Resource Options:**
| Flag | Example | Description |
|------|---------|-------------|
| `-e, --extension` | `-e ./my-ext.ts` | Load extension |
| `--no-extensions` | | Disable extension discovery |
| `--skill` | `--skill ./my-skill` | Load skill |
| `--no-skills` | | Disable skill discovery |
| `--prompt-template` | `--prompt-template ./prompt.md` | Load prompt template |
| `--no-prompt-templates` | | Disable prompt templates |
| `--theme` | `--theme ./theme.json` | Load theme |
| `--no-themes` | | Disable theme discovery |
| `--no-context-files, -nc` | | Disable AGENTS.md discovery |

**Other Options:**
| Flag | Example | Description |
|------|---------|-------------|
| `--system-prompt` | `--system-prompt "You are..."` | Replace system prompt |
| `--append-system-prompt` | `--append-system-prompt "Date: ..."` | Append to system prompt |
| `--verbose` | | Force verbose startup |
| `--mode` | `--mode json` | Run mode: interactive, print, json, rpc |
| `--export` | `--export in.html out.html` | Export session to HTML |
| `--offline` | | Disable network operations |

**Environment Variables:**
| Variable | Description |
|----------|-------------|
| `PI_CODING_AGENT_DIR` | Override config directory |
| `PI_CODING_AGENT_SESSION_DIR` | Override session storage |
| `PI_PACKAGE_DIR` | Override package directory |
| `PI_OFFLINE` | Disable all startup network ops |
| `PI_SKIP_VERSION_CHECK` | Skip version check |
| `PI_TELEMETRY` | Override telemetry |
| `PI_CACHE_RETENTION` | Set to `long` for extended cache |

### Settings.json

Pi merges two JSON settings files:
- `~/.pi/agent/settings.json` (global)
- `.pi/settings.json` (project-local, overrides global)

Settings.json contains approximately 40 keys across these sections:

**Model & Thinking:**
- `defaultProvider`, `defaultModel`, `defaultThinkingLevel`
- `hideThinkingBlock`, `thinkingBudgets`

**UI & Display:**
- `theme`, `quietStartup`, `collapseChangelog`, `doubleEscapeAction`
- `treeFilterMode`, `editorPaddingX`, `autocompleteMaxVisible`, `showHardwareCursor`

**Warnings:**
- `warnings.anthropicExtraUsage`

**Compaction:**
- `compaction.enabled`, `compaction.reserveTokens`, `compaction.keepRecentTokens`

**Branch Summary:**
- `branchSummary.reserveTokens`, `branchSummary.skipPrompt`

**Retry:**
- `retry.enabled`, `retry.maxRetries`, `retry.baseDelayMs`
- `retry.provider.timeoutMs`, `retry.provider.maxRetries`, `retry.provider.maxRetryDelayMs`

**Message Delivery:**
- `steeringMode`, `followUpMode`, `transport`
- `httpIdleTimeoutMs`, `websocketConnectTimeoutMs`

**Terminal & Images:**
- `terminal.showImages`, `terminal.imageWidthCells`, `terminal.clearOnShrink`
- `images.autoResize`, `images.blockImages`

**Shell:**
- `shellPath`, `shellCommandPrefix`, `npmCommand`

**Sessions:**
- `sessionDir`

**Model Cycling:**
- `enabledModels`

**Markdown:**
- `markdown.codeBlockIndent`

**Resources:**
- `packages` (npm/git packages to load)
- `extensions`, `skills`, `prompts`, `themes` (local paths)
- `enableSkillCommands`

The `packages` array is particularly powerful. It supports string form (`"npm:@foo/bar"`) or object form with filtering:

```json
{
  "packages": [
    {
      "source": "npm:my-package",
      "skills": ["brave-search"],
      "extensions": [],
      "prompts": ["review.md"]
    }
  ]
}
```

### SDK Configuration

When embedding pi via the SDK (`createAgentSession()`), additional configuration surfaces become available:

```typescript
const { session } = await createAgentSession({
  // Direct options
  model,
  thinkingLevel,
  tools: ["read", "bash"],
  customTools: [myTool],
  
  // Infrastructure
  authStorage,
  modelRegistry,
  sessionManager,
  settingsManager,
  
  // Resource loading
  resourceLoader,  // DefaultResourceLoader with overrides
  
  // Directories
  cwd,
  agentDir,
});
```

The `DefaultResourceLoader` supports programmatic overrides:
- `additionalExtensionPaths`
- `extensionFactories` (inline TypeScript factories)
- `skillsOverride`
- `promptsOverride`
- `agentsFilesOverride` (context files)
- `systemPromptOverride`
- `eventBus`

This SDK surface is significantly richer than the CLI but requires a Node.js runtime.

### Extensions

Extensions are TypeScript modules that can:
- Register custom tools (`pi.registerTool()`)
- Subscribe to lifecycle events (30+ event types)
- Register commands (`/mycommand`)
- Register keyboard shortcuts
- Register CLI flags
- Replace built-in tools
- Customize UI components
- Register custom providers

Extensions are loaded from:
- `~/.pi/agent/extensions/*.ts` (global)
- `.pi/extensions/*.ts` (project-local)
- npm/git packages (via `packages` in settings)
- CLI `-e` flag (temporary)

### Skills, Prompts, Themes

**Skills** are markdown files with YAML frontmatter following the [Agent Skills standard](https://agentskills.io). They provide specialized workflows. Loaded from `~/.pi/agent/skills/`, `.pi/skills/`, packages, or `--skill` flag.

**Prompt templates** are markdown files that expand into prompts. `/name` invokes them. Loaded from `~/.pi/agent/prompts/`, `.pi/prompts/`, packages, or `--prompt-template` flag.

**Themes** are JSON files defining color palettes. Loaded from `~/.pi/agent/themes/`, `.pi/themes/`, packages, or `--theme` flag.

### Context Files

Pi loads `AGENTS.md` (or `CLAUDE.md`) from:
- `~/.pi/agent/AGENTS.md` (global)
- Parent directories (walking up from cwd)
- Current directory

System prompts can be overridden via `.pi/SYSTEM.md` (project) or `~/.pi/agent/SYSTEM.md` (global), or appended via `APPEND_SYSTEM.md`.

## Gap Analysis

### What Works Today

1. **CLI flags** allow complete ad-hoc configuration
2. **settings.json** allows project-level and global defaults
3. **pi-agent-profile** (community tool) provides declarative YAML profiles that map to CLI flags
4. **SDK** allows deep programmatic embedding

### What's Missing

1. **No first-class declarative format from pi itself.** Users must rely on community tools or shell scripts.
2. **No Go-based launcher.** pi-agent-profile is a Node.js tool. For Go projects (like ours), a Go CLI is preferable.
3. **No glazed integration.** We want structured tabular output, rich help pages, and command composability that Glazed provides.
4. **Limited validation.** pi-agent-profile validates basic structure but doesn't validate that referenced resources exist or that flag combinations are valid.
5. **No profile composition.** Can't inherit from or compose multiple profiles.
6. **No profile discovery.** No standard location or naming convention for profiles.

## Prior Art

### pi-agent-profile (David Gasquez)

**Repository:** https://github.com/davidgasquez/pi-agent-profile
**Approach:** Node.js CLI that reads YAML profiles, validates them with Zod, maps keys to pi CLI flags, and spawns `pi`.

**Profile format (simplified):**
```yaml
model: openai-codex/gpt-5.5
thinking: high
print: true
tools:
  - read
  - grep
  - find
  - ls
exclude-tools:
  - ask_question
skills:
  - python-development
extensions:
  - output-schema
system-prompt: system.md
append-system-prompt: "Current date: !`date +%F`"
```

**Key features:**
- Keys mirror CLI flags without `--`
- Supports `!cmd` and `!file` YAML tags for dynamic values
- Resolves bare skill/extension names to `~/.pi/agent/` directories
- Downloads remote profiles and resources to temp files
- Supports named profiles in `~/.pi/agent/agents/<name>.yaml`
- `--dry-run` prints the generated command
- Boolean `false` maps to `--no-*` flags
- Default isolation: disables prompt-templates, themes, context-files unless explicitly enabled

**Limitations:**
- Node.js only (not Go)
- No profile inheritance/composition
- Limited validation (only scalar/list/!cmd/!file types)
- No integration with pi's settings.json
- Spawns pi CLI; doesn't support SDK embedding

### pi-profiles (Marcin Krzyzanowski)

**Repository:** https://github.com/krzyzanowskim/pi-profiles
**Approach:** Pi package (not standalone CLI) that sets `PI_CODING_AGENT_DIR` before pi starts, then loads a tiny extension showing the active profile.

**Trade-off:** Separates the entire Pi agent directory, not just configuration. More invasive than profile-based approaches.

### OpenClaw

**URL:** https://openclaw-ai.com
**Approach:** Embeds pi via SDK (`createAgentSession()`) for a messaging gateway backend.

**Key integration patterns:**
- Replaces all built-in tools with custom OpenClaw tools
- Dynamic system prompt per channel/context
- Multi-account auth with profile rotation and failover
- Session caching and history limiting
- Custom extensions for compaction safeguarding and context pruning
- Callback-based event handling instead of TUI

**Relevance:** Proves pi works excellently as a general-purpose agent backend, not just a coding tool.

## Proposed Solution

### Architecture Overview

```
User -> pi-launcher CLI -> YAML Profile -> pi CLI (or SDK)
                |
                v
        Profile Resolution
        (local / named / remote / inherited)
                |
                v
        Resource Resolution
        (extensions / skills / prompts / themes / packages)
                |
                v
        Validation -> Command Generation -> Execution
```

### MVP YAML Schema (v1)

For the MVP, the profile is a single YAML file with **no inheritance, no remote resources, no dynamic values**. All keys are optional; omitted keys fall back to pi defaults.

#### Rationale for constraining the schema

1. **No `extends`/`includes`:** Profile composition adds merge semantics, conflict resolution, and circular-dependency checking. MVP should not spend complexity budget on inheritance.
2. **No npm/git/URL resolution:** Resource downloading requires retry logic, temp cleanup, npm/node availability, and cache invalidation. MVP should only support files that already exist.
3. **No dynamic `!cmd`/`!file` tags:** These are security risks (arbitrary command execution) and complicate validation.
4. **No `settings` section:** As established above, settings.json is pi's concern. The launcher only generates CLI flags.

#### Example profile

```yaml
# Profile metadata (human-readable only, not used by pi)
name: code-reviewer

# Model (maps to --model or --provider + --model)
# Three supported forms:
#   1. provider + id: generates --provider <x> and --model <y>
#   2. id only: generates --model <y> (pi resolves provider from pattern)
#   3. pattern: generates --model <pattern>
model:
  provider: anthropic
  id: claude-sonnet-4-20250514
  thinking: medium

# Scoped models for Ctrl+P cycling (maps to --models)
# Each entry is an arbitrary string that pi interprets as a model pattern.
scopedModels:
  - "anthropic/claude-sonnet-4"
  - "gpt-4o"

# Tool allowlist (maps to --tools)
# If present, only these tools are available.
tools:
  - read
  - grep
  - find
  - ls

# Tool blocklist (maps to --exclude-tools)
# If present, these specific tools are disabled.
excludeTools:
  - ask_question

# Full boolean overrides for tool discovery
noTools: false
noBuiltinTools: false

# Extensions (maps to --extension, --no-extensions)
# LOCAL PATHS ONLY. No npm/git/URL.
extensions:
  discovery: true      # if false, adds --no-extensions
  paths:
    - ./extensions/review-gate.ts

# Skills (maps to --skill, --no-skills)
# LOCAL PATHS ONLY.
skills:
  discovery: true
  paths:
    - ./skills/code-review

# Prompt templates (maps to --prompt-template, --no-prompt-templates)
# LOCAL PATHS ONLY.
prompts:
  discovery: true
  paths:
    - ./prompts/review.md

# Themes (maps to --theme, --no-themes)
# LOCAL PATHS ONLY.
themes:
  discovery: true
  paths:
    - ./themes/dark.json

# Context files (maps to --no-context-files / -nc)
# If false, adds --no-context-files.
contextFiles: true

# System prompt (maps to --system-prompt)
# If the value is a path ending in .md, the file is read and contents passed.
# Otherwise the literal string is passed.
systemPrompt: "./reviewer.system.md"

# Appended system prompt (maps to --append-system-prompt)
# Each entry is either a .md path (read and pass contents) or a literal string.
appendSystemPrompt:
  - "./team-guidelines.md"
  - "Use type-safe patterns throughout."

# Run mode (maps to --print, --mode json, --mode rpc)
# Supported: interactive, print, json, rpc.
mode: print

# Session options
session:
  ephemeral: false     # if true, adds --no-session
  name: "code-review"  # maps to --name
  dir: "./.pi/sessions" # maps to --session-dir

# Thinking level (maps to --thinking)
thinking: medium

# Additional CLI args (passed through after all generated flags)
args:
  - --verbose
```

### Design Decisions

#### Decision: Spawn pi CLI vs. Embed SDK

- **Context:** We could either generate CLI arguments and spawn `pi`, or import pi's SDK and create an embedded session.
- **Options considered:**
  1. **Spawn CLI** (like pi-agent-profile): Simpler, no Node.js dependency in Go code, works with any pi version, supports all CLI flags naturally.
  2. **Embed SDK** (like OpenClaw): Deeper integration, custom tools, callback-based events, but requires Node.js runtime and bundling pi packages.
- **Decision:** Spawn CLI for v1. SDK embedding is a future enhancement.
- **Rationale:** The Go CLI should be lightweight and not depend on Node.js. Most pi configuration is expressible via CLI flags. SDK embedding adds enormous complexity.
- **Consequences:** We cannot define custom tools in YAML (must use extensions). Event handling is through pi's stdout, not callbacks.
- **Status:** accepted

#### Decision: YAML over JSON

- **Context:** Pi uses JSON for settings.json. Should profiles be JSON or YAML?
- **Options considered:** JSON (native to pi), YAML (more readable, supports comments, tags like !cmd)
- **Decision:** YAML with optional JSON support.
- **Rationale:** YAML is standard for declarative configuration (Kubernetes, GitHub Actions). Comments are essential for documenting profile intent. YAML anchors/aliases could enable composition patterns.
- **Consequences:** Need a YAML parser (go-yaml). Must validate strictly to avoid type confusion.
- **Status:** accepted

#### Decision: NO profile inheritance in MVP

- **Context:** Users will eventually want base profiles and specialized profiles.
- **Options considered:**
  1. **Single file per profile:** Simple, no merge logic.
  2. **Inheritance via `extends`:** Child profiles override parent keys. Needs merge semantics, cycle detection, error messages for conflicting keys.
  3. **Composition via includes:** Explicit inclusion of fragments. Needs include resolution and ordering.
- **Decision:** Single file only for MVP. Inheritance is a future enhancement.
- **Rationale:** Every line of code spent on merge logic is a line not spent on argument generation, validation, or error messages. Composition is the #1 source of "why didn't my profile work" bugs. Users can use copy-paste and YAML anchors (`&` / `*`) if they need reuse within a single file.
- **Consequences:** Some duplication across profiles. Acceptable for MVP.
- **Status:** accepted

#### Decision: NO remote resource resolution in MVP

- **Context:** Extensions, skills, prompts, and themes can theoretically come from npm packages, git repos, or URLs.
- **Options considered:**
  1. **Local paths only:** Pass through to pi. Pi handles discovery from `~/.pi/agent/` directories.
  2. **Pre-resolve in launcher:** Download/copy to temp locations.
- **Decision:** Local paths only for MVP.
- **Rationale:** Remote resolution requires networking, retries, caching, temp cleanup, and npm/node availability. The MVP command should fail fast if a file doesn't exist, not hang downloading.
- **Consequences:** Users must install packages (`pi install npm:foo`) before referencing them in a profile. This is consistent with pi's existing workflow.
- **Status:** accepted

### Command Design (Glazed) — MVP

```
pi-launcher run <profile.yaml> [message...]
    Launch pi with the given profile.
    <profile.yaml> is a local file path.

    Flags:
    -d, --dry-run   Print the generated pi command, do not execute
    -v, --verbose   Show resolved paths and generated arguments

pi-launcher validate <profile.yaml>
    Validate profile syntax and that all referenced local paths exist.

    Flags:
    --strict        Treat warnings as errors
```

That's it. Two verbs for MVP. `list`, `init`, and `config` are future enhancements.

### Profile Resolution — MVP

No resolution. The argument to `run` or `validate` must be a **file path** (relative or absolute). No named profiles, no URLs, no `~/.pi/launcher/profiles/` directory.

### Resource Resolution — MVP

For each resource type (extension, skill, prompt, theme):

1. **Relative path**: Resolve relative to the profile's directory (the directory containing the YAML file).
2. **Absolute path**: Use as-is.
3. **Bare name**: NOT supported in MVP. Users must provide a path.

All paths are validated with `os.Stat` before generating arguments. If a path does not exist, `pi-launcher` fails with a clear error including the absolute path it tried to resolve.

### Pseudocode: Profile to CLI Arguments (MVP)

```go
func profileToArgs(profile Profile, baseDir string) ([]string, error) {
    var args []string

    // Helper: resolve a profile-relative path to absolute
    resolve := func(p string) (string, error) {
        if filepath.IsAbs(p) { return p, nil }
        return filepath.Abs(filepath.Join(baseDir, p))
    }

    // Helper: read a .md file to string
    readFile := func(p string) (string, error) {
        abs, err := resolve(p)
        if err != nil { return "", err }
        b, err := os.ReadFile(abs)
        if err != nil { return "", fmt.Errorf("profile references non-existent file %s: %w", abs, err) }
        return string(b), nil
    }

    // --provider and --model
    if profile.Model.Provider != "" {
        args = append(args, "--provider", profile.Model.Provider)
    }
    if profile.Model.ID != "" {
        args = append(args, "--model", profile.Model.ID)
    }
    if profile.Model.Thinking != "" {
        args = append(args, "--thinking", profile.Model.Thinking)
    }

    // --models (scoped models, comma-separated patterns)
    if len(profile.ScopedModels) > 0 {
        args = append(args, "--models", strings.Join(profile.ScopedModels, ","))
    }

    // --tools / --exclude-tools / --no-tools / --no-builtin-tools
    if profile.NoTools {
        args = append(args, "--no-tools")
    } else if profile.NoBuiltinTools {
        args = append(args, "--no-builtin-tools")
    } else {
        if len(profile.Tools) > 0 {
            args = append(args, "--tools", strings.Join(profile.Tools, ","))
        }
        if len(profile.ExcludeTools) > 0 {
            args = append(args, "--exclude-tools", strings.Join(profile.ExcludeTools, ","))
        }
    }

    // --no-extensions + --extension (local paths only)
    if profile.Extensions != nil && !profile.Extensions.Discovery {
        args = append(args, "--no-extensions")
    }
    for _, p := range profile.Extensions.Paths {
        abs, err := resolve(p)
        if err != nil { return nil, err }
        args = append(args, "--extension", abs)
    }

    // --no-skills + --skill (local paths only)
    if profile.Skills != nil && !profile.Skills.Discovery {
        args = append(args, "--no-skills")
    }
    for _, p := range profile.Skills.Paths {
        abs, err := resolve(p)
        if err != nil { return nil, err }
        args = append(args, "--skill", abs)
    }

    // --no-prompt-templates + --prompt-template
    if profile.Prompts != nil && !profile.Prompts.Discovery {
        args = append(args, "--no-prompt-templates")
    }
    for _, p := range profile.Prompts.Paths {
        abs, err := resolve(p)
        if err != nil { return nil, err }
        args = append(args, "--prompt-template", abs)
    }

    // --no-themes + --theme
    if profile.Themes != nil && !profile.Themes.Discovery {
        args = append(args, "--no-themes")
    }
    for _, p := range profile.Themes.Paths {
        abs, err := resolve(p)
        if err != nil { return nil, err }
        args = append(args, "--theme", abs)
    }

    // --no-context-files
    if profile.ContextFiles != nil && !*profile.ContextFiles {
        args = append(args, "--no-context-files")
    }

    // --system-prompt (read .md files, pass literal strings)
    if profile.SystemPrompt != "" {
        if strings.HasSuffix(profile.SystemPrompt, ".md") {
            content, err := readFile(profile.SystemPrompt)
            if err != nil { return nil, err }
            args = append(args, "--system-prompt", content)
        } else {
            args = append(args, "--system-prompt", profile.SystemPrompt)
        }
    }

    // --append-system-prompt (same .md-or-literal rule)
    for _, p := range profile.AppendSystemPrompt {
        if strings.HasSuffix(p, ".md") {
            content, err := readFile(p)
            if err != nil { return nil, err }
            args = append(args, "--append-system-prompt", content)
        } else {
            args = append(args, "--append-system-prompt", p)
        }
    }

    // --print, --mode json, --mode rpc
    switch profile.Mode {
    case "print":
        args = append(args, "--print")
    case "json":
        args = append(args, "--mode", "json")
    case "rpc":
        args = append(args, "--mode", "rpc")
    }

    // --name, --session-dir, --no-session
    if profile.Session != nil {
        if profile.Session.Ephemeral {
            args = append(args, "--no-session")
        }
        if profile.Session.Name != "" {
            args = append(args, "--name", profile.Session.Name)
        }
        if profile.Session.Dir != "" {
            args = append(args, "--session-dir", profile.Session.Dir)
        }
    }

    // Pass any additional literal args through after generated ones
    args = append(args, profile.Args...)

    return args, nil
}
```

## Implementation — MVP (Single Phase)

The MVP is deliberately one phase. No named profiles, no remote resources, no settings overrides.

### Step 1: Go scaffold (Day 1)

1. `go mod init github.com/go-go-golems/pi-launcher`
2. Add `github.com/go-go-golems/glazed` dependency
3. Add `gopkg.in/yaml.v3` dependency
4. Create `cmd/pi-launcher/main.go` with glazed cobra root command
5. Add `pkg/` package structure:
   - `pkg/profile/profile.go` — struct definitions
   - `pkg/profile/parse.go` — YAML unmarshalling
   - `pkg/profile/validate.go` — path existence checks
   - `pkg/args/generate.go` — `profileToArgs` function
   - `pkg/cmd/run.go` — `run` verb
   - `pkg/cmd/validate.go` — `validate` verb

### Step 2: Profile structs (Day 1–2)

Match the MVP schema exactly. Example:

```go
type Profile struct {
    Name              string           `yaml:"name"`
    Model             ModelConfig      `yaml:"model"`
    ScopedModels      []string         `yaml:"scopedModels"`
    Tools             []string         `yaml:"tools"`
    ExcludeTools      []string         `yaml:"excludeTools"`
    NoTools           bool             `yaml:"noTools"`
    NoBuiltinTools    bool             `yaml:"noBuiltinTools"`
    Extensions        *ResourceConfig  `yaml:"extensions"`
    Skills            *ResourceConfig  `yaml:"skills"`
    Prompts           *ResourceConfig  `yaml:"prompts"`
    Themes            *ResourceConfig  `yaml:"themes"`
    ContextFiles      *bool            `yaml:"contextFiles"`
    SystemPrompt      string           `yaml:"systemPrompt"`
    AppendSystemPrompt []string        `yaml:"appendSystemPrompt"`
    Mode              string           `yaml:"mode"`
    Session           *SessionConfig   `yaml:"session"`
    Thinking          string           `yaml:"thinking"`
    Args              []string         `yaml:"args"`
}

type ModelConfig struct {
    Provider string `yaml:"provider"`
    ID       string `yaml:"id"`
    Thinking string `yaml:"thinking"`
}

type ResourceConfig struct {
    Discovery bool     `yaml:"discovery"`
    Paths     []string `yaml:"paths"`
}

type SessionConfig struct {
    Ephemeral bool   `yaml:"ephemeral"`
    Name      string `yaml:"name"`
    Dir       string `yaml:"dir"`
}
```

### Step 3: `pi-launcher run` (Day 2–3)

Implement `profileToArgs` matching the pseudocode above. Key rules:
- Profile path must be a local file. No URL detection.
- All resource paths resolved relative to profile directory.
- `.md` system prompt files are read; other values passed literal.
- Spawn `pi` via `os/exec.CommandContext`.
- `--dry-run` prints the command array as a shell-safe string instead of spawning.

### Step 4: `pi-launcher validate` (Day 3)

1. Parse YAML with strict mode (unknown fields = error)
2. Check every `Paths` entry exists on disk with `os.Stat`
3. Check `systemPrompt` / `appendSystemPrompt` `.md` entries exist
4. Validate `mode` is one of `interactive`, `print`, `json`, `rpc`
5. Validate `thinking` is one of pi's levels

### Step 5: Tests and docs (Day 4–5)

1. Unit tests for `profileToArgs` with table-driven tests
2. Integration test with a mock `pi` script that writes received args to stdout
3. Glazed help pages for `run` and `validate`
4. README with two example profiles (`coding.yaml`, `review.yaml`)

### Future enhancements (not MVP)

| Feature | Why deferred |
|---------|-----------|
| Named profiles | Needs `~/.pi/launcher/profiles/` directory, resolution logic, discovery |
| `extends` | Needs merge semantics, cycle detection, precedence rules |
| npm/git/URL resources | Needs networking, caching, temp cleanup, npm dependency |
| `list` verb | Needs named profile directory to exist first |
| `init` verb | Needs templates and interactive prompts |
| `settings` section | Should not exist; settings.json is pi's concern |

## Testing and Validation Strategy

1. **Unit tests:** Profile parsing, resource resolution, argument generation
2. **Integration tests:** Spawn a mock `pi` script that echoes received arguments
3. **Validation tests:** Invalid profiles should produce helpful error messages
4. **End-to-end tests:** Real pi invocations with various profiles

Example test:
```go
func TestProfileToArgs(t *testing.T) {
    profile := Profile{
        Model: ModelConfig{Provider: "anthropic", ID: "claude-sonnet-4"},
        Tools: []string{"read", "grep"},
    }
    args, err := profileToArgs(profile, "/tmp")
    require.NoError(t, err)
    assert.Contains(t, args, "--model")
    assert.Contains(t, args, "claude-sonnet-4")
    assert.Contains(t, args, "--tools")
    assert.Contains(t, args, "read,grep")
}
```

## Risks, Alternatives, and Open Questions

### Risks (MVP)

1. **Pi CLI flag churn:** Pi adds/removes flags frequently. The launcher must be updated to match.
   - *Mitigation:* Design the YAML schema to be forgiving. Unknown keys should warn, not error. Track pi releases.

2. **Security of profile files:** A profile could reference an extension with surprising behavior.
   - *Mitigation:* `--dry-run` always shows exactly what will be passed to pi. Users must review before running unknown profiles.

3. **Profile path portability:** A profile with `./extensions/foo.ts` works on one machine but not another.
   - *Mitigation:* `validate` command checks path existence. Document that profiles are meant to be project-local (checked into the repo), not global.

### Alternatives

1. **Contribute to pi-agent-profile instead of building new:** pi-agent-profile already works well. But it's Node.js, not Go, and doesn't use Glazed.
2. **Wait for upstream pi to support profiles:** Pi may eventually add native profile support. But there's no indication this is planned.
3. **Use shell scripts instead:** Simple but not shareable, type-safe, or discoverable.

### Open Questions

1. Should the launcher support SDK embedding as a `--embed` flag in the future?
2. How should we handle pi package installation (`pi install`) from profiles?
3. Should profiles be sharable as npm/git packages themselves?
4. What's the migration path from pi-agent-profile to pi-launcher?

## References

### Key Files

| File | Path | Description |
|------|------|-------------|
| pi README | `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/README.md` | Main pi documentation |
| pi settings docs | `.../docs/settings.md` | All settings.json options |
| pi extensions docs | `.../docs/extensions.md` | Extension API and events |
| pi SDK docs | `.../docs/sdk.md` | Programmatic usage |
| pi RPC docs | `.../docs/rpc.md` | JSON-RPC protocol |
| pi models docs | `.../docs/models.md` | Custom model configuration |
| pi-agent-profile source | `sources/pi-agent-profile-index.ts` | Prior art implementation |
| pi-agent-profile README | `sources/pi-agent-profile-readme.md` | Prior art documentation |
| OpenClaw pi docs | `sources/openclaw-pi-integration.md` | Non-coding SDK integration |

### External Resources

1. **pi-agent-profile** - https://github.com/davidgasquez/pi-agent-profile
2. **pi-profiles** - https://github.com/krzyzanowskim/pi-profiles
3. **OpenClaw** - https://openclaw-ai.com/en/docs/pi/
4. **pi.dev** - https://pi.dev
5. **Glazed** - https://github.com/go-go-golems/glazed

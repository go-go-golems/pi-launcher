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
- Profile resolution: local paths, named profiles in `~/.pi/launcher/profiles/`, remote URLs
- Resource resolution: extensions, skills, prompts, themes from local paths, npm/git packages, or URLs
- Dry-run mode showing the generated pi command or SDK configuration
- Validation of profiles against the schema

**Out of scope (for v1):**
- Embedding pi via SDK (we spawn the `pi` CLI)
- Custom tool definitions in YAML (tools must be provided by extensions)
- GUI or web interface
- Profile marketplace or registry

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

### YAML Profile Schema

Profiles are YAML files with the following structure. All keys are optional; omitted keys fall back to pi defaults.

```yaml
# Profile metadata
name: code-reviewer
description: Read-only code review profile with focused tools

# Model configuration
model:
  provider: anthropic
  id: claude-sonnet-4-20250514
  # OR pattern: claude-sonnet-4
  thinking: medium
  
# Scoped models for cycling (Ctrl+P)
scopedModels:
  - provider: anthropic
    id: claude-sonnet-4
    thinking: medium
  - provider: openai
    id: gpt-4o
    thinking: off

# Tool configuration
tools:
  enabled: [read, grep, find, ls]
  disabled: [bash, edit, write]
  # OR use boolean flags:
  # noBuiltin: false
  # noTools: false

# System prompt
systemPrompt:
  file: ./reviewer.system.md
  # OR inline:
  # text: "You are a code reviewer..."
  append:
    - file: ./team-guidelines.md
    - text: "Current date: 2026-06-04"
    - cmd: "date +%F"

# Extensions
extensions:
  discovery: false  # --no-extensions
  paths:
    - ./extensions/review-gate.ts
    - npm:pi-web-providers
    - git:github.com/nicobailon/visual-explainer

# Skills
skills:
  discovery: false
  paths:
    - ./skills/code-review
    - brave-search

# Prompt templates
prompts:
  discovery: false
  paths:
    - ./prompts/review.md

# Themes
themes:
  discovery: false
  paths:
    - ./themes/review-theme.json

# Packages (npm/git)
packages:
  - npm:pi-web-providers
  - git:github.com/nicobailon/visual-explainer@v1

# Session configuration
session:
  name: "code-review"
  dir: ./.pi/sessions
  ephemeral: false
  continue: false
  resume: false

# Settings overrides (maps to settings.json keys)
settings:
  compaction:
    enabled: true
    reserveTokens: 8192
  retry:
    enabled: true
    maxRetries: 3
  theme: dark
  quietStartup: true

# Run mode
mode: print  # interactive, print, json, rpc

# Environment variables
env:
  PI_OFFLINE: "1"
  PI_SKIP_VERSION_CHECK: "1"

# Inheritance
extends: ./base-profile.yaml

# Additional CLI args (passed through)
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

#### Decision: Profile inheritance via `extends`

- **Context:** Users will want base profiles (e.g., "always use anthropic, dark theme") and specialized profiles ("code review", "backend agent").
- **Options considered:**
  1. **Single file per profile:** Simple but leads to duplication.
  2. **Inheritance via `extends`:** Child profiles override parent keys.
  3. **Composition via includes:** Explicit inclusion of profile fragments.
- **Decision:** `extends` with shallow merge for v1.
- **Rationale:** Inheritance is the most common pattern in config systems (TypeScript, ESLint, etc.). Shallow merge is predictable.
- **Consequences:** Deep merge for nested objects (like `settings`) requires careful implementation.
- **Status:** proposed

#### Decision: Resource resolution strategy

- **Context:** Extensions, skills, prompts, and themes can come from local paths, npm packages, git repos, or URLs.
- **Options considered:**
  1. **Pass through to pi:** Let pi handle all resource loading. Simplest but pi doesn't support all forms (e.g., raw URLs for extensions).
  2. **Pre-resolve in launcher:** Download/copy resources to temp locations, then pass absolute paths to pi. More work but supports all source types.
- **Decision:** Pre-resolve in launcher.
- **Rationale:** Pi's CLI `-e` and `--skill` flags accept file paths, not URLs or package refs. The launcher must resolve npm/git/URL references to local paths before invoking pi.
- **Consequences:** Launcher must implement npm package resolution, git cloning, and HTTP downloading.
- **Status:** proposed

### Command Design (Glazed)

```
pi-launcher
├── run <profile> [message...]    # Launch pi with profile
│   ├── --dry-run                 # Print command, don't execute
│   ├── --name <name>             # Use named profile
│   ├── --cwd <dir>               # Working directory
│   └── --verbose                 # Show resolved resources
├── validate <profile>            # Validate profile syntax and resources
│   ├── --strict                  # Fail on warnings
│   └── --schema                  # Output JSON schema
├── list                          # List available profiles
│   ├── --all                     # Include built-in profiles
│   └── --format table|json|yaml  # Output format
├── init [name]                   # Create a new profile from template
│   ├── --template <name>         # Template to use
│   └── --output <path>           # Output file path
└── config                        # Configuration management
    ├── get <key>                 # Get config value
    ├── set <key> <value>         # Set config value
    └── profiles-dir              # Show profiles directory
```

### Profile Resolution Order

1. If argument is a path (contains `/` or `\` or ends in `.yaml/.yml`), resolve relative to cwd
2. If argument is a name, look in `~/.pi/launcher/profiles/<name>.yaml`
3. If argument is a URL (`http://` or `https://`), download to temp file
4. If `--name` flag is provided, look in profiles directory

### Resource Resolution

For each resource type (extension, skill, prompt, theme, package):

1. **Bare name** (no slashes): Resolve in `~/.pi/agent/<type>s/<name>`
2. **Relative path**: Resolve relative to profile directory
3. **Absolute path**: Use as-is
4. **`npm:` prefix**: Pass through to pi's package system (or install via npm)
5. **`git:` prefix**: Clone to `~/.pi/launcher/git/`, pass absolute path
6. **URL**: Download to temp file, pass absolute path

### Pseudocode: Profile to CLI Arguments

```go
func profileToArgs(profile Profile, baseDir string) ([]string, error) {
    var args []string
    
    // Model
    if profile.Model.Provider != "" && profile.Model.ID != "" {
        args = append(args, "--model", profile.Model.Provider+"/"+profile.Model.ID)
    } else if profile.Model.ID != "" {
        args = append(args, "--model", profile.Model.ID)
    }
    if profile.Model.Thinking != "" {
        args = append(args, "--thinking", profile.Model.Thinking)
    }
    
    // Scoped models
    if len(profile.ScopedModels) > 0 {
        patterns := make([]string, len(profile.ScopedModels))
        for i, m := range profile.ScopedModels {
            patterns[i] = m.Provider + "/" + m.ID
        }
        args = append(args, "--models", strings.Join(patterns, ","))
    }
    
    // Tools
    if profile.Tools.NoTools {
        args = append(args, "--no-tools")
    } else if profile.Tools.NoBuiltin {
        args = append(args, "--no-builtin-tools")
    } else {
        if len(profile.Tools.Enabled) > 0 {
            args = append(args, "--tools", strings.Join(profile.Tools.Enabled, ","))
        }
        if len(profile.Tools.Disabled) > 0 {
            args = append(args, "--exclude-tools", strings.Join(profile.Tools.Disabled, ","))
        }
    }
    
    // Resources
    if profile.Extensions.Discovery == false {
        args = append(args, "--no-extensions")
    }
    for _, ext := range profile.Extensions.Paths {
        resolved, err := resolveResource("extension", ext, baseDir)
        if err != nil { return nil, err }
        args = append(args, "--extension", resolved)
    }
    
    // Similar for skills, prompts, themes...
    
    // System prompt
    if profile.SystemPrompt.File != "" {
        content, err := readFile(profile.SystemPrompt.File, baseDir)
        if err != nil { return nil, err }
        args = append(args, "--system-prompt", content)
    } else if profile.SystemPrompt.Text != "" {
        args = append(args, "--system-prompt", profile.SystemPrompt.Text)
    }
    for _, append := range profile.SystemPrompt.Append {
        resolved, err := resolveAppend(append, baseDir)
        if err != nil { return nil, err }
        args = append(args, "--append-system-prompt", resolved)
    }
    
    // Mode
    switch profile.Mode {
    case "print":
        args = append(args, "--print")
    case "json":
        args = append(args, "--mode", "json")
    case "rpc":
        args = append(args, "--mode", "rpc")
    }
    
    // Session
    if profile.Session.Ephemeral {
        args = append(args, "--no-session")
    }
    if profile.Session.Name != "" {
        args = append(args, "--name", profile.Session.Name)
    }
    if profile.Session.Dir != "" {
        args = append(args, "--session-dir", profile.Session.Dir)
    }
    if profile.Session.Continue {
        args = append(args, "--continue")
    }
    if profile.Session.Resume {
        args = append(args, "--resume")
    }
    
    // Settings: write merged settings to temp .pi/settings.json
    if len(profile.Settings) > 0 {
        settingsPath, err := writeTempSettings(profile.Settings)
        if err != nil { return nil, err }
        // Set cwd to the directory containing temp settings
        // OR use env var / wrapper approach
    }
    
    // Environment
    // Set env vars before spawning process
    
    // Extra args
    args = append(args, profile.Args...)
    
    return args, nil
}
```

### Settings Handling

Pi reads `.pi/settings.json` from the current working directory. To apply profile-specific settings without modifying the project directory, the launcher can:

1. **Temp directory approach:** Create a temp directory with `.pi/settings.json`, change cwd to it, but set pi's workspace to the real cwd via `--session-dir` and pass absolute paths for file arguments.
2. **Env override approach:** Pi doesn't support overriding settings.json via env vars. This is a limitation.
3. **Future:** Propose upstream support for `--settings` flag or `PI_SETTINGS` env var.

**Decision for v1:** Use the temp directory approach or document that settings in profiles require the `.pi/settings.json` file to exist in the target workspace.

## Implementation Phases

### Phase 1: Foundation (Week 1)

1. **Project scaffolding**
   - Set up Go module in `pi-launcher/`
   - Add glazed dependency
   - Add YAML parsing (gopkg.in/yaml.v3)
   - Add CLI structure with Cobra/Glazed

2. **Profile struct and parsing**
   - Define Go structs matching the YAML schema
   - Implement profile loading from file path
   - Implement profile validation (required fields, type checking)

3. **Basic `run` command**
   - Map profile to pi CLI arguments for top 10 most common flags
   - Spawn `pi` process with `os/exec`
   - Support `--dry-run`

### Phase 2: Resource Resolution (Week 2)

1. **Named profiles**
   - `~/.pi/launcher/profiles/` directory creation
   - Profile resolution by name

2. **Resource resolution**
   - Bare name resolution in `~/.pi/agent/`
   - Relative path resolution
   - URL downloading to temp files
   - Git cloning to `~/.pi/launcher/git/`

3. **`validate` command**
   - Syntax validation
   - Resource existence checks
   - Flag combination validation

4. **`list` command**
   - Discover profiles in profiles directory
   - Glazed table output

### Phase 3: Advanced Features (Week 3)

1. **Profile inheritance**
   - `extends` key support
   - Shallow merge implementation
   - Circular dependency detection

2. **Settings overrides**
   - Temp `.pi/settings.json` generation
   - Merge with existing project settings

3. **System prompt features**
   - File loading
   - `!cmd` execution (like pi-agent-profile)
   - `!file` inclusion

4. **Remote profiles**
   - HTTP/HTTPS profile loading
   - Caching

### Phase 4: Polish (Week 4)

1. **`init` command**
   - Templates: `coding`, `review`, `backend`, `minimal`
   - Interactive wizard

2. **Documentation**
   - README with examples
   - Glazed help pages
   - Man page generation

3. **Testing**
   - Unit tests for profile parsing
   - Integration tests with mock pi
   - Validation tests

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
        Tools: ToolsConfig{Enabled: []string{"read", "grep"}},
    }
    args, err := profileToArgs(profile, "/tmp")
    require.NoError(t, err)
    assert.Contains(t, args, "--model")
    assert.Contains(t, args, "anthropic/claude-sonnet-4")
}
```

## Risks, Alternatives, and Open Questions

### Risks

1. **Pi CLI flag churn:** Pi adds/removes flags frequently. The launcher must be updated to match.
   - *Mitigation:* Design the YAML schema to be forgiving. Unknown keys should warn, not error. Track pi releases.

2. **Settings.json merge complexity:** Pi merges global and project settings. Our temp-directory approach may have edge cases.
   - *Mitigation:* Document limitations. Consider upstream contribution for `--settings` flag.

3. **Node.js dependency for resource resolution:** npm packages and git packages with npm dependencies require `npm` to be installed.
   - *Mitigation:* Document requirement. Consider pure-Go npm resolution in the future.

4. **Security of `!cmd` in YAML:** Running arbitrary commands from YAML profiles is dangerous.
   - *Mitigation:* Require explicit opt-in (`--allow-cmd`). Show commands in dry-run. Never run commands from remote profiles without confirmation.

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

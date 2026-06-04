---
Title: ""
Ticket: ""
Status: ""
Topics: []
DocType: ""
Intent: ""
Owners: []
RelatedFiles:
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/sources/openclaw-pi-integration.md
      Note: Non-coding use case
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/sources/pi-agent-profile-readme.md
      Note: Prior art
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Research Logbook

## Goal

Keep track of every document and external resource consulted during the research phase for the declarative pi-launcher project. For each resource, record what we were looking for, why we chose it, how we found it, what was useful, what was not, and what is out of date or needs updating.

---

## Resource 1: Pi Coding Agent README.md

- **What we were researching:** The complete surface area of the pi coding agent -- what it is, how it's configured, and what options exist.
- **What we were looking for in this document in particular:** A high-level map of all configuration mechanisms: CLI flags, settings files, extensions, skills, packages, SDK, and run modes.
- **Why we chose it:** This is the canonical documentation for pi, installed locally with the npm package. It is the most authoritative source.
- **How we found the resource itself:** Located at `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/README.md` on the local system where pi is installed.
- **What we found useful:**
  - Complete CLI flag reference with 30+ flags across model, session, tool, resource, and other categories.
  - Explanation of settings.json hierarchy (global vs project).
  - Overview of extensions, skills, prompt templates, themes, and pi packages.
  - SDK quickstart showing `createAgentSession()` and its options.
  - RPC mode and JSON mode summaries.
  - Environment variable reference.
- **What we didn't find useful:**
  - The README is a high-level overview. Specifics for each subsystem (e.g., all event types) are in separate docs.
  - No mention of declarative configuration or profiles.
- **What is out of date / what was wrong:**
  - Model list changes frequently as new providers are added. The README lists providers as of the installed version.
  - Some CLI flags may have been added/removed since this version.
- **What would need updating:**
  - Cross-reference with the installed pi version (`pi --version`) to ensure flag compatibility.
  - Re-read when pi is updated.

---

## Resource 2: Pi Settings Documentation (docs/settings.md)

- **What we were researching:** The full set of settings.json keys and their semantics.
- **What we were looking for in this document in particular:** Every configurable setting that lives in `~/.pi/agent/settings.json` or `.pi/settings.json`, so we can design YAML equivalents.
- **Why we chose it:** Settings.json is the primary persistent configuration mechanism for pi. Understanding it is essential for designing a declarative format that can express or override these settings.
- **How we found the resource itself:** Located in the pi package docs directory: `.../pi-coding-agent/docs/settings.md`.
- **What we found useful:**
  - Exhaustive table of ~40 settings across model, UI, warnings, compaction, branch summary, retry, message delivery, terminal, shell, sessions, model cycling, markdown, and resources.
  - JSON examples showing nested objects (compaction, retry).
  - Explanation of project override semantics (nested objects merge).
  - Resource settings (packages, extensions, skills, prompts, themes) with glob patterns and exclusions.
  - Package filtering with object form.
- **What we didn't find useful:**
  - No schema or TypeScript types shown in the doc. Actual validation rules are in pi's source code.
  - No versioning information for when settings were added.
- **What is out of date / what was wrong:**
  - The thinkingBudgets example only shows 4 levels but pi now supports 6 (off, minimal, low, medium, high, xhigh).
  - Some newer settings may not be documented here.
- **What would need updating:**
  - Generate a machine-readable schema from pi's source code for validation.
  - Check for new settings in newer pi versions.

---

## Resource 3: Pi Extensions Documentation (docs/extensions.md)

- **What we were researching:** What extensions can do and how they are loaded, to understand what a profile might need to configure.
- **What we were looking for in this document in particular:** Extension loading paths, lifecycle events, and API methods that might need to be referenced or configured from profiles.
- **Why we chose it:** Extensions are the most powerful customization mechanism in pi. A declarative launcher must correctly specify which extensions to load and how.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Extension auto-discovery paths (global and project-local).
  - Complete lifecycle event diagram and descriptions.
  - All ExtensionAPI methods: registerTool, registerCommand, registerShortcut, registerFlag, setModel, setActiveTools, etc.
  - Custom tool definition with parameters, execution, rendering.
  - Custom provider registration.
  - State management patterns.
  - Examples reference table with 30+ example extensions.
- **What we didn't find useful:**
  - The doc is extremely long (2600+ lines). Much of it is reference material that we'll need to cross-reference during implementation, not design.
  - No information about how extensions are versioned or pinned.
- **What is out of date / what was wrong:**
  - Event list may be incomplete for newer pi versions.
  - Some API methods may have changed signatures.
- **What would need updating:**
  - During implementation, verify API signatures against installed pi version.

---

## Resource 4: Pi SDK Documentation (docs/sdk.md)

- **What we were researching:** How pi can be embedded programmatically, as an alternative to CLI spawning.
- **What we were looking for in this document in particular:** `createAgentSession()` options, `AgentSession` interface, `DefaultResourceLoader` overrides, and run mode utilities.
- **Why we chose it:** Understanding the SDK is important for deciding whether pi-launcher should spawn the CLI or embed the SDK. Also, OpenClaw uses the SDK, so we need to understand what they can do that we cannot via CLI.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Complete `createAgentSession()` options reference.
  - `AgentSession` interface with all methods (prompt, steer, followUp, subscribe, setModel, compact, etc.).
  - `DefaultResourceLoader` override options (systemPromptOverride, additionalExtensionPaths, skillsOverride, etc.).
  - SettingsManager API (create, inMemory, applyOverrides, flush).
  - SessionManager API (create, inMemory, continueRecent, open, list, listAll).
  - Run mode utilities (InteractiveMode, runPrintMode, runRpcMode).
  - Complete example combining all features.
- **What we didn't find useful:**
  - The SDK is Node.js/TypeScript only. Our launcher is Go, so we cannot directly use these APIs unless we embed a Node runtime.
  - Some advanced features (runtime replacement, `withSession` callbacks) are only relevant for SDK embedding.
- **What is out of date / what was wrong:**
  - The doc references `@earendil-works/pi-coding-agent` but OpenClaw uses `@mariozechner/pi-coding-agent` (older namespace). This suggests the package was renamed at some point.
- **What would need updating:**
  - Revisit if we ever add SDK embedding mode to pi-launcher.

---

## Resource 5: Pi Models Documentation (docs/models.md)

- **What we were researching:** How custom models and providers are configured, for potential inclusion in profiles.
- **What we were looking for in this document in particular:** The `models.json` schema, provider configuration, and model definition format.
- **Why we chose it:** Custom models are a common need (local LLMs, proxies). A profile might want to specify or reference custom model configurations.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Minimal and full examples for custom providers (Ollama, LM Studio, etc.).
  - Supported API types (openai-completions, openai-responses, anthropic-messages, google-generative-ai).
  - Value resolution for apiKey and headers (shell commands, env interpolation, escapes).
  - Model configuration fields (id, name, reasoning, input, contextWindow, maxTokens, cost, compat).
  - Thinking level map for model-specific reasoning controls.
  - Overriding built-in providers and per-model overrides.
  - Anthropic and OpenAI compatibility flags.
- **What we didn't find useful:**
  - The doc is very detailed but mostly relevant for users setting up custom models, not for the launcher design.
  - No programmatic API for registering models from a profile.
- **What is out of date / what was wrong:**
  - Compatibility flags may change as pi adds new provider support.
- **What would need updating:**
  - If profiles support custom model definitions, we need to keep the schema in sync with pi's models.json schema.

---

## Resource 6: Pi RPC Documentation (docs/rpc.md)

- **What we were researching:** The JSON-RPC protocol for pi's headless mode, as another way a launcher might interact with pi.
- **What we were looking for in this document in particular:** Commands, events, and the extension UI protocol.
- **Why we chose it:** RPC mode is how non-Node.js applications integrate with pi. Understanding it helps evaluate whether pi-launcher should support RPC mode as a backend.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Complete command reference (prompt, steer, follow_up, abort, get_state, set_model, compact, bash, etc.).
  - Event types and their payloads.
  - Extension UI protocol for dialog methods.
  - Python and Node.js client examples.
  - Message type schemas.
- **What we didn't find useful:**
  - RPC mode is a protocol, not a configuration format. It doesn't directly help with declarative profiles.
  - The extension UI protocol is complex and only needed for custom UI clients.
- **What is out of date / what was wrong:**
  - Command list may grow as pi adds new features.
- **What would need updating:**
  - Relevant if we add an RPC client mode to pi-launcher in the future.

---

## Resource 7: Pi Skills Documentation (docs/skills.md)

- **What we were researching:** How skills work and where they are loaded from, for profile skill configuration.
- **What we were looking for in this document in particular:** Skill locations, SKILL.md format, frontmatter schema, and validation rules.
- **Why we chose it:** Profiles will reference skills. We need to understand how pi discovers and loads them.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Discovery paths (global, project, packages, settings, CLI).
  - SKILL.md format with frontmatter.
  - Frontmatter fields (name, description, license, compatibility, metadata, allowed-tools, disable-model-invocation).
  - Name rules and description best practices.
  - Validation rules and warnings.
  - Example skill structure.
- **What we didn't find useful:**
  - The doc focuses on writing skills, not consuming them from a profile.
- **What is out of date / what was wrong:**
  - No issues identified.
- **What would need updating:**
  - If pi changes skill discovery or frontmatter requirements.

---

## Resource 8: Pi Packages Documentation (docs/packages.md)

- **What we were researching:** How pi packages bundle and share extensions, skills, prompts, and themes.
- **What we were looking for in this document in particular:** Package installation, sources (npm/git/local), package.json manifest format, and filtering.
- **Why we chose it:** Profiles will reference packages. We need to understand how pi installs and loads them.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Install/remove/update commands.
  - Package source types (npm, git, local) with detailed syntax.
  - Creating a pi package with `package.json` `pi` key.
  - Package structure with conventional directories.
  - Dependencies and peerDependencies rules.
  - Package filtering with glob patterns and force-include/exclude.
  - Scope and deduplication rules.
- **What we didn't find useful:**
  - Gallery metadata (video/image) is irrelevant for launcher design.
- **What is out of date / what was wrong:**
  - npm and git install paths may change.
- **What would need updating:**
  - If we implement package installation in the launcher, we need to track pi's package management changes.

---

## Resource 9: pi-agent-profile (David Gasquez)

- **What we were researching:** Existing declarative profile tools for pi to learn from and differentiate from.
- **What we were looking for in this document in particular:** The YAML format, resource resolution strategy, command-line interface, and limitations.
- **Why we chose it:** This is the most prominent existing tool that does exactly what we're proposing. Understanding it is essential to avoid reinventing and to identify gaps.
- **How we found the resource itself:** Web search for "pi coding agent declarative configuration yaml profile" returned this as the top result: https://github.com/davidgasquez/pi-agent-profile
- **What we found useful:**
  - YAML format where keys mirror CLI flags.
  - `!cmd` and `!file` YAML tags for dynamic values.
  - Resource resolution: bare names, relative paths, remote URLs, package refs.
  - Named profiles in `~/.pi/agent/agents/<name>.yaml`.
  - `--dry-run` flag.
  - Default isolation (disables prompts/themes/context-files).
  - Boolean `false` maps to `--no-*` flags.
  - System prompt file loading with `.md` support.
- **What we didn't find useful:**
  - Source code is straightforward but shows the tool is relatively simple (single TypeScript file, ~300 lines).
  - No support for settings.json overrides.
  - No profile inheritance.
  - No validation beyond Zod schema.
- **What is out of date / what was wrong:**
  - The README references `--output-schema` which appears to be an extension-specific flag, not a built-in pi flag.
  - The example `cute-assistant.yaml` uses `openai-codex/gpt-5.5` which is a speculative model name.
- **What would need updating:**
  - Track pi CLI flag changes that would affect the YAML-to-args mapping.

---

## Resource 10: pi-profiles (Marcin Krzyzanowski)

- **What we were researching:** Another existing approach to pi profiles.
- **What we were looking for in this document in particular:** How it differs from pi-agent-profile and what trade-offs it makes.
- **Why we chose it:** Mentioned in web search results as another profile tool.
- **How we found the resource itself:** Web search result: https://github.com/krzyzanowskim/pi-profiles
- **What we found useful:**
  - Uses `PI_CODING_AGENT_DIR` to fully separate agent directories per profile.
  - Loads a tiny extension showing active profile.
- **What we didn't find useful:**
  - Very little documentation available from the search snippet.
  - The approach is more invasive than profile-based configuration.
- **What is out of date / what was wrong:**
  - Unknown; repository not deeply examined.
- **What would need updating:**
  - Would need to clone and examine the repo for detailed comparison.

---

## Resource 11: OpenClaw Pi Integration Documentation

- **What we were researching:** Non-coding uses of pi, specifically how pi is used as a backend for a messaging gateway.
- **What we were looking for in this document in particular:** How OpenClaw embeds pi, what parts of pi it uses, what it replaces, and how it configures sessions dynamically.
- **Why we chose it:** The user explicitly asked about "the backend of a claw or in other non-coding uses." OpenClaw is the most well-documented example of pi used as a general-purpose agent backend.
- **How we found the resource itself:** Web search for "openclaw pi agent SDK backend non-coding" returned OpenClaw's docs: https://openclaw-ai.com/en/docs/pi/
- **What we found useful:**
  - Complete file structure of OpenClaw's pi integration (~40 source files).
  - `runEmbeddedPiAgent()` entry point with full parameter list.
  - `createAgentSession()` usage with custom ResourceLoader.
  - Event subscription architecture with callbacks.
  - Custom tool suite replacing all built-in tools.
  - Dynamic system prompt construction per channel.
  - Multi-account auth with profile rotation and failover.
  - Session caching and history limiting.
  - Compaction safeguard and context pruning extensions.
  - Comparison table of Pi CLI vs OpenClaw Embedded.
- **What we didn't find useful:**
  - The doc is specific to OpenClaw's architecture. Many patterns (message chunking, reply directives) are OpenClaw-specific.
  - Not directly applicable to a CLI launcher.
- **What is out of date / what was wrong:**
  - OpenClaw uses `@mariozechner/pi-*` packages (older namespace). Current pi uses `@earendil-works/pi-*`.
  - Some file names or APIs may have changed in newer pi versions.
- **What would need updating:**
  - Relevant if we add SDK embedding mode in the future.

---

## Resource 12: Pi Prompt Templates Documentation (docs/prompt-templates.md)

- **What we were researching:** How prompt templates work for profile configuration.
- **What we were looking for in this document in particular:** Loading paths, format, argument hints, and usage.
- **Why we chose it:** Profiles may want to load prompt templates.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Locations (global, project, packages, settings, CLI).
  - Frontmatter format (description, argument-hint).
  - Argument syntax ($1, $2, $@, ${@:N}).
  - Loading rules (non-recursive by default).
- **What we didn't find useful:**
  - Minimal doc; most info is straightforward.
- **What is out of date / what was wrong:**
  - None identified.
- **What would need updating:**
  - If pi changes prompt template format.

---

## Resource 13: Pi JSON Mode Documentation (docs/json.md)

- **What we were researching:** Alternative run modes for pi.
- **What we were looking for in this document in particular:** JSON event stream format for `--mode json`.
- **Why we chose it:** Profiles may specify run mode. Understanding JSON mode helps design the `mode` field in profiles.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Event types and TypeScript definitions.
  - Message types (UserMessage, AssistantMessage, ToolResultMessage, etc.).
  - Output format with session header.
- **What we didn't find useful:**
  - The doc is short and mostly links to source code.
- **What is out of date / what was wrong:**
  - None identified.
- **What would need updating:**
  - If we add JSON mode-specific features to profiles.

---

## Resource 14: Pi TUI Documentation (docs/tui.md)

- **What we were researching:** Pi's terminal UI components, mostly for completeness.
- **What we were looking for in this document in particular:** Component interface, built-in components, overlay system.
- **Why we chose it:** Understanding pi's TUI helps understand what extensions can customize. Profiles might reference themes that affect TUI rendering.
- **How we found the resource itself:** Located in the pi package docs directory.
- **What we found useful:**
  - Component interface (render, handleInput, invalidate).
  - Focusable interface for IME support.
  - Overlay positioning and sizing options.
  - Built-in components (Text, Box, Container, Markdown).
- **What we didn't find useful:**
  - The doc is very long and detailed. Most of it is for extension authors, not profile users.
- **What is out of date / what was wrong:**
  - Component API may change.
- **What would need updating:**
  - Not critical for launcher v1 unless we support theme authoring.

---

## Resource 15: Nader Dabit's "How to Build a Custom Agent Framework with PI"

- **What we were researching:** Community perspectives on pi's architecture and SDK.
- **What we were looking for in this document in particular:** Overview of pi's package architecture (pi-ai, pi-agent-core, pi-coding-agent, pi-tui) and how they layer.
- **Why we chose it:** Search result showed it as a comprehensive guide. Wanted to see if there were use cases or patterns we missed.
- **How we found the resource itself:** Web search result: https://nader.substack.com/p/how-to-build-a-custom-agent-framework
- **What we found useful:**
  - Confirmed the package layering: pi-ai -> pi-agent-core -> pi-coding-agent -> pi-tui.
  - Mentions that pi-coding-agent gives you "production-ready agent with built-in tools, session persistence, and extensibility."
- **What we didn't find useful:**
  - Did not read the full article (paywall/subscription required for full content).
  - The gist version (GitHub) was available but provided similar info to pi's own docs.
- **What is out of date / what was wrong:**
  - Published February 2026. Pi evolves quickly; some details may be stale.
- **What would need updating:**
  - Re-read if we pursue SDK embedding.

---

## Resource 16: Pi Package Catalog (pi.dev/packages)

- **What we were researching:** What pi packages exist and what they provide, to understand what profiles might reference.
- **What we were looking for in this document in particular:** Popular packages, their resource types (extensions, skills, prompts, themes).
- **Why we chose it:** Understanding the package ecosystem helps design the `packages` field in profiles.
- **How we found the resource itself:** Linked from pi README: https://pi.dev/packages
- **What we found useful:**
  - Discovered packages like pi-web-providers, pi-subagents, pi-mcp-adapter, pi-powerline-footer.
  - Shows that the ecosystem is active and diverse.
- **What we didn't find useful:**
  - Did not do a systematic cataloging. Just browsed briefly.
- **What is out of date / what was wrong:**
  - Package list changes constantly.
- **What would need updating:**
  - Could do a deeper analysis of popular packages to inform default profile templates.

---

## Summary of Resource Quality

| Resource | Quality | Relevance | Status |
|----------|---------|-----------|--------|
| Pi README | High | Critical | Current |
| Pi settings docs | High | Critical | Current |
| Pi extensions docs | High | High | Current |
| Pi SDK docs | High | Medium | Current |
| Pi models docs | High | Low | Current |
| Pi RPC docs | High | Low | Current |
| Pi skills docs | Medium | Medium | Current |
| Pi packages docs | High | Medium | Current |
| pi-agent-profile | High | Critical | Current |
| pi-profiles | Low | Low | Unknown |
| OpenClaw pi docs | High | High | Slightly dated namespace |
| Pi prompt templates | Medium | Low | Current |
| Pi JSON mode | Medium | Low | Current |
| Pi TUI docs | High | Low | Current |
| Nader Dabit article | Medium | Low | Possibly dated |
| Pi package catalog | Medium | Low | Constantly changing |

## Next Research Steps

1. **Clone and test pi-agent-profile** to understand exact behavior and edge cases.
2. **Clone pi-profiles** for comparison.
3. **Examine pi's examples/sdk/** directory for concrete SDK patterns.
4. **Check pi GitHub issues** for profile/declarative config feature requests.
5. **Survey pi Discord** for community use cases and pain points.
6. **Generate settings.json schema** from pi source code for validation.

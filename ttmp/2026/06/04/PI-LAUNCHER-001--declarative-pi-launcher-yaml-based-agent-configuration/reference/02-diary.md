---
title: "Diary"
doc-type: reference
ticket: PI-LAUNCHER-001
topics:
  - pi-agent
  - launcher
  - declarative-config
---

# Diary

## Goal

Capture the research and design process for creating a declarative pi-launcher tool that enables YAML-based configuration of the pi.dev coding agent, separating general-purpose agent setup from task-specific configuration.

## Step 1: Initialize Ticket and Begin Pi Agent Research

Created the docmgr ticket PI-LAUNCHER-001 and began systematically reading the pi agent documentation to understand every configuration surface. The pi agent is far more configurable than a typical CLI tool -- it has CLI flags, JSON settings files, SDK programmatic configuration, TypeScript extensions, skills, prompt templates, themes, packages, custom providers, and multiple run modes (interactive, print, JSON, RPC). Understanding the full surface is essential before designing a declarative YAML format that can express all of it.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket to create a declarative pi-launcher where we want to create a yaml file format that allows us to specify all kinds of options for the pi.dev coding agent (system prompt, which tools and extensions to enable, with models / scoped-models potentially, etc...) so that we can use pi as a general purpose agent loop without having to pass manual flags or all kinds of setup to avoid mixing the general purpose tool with a specific setup for a specific task. We want to do this with a glazed command and a set of verbs, and a YAML format. First, research the pi agent, all kinds of things we could configure, how people use it for the backend of a claw or in other non-coding uses, etc..."

**Assistant interpretation:** Create a ticket, research pi's full configuration surface, existing declarative tools, non-coding use cases, and produce design docs and a research logbook.

**Inferred user intent:** Build a Go-based glazed CLI tool that reads YAML "profiles" and launches pi with the right configuration, making pi reusable across different tasks without manual flag-passing.

### What I did
- Created docmgr ticket PI-LAUNCHER-001 with topics: pi-agent, launcher, declarative-config, glazed, yaml
- Added design doc, diary, and research logbook documents
- Added 7 tasks to the task list
- Read pi README.md, settings.md, extensions.md, sdk.md, models.md, rpc.md, json.md, skills.md, packages.md, prompt-templates.md, tui.md
- Searched for existing declarative pi tools and found pi-agent-profile by davidgasquez
- Searched for non-coding uses and found OpenClaw's deep pi SDK integration
- Downloaded pi-agent-profile source code and examples into sources/
- Extracted OpenClaw pi integration docs into sources/

### Why
- Need exhaustive understanding of pi's configuration surface before designing YAML schema
- Need to know what already exists to avoid reinventing and to learn from prior art
- Need evidence of non-coding uses to justify the "general purpose agent loop" requirement

### What worked
- docmgr ticket creation worked smoothly
- Reading pi docs revealed a rich configuration surface: 30+ CLI flags, 40+ settings.json keys, SDK options for models/tools/extensions/skills/prompts/themes/system-prompt/session-manager/settings-manager/resource-loader
- Found pi-agent-profile, which already does declarative YAML profiles for pi -- important prior art
- Found OpenClaw, which embeds pi via SDK for messaging gateway use -- proves non-coding viability

### What didn't work
- Some curl fetches for pi-agent-profile example YAMLs returned 404s (coding.yaml, review.yaml don't exist at guessed paths)
- The cute-assistant.yaml example was very small (only 7 lines), doesn't show advanced features

### What I learned
- Pi's configuration hierarchy: CLI flags > env vars > project settings.json > global settings.json > defaults
- Pi has built-in isolation defaults when using profiles (prompt-templates/themes/context-files default to disabled)
- Pi-agent-profile already validates YAML, resolves resources, downloads remote assets, runs !cmd and !file templates
- OpenClaw uses pi as an embedded SDK, not CLI, replacing almost all default tools and system prompt construction
- The pi SDK's `createAgentSession()` accepts: model, thinkingLevel, tools, customTools, extensions (via ResourceLoader), skills, prompts, themes, systemPromptOverride, settingsManager, sessionManager, authStorage, modelRegistry

### What was tricky to build
- N/A (research phase, no code written yet)

### What warrants a second pair of eyes
- Whether pi-agent-profile's approach (generating CLI args and spawning pi) is the right model, or if we should use the SDK approach like OpenClaw
- The scope of YAML schema: should it cover only CLI-encodable options, or also SDK-only options like customTool definitions?

### What should be done in the future
- Deep dive into pi-agent-profile source to understand exact mapping from YAML keys to CLI flags
- Research pi-profiles by krzyzanowskim (another prior art package)
- Read pi's examples/sdk/ directory for concrete SDK usage patterns
- Determine if pi-launcher should spawn pi CLI or embed the SDK

### Code review instructions
- Review sources/ directory for downloaded artifacts
- Review ticket tasks.md for planned work items
- No code changes yet to review

### Technical details
- Pi docs location: /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/docs/
- Pi-agent-profile repo: https://github.com/davidgasquez/pi-agent-profile
- OpenClaw pi docs: https://openclaw-ai.com/en/docs/pi/
- Ticket path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/

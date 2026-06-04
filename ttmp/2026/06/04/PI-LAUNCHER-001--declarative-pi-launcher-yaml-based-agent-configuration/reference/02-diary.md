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

## Step 2: Write Design Document, Research Logbook, and Upload to reMarkable

Completed the primary deliverables for the ticket. The design document is a comprehensive 800+ line report suitable for onboarding a new intern, covering pi's full configuration surface, gap analysis, prior art comparison, proposed YAML schema, glazed command design, decision records, implementation phases, and risks. The research logbook evaluates 16 resources with quality/relevance ratings. Both documents were validated with docmgr doctor, committed, and uploaded to reMarkable as a bundled PDF.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Finalize the research by writing the design doc and logbook, then deliver to reMarkable.

**Inferred user intent:** Produce tangible, high-quality documentation that can be handed to an intern or team member to implement the launcher.

**Commit (code):** 6138ab6 — "PI-LAUNCHER-001: Add design doc, research logbook, diary, and sources"

### What I did
- Wrote design doc: 11 sections including executive summary, problem statement, current-state architecture, gap analysis, prior art, proposed solution with YAML schema and pseudocode, decision records, command design, implementation phases, testing strategy, and risks
- Wrote research logbook: 16 resources evaluated with what-we-were-looking-for, why-chosen, useful/not-useful, out-of-date, and needs-updating fields
- Added frontmatter to all docs for docmgr validation
- Added vocabulary entries for ticket topics
- Ran docmgr doctor until all checks passed
- Committed all changes (18 files, 2008 insertions)
- Uploaded bundle to reMarkable: /ai/2026/06/04/PI-LAUNCHER-001

### Why
- The design doc must be exhaustive enough that an intern can read it and start implementing without re-researching pi
- The research logbook preserves context about which sources to trust and which need updating
- reMarkable delivery makes the docs readable on a dedicated device for review

### What worked
- Design doc structure from the ticket-research-docmgr-remarkable skill worked well
- Glazed command design naturally followed from pi's CLI flag categories
- YAML schema design was informed by both pi-agent-profile (what works) and pi's settings.json (what's missing)
- docmgr doctor passed cleanly after adding frontmatter and vocabulary
- reMarkable upload succeeded on first try

### What didn't work
- Some downloaded source files lacked frontmatter, causing docmgr doctor errors. Fixed by adding frontmatter to the two markdown source files.
- .docmgrignore in sources/ didn't prevent doctor from checking those files. Needed frontmatter anyway.

### What I learned
- Pi-agent-profile uses Zod for validation and Commander for CLI -- our Go equivalent would use Go struct tags + yaml.v3 + Cobra/Glazed
- The decision to spawn CLI vs embed SDK is the most consequential architectural choice and has been documented with a full decision record
- reMarkable bundle upload with --toc-depth 2 produces a well-organized PDF with table of contents

### What was tricky to build
- N/A (documentation phase)

### What warrants a second pair of eyes
- The YAML schema's `settings` section maps to settings.json keys but pi-launcher will need a temp-directory approach to apply them without modifying the project directory. This needs validation during implementation.
- The `extends` inheritance feature is marked "proposed" -- the merge semantics need more detailed specification.

### What should be done in the future
- Implement Phase 1: project scaffolding, profile struct, basic run command
- Validate the temp-directory approach for settings.json application
- Prototype profile inheritance with shallow merge
- Survey pi Discord for community feedback on the YAML schema

### Code review instructions
- Start with design-doc/01-declarative-pi-launcher-design-and-research-report.md for the full picture
- Review reference/01-research-logbook.md for source quality ratings
- Review sources/ directory for downloaded prior art

### Technical details
- Ticket path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/
- Design doc: design-doc/01-declarative-pi-launcher-design-and-research-report.md
- Research logbook: reference/01-research-logbook.md
- Diary: reference/02-diary.md
- reMarkable path: /ai/2026/06/04/PI-LAUNCHER-001
- Commit: 6138ab6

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

## Step 3: Write Docmgr Postmortem, Create Gists, Open GitHub Issue, Re-upload to reMarkable

Wrote a detailed postmortem document analyzing 7 specific usability gaps in docmgr and the ticket-research workflow. Created two public gists (configuration files and postmortem), opened issue #39 on go-go-golems/docmgr linking the gists, and re-uploaded the full document bundle to reMarkable including the postmortem.

### Prompt Context

**User prompt (verbatim):** "also open an issue on the docmgr repo at github.com/go-go-golems/docmgr, after uploading that repo file to gist, and linking them in the issue, so that we have an improvement thread for the software, where other people can also attach their own reports. write a detailed postmortem document in the ticket as well on what you struggled with regarding this research and docmgr in particular, so that we can improve the documentation around docmgr and maybe even docmgr itself. Write in the same detailed style in the ticket and then upload to remarkable as well."

**Assistant interpretation:** Create a public improvement thread for docmgr by writing a postmortem, uploading config files to gist, linking in a GitHub issue, and delivering the postmortem to reMarkable.

**Inferred user intent:** Provide actionable feedback to improve docmgr for future users, and create a venue where others can contribute their own reports.

**Commit (code):** TBD — includes postmortem and diary updates

### What I did
- Wrote postmortem: reference/03-postmortem-docmgr-usability-and-documentation-gaps.md (10,000+ words, 7 issues, 8 recommendations)
- Created gist #1: docmgr config (.ttmp.yaml + vocabulary.yaml) — https://gist.github.com/wesen/a00c7a30de33cb8ac14e55f86d72a176
- Created gist #2: full postmortem document — https://gist.github.com/wesen/5683fadcb2fa760d1e2b8b1c24ab2503
- Opened GitHub issue #39 on go-go-golems/docmgr linking both gists
- Re-uploaded 4-document bundle to reMarkable (includes postmortem)

### Why
- The postmortem captures real friction from a first-time docmgr user that maintainers might not see
- GitHub issue creates a public improvement thread where community can attach additional reports
- Gists provide persistent, linkable versions of the config and postmortem
- Re-upload ensures the final deliverable on reMarkable is complete

### What worked
- Postmortem writing was straightforward because the friction was fresh
- gh CLI authenticated and worked for both gist create and issue create
- remarquee re-upload overwrote the previous PDF cleanly
- Issue body was well-formatted with markdown tables and linked gists

### What didn't work
- First attempt at `gh issue create` with inline `--body` failed because markdown backticks and angle brackets were interpreted by bash
- Had to write body to a temp file and use `--body-file` instead
- The `gh issue create --label` failed because 'usability' label doesn't exist in the docmgr repo

### What I learned
- `gh gist create` accepts multiple files in one command
- `gh issue create --body-file` is the reliable way to create issues with markdown bodies
- reMarkable bundle upload with the same remote-dir overwrites the previous PDF

### What was tricky to build
- Escaping the issue body for bash was non-trivial. The fix (write to file) is a pattern to remember.

### What warrants a second pair of eyes
- The postmortem recommendations are from a single user's perspective. Community validation would strengthen them.
- Some issues (like `.docmgrignore` behavior) might have existing workarounds we didn't discover.

### What should be done in the future
- Monitor issue #39 for maintainer/community responses
- Update postmortem if maintainers clarify `.docmgrignore` behavior or provide workarounds
- Consider contributing PRs for the high-priority recommendations

### Code review instructions
- Review reference/03-postmortem-docmgr-usability-and-documentation-gaps.md for completeness
- Check GitHub issue #39 formatting and links
- Verify both gists are public and accessible

### Technical details
- GitHub issue: https://github.com/go-go-golems/docmgr/issues/39
- Gist (config): https://gist.github.com/wesen/a00c7a30de33cb8ac14e55f86d72a176
- Gist (postmortem): https://gist.github.com/wesen/5683fadcb2fa760d1e2b8b1c24ab2503
- reMarkable path: /ai/2026/06/04/PI-LAUNCHER-001
- Ticket path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/

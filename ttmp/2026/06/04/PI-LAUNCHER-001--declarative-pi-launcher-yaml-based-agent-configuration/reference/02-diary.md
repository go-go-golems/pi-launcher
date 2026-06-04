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

## Step 4: Reduce Design Doc to MVP and Answer settings.json Question

Updated the design doc to reflect strict MVP constraints: single explicit YAML file, no extends/include, no npm/git/URL resource resolution, no !cmd/!file dynamic values. The key decision: **the YAML schema has NO `settings` section**. The launcher only generates CLI flags; settings.json is pi's persistent configuration concern, not the launcher's.

### Prompt Context

**User prompt (verbatim):** "Ok, we want an MVP: only support a single explicit YAML, no extends / include. no npm /git /url for resources. Update the doc. Why do we require a settings.json?"

**Assistant interpretation:** Strip the design to MVP scope and explicitly justify why settings.json is out of scope.

**Inferred user intent:** Avoid scope creep and keep the first version focused and shippable.

**Commit (code):** TBD

### What I did
- Removed `extends`, `settings`, `env`, `packages`, `!cmd`, `!file` from YAML schema
- Removed named profiles, remote URLs, npm/git resolution from architecture
- Simplified command design to just `run` and `validate` verbs
- Simplified pseudocode to match MVP struct (flat tools list, no nested enabled/disabled)
- Replaced 4-phase implementation plan with single 5-day MVP plan (scaffold, structs, run, validate, tests)
- Added explicit "Rationale for constraining the schema" subsection explaining each MVP cut
- Added explicit "Why settings.json is NOT needed in the launcher" section with the layered-authority argument
- Updated risks and open questions to match MVP scope

### Why
- The original design was too ambitious for a first version. Every deferred feature (inheritance, remote resolution, settings merge) was a source of complexity and bugs.
- Settings.json is a persistent config system. The launcher is an invocation config system. They are orthogonal.
- CLI flags already override settings.json. If a setting is important enough to change per-launch, pi should expose a CLI flag for it.

### What worked
- The cut was clean. Removing features revealed a much simpler core: the launcher is just a YAML-to-CLI-args transformer with path resolution.
- The Go struct design became obvious once inheritance and dynamic values were removed.

### What didn't work
- Some search/grep operations on the long markdown file took multiple attempts to find exact text matches for `edit`.

### What I learned
- MVP decisions are clearer when you state the rationale explicitly: "We are NOT doing X because Y." The original design had too many "proposed" and "accepted" features that should have been "deferred."
- Settings.json was a false requirement. It was proposed because the original design tried to be exhaustive. The user correctly questioned it.

### What was tricky to build
- N/A (documentation edit)

### What warrants a second pair of eyes
- The `ContextFiles` field uses `*bool` because `false` is meaningful (adds `--no-context-files`) and must be distinguishable from "omitted." Is this the right Go representation?
- The `mode` field semantics: `interactive` is the pi default and maps to no flag. `print`, `json`, `rpc` add their respective flags.

### What should be done in the future
- Begin the 5-day MVP implementation (Step 1: Go scaffold)
- Create two example profiles (coding, review) to validate the schema feels natural
- Consider whether `--verbose` should show the resolved absolute paths for every resource

### Code review instructions
- Review design-doc/01-declarative-pi-launcher-design-and-research-report.md, sections:
  - "MVP constraints"
  - "Why settings.json is NOT needed in the launcher"
  - "MVP YAML Schema"
  - "Pseudocode: Profile to CLI Arguments (MVP)"
  - "Implementation — MVP"

### Technical details
- Settings.json section removed entirely
- `model` struct now has three resolved forms (provider+id, id-only, pattern string)
- `scopedModels` is now `[]string` instead of a typed struct array
- `tools` is `[]string`, `excludeTools` is `[]string`, `noTools` and `noBuiltinTools` are flat booleans
- `systemPrompt` is a single string (path or literal), `appendSystemPrompt` is `[]string`
- All resource configs use `*ResourceConfig` with `Discovery bool` and `Paths []string`

## Step 6: Critique the MVP Plan and Write a Replacement Implementation Guide

Created a new design document that treats the previous MVP plan as a draft from a junior engineer and reviews it critically. The new document preserves the good scope decisions, points out the weak spots, reframes the product as a compiler from local YAML to deterministic `pi` argv, and provides a cleaner intern-ready implementation guide.

### Prompt Context

**User prompt (verbatim):** "This plan was written by your little brother, and we are goign to go over it. Write a new document where after doing your own analysis and design and research, you point out what's good, what's bad, what they should have known better, what could be reframed, and then do your own implementation guide.

Create  a detailed analysis / design / implementation guide + report that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Write a new critique-and-replacement implementation guide, not just tweak the existing plan.

**Inferred user intent:** Improve the technical quality of the plan before handing it to an intern, with sharper design boundaries and implementable architecture.

**Commit (code):** TBD

### What I did
- Loaded the Glazed command authoring guidance.
- Inspected the current repo template state: empty `cmd/XXX/main.go`, template `go.mod`, and template `Makefile`.
- Read Glazed's root command wiring pattern in `glazed/cmd/glaze/main.go`.
- Wrote `design-doc/02-mvp-plan-review-and-implementation-guide.md`.
- Related the new guide to the current repo files and Glazed reference files.
- Updated the changelog for Step 6.

### Why
- The prior task list was useful but too checklist-like. It did not define core abstractions, error taxonomy, dry-run semantics, subprocess handoff, or Glazed integration boundaries clearly enough.
- A new intern needs a conceptual map and implementation path, not just file names.

### What worked
- Reframing pi-launcher as a compiler made the design much clearer: YAML -> Profile -> ResolvedProfile -> ValidationReport -> LaunchPlan -> pi process.
- The Glazed skill clarified that `validate` should be a row-emitting Glazed command, while `run` can be custom Cobra because it usually hands the terminal to pi.

### What didn't work
- N/A. This was a documentation/design pass.

### What I learned
- The current repo has not been de-templatized; `XXX` still appears in module path, binary path, and command directory.
- The implementation guide must start with renaming/de-template work before package design.

### What was tricky to build
- The subtle point is that not every CLI command should be forced into a Glazed row-emitting command. `run` is fundamentally an interactive process launcher; `validate` is a structured report generator.

### What warrants a second pair of eyes
- The proposed schema flattens `provider`, `model`, and `thinking` to top-level fields. This is cleaner, but the team should confirm they prefer this over the nested model object from the previous plan.
- The markdown-or-literal rule (`*.md` means read file, otherwise literal string) is intentionally simple but has edge cases.

### What should be done in the future
- Use `02-mvp-plan-review-and-implementation-guide.md` as the implementation source of truth.
- Update `tasks.md` if the team accepts the refined schema and package layout.
- Start implementation by de-templatizing the repository.

### Code review instructions
- Start with `design-doc/02-mvp-plan-review-and-implementation-guide.md`.
- Review the sections: "Review of the Existing MVP Plan", "Reframed Product Definition", "Recommended MVP Schema", "Go Package Design", and "Glazed / Cobra Command Design".

### Technical details
- New doc: `ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/02-mvp-plan-review-and-implementation-guide.md`
- Glazed root reference: `/home/manuel/workspaces/2026-06-04/pi-launcher/glazed/cmd/glaze/main.go`
- Current template entrypoint: `/home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/cmd/XXX/main.go`

## Step 7: Write a Short Playbook for Better Analysis and Design Work

Wrote a concise playbook addressed to the "little brother" planner. The playbook distills the critique into reusable habits: start from the problem sentence, find the pipeline, define invariants, separate MVP from future ideas, research with specific questions, critique prior plans before extending them, design the data model before files, define error behavior, explain framework-specific choices, and end with implementable steps.

### Prompt Context

**User prompt (verbatim):** "write a concise and clear document for our little brother that they can apply the next time they are asked to do an analysis and a design, so that they do a better job: how to decompose the problem, what to focus on first, how to go from there, what kind of research and resources to pull in, and how to analyze them, etc... Store in ticket and upload to remarkable. at most 2-3 pages."

**Assistant interpretation:** Convert the critique into a short reusable playbook for future analysis/design tasks.

**Inferred user intent:** Teach the junior planner better thinking patterns, not only fix this ticket.

**Commit (code):** TBD

### What I did
- Created `playbook/01-how-to-write-better-analysis-and-design-plans.md`.
- Kept it short and structured for a 2-3 page read.
- Related it to the MVP critique guide and relevant skills.
- Updated the changelog.

### Why
- The previous documents are detailed but too long for a quick behavior-correction guide.
- A concise playbook makes the lessons reusable across future design tasks.

### What worked
- The clearest framing was: do not start with files and tasks; start with concepts and constraints.
- The "pipeline" pattern provides a repeatable way to decompose many kinds of software problems.

### What didn't work
- N/A.

### What I learned
- A short guide should teach a sequence of thinking moves, not repeat the full implementation design.

### What was tricky to build
- Keeping the document short while still useful required cutting examples aggressively.

### What warrants a second pair of eyes
- Whether this should become a general skill/playbook outside this ticket if it proves useful.

### What should be done in the future
- Use the playbook before starting the next design/research document.
- Consider turning it into a reusable team guideline.

### Code review instructions
- Review `playbook/01-how-to-write-better-analysis-and-design-plans.md` for clarity and concision.

### Technical details
- New doc path: `ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/playbook/01-how-to-write-better-analysis-and-design-plans.md`

## Step 8: Add Complete Research Logbook Including Planning Artifacts

Created an expanded research logbook that includes both external resources and ticket-local planning artifacts, including the original plan, the MVP revision, the critique guide, task list, diary, postmortem, playbook, gists, and GitHub issue. This explicitly answers the user's request to include the "little brother's" thinking/reading/analyzing as represented by the available planning artifacts, without exposing hidden chain-of-thought.

### Prompt Context

**User prompt (verbatim):** "Create a research logbook document in the ticket that allows us to keep track of which resources    
 are useful / out of date / need updating .                                                          
                                                                                                      
 For all the documents and external resources you read, list:                                        
                                                                                                      
 - what you were researching                                                                         
 - what you were looking for in this document in particular                                          
 - why you chose it
 - how you found the resource itself
 - what you found useful in the document                                                             
 - what you didn't find useful                                                                       
 - what is out of date / what was wrong                                                              
 - what would need updating.                                                                         
                                                                                                      
 Store in ticket and upload to remarkable.     


---

Since you have access to all of your little brother's thinking and reading and analyzing, include those as well."

**Assistant interpretation:** Create a comprehensive logbook covering every external source plus the ticket's internal planning artifacts and conclusions.

**Inferred user intent:** Preserve resource quality metadata and decision provenance so future implementers know what to trust and what has been superseded.

**Commit (code):** TBD

### What I did
- Created `reference/04-complete-research-logbook-including-planning-artifacts.md`.
- Included 32 entries covering external docs, prior art, repo files, Glazed references, ticket docs, gists, and GitHub issue #39.
- Added a quick status table and source hierarchy for implementation.
- Noted that hidden chain-of-thought is not exposed; only available artifacts, prompts, observations, and decisions are summarized.
- Related the logbook to key ticket and external files.
- Updated changelog.

### Why
- The first research logbook covered external sources but not the planning documents created later.
- Future readers need to know that the original design doc is useful history but not the current implementation source of truth.

### What worked
- The artifact hierarchy is now explicit: use doc 02 as the implementation guide, not doc 01 alone.
- The logbook calls out that `tasks.md` needs schema alignment before coding.

### What didn't work
- N/A.

### What I learned
- A complete logbook should include local planning artifacts, not just external research sources.

### What was tricky to build
- Balancing completeness with clarity. The document is longer than the original logbook but now reflects the full ticket history.

### What warrants a second pair of eyes
- Whether `tasks.md` should immediately be rewritten to match doc 02's refined schema.

### What should be done in the future
- Use `reference/04-complete-research-logbook-including-planning-artifacts.md` when resuming implementation.
- Update it if tasks or schema decisions change.

### Code review instructions
- Review the quick status table and "What Should Drive Implementation Now" section first.

### Technical details
- New doc path: `ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/04-complete-research-logbook-including-planning-artifacts.md`

## Step 9: Align Task List With Refined MVP Guide

Before coding, rewrote `tasks.md` so it matches the refined implementation guide rather than the older draft plan. The task list now uses the current schema names (`provider`, `model`, `promptTemplates`, `extraArgs`, `session.noSession`) and current package boundaries (`profile`, `launch`, `commands`, `app`).

### Prompt Context

**User prompt (verbatim):** "Align tasks.md, then implement them task by task, committing at appropriate  intervals (ttmp included), keeping a detailed diary as you work. Test in tmux."

**Assistant interpretation:** First synchronize the ticket's task tracker with the accepted design, then proceed implementation in focused commits with diary entries and tmux smoke tests.

**Inferred user intent:** Prevent implementation from following stale tasks and ensure progress remains reviewable.

**Commit (code):** TBD

### What I did
- Replaced the stale task list with a refined phased plan based on design doc 02.
- Added an explicit "Implementation Source of Truth" section.
- Split implementation into seven phases: de-template/root CLI, profile parsing, validation, launch generation, validate command, run command, examples/help/tmux smoke tests.
- Updated changelog and ran `docmgr doctor`.

### Why
- The previous tasks still referenced stale names like `ModelConfig`, `ResourceConfig`, `args`, `prompts`, and `session.ephemeral`.
- Starting implementation with stale tasks would create drift between docs and code.

### What worked
- The refined guide translated cleanly into implementation phases.
- `docmgr task list` can now serve as a real implementation checklist.

### What didn't work
- N/A.

### What I learned
- The task file must be treated as executable project state, not just prose. If schema changes, tasks must change too.

### What was tricky to build
- N/A.

### What warrants a second pair of eyes
- Whether to include `--pi` and `--cwd` flags in `run`; they are marked "if useful" in tasks and should be decided during implementation.

### What should be done in the future
- Start Phase 1: de-template repo and root CLI.
- Check off tasks using docmgr as each phase completes.

### Code review instructions
- Review `tasks.md` against `design-doc/02-mvp-plan-review-and-implementation-guide.md`.

### Technical details
- Updated file: `ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/tasks.md`

## Step 10: Phase 1 Implementation — De-template Repository and Root CLI

Started implementation by turning the generated `XXX` template into the `pi-launcher` application. This included renaming the Go module, moving the command directory, updating Makefile/release/logcopter references, adding Glazed/YAML/Cobra dependencies, and wiring a minimal Glazed-style root command with logging and help support.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Implement the aligned tasks one phase at a time, committing focused checkpoints with ticket docs included.

**Inferred user intent:** Build the MVP while preserving reviewable history and an implementation diary.

**Commit (code):** TBD

### What I did
- Renamed module path from `github.com/go-go-golems/XXX` to `github.com/go-go-golems/pi-launcher`.
- Moved `cmd/XXX/main.go` to `cmd/pi-launcher/main.go`.
- Replaced `XXX` references in Makefile, goreleaser config, release workflow, AGENT.md, logcopter files, and README where the simple template substitution applied.
- Fixed invalid Go package name in `logcopter_generate.go` after the template replacement produced `package pi-launcher`.
- Added dependencies: `github.com/go-go-golems/glazed`, `gopkg.in/yaml.v3`, `github.com/spf13/cobra`.
- Added `pkg/app/root.go` with Glazed logging and help root setup.
- Updated `cmd/pi-launcher/main.go` to create and execute the root command.
- Ran `gofmt`, `go test ./...`, and `go build ./cmd/pi-launcher` successfully.

### Why
- The repo was still a template. Implementation could not proceed cleanly until module path, command path, and root wiring were real.
- Glazed root setup belongs at the root before subcommands are added.

### What worked
- Workspace-local Glazed dependency resolved successfully via `go get`.
- The minimal root command compiled and tested cleanly.

### What didn't work
- A broad text replacement changed the root package declaration in `logcopter_generate.go` to invalid `package pi-launcher`. Fixed manually to `package pi_launcher`.
- `go build ./cmd/pi-launcher` created a local binary named `pi-launcher`; removed it before committing.

### What I learned
- The template replacement must be followed by a grep/build pass because module names and Go package names have different naming rules.
- Root command setup can be committed before any business logic; this is a good Phase 1 boundary.

### What was tricky to build
- The main sharp edge was the hyphenated binary/module name vs. underscore package name for root-level generated files.

### What warrants a second pair of eyes
- Release workflow and goreleaser config were updated mechanically and may need human review before actual release use.
- Whether `logcopter_generate.go` should remain at root with `package pi_launcher` or be moved/removed later.

### What should be done in the future
- Implement Phase 2 profile parsing and strict YAML tests.
- Add actual command registration once `validate` and `run` exist.

### Code review instructions
- Start with `pkg/app/root.go` and `cmd/pi-launcher/main.go`.
- Check template substitutions in `Makefile`, `.goreleaser.yaml`, and `.github/workflows/release.yaml`.
- Validate with `go test ./...` and `go build ./cmd/pi-launcher`.

### Technical details
- Commands run: `go get github.com/go-go-golems/glazed@latest gopkg.in/yaml.v3@latest github.com/spf13/cobra@latest`
- Verification: `gofmt -w logcopter_generate.go cmd/pi-launcher/main.go pkg/app/root.go && go test ./... && go build ./cmd/pi-launcher`
- Removed generated local binary: `rm -f pi-launcher`

## Step 11: Phase 2 Implementation — Profile Structs and Strict YAML Parsing

Implemented the raw YAML profile data model and strict parser. This establishes the first compiler stage: local profile file to typed Go struct. The parser uses `yaml.Decoder.KnownFields(true)` so stale or out-of-scope keys such as `settings` and `url` fail immediately.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Continue implementation task by task after the Phase 1 checkpoint.

**Inferred user intent:** Build the MVP in reviewable increments while keeping docs and tests in sync.

**Commit (code):** TBD

### What I did
- Added `pkg/profile/types.go` with `Profile`, `ResourceBlock`, and `SessionBlock`.
- Added `pkg/profile/parse.go` with `ParseProfile(path string)` using strict YAML parsing.
- Added parse tests for minimal profile, full profile, unknown top-level field, unknown nested field, and invalid YAML.
- Ran `gofmt` and `go test ./...` successfully.
- Checked off Phase 2 tasks and updated the changelog.

### Why
- The launcher needs a stable raw profile model before path resolution, validation, or argv generation can be implemented.
- Strict parsing enforces the MVP boundary: no `settings`, no remote `url`, no accidental misspelled fields.

### What worked
- `yaml.Decoder.KnownFields(true)` catches both unknown top-level and nested fields.
- The test suite now documents accepted field names like `promptTemplates`, `extraArgs`, and `session.noSession`.

### What didn't work
- N/A.

### What I learned
- The strict parser is an effective guardrail against scope creep because unsupported YAML keys fail before any runtime behavior occurs.

### What was tricky to build
- The `contextFiles` field needs to be `*bool` so omitted and explicit `false` are distinguishable.

### What warrants a second pair of eyes
- Whether `ResourceBlock.Discovery` should default to `true` when omitted. As currently modeled, a present block with omitted `discovery` decodes to false; validation/resolution may need to treat zero value carefully or document it.

### What should be done in the future
- Implement resolution/validation and decide the exact defaulting semantics for `ResourceBlock.Discovery`.

### Code review instructions
- Review `pkg/profile/types.go` first to confirm schema names.
- Review `pkg/profile/parse_test.go` for field-name and unknown-field behavior.
- Validate with `go test ./...`.

### Technical details
- Commands run: `gofmt -w pkg/profile/types.go pkg/profile/parse.go pkg/profile/parse_test.go && go test ./...`

## Step 12: Phase 3 Implementation — Path Resolution, Prompt Loading, and Validation Report

Implemented the second compiler stage: raw `Profile` to `ResolvedProfile` plus `ValidationReport`. Profile-relative paths now resolve against the YAML file's directory, markdown prompt files are loaded into prompt text, and validation findings capture enum errors, conflicts, missing resources, and prompt-file read failures.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Continue the MVP compiler pipeline by adding resolution and validation after strict parsing.

**Inferred user intent:** Keep implementation aligned with the design invariants before moving to argv generation.

**Commit (code):** TBD

### What I did
- Changed `ResourceBlock.Discovery` from `bool` to `*bool` so omitted discovery preserves pi defaults.
- Added `pkg/profile/resolve.go` with `ResolvedProfile`, `ResolveProfile`, profile-relative path resolution, markdown path detection, and markdown prompt loading.
- Added `pkg/profile/validate.go` with `Finding`, `ValidationReport`, severity constants, enum validation, conflict checks, and resource path checks.
- Added tests for profile-relative path resolution, markdown prompt loading, missing prompt findings, enum/conflict validation, missing resource paths, and explicit discovery false semantics.
- Ran `gofmt` and `go test ./...` successfully.
- Checked off Phase 3 tasks and updated changelog.

### Why
- The launcher must validate local paths before spawning pi.
- The key invariant is that resource paths are relative to the YAML file, not the caller's cwd.
- `ResourceBlock.Discovery` needed tri-state semantics: omitted, true, false.

### What worked
- Path resolution tests make the profile-dir invariant explicit.
- The validation report structure is now reusable by the future `validate` command.

### What didn't work
- The original `Discovery bool` shape was too lossy. It could not distinguish omitted from explicit false.

### What I learned
- YAML booleans that have meaningful false values often need pointer types in Go.
- Prompt loading belongs in resolution, while resource existence checks belong in validation.

### What was tricky to build
- The markdown-or-literal rule has an unavoidable MVP edge case: any literal ending in `.md` is treated as a path. This is documented and acceptable for now.

### What warrants a second pair of eyes
- Whether prompt-file read failures should be produced during resolution (current behavior) or delayed entirely to validation.
- Whether missing session dir parent should be a warning in MVP; not implemented yet.

### What should be done in the future
- Implement Phase 4 launch plan generation using `ResolvedProfile`.
- Keep validation row output in `validate` command faithful to `Finding` fields.

### Code review instructions
- Review `pkg/profile/resolve.go` for path and prompt behavior.
- Review `pkg/profile/validate.go` for finding codes and severity semantics.
- Review `pkg/profile/resolve_validate_test.go` for expected behavior.
- Validate with `go test ./...`.

### Technical details
- Commands run: `gofmt -w pkg/profile/types.go pkg/profile/parse_test.go pkg/profile/resolve.go pkg/profile/validate.go pkg/profile/resolve_validate_test.go && go test ./...`

## Step 13: Phase 4 Implementation — Launch Plan Generation and Dry-run Rendering

Implemented the third compiler stage: `ResolvedProfile` to deterministic `LaunchPlan`. This stage maps the refined YAML schema onto pi's CLI flags in a stable order, appends prompt arguments after generated and extra arguments, and provides a shell-safe dry-run renderer.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Continue implementation with deterministic argv generation before command wiring.

**Inferred user intent:** Build the launcher's core compiler behavior and cover it with tests before integrating it into CLI commands.

**Commit (code):** TBD

### What I did
- Added `pkg/launch/plan.go` with `LaunchPlan` and generation `Options`.
- Added `pkg/launch/generate.go` to map provider, model, thinking, scopedModels, tools, resources, contextFiles, prompts, mode, session, extraArgs, and prompt args into pi argv.
- Added `pkg/launch/dryrun.go` with shell-safe rendering and human-readable dry-run output.
- Added table-driven tests for deterministic argument order, `noTools` dominance, mode behavior, and shell quoting.
- Fixed a test failure caused by nil vs empty slice comparison.
- Ran `gofmt` and `go test ./...` successfully.
- Checked off Phase 4 tasks and updated changelog.

### Why
- Command handlers should be thin wrappers over a tested launch-plan generator.
- Deterministic argv order makes dry-runs reviewable and tests stable.

### What worked
- The compiler-stage separation paid off: launch generation could be tested without Cobra, Glazed, or subprocesses.
- `ResourceBlock.DisableDiscovery()` cleanly handles tri-state discovery semantics.

### What didn't work
- Initial mode test expected `nil` args for interactive/default mode, while generator produced an empty slice. The behavior is equivalent; the test was corrected to treat both as empty.

### What I learned
- Dry-run output is an API. Keeping `ShellCommand` separate from `PrintDryRun` makes it easy to test quoting independently.

### What was tricky to build
- Argument order matters. The generator intentionally orders flags by semantic groups rather than struct field iteration.

### What warrants a second pair of eyes
- Whether `extraArgs` should appear before or after prompt args. Current behavior: generated flags, extraArgs, then prompt args.
- Whether dry-run should redact API keys if a future profile field passes sensitive values.

### What should be done in the future
- Wire `validate` to emit `Finding` rows.
- Wire `run` to build a launch plan and either dry-run or execute it.

### Code review instructions
- Start with `pkg/launch/generate.go`.
- Confirm the ordering matches doc 02.
- Review `pkg/launch/generate_test.go` for expected argv behavior.
- Validate with `go test ./...`.

### Technical details
- Commands run: `gofmt -w pkg/launch/plan.go pkg/launch/generate.go pkg/launch/dryrun.go pkg/launch/generate_test.go && go test ./...`

## Step 14: Phase 5 Implementation — Glazed `validate` Command

Implemented `pi-launcher validate` as a Glazed row-emitting command. It parses a local YAML profile, resolves paths, validates the resolved profile, emits one row per finding, and emits a single `ok` row for valid profiles. It is registered on the root command and supports Glazed output formats such as JSON.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Wire the validation report into a user-facing Glazed command.

**Inferred user intent:** Make profile validation usable from the CLI and CI before adding process execution.

**Commit (code):** TBD

### What I did
- Added `pkg/commands/validate.go` with `ValidateCommand`, settings, `RunIntoGlazeProcessor`, `BuildValidationReport`, row conversion, and severity counting.
- Registered the validate command in `pkg/app/root.go` with `cli.BuildCobraCommandFromCommand`.
- Added `pkg/commands/validate_test.go` for valid profile, missing path, row conversion, and severity counting.
- Ran `go test ./...` and `go build ./cmd/pi-launcher` successfully.
- Ran a smoke test: `go run ./cmd/pi-launcher validate "$tmpdir/profile.yaml" --output json`, which emitted an `ok` row.
- Checked off Phase 5 tasks and updated changelog.

### Why
- Validation is structured data, so it fits Glazed output well.
- A standalone validate command catches bad profiles before `run` can spawn pi.

### What worked
- The existing `Finding` model mapped cleanly into Glazed rows.
- Glazed JSON output works for valid profiles.

### What didn't work
- Test initially used `Row.Get` as a single-value function. Glazed rows use an ordered map where `Get` returns `(value, present)`. Fixed the test.

### What I learned
- Command helpers should be separately testable from Glazed execution. `BuildValidationReport`, `FindingRow`, and `CountSeverity` make that possible.

### What was tricky to build
- Returning an error after emitting rows may affect how Glazed displays rows on invalid profiles. This needs smoke testing with invalid profiles during final test phase.

### What warrants a second pair of eyes
- Whether parse errors should also be rendered as structured rows rather than returned as plain errors.
- Whether `validate` should always exit non-zero on warnings or only with `--strict`; current behavior is only `--strict`.

### What should be done in the future
- Implement `run` as custom Cobra and reuse `BuildValidationReport`/profile resolution.
- Add invalid-profile CLI smoke tests.

### Code review instructions
- Review `pkg/commands/validate.go` for Glazed command structure.
- Review `pkg/app/root.go` command registration.
- Validate with `go run ./cmd/pi-launcher validate <profile> --output json`.

### Technical details
- Commands run: `gofmt -w pkg/commands/validate.go pkg/commands/validate_test.go pkg/app/root.go && go test ./... && go build ./cmd/pi-launcher && rm -f pi-launcher`
- Smoke: `go run ./cmd/pi-launcher validate "$tmpdir/profile.yaml" --output json`

## Step 15: Phase 6 Implementation — Custom Cobra `run` Command

Implemented `pi-launcher run` as a custom Cobra command rather than forcing it through Glazed row output. The command parses, resolves, validates, and generates a launch plan. It either prints a dry-run plan or executes pi with inherited terminal stdio.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Wire the launch compiler into an executable command while preserving interactive subprocess behavior.

**Inferred user intent:** Make the MVP actually launch pi while keeping validation and dry-run safety.

**Commit (code):** TBD

### What I did
- Added `pkg/launch/exec.go` with `ExecuteLaunchPlan` using `exec.CommandContext` and inherited stdio.
- Added `pkg/commands/run.go` with custom Cobra command, `--dry-run`, `--verbose`, `--pi`, and `--cwd` flags.
- Added `BuildLaunchPlan` helper reused by tests.
- Added `PrintFindings` helper for validation errors before spawn.
- Registered `run` on the root command.
- Added `pkg/commands/run_test.go` for valid plan generation, validation findings, and finding formatting.
- Ran `gofmt`, `go test ./...`, and `go build ./cmd/pi-launcher` successfully.
- Smoke-tested dry-run with `go run ./cmd/pi-launcher run "$tmpdir/profile.yaml" --dry-run "hello world"`.
- Checked off implemented Phase 6 tasks and updated changelog.

### Why
- `run` usually hands the terminal to pi, so custom Cobra is the right fit.
- Dry-run must be available before execution for review and safety.

### What worked
- The existing profile and launch packages made the command implementation thin.
- Dry-run output is understandable and shell-safe.

### What didn't work
- N/A. The command compiled and dry-run worked on the first smoke.

### What I learned
- Separating `BuildLaunchPlan` from Cobra flag handling makes the command easier to test.

### What was tricky to build
- Preserving pi's interactive behavior means `run` cannot be treated like a normal structured-output command.

### What warrants a second pair of eyes
- Whether local `--verbose` should coexist with Glazed/logging flags long-term. It currently works in smoke tests.
- Whether `--pi` should default to `pi` or search PATH during validation.

### What should be done in the future
- Add examples and tmux/mock-pi integration tests.
- Verify invalid-profile CLI behavior displays findings before returning non-zero.

### Code review instructions
- Review `pkg/commands/run.go` and `pkg/launch/exec.go`.
- Validate with `go run ./cmd/pi-launcher run <profile> --dry-run "prompt"`.
- Run `go test ./...`.

### Technical details
- Commands run: `gofmt -w pkg/commands/run.go pkg/commands/run_test.go pkg/app/root.go pkg/launch/exec.go && go test ./... && go build ./cmd/pi-launcher && rm -f pi-launcher`
- Smoke: `go run ./cmd/pi-launcher run "$tmpdir/profile.yaml" --dry-run "hello world"`

## Step 16: Phase 7 Implementation — Examples, Help, Mock-pi Integration, and tmux Validation

Finished the MVP polish and validation phase. Added example YAML profiles, replaced the template README with pi-launcher usage documentation, embedded a Glazed help topic, added mock-pi subprocess integration coverage, and verified subprocess handoff in tmux.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Complete the remaining implementation tasks, including examples, documentation, automated tests, and terminal subprocess validation.

**Inferred user intent:** Produce a reviewable MVP that is documented, tested, and known to behave correctly in an interactive terminal setting.

**Commit (code):** TBD

### What I did
- Added `examples/review.yaml` and `examples/minimal-print.yaml`.
- Rewrote `README.md` with MVP scope, commands, profile schema, dry-run usage, and mock-pi testing instructions.
- Added embedded Glazed help docs in `pkg/doc` and `pkg/doc/topics/01-validate-command.md`.
- Registered docs in the root help system.
- Added `pkg/launch/exec_test.go` with a mock `pi` executable earlier in PATH.
- Ran `go test ./...`, `go build ./cmd/pi-launcher`, `validate`, `run --dry-run`, and `help validate-command` successfully.
- Ran a tmux subprocess handoff test with a mock `pi`; it captured expected argv and exit code 0.
- Checked off final implementation tasks and updated changelog.

### Why
- Examples and help make the MVP discoverable.
- Mock-pi integration validates subprocess execution without invoking the real agent.
- tmux validation checks the interactive handoff path under a terminal multiplexer, as requested.

### What worked
- `validate ./examples/review.yaml` emitted an `ok` row.
- `run ./examples/review.yaml --dry-run` produced the expected deterministic argv.
- The tmux mock-pi test captured: `cwd=/.../examples`, `argc=5`, `--model`, `claude-sonnet-4`, `--print`, `--no-session`, and `tmux prompt`.
- `help validate-command` displayed the embedded help page.

### What didn't work
- Initial mock-pi integration test accidentally invoked the real `pi` binary. Go's `exec.Command` resolves the executable using the parent process PATH, not the `cmd.Env` override used for the child. The fix was to use `t.Setenv("PATH", ...)` before calling `ExecuteLaunchPlan`.

### What I learned
- PATH-sensitive subprocess tests must set the parent test process environment when the executable name is not an absolute path.

### What was tricky to build
- The mock-pi integration test needed to validate both PATH lookup and child environment behavior. The executable lookup and child env are two separate mechanisms in Go's `os/exec`.

### What warrants a second pair of eyes
- README profile schema should be compared against doc 02 one more time during review.
- The final behavior intentionally ignores resource blocks with `discovery: true` and empty `paths`; it does not emit explicit enable-discovery flags because pi discovery is the default.

### What should be done in the future
- Upload the final implementation diary/report bundle to reMarkable if desired.
- Consider adding CI workflow updates once the MVP API settles.

### Code review instructions
- Start with examples and README to understand intended behavior.
- Review `pkg/doc` help registration.
- Review `pkg/launch/exec_test.go` for subprocess behavior.
- Validate with `go test ./...`, `go build ./cmd/pi-launcher`, `./pi-launcher validate ./examples/review.yaml`, and `./pi-launcher run ./examples/review.yaml --dry-run "review this repository"`.

### Technical details
- Commands run: `gofmt -w ./cmd ./pkg && go test ./... && go build ./cmd/pi-launcher && ./pi-launcher validate ./examples/review.yaml && ./pi-launcher run ./examples/review.yaml --dry-run "review this repository" && rm -f pi-launcher`
- Help smoke: `go run ./cmd/pi-launcher help validate-command | head -40`
- tmux mock-pi test captured argv through `PI_LAUNCHER_TEST_ARGV` and returned `exit=0`.

## Step 17: Add Embedded Getting Started and User Guide Help Entries

Added the two broader Glazed help entries that were missing from the binary. Previously the binary had only the focused `validate-command` help page plus the repository README; it did not yet have a full getting-started tutorial or user guide exposed through `pi-launcher help`.

### Prompt Context

**User prompt (verbatim):** "add a user-guide and a getting-started glazed help entry doc to th ebinary, or did you already?"

**Assistant interpretation:** Confirm whether broad help entries already exist and, if not, add them to the embedded Glazed docs.

**Inferred user intent:** Make the CLI self-documenting for new users, not just documented in README files.

**Commit (code):** TBD

### What I did
- Added `pkg/doc/tutorials/01-getting-started.md` with a step-by-step first-run workflow.
- Added `pkg/doc/topics/02-user-guide.md` with profile schema, validation, run/dry-run behavior, argument ordering, and troubleshooting.
- Verified slugs are unique: `getting-started`, `user-guide`, and `validate-command`.
- Ran `go test ./...` successfully.
- Verified both pages render with `go run ./cmd/pi-launcher help getting-started` and `go run ./cmd/pi-launcher help user-guide`.
- Updated changelog.

### Why
- CLI help should support onboarding without requiring users to open the README.
- `getting-started` and `user-guide` serve different needs: tutorial flow vs reference guidance.

### What worked
- Existing embedded help wiring in `pkg/doc/doc.go` and `pkg/app/root.go` picked up the new Markdown files automatically.
- Both new slugs rendered through the binary.

### What didn't work
- N/A.

### What I learned
- The previous help-doc implementation was only partial: the binary had `validate-command`, but not a broader user-facing tutorial or guide.

### What was tricky to build
- The docs needed to stay aligned with strict MVP scope: one local YAML file, no profile registry, no remote resources, and no settings merge behavior.

### What warrants a second pair of eyes
- Confirm the user guide examples stay aligned with future schema changes.

### What should be done in the future
- Add command-specific help pages for `run` if the command grows more flags.

### Code review instructions
- Run `pi-launcher help getting-started` and `pi-launcher help user-guide`.
- Review the new Markdown frontmatter for Glazed help fields and slug uniqueness.

### Technical details
- Commands run: `gofmt -w pkg/doc/doc.go pkg/app/root.go && go test ./... && go run ./cmd/pi-launcher help getting-started | head -30 && go run ./cmd/pi-launcher help user-guide | head -30`.

## Step 18: Fix `GOWORK=off` Lint/Test Dependency Metadata

Fixed the `make lint test` failure reported by the user. The implementation had been validated mostly in the repository workspace, where the local `glazed` checkout supplied dependency metadata. The Makefile intentionally runs lint and tests with `GOWORK=off`, which exposed missing `go.sum` entries for transitive Glazed packages.

### Prompt Context

**User prompt (verbatim):** "❯ make lint test        
GOWORK=off golangci-lint run -v
INFO golangci-lint has version 2.4.0 built with go1.26.1 from (unknown, modified: ?, mod sum: \"h1:qz6O6vr7kVzXJqyvHjHSz5fA3D+PM8v96QU5gxZCNWM=\") on (unknown) 
INFO [config_reader] Config search paths: [./ /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher /home/manuel/workspaces/2026-06-04/pi-launcher /home/manuel/workspaces/2026-06-04 /home/manuel/workspaces /home/manuel /home /] 
INFO [config_reader] Used config file .golangci.yml 
INFO [config_reader] Module name \"github.com/go-go-golems/pi-launcher\" 
INFO maxprocs: Leaving GOMAXPROCS=8: CPU quota undefined 
INFO [goenv] Read go env for 5.305917ms: map[string]string{\"GOCACHE\":\"/home/manuel/.cache/go-build\", \"GOROOT\":\"/home/manuel/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.4.linux-amd64\"} 
INFO [lintersdb] Active 9 linters: [errcheck exhaustive gofmt govet ineffassign nonamedreturns predeclared staticcheck unused] 
INFO [loader] Go packages loading at mode 8767 (compiled_files|deps|files|imports|name|types_sizes|exports_file) took 160.687627ms 
INFO [runner/filename_unadjuster] Pre-built 0 adjustments in 1.484919ms 
INFO [linters_context/goanalysis] analyzers took 6.389573938s with top 10 stages: buildir: 4.201660924s, exhaustive: 589.016139ms, ctrlflow: 300.54112ms, inspect: 267.309791ms, printf: 244.283702ms, fact_deprecated: 116.708534ms, fact_purity: 105.049671ms, SA5012: 81.830708ms, nilness: 79.888096ms, typedness: 53.962555ms 
WARN [runner] Can't run linter goanalysis_metalinter: inspect: failed to load package help: could not load export data: no export data for \"github.com/go-go-golems/glazed/pkg/help\" 
INFO [runner/exclusion_rules] Skipped 0 issues by rules: [Text: \"SA1019: cli.CreateProcessorLegacy\", Linters: \"staticcheck\"] 
INFO [runner] processing took 6.66µs with stages: exclusion_rules: 4.318µs, max_same_issues: 361ns, exclusion_paths: 331ns, path_absoluter: 250ns, nolint_filter: 235ns, diff: 148ns, fixer: 121ns, severity-rules: 119ns, path_relativity: 117ns, source_code: 113ns, filename_unadjuster: 113ns, sort_results: 111ns, max_from_linter: 57ns, path_shortener: 32ns, max_per_file_from_linter: 31ns, uniq_by_line: 31ns, invalid_issue: 30ns, cgo: 30ns, generated_file_filter: 30ns 
INFO [runner] linters took 1.649756576s with stages: goanalysis_metalinter: 1.649720806s 
ERRO Running error: can't run linter goanalysis_metalinter
inspect: failed to load package help: could not load export data: no export data for \"github.com/go-go-golems/glazed/pkg/help\" 
make: *** [Makefile:17: lint] Error 3 ?"

**Assistant interpretation:** Diagnose and fix the Makefile lint/test failure under `GOWORK=off`.

**Inferred user intent:** Ensure the repository passes its standard local quality gate without relying on the surrounding Go workspace.

**Commit (code):** TBD

### What I did
- Reproduced the workspace difference with `go env GOWORK GOMOD GOVERSION` and `GOWORK=off go test ./...`.
- Confirmed `GOWORK=off` used `github.com/go-go-golems/glazed v1.3.6` from the module cache rather than the local workspace checkout.
- Ran `GOWORK=off go mod tidy`.
- Reran `make lint test` successfully.
- Updated changelog.

### Why
- The Makefile explicitly uses `GOWORK=off` for lint and tests, so the module must be self-contained through `go.mod` and `go.sum`.

### What worked
- `GOWORK=off go mod tidy` added the missing checksums and promoted direct imports (`glazed`, `cobra`, `yaml.v3`) into the direct require block.
- `make lint test` completed with `0 issues` and all tests passing.

### What didn't work
- Earlier `go test ./...` runs passed because they used the parent `go.work`, hiding missing module sums.

### What I learned
- For repositories with a parent workspace, always run the Makefile target as written before declaring the final gate clean.

### What was tricky to build
- The lint error presented as missing export data for `github.com/go-go-golems/glazed/pkg/help`, but the actionable cause was incomplete module sums for Glazed transitive imports when the workspace was disabled.

### What warrants a second pair of eyes
- The `go.mod` indirect dependency list grew substantially because Glazed pulls in help/rendering/output dependencies. This is expected for a self-contained `GOWORK=off` module, but worth reviewing.

### What should be done in the future
- Keep using `make lint test` as the final validation command, not only `go test ./...`.

### Code review instructions
- Review `go.mod` and `go.sum` only.
- Validate with `make lint test`.

### Technical details
- Failing command from user: `make lint test`.
- Fix command: `GOWORK=off go mod tidy`.
- Validation command: `make lint test`.

## Step 19: Switch Examples to Umans GLM-5.1 and Add Commented Reference Profiles

Updated the example corpus so YAML examples default to `provider: umans` and `model: glm-5.1`. Expanded the examples into a small reference library where each demonstrated section includes comments explaining the corresponding pi-launcher field or pi flag mapping.

### Prompt Context

**User prompt (verbatim):** "I actually want to use umans glm-5.1 as the default model in the yamls. Make a bunch more examples, and in each example put in comments the documentation for the flag/section in question, as a refrence for people to tweak the examples later on"

**Assistant interpretation:** Change example YAML defaults from Anthropic/Claude to Umans/GLM-5.1, add more practical examples, and make each example self-documenting through YAML comments.

**Inferred user intent:** Turn the examples directory into a tweakable reference catalog for users who will copy and modify profiles.

**Commit (code):** TBD

### What I did
- Updated existing YAML examples to use `provider: umans` and `model: glm-5.1`.
- Added commented examples for minimal print mode, interactive review, local resources, prompt composition, JSON output, persistent sessions, and read-only tools.
- Added local validation assets under `examples/assets/` for resource examples: extension placeholder, skill placeholder, prompt template, theme JSON, and prompt Markdown files.
- Updated README and embedded help docs so schema snippets also use `umans` / `glm-5.1`.
- Validated every `examples/*.yaml` profile with `GOWORK=off go run ./cmd/pi-launcher validate ... --output json`.
- Ran `make lint test` successfully.
- Updated changelog.

### Why
- Examples are often copied directly. Using the preferred provider/model in all YAML examples reduces follow-up edits and avoids teaching the wrong default.
- Inline YAML comments make examples useful as living reference material, not just fixtures.

### What worked
- All examples validated successfully after adding real local asset paths for resource examples.
- The Makefile quality gate still passes.

### What didn't work
- N/A.

### What I learned
- Resource examples are more useful when they validate out of the box; placeholder files avoid making users fix missing paths before learning the schema.

### What was tricky to build
- The examples needed enough comments to document each section without becoming invalid YAML or relying on nonexistent resource paths.

### What warrants a second pair of eyes
- Confirm `umans/glm-5.1` is the desired scoped model spelling for in-session switching; top-level provider/model are definitely `umans` and `glm-5.1` per the request.

### What should be done in the future
- Add a command that validates all bundled examples if examples continue to grow.

### Code review instructions
- Start in `examples/` and read each YAML file as user-facing documentation.
- Validate with `for f in examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json; done`.
- Run `make lint test`.

### Technical details
- Commands run: `for f in examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json; done && make lint test`.

## Step 20: Add Playful Persona Example Profiles

Added several more interesting example profiles that demonstrate pi-launcher configuration through playful assistant personas. These examples keep the same self-documenting YAML-comment style, but make the catalog more fun and memorable than only review and validation profiles.

### Prompt Context

**User prompt (verbatim):** "make a few fun examples that are more interesting than that, like a clown example, etc..."

**Assistant interpretation:** Expand the examples catalog with whimsical, copyable profiles that still validate and teach real fields.

**Inferred user intent:** Make the project more approachable and show that profiles can encode tone/persona as well as technical launch flags.

**Commit (code):** TBD

### What I did
- Added `examples/fun-clown-coach.yaml` with a playful debugging coach persona.
- Added `examples/fun-noir-detective.yaml` for dramatic bug investigations.
- Added `examples/fun-pirate-docs.yaml` for entertaining documentation review.
- Added `examples/fun-rubber-duck.yaml` as a tool-free thinking partner.
- Added `examples/fun-zen-gardener.yaml` for calm refactoring planning.
- Added local prompt assets and placeholder themes needed by the examples.
- Validated every new `examples/fun-*.yaml` profile.
- Ran `make lint test` successfully.
- Updated changelog.

### Why
- Fun examples make the profile format easier to explore and remember.
- Persona examples exercise useful fields such as `systemPrompt`, `appendSystemPrompt`, `themes`, `noTools`, `contextFiles`, `session`, and `thinking`.

### What worked
- All new examples validate successfully with `GOWORK=off go run ./cmd/pi-launcher validate ... --output json`.
- The full Makefile gate passes.

### What didn't work
- N/A.

### What I learned
- Persona examples are a good way to document the difference between mode, tools, prompts, and resources without feeling like dry reference material.

### What was tricky to build
- The examples needed to stay whimsical while remaining practical and technically accurate. The prompt assets keep persona text out of the YAML while still demonstrating path-based prompt loading.

### What warrants a second pair of eyes
- Whether the persona examples are playful enough without being too distracting for a professional README/examples directory.

### What should be done in the future
- Add a generated examples index if the catalog grows much larger.

### Code review instructions
- Review `examples/fun-*.yaml` and `examples/assets/prompts/*.md`.
- Validate with `for f in examples/fun-*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json; done`.
- Run `make lint test`.

### Technical details
- Commands run: `for f in examples/fun-*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json; done && make lint test`.

## Step 21: Add `extensions.sources` for Pi Package Sources

Implemented first-class support for temporary pi package sources through `extensions.sources`. These sources map to pi's repeatable `--extension/-e` flag, which is the documented mechanism for loading npm/git/local pi packages for the current run.

### Prompt Context

**User prompt (verbatim):** "ok, do the sources. what about skills?"

**Assistant interpretation:** Add source-style package loading to the YAML schema and clarify how package-provided skills should be represented.

**Inferred user intent:** Avoid raw `extraArgs` for common npm/git package loading while keeping skill loading behavior clear.

**Commit (code):** TBD

### What I did
- Added `sources` to `ResourceBlock`.
- Added `ResolvedProfile.ExtensionSources` and resolution logic that passes through npm/git/url sources while resolving local sources relative to the profile file.
- Mapped `extensions.sources` to repeated `--extension` flags in launch generation.
- Added validation for local extension sources and explicit errors for `sources` under `skills`, `promptTemplates`, and `themes` to avoid silent no-ops.
- Added tests for source resolution, validation, and launch argv generation.
- Added `examples/package-sources.yaml` with the requested npm package sources and comments explaining package-provided skills.
- Updated README and embedded user guide docs.
- Validated all examples and ran `make lint test`.
- Smoke-tested dry-run output for `examples/package-sources.yaml`.

### Why
- Pi documents `--extension/-e <source>` as the temporary package loading mechanism. Package sources can contain extensions, skills, prompt templates, and themes through the package manifest.
- Local standalone skills still use `skills.paths` because Pi documents `--skill <path>`, not `--skill npm:...`.

### What worked
- `extensions.sources` emits repeated `--extension` flags for npm sources.
- The package-sources example validates without installing remote packages because validation checks syntax/local path shape, not remote availability.

### What didn't work
- N/A.

### What I learned
- The name `--extension` is broader than local extension files in Pi: it is also the temporary pi package source flag.

### What was tricky to build
- Avoiding ambiguity for skills was the main design point. Accepting `skills.sources` would imply `--skill npm:...` support that Pi docs do not advertise. The implementation rejects non-extension `sources` and explains that package-provided skills are loaded via `extensions.sources`.

### What warrants a second pair of eyes
- Confirm whether future Pi versions add package-source support to `--skill`, `--prompt-template`, or `--theme`; if they do, the current validation rule should be revisited.

### What should be done in the future
- Add a dedicated help topic for package sources if users rely on this heavily.

### Code review instructions
- Review `pkg/profile/resolve.go`, `pkg/profile/validate.go`, and `pkg/launch/generate.go`.
- Review `examples/package-sources.yaml` for the user-facing schema.
- Validate with `GOWORK=off go run ./cmd/pi-launcher run examples/package-sources.yaml --dry-run "hello"` and `make lint test`.

### Technical details
- Validation: `for f in examples/package-sources.yaml examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json >/dev/null; done && make lint test`.
- Dry-run smoke: `GOWORK=off go run ./cmd/pi-launcher run examples/package-sources.yaml --dry-run "hello"`.

## Step 22: Load `npm:pi-provider-umans` in Every Example

Updated the example catalog so each YAML profile explicitly loads the Umans provider package through `extensions.sources`. This makes the examples self-contained with respect to the requested default provider/model pair: `provider: umans`, `model: glm-5.1`, and package source `npm:pi-provider-umans`.

### Prompt Context

**User prompt (verbatim):** "Update the examples and have them load \"npm:pi-provider-umans\""

**Assistant interpretation:** Add `npm:pi-provider-umans` to the examples using the newly implemented `extensions.sources` schema.

**Inferred user intent:** Ensure copied example profiles load the provider package needed for the Umans/GLM setup without requiring users to remember an extra flag.

**Commit (code):** TBD

### What I did
- Added `extensions.sources: [npm:pi-provider-umans]` to every example that did not already include it.
- Preserved the existing multi-package `examples/package-sources.yaml` block.
- Cleaned up comment placement so the generated comments live inside the `extensions` block.
- Validated every `examples/*.yaml` file.
- Ran `make lint test` successfully.
- Updated changelog.

### Why
- Examples should be copy/paste-ready for the default Umans provider workflow.
- `extensions.sources` is now the first-class pi-launcher way to express temporary package loading.

### What worked
- All examples validate successfully.
- The Makefile lint/test gate still passes.

### What didn't work
- The first insertion pass put source comments after some top-level comments while still parsing as YAML. I normalized the blocks so the comments are visually inside `extensions` before validation and commit.

### What I learned
- Automated edits to commented YAML need to treat comments as structural documentation, not just syntactic whitespace.

### What was tricky to build
- Some examples already had `extensions` blocks and some did not. The edit had to preserve hand-written examples, especially the existing multi-package `package-sources.yaml`.

### What warrants a second pair of eyes
- Confirm whether examples that intentionally disable extension discovery should still load `npm:pi-provider-umans`. Current behavior is yes: `discovery: false` disables discovery but explicit `sources` still load.

### What should be done in the future
- Add `make validate-examples` to keep the example catalog checked in CI.

### Code review instructions
- Inspect `examples/*.yaml` for `extensions.sources` and comments.
- Validate with `for f in examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json >/dev/null; done`.
- Run `make lint test`.

### Technical details
- Commands run: `for f in examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json >/dev/null; done && make lint test`.

## Step 23: Remove `extensions.paths` in Favor of `extensions.sources`

Removed `extensions.paths` from the accepted schema and migrated examples/docs to use `extensions.sources` only. Paths are still supported for `skills`, `promptTemplates`, and `themes`, because those pi flags remain path-based.

### Prompt Context

**User prompt (verbatim):** "alright,remove extensions.paths (fromexamples too)"

**Assistant interpretation:** Make extension loading source-based only and remove extension path examples/acceptance.

**Inferred user intent:** Avoid redundant schema choices for extensions now that `sources` can represent local files, local packages, npm packages, git packages, and URLs.

**Commit (code):** TBD

### What I did
- Split `ExtensionBlock` from `ResourceBlock`.
- Removed `paths` from the extension schema; `ExtensionBlock` now has only `discovery` and `sources`.
- Updated resolution and launch generation so extensions use only `ExtensionSources`.
- Kept `ResourceBlock.paths` for skills, prompt templates, and themes.
- Added a parser test proving `extensions.paths` is rejected by strict YAML parsing.
- Migrated all examples from `extensions.paths` to `extensions.sources`.
- Updated README and embedded user guide documentation.
- Validated all examples and ran `make lint test` successfully.

### Why
- Pi's `--extension/-e` accepts broad sources, so one extension field is clearer than both `paths` and `sources`.
- Keeping `paths` for skills/templates/themes preserves the documented pi CLI semantics for those resource types.

### What worked
- Strict parsing now rejects `extensions.paths` with an unknown field error.
- Examples continue to validate.
- The quality gate passes.

### What didn't work
- A first automated removal pass left one local source line malformed in `local-resources.yaml`; I fixed it manually before validation.

### What I learned
- Sharing one YAML struct for resource sections made it too easy to accept fields that only make sense for extensions. Splitting `ExtensionBlock` makes the schema clearer.

### What was tricky to build
- Removing `paths` only for extensions required separating the type while preserving existing behavior for the other resource sections.

### What warrants a second pair of eyes
- Confirm that rejecting `extensions.paths` immediately is acceptable rather than supporting a deprecation period.

### What should be done in the future
- Consider a migration note in the README if existing users have profiles with `extensions.paths`.

### Code review instructions
- Review `pkg/profile/types.go`, `pkg/profile/resolve.go`, `pkg/profile/validate.go`, and `pkg/launch/generate.go`.
- Review examples for `extensions.sources` and absence of `extensions.paths`.
- Validate with all examples and `make lint test`.

### Technical details
- Commands run: `for f in examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json >/dev/null; done && make lint test`.

## Step 24: Switch Default Examples to OpenAI Codex GPT-5.3 Codex Spark

Updated the default provider/model used in examples and user-facing docs to `provider: openai-codex` and `model: gpt-5.3-codex-spark`. Also removed the old Umans provider package source from default examples, since it no longer matches the requested provider/model pair.

### Prompt Context

**User prompt (verbatim):** "Actually update to use provider openai-codex and model gpt-5.3-codex-spark per default."

**Assistant interpretation:** Replace the previous Umans/GLM defaults in examples and documentation with the new OpenAI Codex provider and model.

**Inferred user intent:** Make copied profiles use the preferred current provider/model without additional edits.

**Commit (code):** TBD

### What I did
- Updated all example YAML profiles to `provider: openai-codex` and `model: gpt-5.3-codex-spark`.
- Updated scoped model examples to use `openai-codex/gpt-5.3-codex-spark`.
- Removed the old provider-package source from default examples and docs.
- Kept `examples/package-sources.yaml` as a package-source demonstration, without the old provider package.
- Updated README and embedded help docs.
- Scrubbed the old package name from tests, replacing it with a neutral `npm:example-pi-package` where package-source mechanics are tested.
- Validated all examples and ran `make lint test`.

### Why
- The examples are intended to be copied. The default provider/model should match the user's preferred workflow.
- Loading the previous provider package would be misleading after switching providers.

### What worked
- All examples validate successfully with the new provider/model strings.
- The Makefile gate passes.

### What didn't work
- A broad string replacement briefly changed the word `humans` to `hopenai-codex` in one comment and converted the old package name to a likely nonexistent OpenAI Codex package. I corrected both before validation and commit.

### What I learned
- Provider/model replacement should be token-aware; plain substring replacement is risky when provider names are common words or substrings.

### What was tricky to build
- The examples had both top-level defaults and package-loading examples. I needed to update defaults while not implying that OpenAI Codex requires a provider package source.

### What warrants a second pair of eyes
- Confirm the scoped model string `openai-codex/gpt-5.3-codex-spark` is the desired format for pi's `--models` list.

### What should be done in the future
- Add `make validate-examples` so example validation is an explicit reusable target.

### Code review instructions
- Search for `umans`, `glm-5.1`, and `pi-provider-umans`; only the ordinary word `humans` should remain if present.
- Validate all examples and run `make lint test`.

### Technical details
- Commands run: `for f in examples/*.yaml; do GOWORK=off go run ./cmd/pi-launcher validate "$f" --output json >/dev/null; done && make lint test`.

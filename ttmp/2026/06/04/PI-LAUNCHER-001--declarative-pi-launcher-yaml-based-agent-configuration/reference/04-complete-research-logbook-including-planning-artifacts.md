---
Title: Complete Research Logbook Including Planning Artifacts
Ticket: PI-LAUNCHER-001
Status: active
Topics:
    - pi-agent
    - launcher
    - declarative-config
    - glazed
    - yaml
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/README.md
      Note: Canonical pi CLI reference
    - Path: ../../../../../../../../../../.pi/agent/skills/glazed-command-authoring/SKILL.md
      Note: Glazed implementation guidance
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/01-declarative-pi-launcher-design-and-research-report.md
      Note: Original and MVP design history
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/02-mvp-plan-review-and-implementation-guide.md
      Note: Current implementation source of truth
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/02-diary.md
      Note: Chronological planning and decision context
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/tasks.md
      Note: Task list that should be aligned before implementation
ExternalSources: []
Summary: Expanded research logbook covering external resources and ticket-local planning artifacts used to shape the pi-launcher MVP.
LastUpdated: 2026-06-04T12:40:00-04:00
WhatFor: Track which resources and planning artifacts were useful, stale, wrong, or need updating.
WhenToUse: Use when resuming implementation, reviewing prior decisions, or updating the design after new evidence.
---


# Complete Research Logbook Including Planning Artifacts

## Goal

This logbook records every important resource that shaped the pi-launcher ticket. It includes both external/documentation sources and ticket-local planning artifacts created during the work. The purpose is to help future readers decide which sources are authoritative, which are only useful as historical context, and which need updating before implementation.

Important note: this document summarizes available artifacts, prompts, observations, and decisions. It does not expose hidden chain-of-thought. Where the user referred to the "little brother's thinking," this logbook records the planning artifacts and conclusions that are present in the ticket: the original design, the MVP revision, the critique guide, the task list, the diary, and the postmortem.

---

## Quick Status Table

| Resource | Type | Current usefulness | Needs update? |
|----------|------|--------------------|---------------|
| Pi README | External doc | High | Check after pi upgrades |
| Pi settings docs | External doc | Medium | Keep as reference, not MVP input |
| Pi extensions docs | External doc | High | Check API signatures before coding extensions |
| Pi SDK docs | External doc | Medium | Future SDK mode only |
| Pi RPC docs | External doc | Low for MVP | Future RPC integrations only |
| Pi models docs | External doc | Medium | Useful for model field semantics |
| Pi skills docs | External doc | Medium | Useful for resource semantics |
| Pi packages docs | External doc | Low for MVP | Future package support only |
| Pi prompt templates docs | External doc | Medium | Useful for local prompt-template paths |
| Pi JSON docs | External doc | Low/Medium | Useful for `mode: json` |
| Pi TUI docs | External doc | Low for MVP | Extension/UI work only |
| pi-agent-profile | Prior art | High | Good contrast, but not copied wholesale |
| pi-profiles | Prior art | Low | Needs deeper inspection before citing strongly |
| OpenClaw Pi integration | Prior art | Medium | Future SDK/backend context only |
| Glazed command authoring skill | Local guidance | High | Use during implementation |
| Glazed `cmd/glaze/main.go` | Local code reference | High | Use for root command wiring |
| Current pi-launcher repo files | Local source | High | Must be updated first |
| Original design doc | Ticket artifact | Historical / medium | Superseded by MVP critique guide |
| MVP critique guide | Ticket artifact | Highest | Implementation source of truth |
| Task list | Ticket artifact | Medium | Needs alignment with critique guide schema |
| Diary | Ticket artifact | High | Good continuation context |
| Docmgr postmortem | Ticket artifact | Medium | Useful for docmgr improvements |
| Short planning playbook | Ticket artifact | Medium | Reusable process guide |
| GitHub issue #39 | External tracker | Medium | Monitor for docmgr feedback |
| Gists | External artifacts | Low/Medium | Snapshot references only |

---

## External Documentation and Prior Art

### 1. Pi Coding Agent README

- **What you were researching:** The overall pi agent feature surface and how users configure it.
- **What you were looking for in this document in particular:** CLI flags, run modes, resource loading, settings, SDK/RPC pointers, and how pi presents itself conceptually.
- **Why you chose it:** It is the canonical installed README for the pi package.
- **How you found the resource itself:** Local pi documentation path: `/home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/README.md`.
- **What you found useful:** The CLI reference, resource flags, model flags, session flags, `--system-prompt`, `--append-system-prompt`, and the distinction between CLI, JSON, RPC, and SDK modes.
- **What you didn't find useful:** It is broad and not focused on launcher design. It describes everything pi can do, which can tempt the plan into over-scoping.
- **What is out of date / what was wrong:** The provider/model list can change quickly with pi releases.
- **What would need updating:** Re-check flags with `pi --help` or README after every pi upgrade.

### 2. Pi Settings Documentation (`docs/settings.md`)

- **What you were researching:** Whether the launcher needs to generate or manage `settings.json`.
- **What you were looking for in this document in particular:** Which settings are only available through settings files and whether they are launch-time concerns.
- **Why you chose it:** The first design tried to include settings overrides, so the settings surface needed inspection.
- **How you found the resource itself:** Local pi docs directory under the installed package.
- **What you found useful:** It clarified that settings are persistent defaults: global and project-local.
- **What you didn't find useful:** It does not provide a clean CLI-level override mechanism for arbitrary settings.
- **What is out of date / what was wrong:** Nothing clearly wrong, but this resource is not an MVP driver.
- **What would need updating:** The design should keep saying: no settings section in MVP. If pi later adds a `--settings` flag, revisit.

### 3. Pi Extensions Documentation (`docs/extensions.md`)

- **What you were researching:** How extensions are loaded and what profile resource paths need to support.
- **What you were looking for in this document in particular:** Extension locations, `--extension` behavior, registered tools/commands/flags, and extension capabilities.
- **Why you chose it:** Extensions are the main way a pi invocation becomes task-specific.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** Extension loading locations, CLI loading via `-e/--extension`, and the fact that extensions can register tools and even flags.
- **What you didn't find useful:** The full event API is too deep for MVP. We only need local extension paths.
- **What is out of date / what was wrong:** Extension APIs may change; do not hard-code extension internals.
- **What would need updating:** Before adding extension-aware validation beyond path existence, re-read this doc and examples.

### 4. Pi SDK Documentation (`docs/sdk.md`)

- **What you were researching:** Whether pi-launcher should embed pi instead of spawning the CLI.
- **What you were looking for in this document in particular:** `createAgentSession`, `DefaultResourceLoader`, `SessionManager`, `SettingsManager`, and SDK run modes.
- **Why you chose it:** OpenClaw uses the SDK; we needed to understand that alternative.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** It showed the SDK is powerful but much larger in scope than the MVP.
- **What you didn't find useful:** SDK details are not needed for the local YAML-to-argv MVP.
- **What is out of date / what was wrong:** Namespaces differ in some external docs (`@mariozechner` vs `@earendil-works`).
- **What would need updating:** Revisit only if adding future `--embed` mode.

### 5. Pi RPC Documentation (`docs/rpc.md`)

- **What you were researching:** Whether the launcher should control pi as a subprocess protocol client.
- **What you were looking for in this document in particular:** RPC commands, streaming behavior, UI protocol, and state management.
- **Why you chose it:** RPC is pi's non-Node integration mode.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** Clarified that RPC is a full client protocol, not just launch configuration.
- **What you didn't find useful:** Too much for MVP.
- **What is out of date / what was wrong:** Command set may change.
- **What would need updating:** Use later if building a long-running controller around pi.

### 6. Pi Models Documentation (`docs/models.md`)

- **What you were researching:** How model/provider strings should be represented.
- **What you were looking for in this document in particular:** Provider/model patterns, custom providers, thinking level maps.
- **Why you chose it:** The YAML schema needs clear `provider`, `model`, and `thinking` semantics.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** It confirmed model/provider configuration is rich, but MVP can simply pass strings to pi.
- **What you didn't find useful:** Custom provider schemas are not MVP scope.
- **What is out of date / what was wrong:** Model IDs and compat options change frequently.
- **What would need updating:** Re-check before adding schema-level validation of model names. MVP should not validate model existence.

### 7. Pi Skills Documentation (`docs/skills.md`)

- **What you were researching:** How skills are represented and loaded.
- **What you were looking for in this document in particular:** Skill path semantics and discovery toggles.
- **Why you chose it:** Profiles may specify local skills via `--skill`.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** Skill locations and the fact that explicit `--skill` paths still load even when discovery is disabled.
- **What you didn't find useful:** Skill authoring details are not needed for launcher MVP.
- **What is out of date / what was wrong:** None observed.
- **What would need updating:** Revisit if validating SKILL.md frontmatter in the launcher.

### 8. Pi Packages Documentation (`docs/packages.md`)

- **What you were researching:** Whether npm/git/package references belong in the profile.
- **What you were looking for in this document in particular:** Package source syntax and installation behavior.
- **Why you chose it:** The original design considered npm/git/URL resource references.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** It showed package support is already a pi feature.
- **What you didn't find useful:** Package management is not MVP scope.
- **What is out of date / what was wrong:** Package install behavior may change.
- **What would need updating:** If adding package support, defer to pi's own `pi install` rather than reimplementing package management.

### 9. Pi Prompt Templates Documentation (`docs/prompt-templates.md`)

- **What you were researching:** How prompt templates should appear in the YAML schema.
- **What you were looking for in this document in particular:** CLI path flag and naming.
- **Why you chose it:** The schema originally used `prompts`, but the critique guide recommends `promptTemplates` to avoid confusion with system prompts.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** Confirms prompt templates are local `.md` files loaded by flag/settings/package.
- **What you didn't find useful:** Argument expansion is not launcher concern.
- **What is out of date / what was wrong:** None observed.
- **What would need updating:** Revisit if launcher adds template validation.

### 10. Pi JSON Mode Documentation (`docs/json.md`)

- **What you were researching:** What `mode: json` should map to.
- **What you were looking for in this document in particular:** Whether JSON mode is a launch flag or a protocol mode.
- **Why you chose it:** The YAML schema includes `mode`.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** `mode: json` maps to `--mode json` and streams events.
- **What you didn't find useful:** Event schemas are not needed for MVP.
- **What is out of date / what was wrong:** Event schema may evolve.
- **What would need updating:** Use if adding output processing around JSON mode.

### 11. Pi TUI Documentation (`docs/tui.md`)

- **What you were researching:** Whether launcher needs TUI concerns.
- **What you were looking for in this document in particular:** Extension UI and custom rendering boundaries.
- **Why you chose it:** It was part of understanding full pi capabilities.
- **How you found the resource itself:** Local pi docs directory.
- **What you found useful:** It confirmed TUI customization is extension territory.
- **What you didn't find useful:** Not relevant to YAML-to-argv MVP.
- **What is out of date / what was wrong:** Component APIs may change.
- **What would need updating:** Not needed unless launcher gets UI features.

### 12. pi-agent-profile Repository

- **What you were researching:** Prior art for declarative pi YAML profiles.
- **What you were looking for in this document in particular:** Schema style, argument generation, path/resource handling, dynamic tags.
- **Why you chose it:** Search result directly matched the proposed tool.
- **How you found the resource itself:** Kagi search for pi declarative YAML/profile launcher.
- **What you found useful:** It proved YAML-to-pi-CLI is viable and showed useful features like dry-run and local/remote profile loading.
- **What you didn't find useful:** It includes more scope than our MVP: URLs, npm/git-ish resources, dynamic tags.
- **What is out of date / what was wrong:** Example model names may be speculative; exact flag compatibility should be checked against installed pi.
- **What would need updating:** Use as prior art, not a blueprint. MVP should be simpler.

### 13. pi-profiles Repository

- **What you were researching:** Alternative profile approach using isolated pi agent directories.
- **What you were looking for in this document in particular:** Whether `PI_CODING_AGENT_DIR` profiles are better than YAML-to-argv.
- **Why you chose it:** Search surfaced it as related prior art.
- **How you found the resource itself:** Kagi search results.
- **What you found useful:** It highlighted an alternative: isolate the entire agent directory.
- **What you didn't find useful:** Not deeply inspected; too invasive for MVP.
- **What is out of date / what was wrong:** Unknown.
- **What would need updating:** Clone/read before using as a serious comparison.

### 14. OpenClaw Pi Integration Documentation

- **What you were researching:** How pi is used as a backend outside normal coding CLI use.
- **What you were looking for in this document in particular:** SDK embedding, custom tool injection, session management, messaging backend integration.
- **Why you chose it:** The user explicitly mentioned "claw" and non-coding uses.
- **How you found the resource itself:** Kagi search for OpenClaw pi SDK integration.
- **What you found useful:** It proved pi can be embedded as a general-purpose agent runtime.
- **What you didn't find useful:** Too far beyond MVP. OpenClaw's architecture is not a local launcher.
- **What is out of date / what was wrong:** Uses older package namespace in examples.
- **What would need updating:** Revisit if adding SDK embedding.

### 15. Nader Dabit / Custom Agent Framework Article

- **What you were researching:** Community explanation of pi's layered architecture.
- **What you were looking for in this document in particular:** How pi-ai, pi-agent-core, pi-coding-agent, and pi-tui fit together.
- **Why you chose it:** Search result suggested a broad architecture overview.
- **How you found the resource itself:** Kagi search.
- **What you found useful:** Reinforced package layering.
- **What you didn't find useful:** Not as authoritative as local pi docs; full article not deeply used.
- **What is out of date / what was wrong:** Could lag behind package renames/API changes.
- **What would need updating:** Low priority.

### 16. Pi Package Catalog

- **What you were researching:** Ecosystem expectations around extensions/packages.
- **What you were looking for in this document in particular:** What users might want to reference from profiles.
- **Why you chose it:** Linked from pi docs and relevant to future package support.
- **How you found the resource itself:** Pi README / web search.
- **What you found useful:** Shows there are useful packages but also reinforces that package management is pi's own concern.
- **What you didn't find useful:** Dynamic catalog is not stable design input.
- **What is out of date / what was wrong:** Catalog changes constantly.
- **What would need updating:** Re-check only when designing post-MVP package support.

---

## Local Repository and Framework Sources

### 17. Current `cmd/XXX/main.go`

- **What you were researching:** Actual repository starting point.
- **What you were looking for in this document in particular:** Whether an application entrypoint already exists.
- **Why you chose it:** Before designing implementation, inspect the repo state.
- **How you found the resource itself:** `find`/`read` in the local pi-launcher repository.
- **What you found useful:** It showed the repo is still an empty template.
- **What you didn't find useful:** No implementation exists.
- **What is out of date / what was wrong:** `XXX` template name is wrong for the final app.
- **What would need updating:** Rename to `cmd/pi-launcher/main.go` and wire root command.

### 18. Current `go.mod`

- **What you were researching:** Module path and dependencies.
- **What you were looking for in this document in particular:** Whether the module has already been renamed and whether glazed is present.
- **Why you chose it:** Implementation starts with module correctness.
- **How you found the resource itself:** Local repo read.
- **What you found useful:** Confirms module still says `github.com/go-go-golems/XXX`.
- **What you didn't find useful:** Existing dependencies are template/logcopter only.
- **What is out of date / what was wrong:** Module path is wrong for pi-launcher.
- **What would need updating:** Change module path, add glazed and yaml dependencies, update logcopter prefixes.

### 19. Current `Makefile`

- **What you were researching:** Build/test/release workflow.
- **What you were looking for in this document in particular:** Targets that need renaming or can be reused.
- **Why you chose it:** Intern implementation should not forget build plumbing.
- **How you found the resource itself:** Local repo read.
- **What you found useful:** Existing targets for test, build, lint, release can be adapted.
- **What you didn't find useful:** It still references `XXX` throughout.
- **What is out of date / what was wrong:** Binary names, install target, release module path are wrong.
- **What would need updating:** Replace `XXX` with `pi-launcher`, update install path, logcopter area prefix.

### 20. Glazed Command Authoring Skill

- **What you were researching:** Correct current patterns for Glazed commands.
- **What you were looking for in this document in particular:** Imports, command skeletons, root wiring, help/logging setup, `RunIntoGlazeProcessor` conventions.
- **Why you chose it:** The launcher is explicitly intended to use Glazed.
- **How you found the resource itself:** Available skill: `/home/manuel/.pi/agent/skills/glazed-command-authoring/SKILL.md`.
- **What you found useful:** It clarified import paths, field definitions, root help/logging wiring, and when to use Glazed output.
- **What you didn't find useful:** It does not directly address interactive subprocess handoff, so the critique guide had to reason about `run` separately.
- **What is out of date / what was wrong:** Should be kept in sync with Glazed version.
- **What would need updating:** Re-read before coding commands.

### 21. Glazed `cmd/glaze/main.go`

- **What you were researching:** Concrete root command initialization.
- **What you were looking for in this document in particular:** How logging, help, and command registration are wired in a real Glazed CLI.
- **Why you chose it:** Real nearby code is better than memory.
- **How you found the resource itself:** Grep/search in local `glazed` repo.
- **What you found useful:** Root command pattern with `logging.AddLoggingSectionToRootCommand`, `help.NewHelpSystem`, `help_cmd.SetupCobraRootCommand`, and `cli.BuildCobraCommand`.
- **What you didn't find useful:** It is a large app with commands not relevant to pi-launcher.
- **What is out of date / what was wrong:** It is current local code but may not match a future Glazed version.
- **What would need updating:** Use as root wiring reference during implementation.

---

## Ticket-Local Planning Artifacts ("Little Brother" Artifacts Included)

### 22. Original Design Document: `01-declarative-pi-launcher-design-and-research-report.md`

- **What you were researching:** The first comprehensive design for pi-launcher.
- **What you were looking for in this document in particular:** Initial understanding of the full pi configuration surface and a possible schema.
- **Why you chose it:** It was the first major planning artifact created in the ticket.
- **How you found the resource itself:** Ticket design-doc directory.
- **What you found useful:** Broad map of pi docs, prior art, and possible features.
- **What you didn't find useful:** It over-scoped the MVP: inheritance, settings overrides, package/URL resources, dynamic tags.
- **What is out of date / what was wrong:** Superseded by later MVP decisions. The settings.json proposal was specifically rejected.
- **What would need updating:** Keep as historical context; do not implement from it directly.

### 23. MVP Revision Inside Original Design Doc

- **What you were researching:** Corrected MVP constraints after user feedback.
- **What you were looking for in this document in particular:** Removal of settings, extends/includes, remote resources.
- **Why you chose it:** It records the first major scope correction.
- **How you found the resource itself:** Same original design doc, later edited.
- **What you found useful:** Explicit answer that the YAML schema has no `settings` section.
- **What you didn't find useful:** It still coexists with older historical sections, so it can be confusing unless read carefully.
- **What is out of date / what was wrong:** Some older sections in the same document still discuss broad research beyond MVP.
- **What would need updating:** Prefer the separate critique guide as implementation source of truth.

### 24. MVP Task List (`tasks.md`)

- **What you were researching:** Implementation sequencing.
- **What you were looking for in this document in particular:** Concrete tasks and phases.
- **Why you chose it:** User requested detailed phases/tasks.
- **How you found the resource itself:** Ticket root tasks file.
- **What you found useful:** It decomposes MVP into scaffold, parsing, run, validate, tests/docs.
- **What you didn't find useful:** It follows the earlier schema/file layout and may not fully align with the critique guide's refined schema (`provider`, `model`, `promptTemplates`, `extraArgs`).
- **What is out of date / what was wrong:** Needs alignment with `02-mvp-plan-review-and-implementation-guide.md` before coding.
- **What would need updating:** Update tasks to reflect refined schema and package layout if the team accepts the critique guide.

### 25. MVP Critique and Implementation Guide (`02-mvp-plan-review-and-implementation-guide.md`)

- **What you were researching:** How to improve the prior MVP plan and create a better intern guide.
- **What you were looking for in this document in particular:** Critique, reframing, final schema, package design, validation and launch plan.
- **Why you chose it:** It is the most mature implementation guide in the ticket.
- **How you found the resource itself:** Ticket design-doc directory; created after user asked to critique "little brother" plan.
- **What you found useful:** Clear compiler framing: local YAML -> Profile -> ResolvedProfile -> ValidationReport -> LaunchPlan -> pi process. It also distinguishes Glazed `validate` from custom Cobra `run`.
- **What you didn't find useful:** It is longer than a quick checklist and should be paired with updated tasks.
- **What is out of date / what was wrong:** Current as of latest design pass.
- **What would need updating:** If schema decisions change, update this first, then tasks and README examples.

### 26. Diary (`reference/02-diary.md`)

- **What you were researching:** Chronological context and why decisions changed.
- **What you were looking for in this document in particular:** User prompts, interpretation, failures, and what changed over time.
- **Why you chose it:** It captures the work narrative.
- **How you found the resource itself:** Ticket reference directory.
- **What you found useful:** It records why settings.json was removed, why the critique guide was written, and how docmgr friction appeared.
- **What you didn't find useful:** It is chronological, not a final design source.
- **What is out of date / what was wrong:** Some earlier steps reflect superseded design ideas.
- **What would need updating:** Continue appending when implementation starts.

### 27. Research Logbook (`reference/01-research-logbook.md`)

- **What you were researching:** Initial resource evaluation.
- **What you were looking for in this document in particular:** External sources and their usefulness.
- **Why you chose it:** It was the first logbook requested by the user.
- **How you found the resource itself:** Ticket reference directory.
- **What you found useful:** Good evaluation of major external docs.
- **What you didn't find useful:** It did not include later planning artifacts and critique documents.
- **What is out of date / what was wrong:** Superseded by this complete logbook for full ticket context.
- **What would need updating:** Keep for history; use this `04` document for current tracking.

### 28. Docmgr Postmortem (`reference/03-postmortem-docmgr-usability-and-documentation-gaps.md`)

- **What you were researching:** Friction in docmgr workflow.
- **What you were looking for in this document in particular:** What made ticket/doc management harder than it needed to be.
- **Why you chose it:** User requested a postmortem to improve docmgr.
- **How you found the resource itself:** Ticket reference directory.
- **What you found useful:** Concrete docmgr improvement opportunities: `.docmgrignore`, frontmatter, vocab suggestions, relation inspection.
- **What you didn't find useful:** Not directly relevant to pi-launcher implementation.
- **What is out of date / what was wrong:** May become stale if docmgr improves.
- **What would need updating:** Update after maintainers respond to GitHub issue #39.

### 29. Short Playbook (`playbook/01-how-to-write-better-analysis-and-design-plans.md`)

- **What you were researching:** How to teach the junior planner to write better future analyses.
- **What you were looking for in this document in particular:** Reusable process guidance.
- **Why you chose it:** User requested a 2-3 page concise guide.
- **How you found the resource itself:** Ticket playbook directory.
- **What you found useful:** It distills the meta-lessons: start with concepts, draw pipeline, define invariants, separate MVP/non-goals/future work.
- **What you didn't find useful:** It is generic; it does not replace pi-launcher-specific design docs.
- **What is out of date / what was wrong:** Current.
- **What would need updating:** Could become a general team playbook outside this ticket.

### 30. GitHub Issue #39 on `go-go-golems/docmgr`

- **What you were researching:** Public improvement thread for docmgr based on this workflow.
- **What you were looking for in this document in particular:** A place to collect feedback and community reports.
- **Why you chose it:** User asked to open an issue after creating gists.
- **How you found the resource itself:** Created with `gh issue create`.
- **What you found useful:** Public, linkable tracking of docmgr usability issues.
- **What you didn't find useful:** Not an implementation source for pi-launcher.
- **What is out of date / what was wrong:** It reflects one workflow snapshot.
- **What would need updating:** Monitor for comments/resolutions.

### 31. Gist: `.ttmp.yaml` + `vocabulary.yaml`

- **What you were researching:** Shareable docmgr configuration snapshot.
- **What you were looking for in this document in particular:** Config and vocabulary context for issue #39.
- **Why you chose it:** User asked to upload repo file(s) to gist and link them.
- **How you found the resource itself:** Created with `gh gist create`.
- **What you found useful:** External link for docmgr maintainers.
- **What you didn't find useful:** Snapshot only; not an implementation guide.
- **What is out of date / what was wrong:** May diverge from repo after future vocab updates.
- **What would need updating:** Recreate/update gist only if maintainers need a fresh snapshot.

### 32. Gist: Docmgr Postmortem

- **What you were researching:** Shareable version of postmortem.
- **What you were looking for in this document in particular:** Public standalone copy of docmgr usability findings.
- **Why you chose it:** User asked to link reports in the issue.
- **How you found the resource itself:** Created with `gh gist create`.
- **What you found useful:** Makes the postmortem easy to reference outside this repo.
- **What you didn't find useful:** It can become stale relative to ticket doc.
- **What is out of date / what was wrong:** Snapshot only.
- **What would need updating:** If postmortem changes materially, update or recreate gist.

---

## What Should Drive Implementation Now

Use these as the source hierarchy:

1. **Primary implementation guide:** `design-doc/02-mvp-plan-review-and-implementation-guide.md`
2. **Short process reminder:** `playbook/01-how-to-write-better-analysis-and-design-plans.md`
3. **Historical/expanded background:** `design-doc/01-declarative-pi-launcher-design-and-research-report.md`
4. **Implementation task tracking:** `tasks.md`, but update it to match doc 02 before coding
5. **External API checks:** local pi docs and Glazed command authoring skill

Do not implement from the first design doc alone. It contains useful research but also superseded scope.

## Immediate Updates Needed Before Coding

1. Align `tasks.md` with the refined schema from doc 02:
   - `provider` and `model` top-level
   - `promptTemplates`, not `prompts`
   - `extraArgs`, not `args`
   - `session.noSession`, not `session.ephemeral`
2. De-template the repo:
   - `XXX -> pi-launcher`
   - module path
   - command directory
   - Makefile/logcopter/release paths
3. Re-read Glazed command authoring skill immediately before wiring commands.
4. Confirm whether `run` should stay custom Cobra while `validate` uses Glazed rows.

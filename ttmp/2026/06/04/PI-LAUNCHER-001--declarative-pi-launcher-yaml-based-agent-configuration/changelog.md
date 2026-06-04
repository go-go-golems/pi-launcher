# Changelog

## 2026-06-04

- Initial workspace created


## 2026-06-04

Step 1: Initialize ticket, research pi configuration surface, existing tools, and non-coding uses

### Related Files

- /home/manuel/.nvm/versions/node/v22.22.1/lib/node_modules/@earendil-works/pi-coding-agent/README.md — Primary pi documentation
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/01-declarative-pi-launcher-design-and-research-report.md — Design doc created
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/01-research-logbook.md — Research logbook created
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/02-diary.md — Diary created


## 2026-06-04

Step 2: Write design doc, research logbook, validate with doctor, upload to reMarkable (commit 6138ab6)

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/01-declarative-pi-launcher-design-and-research-report.md — Primary design document
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/01-research-logbook.md — Research logbook


## 2026-06-04

Step 3: Write docmgr postmortem, create gists, open GitHub issue #39, re-upload to reMarkable with postmortem

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/03-postmortem-docmgr-usability-and-documentation-gaps.md — Postmortem document


## 2026-06-04

Step 4: Reduce design doc to MVP, remove settings.json, no extends/remote resources (commit 9a947b0)

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/01-declarative-pi-launcher-design-and-research-report.md — MVP design doc


## 2026-06-04

Step 5: Add detailed MVP task list with 5 implementation phases and 8 post-MVP enhancements (commit 8666791)

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/tasks.md — 59 tasks total


## 2026-06-04

Step 6: Add critical MVP plan review and replacement implementation guide for intern handoff

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/02-mvp-plan-review-and-implementation-guide.md — New critique and implementation guide


## 2026-06-04

Step 7: Add concise playbook for writing better analysis and design plans

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/playbook/01-how-to-write-better-analysis-and-design-plans.md — New concise analysis/design playbook


## 2026-06-04

Step 8: Add complete research logbook including external resources and ticket-local planning artifacts

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/04-complete-research-logbook-including-planning-artifacts.md — Expanded resource and planning artifact logbook


## 2026-06-04

Step 9: Align tasks.md with refined MVP guide before implementation

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/02-mvp-plan-review-and-implementation-guide.md — Source of truth for updated tasks
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/tasks.md — Aligned phase/task list


## 2026-06-04

Step 10: Phase 1 de-template repository and add Glazed root CLI skeleton

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/cmd/pi-launcher/main.go — New application entrypoint
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/go.mod — Renamed module and added dependencies
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/app/root.go — Glazed root command wiring
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/reference/02-diary.md — Implementation diary update


## 2026-06-04

Step 11: Phase 2 profile structs and strict YAML parser with tests

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/parse.go — Strict YAML parser
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/parse_test.go — Parsing tests
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/types.go — Profile schema structs


## 2026-06-04

Step 12: Phase 3 profile path resolution, prompt loading, validation report, and tests

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/resolve.go — Path resolution and markdown prompt loading
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/resolve_validate_test.go — Resolution and validation tests
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/validate.go — Validation report and findings


## 2026-06-04

Step 13: Phase 4 deterministic launch plan generation and dry-run rendering with tests

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/dryrun.go — Dry-run shell rendering
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/generate.go — ResolvedProfile to pi argv
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/generate_test.go — Launch plan tests
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/plan.go — LaunchPlan model


## 2026-06-04

Step 14: Phase 5 Glazed validate command with structured findings and tests

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/app/root.go — Registered validate command
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/commands/validate.go — Glazed validate command
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/commands/validate_test.go — Validate command helper tests


## 2026-06-04

Step 15: Phase 6 custom Cobra run command with dry-run and subprocess execution

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/app/root.go — Registered run command
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/commands/run.go — Custom run command
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/commands/run_test.go — Run helper tests
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/exec.go — Subprocess executor


## 2026-06-04

Step 16: Phase 7 examples, README, help docs, mock-pi integration, and tmux validation

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/README.md — MVP usage documentation
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/minimal-print.yaml — Minimal profile example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/review.yaml — Review profile example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/doc/topics/01-validate-command.md — Glazed help topic
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/exec_test.go — Mock pi integration test


## 2026-06-04

Step 17: Add embedded getting-started and user-guide Glazed help entries

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/doc/topics/02-user-guide.md — User guide help topic
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/doc/tutorials/01-getting-started.md — Getting started help tutorial


## 2026-06-04

Step 18: Fix GOWORK=off lint/test by tidying module sums for Glazed dependencies

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/go.mod — Direct and transitive dependencies after GOWORK=off tidy
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/go.sum — Checksums required for GOWORK=off lint/test


## 2026-06-04

Step 19: Switch example YAMLs to umans/glm-5.1 and add commented reference examples

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/README.md — Updated documented default provider/model
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples — Commented example YAMLs and local validation assets
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/doc — Updated embedded help examples


## 2026-06-04

Step 20: Add playful persona example profiles with validating local prompt/theme assets

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/fun-clown-coach.yaml — Playful debugging coach example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/fun-noir-detective.yaml — Noir bug investigation example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/fun-pirate-docs.yaml — Pirate documentation editor example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/fun-rubber-duck.yaml — Tool-free rubber duck example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/fun-zen-gardener.yaml — Refactoring gardener example


## 2026-06-04

Step 21: Add extensions.sources for pi package sources and document skills behavior

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples/package-sources.yaml — Package source example
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/generate.go — Map extension sources to --extension
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/resolve.go — Extension source resolution
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/types.go — ResourceBlock sources schema
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/validate.go — Source validation and unsupported non-extension sources


## 2026-06-04

Step 22: Update all example YAMLs to load npm:pi-provider-umans via extensions.sources

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples — All example profiles load npm:pi-provider-umans


## 2026-06-04

Step 23: Remove extensions.paths in favor of extensions.sources

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/README.md — Document extensions.sources-only schema
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples — Examples migrated from extensions.paths to sources
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/launch/generate.go — Extension generation uses sources only
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/profile/types.go — Separate ExtensionBlock without paths


## 2026-06-04

Step 24: Switch default examples/docs to openai-codex gpt-5.3-codex-spark

### Related Files

- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/README.md — Default provider/model updated
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/examples — Example profiles now default to openai-codex/gpt-5.3-codex-spark
- /home/manuel/workspaces/2026-06-04/pi-launcher/pi-launcher/pkg/doc — Embedded help docs updated


# Tasks

## Research & Design (COMPLETED)

- [x] Research pi agent configuration surface: CLI flags, settings.json, SDK options, extensions, skills, packages
- [x] Research existing declarative pi tools: pi-agent-profile, pi-profiles, etc.
- [x] Research non-coding uses of pi: OpenClaw, SDK embeddings, RPC backends
- [x] Write design doc for intern onboarding
- [x] Reduce original design to MVP scope: local explicit YAML only, no settings, no remote resources
- [x] Write critique and replacement MVP implementation guide
- [x] Write concise analysis/design playbook
- [x] Write research logbook with resource evaluations
- [x] Write complete research logbook including planning artifacts
- [x] Write docmgr postmortem
- [x] Upload documents to reMarkable
- [x] Open docmgr GitHub issue #39 with gists

## Implementation Source of Truth

- [x] Use `design-doc/02-mvp-plan-review-and-implementation-guide.md` as the implementation source of truth
- [x] Keep `tasks.md` aligned with doc 02 when schema/package decisions change
- [x] Continue appending implementation diary entries in `reference/02-diary.md`
- [x] Commit focused checkpoints with `ttmp/` updates included

## Phase 1: De-template Repository and Root CLI

- [x] Rename module path from `github.com/go-go-golems/XXX` to `github.com/go-go-golems/pi-launcher`
- [x] Rename command directory `cmd/XXX` to `cmd/pi-launcher`
- [x] Replace `XXX` references in Makefile, goreleaser config, logcopter settings, README where relevant
- [x] Add dependencies: `github.com/go-go-golems/glazed`, `gopkg.in/yaml.v3`, Cobra if not already transitive
- [x] Create root command package `pkg/app/root.go`
- [x] Wire Glazed-style root logging with `logging.AddLoggingSectionToRootCommand`
- [x] Wire Glazed help system with `help.NewHelpSystem` and `help_cmd.SetupCobraRootCommand`
- [x] Create `cmd/pi-launcher/main.go` that calls the root command
- [x] Verify `go test ./...` and `go build ./cmd/pi-launcher` pass

## Phase 2: Profile Parsing and Types

- [ ] Create `pkg/profile/types.go` with refined schema: `provider`, `model`, `thinking`, `scopedModels`, `tools`, `excludeTools`, `noTools`, `noBuiltinTools`, resource blocks, `contextFiles`, `systemPrompt`, `appendSystemPrompt`, `mode`, `session`, `extraArgs`
- [ ] Use `promptTemplates`, not `prompts`
- [ ] Use `extraArgs`, not `args`
- [ ] Use `session.noSession`, not `session.ephemeral`
- [ ] Create `pkg/profile/parse.go` with strict YAML parsing via `yaml.Decoder.KnownFields(true)`
- [ ] Return clear parse errors that include the profile path
- [ ] Add parse tests: minimal valid profile, full valid profile, invalid YAML, unknown field

## Phase 3: Path Resolution, Prompt Loading, and Validation Report

- [ ] Create `pkg/profile/resolve.go` with profile-relative path resolution
- [ ] Ensure all relative paths resolve relative to the YAML file's directory, not process cwd
- [ ] Implement markdown-or-literal rule for `systemPrompt` and `appendSystemPrompt`
- [ ] Create `pkg/profile/validate.go` with `Finding` and `ValidationReport`
- [ ] Validate `mode` enum: empty, `interactive`, `print`, `json`, `rpc`
- [ ] Validate `thinking` enum: empty, `off`, `minimal`, `low`, `medium`, `high`, `xhigh`
- [ ] Validate conflicts: `noTools` with `tools`; `noTools` with `noBuiltinTools` warning or handled dominance
- [ ] Validate all local resource paths exist: extensions, skills, prompt templates, themes
- [ ] Validate markdown prompt files exist and are readable
- [ ] Add validation tests for missing paths, invalid enum, and conflicts

## Phase 4: Launch Plan Generation and Dry-run

- [ ] Create `pkg/launch/plan.go` with `LaunchPlan{Executable,Cwd,Args,Env}`
- [ ] Create `pkg/launch/generate.go` that converts `ResolvedProfile` to deterministic pi argv
- [ ] Enforce deterministic argument order from doc 02
- [ ] Map `provider` to `--provider`
- [ ] Map `model` to `--model`
- [ ] Map `thinking` to `--thinking`
- [ ] Map `scopedModels` to comma-joined `--models`
- [ ] Map tools/excludeTools/noTools/noBuiltinTools to pi tool flags
- [ ] Map resource discovery and paths to pi resource flags
- [ ] Map `contextFiles: false` to `--no-context-files`
- [ ] Map system prompt text to `--system-prompt`
- [ ] Map append system prompts to repeated `--append-system-prompt`
- [ ] Map `mode: print/json/rpc` to pi mode flags; `interactive` emits no mode flag
- [ ] Map session options to `--no-session`, `--name`, `--session-dir`
- [ ] Append `extraArgs` verbatim after generated flags
- [ ] Append CLI prompt arguments after `extraArgs`
- [ ] Create `pkg/launch/dryrun.go` with shell-safe one-line rendering and verbose resolved-path output
- [ ] Add table-driven launch plan tests

## Phase 5: `validate` Command

- [ ] Implement `pkg/commands/validate.go` as a Glazed row-emitting command
- [ ] Define settings with `glazed` tags for `profile` and `strict`
- [ ] Emit one row per validation finding with fields: severity, code, field, path, message
- [ ] Emit an `ok` row when there are no findings
- [ ] Return non-zero on errors; with `--strict`, return non-zero on warnings too
- [ ] Build the command with `cli.BuildCobraCommandFromCommand`
- [ ] Add command tests or integration smoke for human and JSON output

## Phase 6: `run` Command

- [ ] Implement `pkg/commands/run.go` as custom Cobra command, not forced Glazed row output
- [ ] Accept `run <profile.yaml> [prompt...]`
- [ ] Add `--dry-run`, `--verbose`, `--pi`, and `--cwd` flags if useful
- [ ] Parse, resolve, validate, and generate launch plan
- [ ] On validation errors, print clear findings and do not spawn pi
- [ ] In dry-run, print executable, cwd, argv vector, and shell-safe command
- [ ] In normal mode, spawn pi with inherited stdin/stdout/stderr via `os/exec.CommandContext`
- [ ] Return pi's exit status appropriately
- [ ] Add integration test using a mock `pi` executable earlier in PATH

## Phase 7: Examples, Help, and tmux Smoke Tests

- [ ] Add `examples/review.yaml`
- [ ] Add `examples/minimal-print.yaml`
- [ ] Add README usage for `validate`, `run --dry-run`, and mock pi testing
- [ ] Add Glazed help docs for `validate`
- [ ] Run `gofmt -w ./cmd ./pkg`
- [ ] Run `go test ./...`
- [ ] Run `go build ./cmd/pi-launcher`
- [ ] Test `pi-launcher validate ./examples/review.yaml`
- [ ] Test `pi-launcher run ./examples/review.yaml --dry-run`
- [ ] Test in tmux with a mock `pi` executable to verify subprocess handoff and argv capture
- [ ] Commit final MVP implementation checkpoint

## Post-MVP (Future Enhancements)

- [ ] Named profiles: `pi-launcher run --name reviewer` resolving `~/.pi/launcher/profiles/`
- [ ] `list` verb: discover and display available profiles
- [ ] `init` verb: create profile from templates (coding, review, minimal)
- [ ] Profile inheritance: `extends: ./base.yaml` with shallow merge
- [ ] Remote profiles: HTTP/HTTPS YAML loading with caching
- [ ] npm/git resource resolution: auto-install packages before launch
- [ ] SDK embedding mode: `--embed` flag for Node.js runtime integration
- [ ] Dynamic YAML tags: `!cmd`, `!file` with opt-in security flags

# Tasks

## Research & Design (COMPLETED)

- [x] Research pi agent configuration surface: CLI flags, settings.json, SDK options, extensions, skills, packages
- [x] Research existing declarative pi tools: pi-agent-profile, pi-profiles, etc.
- [x] Research non-coding uses of pi: OpenClaw, SDK embeddings, RPC backends
- [x] Write design doc for intern onboarding
- [x] Write research logbook with resource evaluations
- [x] Write docmgr postmortem
- [x] Upload documents to reMarkable
- [x] Open docmgr GitHub issue #39 with gists

## MVP Implementation — Phase 1: Go Scaffold (Day 1)

- [ ] Initialize Go module `github.com/go-go-golems/pi-launcher`
- [ ] Add dependencies: glazed, yaml.v3
- [ ] Create `cmd/pi-launcher/main.go` with glazed Cobra root command
- [ ] Create package structure:
  - `pkg/profile/profile.go` — struct definitions matching MVP schema
  - `pkg/profile/parse.go` — YAML unmarshalling with strict mode
  - `pkg/profile/validate.go` — path existence checks, mode validation
  - `pkg/args/generate.go` — `profileToArgs` function
  - `pkg/cmd/run.go` — `run` verb implementation
  - `pkg/cmd/validate.go` — `validate` verb implementation

## MVP Implementation — Phase 2: Profile Structs & Parsing (Day 1–2)

- [ ] Define `Profile` struct with all MVP fields
- [ ] Define `ModelConfig`, `ResourceConfig`, `SessionConfig` structs
- [ ] Implement `ParseProfile(path string) (*Profile, error)`
- [ ] Implement strict YAML parsing (unknown fields = error)
- [ ] Implement path resolution helper: profile-relative to absolute
- [ ] Implement `.md` file reader for system prompts
- [ ] Write unit tests for parsing valid and invalid YAML

## MVP Implementation — Phase 3: `pi-launcher run` (Day 2–3)

- [ ] Implement `profileToArgs(profile, baseDir) ([]string, error)` matching pseudocode
- [ ] Handle all model forms: provider+id, id-only, pattern
- [ ] Handle tools: `--tools`, `--exclude-tools`, `--no-tools`, `--no-builtin-tools`
- [ ] Handle resources: `--extension`, `--skill`, `--prompt-template`, `--theme` with absolute paths
- [ ] Handle discovery flags: `--no-extensions`, `--no-skills`, `--no-prompt-templates`, `--no-themes`, `--no-context-files`
- [ ] Handle system prompt: read `.md` files, pass literal strings
- [ ] Handle append system prompt: same `.md`/literal rule
- [ ] Handle mode: `--print`, `--mode json`, `--mode rpc`
- [ ] Handle session: `--no-session`, `--name`, `--session-dir`
- [ ] Handle thinking: `--thinking`
- [ ] Pass through `args` slice as literal trailing arguments
- [ ] Implement `--dry-run`: print shell-safe command string, exit 0
- [ ] Implement `--verbose`: show resolved absolute paths
- [ ] Spawn `pi` via `os/exec.CommandContext` with inherited stdio
- [ ] Write unit tests for argument generation (table-driven)

## MVP Implementation — Phase 4: `pi-launcher validate` (Day 3)

- [ ] Parse YAML with strict unknown-field checking
- [ ] Check every resource `Paths` entry exists (`os.Stat`)
- [ ] Check `systemPrompt` exists if it ends in `.md`
- [ ] Check every `appendSystemPrompt` `.md` entry exists
- [ ] Validate `mode` is one of `interactive`, `print`, `json`, `rpc`
- [ ] Validate `thinking` is one of pi's levels (off, minimal, low, medium, high, xhigh)
- [ ] Validate no conflicting flags (e.g., `noTools: true` AND non-empty `tools`)
- [ ] Return clear error messages with absolute paths attempted
- [ ] Implement `--strict`: treat warnings as errors
- [ ] Write unit tests for validation scenarios

## MVP Implementation — Phase 5: Tests & Docs (Day 4–5)

- [ ] Integration test: mock `pi` script that echoes argv, verify full command generation
- [ ] Add glazed help pages for `run` and `validate` verbs
- [ ] Write README.md with:
  - Installation instructions
  - Two example profiles (`coding.yaml`, `review.yaml`)
  - `pi-launcher run ./profile.yaml --dry-run` example
  - `pi-launcher validate ./profile.yaml` example
- [ ] Add `Makefile` targets: `build`, `test`, `lint`
- [ ] Run `gofmt`, `golangci-lint`
- [ ] Verify `go test ./...` passes
- [ ] Commit with clean history

## Post-MVP (Future Enhancements)

- [ ] Named profiles: `pi-launcher run --name reviewer` resolving `~/.pi/launcher/profiles/`
- [ ] `list` verb: discover and display available profiles
- [ ] `init` verb: create profile from templates (coding, review, minimal)
- [ ] Profile inheritance: `extends: ./base.yaml` with shallow merge
- [ ] Remote profiles: HTTP/HTTPS YAML loading with caching
- [ ] npm/git resource resolution: auto-install packages before launch
- [ ] SDK embedding mode: `--embed` flag for Node.js runtime integration
- [ ] Dynamic YAML tags: `!cmd`, `!file` with opt-in security flags

---
Title: pi-launcher User Guide
Slug: user-guide
Short: Reference guide for YAML profiles, validation, launch plans, and run-time behavior.
Topics:
- pi-launcher
- user-guide
- profiles
- validation
Commands:
- validate
- run
Flags:
- dry-run
- verbose
- pi
- cwd
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

This guide explains how to use `pi-launcher` after the first quickstart. It focuses on the MVP contract: compile one local YAML file into a deterministic `pi` invocation, validate it before execution, and keep all resource paths local and explicit.

The launcher is best understood as a small compiler pipeline:

```text
profile.yaml -> strict parse -> resolve local paths -> validate -> launch plan -> pi process
```

Each stage is deliberately simple. The profile file describes intent, resolution makes file paths absolute, validation reports actionable findings, and the launch plan becomes the argv vector passed to `pi`.

## MVP scope

`pi-launcher` currently supports two user-facing verbs:

- `validate`: parse, resolve, and validate a profile, then emit structured findings.
- `run`: validate a profile, generate a launch plan, and either dry-run or execute `pi`.

The MVP intentionally does not support:

- `extends` or include files
- named profiles stored in a global registry
- npm, git, URL, or package resource loading
- dynamic YAML tags
- `settings.json` generation or merging

This keeps profile behavior inspectable and avoids hidden global state.

## Profile fields

A profile is a YAML object. Unknown fields are rejected during parsing.

```yaml
name: reviewer
provider: umans
model: glm-5.1
thinking: medium

scopedModels:
  - umans/glm-5.1
  - gpt-4o

tools:
  - read
  - grep
excludeTools:
  - ask_question
noTools: false
noBuiltinTools: false

extensions:
  discovery: false
  sources:
    - ./extensions/review-gate.ts
    - npm:pi-provider-umans

skills:
  discovery: true
  paths: []

promptTemplates:
  discovery: true
  paths: []

themes:
  discovery: true
  paths: []

contextFiles: false
systemPrompt: ./prompts/system.md
appendSystemPrompt:
  - ./prompts/guidelines.md
  - "Prefer small, reviewable changes."

mode: print
session:
  noSession: true
  name: review
  dir: ./.pi/sessions

extraArgs:
  - --verbose
```

Important naming details:

- Use `promptTemplates`, not `prompts`.
- Use `extraArgs`, not `args`.
- Use `session.noSession`, not `session.ephemeral`.
- Put `provider`, `model`, and `thinking` at the top level.

## Resource blocks

Resource blocks are used for extensions, skills, prompt templates, and themes:

```yaml
extensions:
  discovery: false
  sources:
    - ./extensions/review-gate.ts
    - npm:pi-provider-umans
```

`discovery: false` disables pi's default discovery for that resource type. If `discovery` is omitted, pi's default behavior is preserved.

`extensions.sources` maps to pi's repeatable `--extension/-e` source flag. Sources can be local extension files/directories, npm specs, git specs, or URLs. Relative local sources are resolved relative to the profile file. Package sources can contain extensions, skills, prompt templates, and themes through their package manifest. For local standalone skills, keep using `skills.paths`; for skills bundled in an npm/git pi package, use `extensions.sources` to load the package.

For `skills`, `promptTemplates`, and `themes`, use `paths`; those pi flags are path-based.

## Prompt text fields

`systemPrompt` can be inline text or a path to a Markdown file. `appendSystemPrompt` accepts a list of inline text values or Markdown file paths. Markdown files are loaded before the launch plan is generated.

This means a profile can keep long instructions in separate local files while still producing a deterministic `--system-prompt` and repeated `--append-system-prompt` argv sequence.

## Validation workflow

Run validation before execution:

```bash
pi-launcher validate ./examples/review.yaml
```

For scripts and CI, use structured output:

```bash
pi-launcher validate ./examples/review.yaml --output json
```

Each finding has these fields:

- `severity`
- `code`
- `field`
- `path`
- `message`

By default, errors fail validation. Warnings are informational unless you pass `--strict`.

## Run and dry-run workflow

Use dry-run to inspect exactly what will be executed:

```bash
pi-launcher run ./examples/review.yaml --dry-run "review this repository"
```

Useful flags:

- `--dry-run`: print the launch plan without spawning `pi`.
- `--verbose`: include verbose dry-run details.
- `--pi`: choose a specific `pi` executable.
- `--cwd`: override the working directory. The default is the profile directory.

When not using `--dry-run`, `run` executes `pi` with inherited stdin, stdout, and stderr. The exit status from `pi` is returned to the caller.

## Argument ordering

The launch plan uses stable ordering so dry-runs and tests are predictable:

1. generated flags from the profile
2. `extraArgs` from the profile, verbatim
3. prompt arguments from the command line

This lets you add escape-hatch flags through `extraArgs` while keeping user prompt text last.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `unknown field` | The profile contains a key outside the MVP schema. | Check the field names and remove unsupported keys. |
| `path_not_found` | A local resource or Markdown prompt file cannot be found. | Remember paths are relative to the YAML file. |
| `noTools` conflicts with `tools` | The profile asks for all tools to be disabled while also selecting specific tools. | Remove either `noTools` or the explicit `tools` list. |
| Dry-run command looks surprising | `extraArgs` and CLI prompt args are appended after generated flags. | Inspect the argv vector section, not only the shell command. |
| Real `pi` is launched during tests | The executable was resolved from the current `PATH`. | Use `--pi` with a mock executable or prepend the mock directory to `PATH`. |

## See Also

- `pi-launcher help getting-started`
- `pi-launcher help validate-command`
- `pi-launcher validate --help`
- `pi-launcher run --help`

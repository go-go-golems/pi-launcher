# pi-launcher

`pi-launcher` launches the [`pi`](https://pi.dev) coding agent from a single local YAML profile.

The MVP is intentionally small:

- one explicit local YAML file per run
- no `extends` / includes
- no npm, git, or URL resource resolution
- no settings.json generation
- no SDK embedding

The launcher compiles a YAML profile into deterministic `pi` CLI arguments.

```text
profile.yaml -> parse -> resolve local paths -> validate -> launch plan -> pi process
```

## Install / build

```bash
go build ./cmd/pi-launcher
```

## Validate a profile

```bash
pi-launcher validate ./examples/review.yaml
pi-launcher validate ./examples/review.yaml --output json
```

A valid profile emits one `ok` row. Invalid profiles emit structured findings with:

- `severity`
- `code`
- `field`
- `path`
- `message`

## Dry-run a launch

```bash
pi-launcher run ./examples/review.yaml --dry-run "review this repository"
```

Dry-run prints:

- executable
- working directory
- argument vector
- shell-safe command

## Run pi

```bash
pi-launcher run ./examples/minimal-print.yaml "Summarize this repository"
```

The `run` command validates the profile first. If validation fails, it prints findings and does not spawn `pi`.

## Mock-pi testing

You can test subprocess handoff without invoking the real `pi` binary:

```bash
tmpdir=$(mktemp -d)
cat > "$tmpdir/pi" <<'SH'
#!/bin/sh
printf '%s\n' "$@" > "$PI_LAUNCHER_TEST_ARGV"
SH
chmod +x "$tmpdir/pi"

PI_LAUNCHER_TEST_ARGV="$tmpdir/argv.txt" \
  PATH="$tmpdir:$PATH" \
  pi-launcher run ./examples/minimal-print.yaml "hello"

cat "$tmpdir/argv.txt"
```

## Profile schema

```yaml
name: reviewer
provider: openai-codex
model: gpt-5.3-codex-spark
thinking: medium

scopedModels:
  - openai-codex/gpt-5.3-codex-spark
  - gpt-4o

tools:
  - read
  - grep
  - find
  - ls

excludeTools:
  - ask_question

extensions:
  discovery: false
  sources:
    - ./extensions/review-gate.ts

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

Relative paths are resolved relative to the YAML file, not the current working directory.

Use `extensions.sources` for all extension sources, including local extension files/directories and pi package sources such as `npm:` or `git:` specs. Sources are passed as repeated `--extension` flags and packages can provide extensions, skills, prompt templates, and themes. Use `skills.paths` for local standalone skill directories.

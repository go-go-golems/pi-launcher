---
Title: Getting Started with pi-launcher
Slug: getting-started
Short: Create, validate, dry-run, and launch your first local pi YAML profile.
Topics:
- pi-launcher
- getting-started
- profiles
Commands:
- validate
- run
Flags:
- dry-run
- output
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

This tutorial walks you through the shortest useful `pi-launcher` workflow: choose a profile, validate it, inspect the generated `pi` command, and then run it. The goal is to make the launcher predictable before it hands control to the interactive `pi` process.

`pi-launcher` intentionally starts from one explicit local YAML file. The MVP does not read named profiles, remote resources, package registries, or `settings.json` overrides. That constraint keeps the first workflow easy to audit.

## Build the binary

Build the command from the repository root:

```bash
go build ./cmd/pi-launcher
```

This creates a `pi-launcher` binary in the current directory when you use `go build -o pi-launcher ./cmd/pi-launcher`, or checks that the command compiles when you run the package build directly.

## Validate the bundled example

Start with the included review profile:

```bash
pi-launcher validate ./examples/review.yaml
```

A valid profile emits one `ok` row. You can ask Glazed for machine-readable output:

```bash
pi-launcher validate ./examples/review.yaml --output json
```

Validation matters because `run` refuses to spawn `pi` when the profile has validation errors. This gives you a safe preflight check for CI and local review.

## Inspect the generated command

Use `run --dry-run` before launching the real agent:

```bash
pi-launcher run ./examples/review.yaml --dry-run "review this repository"
```

Dry-run prints the executable, working directory, argv vector, and shell-safe command. The generated flags come first, `extraArgs` from the profile come next, and prompt arguments from the CLI come last.

## Launch pi

After validation and dry-run look correct, remove `--dry-run`:

```bash
pi-launcher run ./examples/minimal-print.yaml "Summarize this repository"
```

`run` executes `pi` with inherited stdin, stdout, and stderr. That is why `run` is implemented as a normal Cobra command rather than a Glazed row-output command: the launched agent needs to own the terminal.

## Try a tiny profile

Create a file named `quickstart.yaml`:

```yaml
name: quickstart
model: gpt-5.3-codex-spark
mode: print
session:
  noSession: true
```

Then run:

```bash
pi-launcher validate ./quickstart.yaml
pi-launcher run ./quickstart.yaml --dry-run "hello"
```

Relative paths in a profile are resolved relative to the YAML file, not the shell's current working directory.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `unknown field` during validation | The YAML contains a key that is not in the MVP schema. | Check spelling such as `promptTemplates`, `extraArgs`, and `session.noSession`. |
| A resource path is reported missing | Local paths are resolved relative to the profile file. | Move the file next to the profile or update the relative path. |
| `run` does not start `pi` | Validation found errors first. | Run `pi-launcher validate <profile>` and fix the reported findings. |
| The wrong `pi` binary is used | Another `pi` appears earlier in `PATH`. | Use `pi-launcher run <profile> --pi /absolute/path/to/pi`. |

## See Also

- `pi-launcher help user-guide`
- `pi-launcher help validate-command`
- `pi-launcher validate --help`
- `pi-launcher run --help`

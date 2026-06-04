---
Title: Validate Command
Slug: validate-command
Short: Validate a local pi-launcher YAML profile and emit structured findings
Topics:
- pi-launcher
- validate
- profiles
IsTemplate: false
IsTopLevel: true
ShowPerDefault: true
SectionType: GeneralTopic
---

# Validate Command

`pi-launcher validate` checks a single local YAML profile before you launch `pi`.

It performs four checks:

1. Parses YAML with strict known-field validation.
2. Resolves local paths relative to the profile file.
3. Validates enum values such as `mode` and `thinking`.
4. Emits one structured row per finding.

Example:

```bash
pi-launcher validate ./examples/review.yaml
pi-launcher validate ./examples/review.yaml --output json
```

If the profile is valid, the command emits one `ok` row. If the profile has errors, it emits rows with `severity`, `code`, `field`, `path`, and `message`.

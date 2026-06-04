---
Title: How to Write Better Analysis and Design Plans
Ticket: PI-LAUNCHER-001
Status: active
Topics:
    - pi-agent
    - launcher
    - declarative-config
    - glazed
    - yaml
DocType: playbook
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../.pi/agent/skills/glazed-command-authoring/SKILL.md
      Note: Framework-specific design guidance example
    - Path: ../../../../../../../../../../.pi/agent/skills/ticket-research-docmgr-remarkable/SKILL.md
      Note: Research/design workflow reference
    - Path: ttmp/2026/06/04/PI-LAUNCHER-001--declarative-pi-launcher-yaml-based-agent-configuration/design-doc/02-mvp-plan-review-and-implementation-guide.md
      Note: Source critique that informed the playbook
ExternalSources: []
Summary: A short playbook for producing stronger technical analysis and design reports.
LastUpdated: 2026-06-04T12:24:22.106208937-04:00
WhatFor: Use before writing an analysis/design plan for a software task.
WhenToUse: When asked to research, critique, design, or plan an implementation.
---


# How to Write Better Analysis and Design Plans

## Purpose

This is a short playbook for writing a stronger analysis and design document. Use it when someone asks you to research a problem, propose an implementation, or prepare work for another engineer. Your goal is not to create a long checklist. Your goal is to make the problem legible, expose the hard decisions, and give the implementer a path that will actually work.

## The Core Rule

Do not start with files and tasks. Start with concepts and constraints.

A weak plan says:

- create `pkg/foo/foo.go`
- add parser
- add tests

A strong plan says:

- the system is a compiler from input format to output behavior
- these are the stages of that compiler
- these invariants must always hold
- these are the failure cases
- these files exist because each owns one stage

Files are the result of design, not the design itself.

## Step 1: Restate the Problem in One Sentence

Write one sentence that says what the software does, for whom, and at what boundary.

Good example:

> `pi-launcher` reads one local YAML file and compiles it into a deterministic invocation of the `pi` CLI.

This sentence gives you scope. It tells you what is in and out. If a feature does not fit the sentence, it is probably not MVP.

## Step 2: Draw the Pipeline

Most software tasks have a pipeline. Find it.

For a launcher:

```text
YAML file
  -> parsed profile
  -> resolved local paths
  -> validation report
  -> launch plan
  -> subprocess execution
```

For an API:

```text
request
  -> authentication
  -> validation
  -> domain operation
  -> persistence
  -> response
```

For a migration:

```text
old representation
  -> reader
  -> normalizer
  -> new representation
  -> verifier
```

Once you have the pipeline, each package, function, and test has a place.

## Step 3: Identify Invariants

Invariants are facts that should always be true. They matter more than tasks.

Examples:

- relative paths are resolved relative to the YAML file, not the process cwd
- `validate` never launches `pi`
- `run --dry-run` never launches `pi`
- if validation passes, all referenced local resources exist
- argument generation is deterministic and tested

Write invariants before implementation steps. They prevent accidental complexity.

## Step 4: Separate Product Scope from Future Ideas

Make three lists:

### MVP

Only what must exist for the first useful version.

### Explicit non-goals

Things you are intentionally not doing now.

### Future enhancements

Good ideas that should not pollute the first design.

Be ruthless. If you include inheritance, remote downloads, caching, dynamic commands, or plugin systems in MVP, you are probably designing the third version before the first one works.

## Step 5: Research the Right Sources

Pull in sources that answer specific questions. Do not browse randomly.

Use this pattern:

| Question | Source to inspect |
|----------|------------------|
| What does the upstream tool support? | README, CLI reference, docs |
| What APIs exist? | SDK docs, source interfaces, examples |
| How do similar tools work? | Prior-art repos, package examples |
| How is this framework used here? | Nearby repo code, existing commands |
| What can go wrong? | Issues, tests, postmortems |

For each resource, write why you chose it and what it changed in your design. If a source did not change your design, it may not need to be in the report.

## Step 6: Critique Prior Plans Before Extending Them

When reviewing an existing plan, do not just edit it. Ask:

- What did it get right?
- What is vague?
- What is over-scoped?
- What decisions are hidden inside task bullets?
- What will confuse the implementer?
- What should have been known from the docs or repo state?

Then reframe the plan around the actual abstraction. In this ticket, the better abstraction was not "a YAML config tool" but "a compiler from profile to argv."

## Step 7: Design the Data Model Before the File Layout

Define the structs or domain objects first.

Example:

```go
type Profile struct { ... }          // raw YAML
type ResolvedProfile struct { ... }  // absolute paths, loaded prompt text
type ValidationReport struct { ... } // findings
type LaunchPlan struct { ... }       // executable, cwd, argv, env
```

Only after that should you decide files:

```text
pkg/profile/parse.go
pkg/profile/resolve.go
pkg/profile/validate.go
pkg/launch/generate.go
pkg/launch/exec.go
```

Good package layout follows ownership boundaries.

## Step 8: Define Error Behavior

A real implementation guide must say what can fail and how the user sees it.

At minimum, list:

- parse errors
- unknown fields
- invalid enum values
- missing local paths
- conflicting options
- missing executable
- subprocess failure

Good errors include:

- what failed
- which field caused it
- what value was provided
- what values are allowed
- which absolute path was checked

## Step 9: Explain Framework-Specific Choices

If the project uses a framework, explain where the framework fits and where it should not be forced.

Example for Glazed:

- `validate` should be a Glazed row-emitting command because validation findings are structured data
- `run` may be custom Cobra because it hands the terminal to an interactive subprocess

This is better than saying "make every command a Glazed command" without thinking about runtime behavior.

## Step 10: End With an Implementable Guide

A good design document ends with a guide the intern can follow:

1. rename template project
2. define structs
3. parse YAML strictly
4. resolve paths
5. validate profile
6. generate launch plan
7. implement dry-run
8. execute subprocess
9. write tests
10. document examples

Each step should have exit criteria. Example: "this step is done when `validate` reports a missing extension path with an absolute path in the error."

## Exit Criteria for Your Analysis Document

Your analysis/design is good enough when a reviewer can answer:

- What is the system's core abstraction?
- What is explicitly out of scope?
- What are the invariants?
- What are the main failure modes?
- Which docs or code examples informed the design?
- What exact implementation order should an intern follow?
- What tests prove it works?

If those answers are not clear, keep thinking before writing more tasks.

#!/usr/bin/env node
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { basename, dirname, isAbsolute, join, resolve } from "node:path";
import { Command } from "commander";
import yaml from "js-yaml";
import { z } from "zod";

type Callable = { __kind: "cmd" | "file"; value: string };
type Value = string | number | boolean | string[] | Callable | Array<string | Callable> | undefined;
type Profile = Record<string, Value>;

const cmdType = new yaml.Type("!cmd", {
  kind: "scalar",
  construct: (value) => ({ __kind: "cmd", value }) satisfies Callable,
});
const fileType = new yaml.Type("!file", {
  kind: "scalar",
  construct: (value) => ({ __kind: "file", value }) satisfies Callable,
});
const schema = yaml.DEFAULT_SCHEMA.extend([cmdType, fileType]);

const profileSchema = z.record(z.string(), z.unknown()).superRefine((profile, ctx) => {
  for (const [key, value] of Object.entries(profile)) {
    if (value === null || typeof value === "object" && !Array.isArray(value) && !("__kind" in value)) {
      ctx.addIssue({ code: "custom", path: [key], message: "must be a scalar, list, !file, or !cmd" });
    }
  }
});

const repeatable = new Set(["extension", "extensions", "skill", "skills", "prompt-template", "prompt-templates", "theme", "themes", "append-system-prompt"]);
const pluralFlags: Record<string, string> = {
  extensions: "extension",
  skills: "skill",
  "prompt-templates": "prompt-template",
  themes: "theme",
};
const booleanNegations: Record<string, string> = {
  tools: "--no-tools",
  "builtin-tools": "--no-builtin-tools",
  extensions: "--no-extensions",
  skills: "--no-skills",
  "prompt-templates": "--no-prompt-templates",
  themes: "--no-themes",
  "context-files": "--no-context-files",
  session: "--no-session",
};
const booleanFlags = new Set(["print", "continue", "resume", "verbose", "offline"]);
const commaSeparatedFlags = new Set(["tools", "exclude-tools", "models"]);
const defaultDisabledKeys = ["prompt-templates", "themes", "context-files"];

const program = new Command()
  .name("pi-profile")
  .description("Run Pi from a reusable YAML agent profile")
  .argument("[profile]", "profile path, URL, or local name from ~/.pi/agent/agents/<name>.yaml")
  .option("-n, --name <name>", "local named profile")
  .option("--dry-run", "print the generated command instead of executing it")
  .option("--pi <command>", "Pi executable", "pi")
  .allowUnknownOption(true)
  .allowExcessArguments(true)
  .parse(process.argv);

const opts = program.opts<{ name?: string; dryRun?: boolean; pi: string }>();
const profileRef = opts.name ?? program.args[0];
const extraArgs = program.args.slice(profileRef === program.args[0] ? 1 : 0);

try {
  if (!profileRef) throw new Error("missing profile. Pass a path, URL, or --name <name>.");
  const loaded = await loadProfile(profileRef);
  const profile = profileSchema.parse(yaml.load(loaded.text, { schema })) as Profile;
  const args = [...await profileToArgs(profile, loaded.baseDir), ...extraArgs];
  if (opts.dryRun) {
    console.log([opts.pi, ...args].map(shellQuote).join(" "));
    process.exit(0);
  }
  const result = spawnSync(opts.pi, args, { stdio: "inherit" });
  if (result.error) throw result.error;
  process.exit(result.status ?? 1);
} catch (error) {
  console.error(`pi-profile: ${error instanceof Error ? error.message : String(error)}`);
  process.exit(1);
}

async function loadProfile(ref: string): Promise<{ text: string; baseDir: string }> {
  if (/^https?:\/\//.test(ref)) {
    const response = await fetch(ref);
    if (!response.ok) throw new Error(`failed to fetch profile ${ref}: HTTP ${response.status}`);
    return { text: await response.text(), baseDir: ref.slice(0, ref.lastIndexOf("/")) };
  }
  const path = resolvePath(ref.includes("/") || ref.endsWith(".yaml") || ref.endsWith(".yml") ? ref : `~/.pi/agent/agents/${ref}.yaml`);
  if (!existsSync(path)) throw new Error(`profile not found: ${path}`);
  return { text: readFileSync(path, "utf8"), baseDir: dirname(path) };
}

async function profileToArgs(profile: Profile, baseDir: string): Promise<string[]> {
  const args = defaultDisabledKeys
    .filter((key) => !(key in profile))
    .map((key) => booleanNegations[key]);

  for (const [key, raw] of Object.entries(profile)) {
    if (["name", "description", "metadata"].includes(key)) continue;
    if (raw === undefined) continue;
    if (raw === false) {
      const negated = booleanNegations[key];
      if (!negated) throw new Error(`${key}: false is not supported for this Pi flag`);
      args.push(negated);
      continue;
    }
    if (raw === true) {
      if (key in booleanNegations) continue;
      if (!booleanFlags.has(key)) throw new Error(`${key}: true is only valid for boolean Pi flags`);
      args.push(`--${key}`);
      continue;
    }
    const values = Array.isArray(raw) ? raw : [raw];
    if (values.length > 1 && !repeatable.has(key) && !commaSeparatedFlags.has(key)) {
      throw new Error(`${key}: lists are only valid for repeatable or comma-separated Pi flags`);
    }
    const resolvedValues = await Promise.all(values.map((value) => resolveValue(value, key, baseDir)));
    const flagValues = commaSeparatedFlags.has(key) ? [resolvedValues.join(",")] : resolvedValues;
    const flag = pluralFlags[key] ?? key;
    if (key === "skills") args.push("--no-skills");
    if (key === "extensions") args.push("--no-extensions");
    for (const value of flagValues) args.push(`--${flag}`, await materializeResource(flag, value, baseDir));
  }
  return args;
}

async function materializeResource(flag: string, value: string, baseDir: string): Promise<string> {
  if (!["skill", "extension", "prompt-template", "theme"].includes(flag)) return value;
  if (/^https?:\/\//.test(value)) return await downloadResource(flag, value);
  return resolveResourcePath(flag, value, baseDir);
}

async function downloadResource(flag: string, url: string): Promise<string> {
  return await downloadFile(url, flag);
}

async function downloadFile(url: string, label: string): Promise<string> {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`failed to fetch remote ${label} ${url}: HTTP ${response.status}`);
  const dir = mkdtempSync(join(tmpdir(), `pi-profile-${label}-`));
  const file = join(dir, basename(new URL(url).pathname) || `${label}.yaml`);
  writeFileSync(file, await response.text());
  return file;
}

function resolveResourcePath(flag: string, value: string, baseDir: string): string {
  if (!value.includes("/") && !value.includes("\\") && !value.includes(":")) {
    const named = resolveNamedResource(flag, value);
    if (named) return named;
  }
  const path = resolvePath(value, baseDir);
  return existsSync(path) ? path : value;
}

function resolveNamedResource(flag: string, name: string): string | undefined {
  const roots: Record<string, string> = {
    skill: "~/.pi/agent/skills",
    extension: "~/.pi/agent/extensions",
    "prompt-template": "~/.pi/agent/prompt-templates",
    theme: "~/.pi/agent/themes",
  };
  const root = roots[flag];
  if (!root) return undefined;
  const base = resolvePath(`${root}/${name}`);
  const candidates = flag === "extension" ? [base, `${base}.ts`, join(base, "index.ts")] : [base];
  const found = candidates.find(existsSync);
  if (!found && (flag === "skill" || flag === "extension")) throw new Error(`${flag} not found: ${name} (${candidates.join(", ")})`);
  return found;
}

async function resolveValue(value: string | number | boolean | Callable, key: string, baseDir: string): Promise<string> {
  if (typeof value === "number" || typeof value === "boolean") return String(value);
  if (typeof value === "string") return await resolveStringValue(value, key, baseDir);
  if (value.__kind === "cmd") return runCommand(value.value);
  if (value.__kind === "file") return await readText(value.value, baseDir);
  throw new Error("unsupported value");
}

async function resolveStringValue(value: string, key: string, baseDir: string): Promise<string> {
  const promptKeys = new Set(["system-prompt", "append-system-prompt"]);
  if (promptKeys.has(key) && looksLikeMarkdownPath(value)) return renderCommandTemplates(await readText(value, baseDir));
  return renderCommandTemplates(await resolveExistingRelativePath(value, baseDir));
}

async function resolveExistingRelativePath(value: string, baseDir: string): Promise<string> {
  if (/^https?:\/\//.test(value) || isAbsolute(value) || value.startsWith("~/")) return value;
  const url = resolveUrl(value, baseDir);
  if (url && looksLikeFilePath(value)) return await downloadFile(url, "asset");
  const path = resolvePath(value, baseDir);
  return existsSync(path) ? path : value;
}

function looksLikeFilePath(value: string): boolean {
  const trimmed = value.trim();
  if (trimmed.startsWith("./") || trimmed.startsWith("../")) return true;
  return /(^|[/\\])[^\n]+\.(json|ya?ml|mdx?|txt|ts|js)$/i.test(trimmed);
}

function looksLikeMarkdownPath(value: string): boolean {
  return /(^|[/\\])[^\n]+\.mdx?$/i.test(value.trim());
}

function renderCommandTemplates(text: string): string {
  return text.replace(/!`([^`]+)`/g, (_match, command: string) => runCommand(command));
}

async function readText(pathOrUrl: string, baseDir: string): Promise<string> {
  const url = resolveUrl(pathOrUrl, baseDir);
  if (url) {
    const response = await fetch(url);
    if (!response.ok) throw new Error(`failed to fetch ${url}: HTTP ${response.status}`);
    return await response.text();
  }
  return readFileSync(resolvePath(pathOrUrl, baseDir), "utf8");
}

function resolveUrl(pathOrUrl: string, baseDir: string): string | undefined {
  if (/^https?:\/\//.test(pathOrUrl)) return pathOrUrl;
  if (!/^https?:\/\//.test(baseDir)) return undefined;
  return new URL(pathOrUrl, `${baseDir}/`).toString();
}

function runCommand(command: string): string {
  const result = spawnSync(command, { shell: true, encoding: "utf8" });
  if (result.status !== 0) throw new Error(`!cmd failed (${command}): ${result.stderr.trim() || `exit ${result.status}`}`);
  return result.stdout.trimEnd();
}

function resolvePath(path: string, baseDir = process.cwd()): string {
  const expanded = path.startsWith("~/") ? join(homedir(), path.slice(2)) : path;
  return isAbsolute(expanded) ? expanded : resolve(baseDir, expanded);
}

function shellQuote(value: string): string {
  return /^[A-Za-z0-9_./:=,@-]+$/.test(value) ? value : `'${value.replaceAll("'", `'\\''`)}'`;
}

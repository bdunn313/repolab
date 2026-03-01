# A/B Test — Agentic Summary Script

## Status
**DONE** — 2026-02-28

## Summary

Implemented as a pure template addition — no Go codebase changes needed.

- `internal/template/templates/ab-test/scripts/summarize.ts` — TypeScript script (executed with bun) that gathers git context (commit log + diff since merge-base) from both environments, calls the Claude API via `@anthropic-ai/sdk`, and writes a structured markdown judgment to `scratch/summary-<ts>.md`; supports `--repo`, `--model`, `--context`, `--output`, and `--help` flags; includes a token-budget truncation guard at ~80k tokens
- `internal/template/templates/ab-test/package.json` — bun project manifest declaring `@anthropic-ai/sdk ^0.36.0`; `name` field rendered via `{{.LabName}}` at lab creation
- `internal/template/templates/ab-test/mise.toml` — added `[tools]` section with `bun = "latest"`, `ANTHROPIC_MODEL = "claude-sonnet-4-6"` to `[env]`, and `[tasks.summarize]` task running `bun run scripts/summarize.ts`
- `internal/template/template_test.go` — four new tests: `TestAbTestTemplate_SummarizeScriptExists` (file rendered), `TestAbTestTemplate_SummarizeRendersLabName` (template vars substituted, no raw `{{` in output), `TestAbTestTemplate_PackageJsonExists` (package.json rendered with lab name and SDK dep), `TestAbTestTemplate_MiseTomlHasSummarizeTask` (bun tool, ANTHROPIC_MODEL, and summarize task all present)

## Overview

Add `scripts/summarize.ts` to the `ab-test` embedded template — a TypeScript script
(executed with `bun`) that gathers context from both environments, calls the Claude API
via the Anthropic SDK, and writes a structured markdown summary to `scratch/`. The
summary acts as an AI-authored "judge" step: given what each agent produced, which
approach is stronger and why?

This is a pure template addition — no changes to the repolab Go codebase are needed.

---

## Motivation

After running agents and reviewing raw diffs (see `ab-test-comparison-tools.md`), the
user often wants a synthesized opinion: *which approach is better, and why?* The
comparison scripts in the previous spec produce data; this script turns that data into
analysis. It follows the same pattern as the harness — generic enough to work with any
repo, but immediately usable with zero configuration after lab creation.

---

## Runtime Stack

| Concern | Tool | Rationale |
|---------|------|-----------|
| Script runtime | `bun` | Fast, no npm install step, native TypeScript execution |
| Runtime management | `mise` | Consistent with the multi-repo template pattern |
| AI SDK | `@anthropic-ai/sdk` | Official Anthropic SDK for Node/Bun |
| Model | `claude-sonnet-4-6` (default) | Latest capable model; overridable via env var |

`mise` manages the bun version so users don't need bun pre-installed. The ab-test
template's `mise.toml` declares `bun` as a tool and the `summarize` task installs
dependencies (if needed) before running the script.

---

## Files to Add to the ab-test Template

```
internal/template/templates/ab-test/
├── scripts/
│   └── summarize.ts        # agentic summary (this spec)
├── package.json            # bun project manifest with @anthropic-ai/sdk dep
└── mise.toml               # updated: adds bun tool + summarize task
```

---

## `mise.toml` Update

```toml
[tools]
bun = "latest"

[env]
LAB_NAME = "{{.LabName}}"
ANTHROPIC_MODEL = "claude-sonnet-4-6"

# ... existing tasks ...

[tasks.summarize]
description = "Generate an AI comparison summary of env-a vs env-b changes"
run = "bun run scripts/summarize.ts"
```

Bun resolves dependencies from `package.json` on first run without a separate install
step, so `bun run scripts/summarize.ts` works out of the box after `mise install`.

---

## `package.json`

```json
{
  "name": "{{.LabName}}-ab-lab",
  "private": true,
  "scripts": {
    "summarize": "bun run scripts/summarize.ts"
  },
  "dependencies": {
    "@anthropic-ai/sdk": "^0.36.0"
  }
}
```

The `name` field is rendered at lab creation time via `{{.LabName}}` — a harmless
cosmetic touch.

---

## `scripts/summarize.ts`

### Interface

```
Usage: bun run scripts/summarize.ts [OPTIONS]

Options:
  --repo <name>     Target repo (default: first repo found, or all sequentially)
  --model <id>      Claude model ID (default: $ANTHROPIC_MODEL or claude-sonnet-4-6)
  --context <path>  Path to a file whose contents are prepended to the prompt
                    (e.g. a hand-written comparison goal or test spec)
  --output <path>   Write summary to this file (default: scratch/summary-<ts>.md)
  --help            Print help and exit

Environment:
  ANTHROPIC_API_KEY   Required. Standard Anthropic SDK env var.
  ANTHROPIC_MODEL     Override the default model.
```

### Context Gathering

Before calling the API, the script assembles a context bundle for each environment and
repo. It runs git commands via `Bun.spawn` / Node's `child_process.execSync`:

| Context item | Command |
|-------------|---------|
| Commit log (since lab creation) | `git log --oneline <merge-base>..HEAD` |
| Full diff (since lab creation) | `git diff <merge-base>..HEAD` |
| Working tree status | `git status --short` |
| Untracked scratch files | `ls scratch/` filtered to non-summary files |

The merge base is derived the same way as in `diff-envs.sh`:
```
git merge-base <branch-a> <branch-b>
```

Context is capped at a configurable token budget (default: 80 000 tokens estimated by
character count ÷ 4) to avoid hitting context limits. If the diff is large, the script
truncates it with a visible `[truncated ...]` marker rather than silently cutting off.

### Prompt Structure

The script sends a single `user` message containing:

```
You are reviewing an A/B experiment between two AI coding agents.
Both agents were given the same starting codebase and the same prompt.
Your job is to compare their approaches and recommend which is stronger.

Lab: <lab-name>
Repo: <repo-name>
Date: <ISO timestamp>

<if --context file provided: insert its contents here>

---

## Environment A — branch: repolab/<lab>/a/<repo>

### Commits
<git log output>

### Changes (diff from baseline)
<git diff output>

---

## Environment B — branch: repolab/<lab>/b/<repo>

### Commits
<git log output>

### Changes (diff from baseline)
<git diff output>

---

Please provide:
1. **Executive summary** (2–3 sentences): what did each agent do?
2. **Approach comparison**: key architectural / design differences
3. **Strengths and weaknesses** of each approach
4. **Recommendation**: which approach to build on, and why
5. **Suggested next steps** for the winning approach

Format your response as a markdown document suitable for saving as a project artifact.
```

### Output Format

The script writes a markdown file to `scratch/summary-<YYYYMMDD-HHMMSS>.md`:

```markdown
# A/B Summary: <lab-name> — <repo>

Generated: <timestamp>
Model: claude-sonnet-4-6
Branches: repolab/<lab>/a/<repo> vs repolab/<lab>/b/<repo>

## Executive Summary
...

## Approach Comparison
...

## Strengths and Weaknesses
...

## Recommendation
...

## Suggested Next Steps
...

---
*Generated by repolab ab-test summarize script*
```

The Claude API response is written verbatim after a small front-matter header that the
script prepends. This keeps the output clean and easy to review in any markdown viewer.

### Script Structure (annotated)

```typescript
#!/usr/bin/env bun
// scripts/summarize.ts — A/B environment agentic summary
// Rendered at lab creation: lab name and repo list are embedded as constants.

import Anthropic from "@anthropic-ai/sdk";
import { execSync } from "node:child_process";
import { writeFileSync, mkdirSync, existsSync } from "node:fs";
import { join, dirname } from "node:path";

// ── Lab constants (rendered by Go text/template at lab creation) ──────────
const LAB_NAME = "{{.LabName}}";
const REPOS: string[] = [{{range (index .Environments 0).Repos}}"{{.Name}}", {{end}}];
const ENV_A_BRANCH_PREFIX = "repolab/{{.LabName}}/a";
const ENV_B_BRANCH_PREFIX = "repolab/{{.LabName}}/b";

// ── Runtime config ────────────────────────────────────────────────────────
const LAB_DIR = join(import.meta.dir, "..");
const MODEL = process.env.ANTHROPIC_MODEL ?? "claude-sonnet-4-6";
const MAX_DIFF_CHARS = 320_000; // ~80k tokens

// ── Helpers ───────────────────────────────────────────────────────────────
function git(dir: string, ...args: string[]): string {
  try {
    return execSync(`git -C ${JSON.stringify(dir)} ${args.join(" ")}`, {
      encoding: "utf-8",
      stdio: ["ignore", "pipe", "ignore"],
    }).trim();
  } catch {
    return "(no output)";
  }
}

function gatherEnvContext(envName: "a" | "b", repo: string): string {
  const repoDir = join(LAB_DIR, `env-${envName}`, "repos", repo);
  const branchA = git(join(LAB_DIR, "env-a", "repos", repo), "branch", "--show-current");
  const branchB = git(join(LAB_DIR, "env-b", "repos", repo), "branch", "--show-current");
  const mergeBase = git(repoDir, "merge-base", branchA, branchB);
  const log = git(repoDir, "log", "--oneline", `${mergeBase}..HEAD`);
  let diff = git(repoDir, "diff", `${mergeBase}..HEAD`);
  if (diff.length > MAX_DIFF_CHARS) {
    diff = diff.slice(0, MAX_DIFF_CHARS) + "\n[truncated — diff exceeded token budget]";
  }
  return `### Commits\n${log || "(none)"}\n\n### Changes (diff from baseline)\n\`\`\`diff\n${diff || "(no changes)"}\n\`\`\``;
}

// ── Main ──────────────────────────────────────────────────────────────────
async function main() {
  // Parse CLI args (minimalist — no dependency needed for this interface)
  const args = process.argv.slice(2);
  const repo = args[args.indexOf("--repo") + 1] ?? REPOS[0];
  const outputFlag = args[args.indexOf("--output") + 1];
  const contextFile = args[args.indexOf("--context") + 1];
  const model = args[args.indexOf("--model") + 1] ?? MODEL;

  if (!repo) {
    console.error("No repo specified and no repos found in lab.");
    process.exit(1);
  }

  const ts = new Date().toISOString().replace(/[:.]/g, "-").slice(0, 19);
  const outputPath = outputFlag ?? join(LAB_DIR, "scratch", `summary-${ts}.md`);
  mkdirSync(dirname(outputPath), { recursive: true });

  console.log(`Gathering context for repo: ${repo}`);
  const ctxA = gatherEnvContext("a", repo);
  const ctxB = gatherEnvContext("b", repo);

  let extraContext = "";
  if (contextFile && existsSync(contextFile)) {
    extraContext = `\n${Bun.file(contextFile).text()}\n\n---\n`;
  }

  const prompt = buildPrompt({ labName: LAB_NAME, repo, ctxA, ctxB, extraContext });

  console.log(`Calling Claude (${model})...`);
  const client = new Anthropic();
  const message = await client.messages.create({
    model,
    max_tokens: 4096,
    messages: [{ role: "user", content: prompt }],
  });

  const content = message.content[0].type === "text" ? message.content[0].text : "";
  const frontMatter = [
    `# A/B Summary: ${LAB_NAME} — ${repo}`,
    ``,
    `Generated: ${new Date().toISOString()}`,
    `Model: ${model}`,
    `Branches: ${ENV_A_BRANCH_PREFIX}/${repo} vs ${ENV_B_BRANCH_PREFIX}/${repo}`,
    ``,
    `---`,
    ``,
  ].join("\n");

  writeFileSync(outputPath, frontMatter + content + "\n\n---\n*Generated by repolab ab-test summarize*\n");
  console.log(`\nSummary written to: ${outputPath}`);
}

function buildPrompt(opts: {
  labName: string; repo: string;
  ctxA: string; ctxB: string; extraContext: string;
}): string {
  return `You are reviewing an A/B experiment between two AI coding agents. ` +
    `Both agents were given the same starting codebase and the same prompt. ` +
    `Your job is to compare their approaches and recommend which is stronger.\n\n` +
    `Lab: ${opts.labName}\nRepo: ${opts.repo}\nDate: ${new Date().toISOString()}\n` +
    opts.extraContext +
    `\n---\n\n## Environment A\n\n${opts.ctxA}\n\n---\n\n` +
    `## Environment B\n\n${opts.ctxB}\n\n---\n\n` +
    `Please provide:\n` +
    `1. **Executive summary** (2–3 sentences): what did each agent do?\n` +
    `2. **Approach comparison**: key architectural or design differences\n` +
    `3. **Strengths and weaknesses** of each approach\n` +
    `4. **Recommendation**: which approach to build on, and why\n` +
    `5. **Suggested next steps** for the winning approach\n\n` +
    `Format your response as a markdown document suitable for saving as a project artifact.`;
}

main().catch((e) => { console.error(e); process.exit(1); });
```

---

## End-to-End Workflow

```mermaid
flowchart TD
    A[lab created with ab-test template] --> B[mise install\ninstalls bun via mise]
    B --> C[run-agents.sh\nagents make changes in env-a and env-b]
    C --> D{Review options}
    D --> E[comparison scripts\ndiff-envs, compare-logs, compare-tests]
    D --> F[mise run summarize\nbun scripts/summarize.ts]
    E --> G[scratch/diff-*.diff\nscratch/logs-*.txt]
    F --> H[Anthropic API\nclaude-sonnet-4-6]
    H --> I[scratch/summary-*.md\nstructured markdown judgment]
    G --> J{Choose a winner}
    I --> J
    J --> K[git merge winning branch\nback to main]
```

---

## Integration with `--context` Flag

The `--context` flag lets users provide a hand-written evaluation rubric or test spec
that the model uses as a grading criterion. For example:

```markdown
# Evaluation Criteria

We are comparing two auth implementations. Prefer the approach that:
- Uses JWT over sessions (stateless for horizontal scaling)
- Includes refresh token rotation
- Has unit test coverage > 80%
- Does not add new external dependencies
```

```bash
bun run scripts/summarize.ts \
  --repo my-api \
  --context scratch/eval-criteria.md \
  --output scratch/summary-auth.md
```

This transforms the script from a generic diff-summarizer into a targeted evaluation
tool aligned with the team's specific quality criteria.

---

## Implementation Notes

- The script uses `import.meta.dir` (Bun-native) to locate the lab root relative to
  the script file — no `__dirname` shim needed
- `@anthropic-ai/sdk` is compatible with Bun's native `fetch` implementation; no
  additional polyfills are needed
- The `git` helper silences stderr with `stdio: ["ignore", "pipe", "ignore"]` so git
  warnings (detached HEAD, etc.) don't pollute the output
- The truncation guard protects against very large diffs exhausting the model's context
  window; the `[truncated]` marker makes the cutoff visible in the summary
- `package.json` is rendered through `text/template` so `{{.LabName}}` in the `name`
  field is substituted at lab creation; this is purely cosmetic but keeps the manifest
  accurate
- `Bun.file(path).text()` is used for reading the context file because it returns a
  Promise; everything else uses synchronous `node:fs` for simplicity

## Out of Scope

- Multi-turn conversation / iterative refinement with the model
- Streaming the Claude response to the terminal (output is written on completion)
- Support for non-Anthropic models (OpenAI, Gemini) — separate scripts can be added
  later following the same pattern
- Automated scoring or numeric ranking of approaches

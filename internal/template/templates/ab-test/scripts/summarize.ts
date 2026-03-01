#!/usr/bin/env bun
// scripts/summarize.ts — A/B environment agentic summary
// Rendered at lab creation: lab name and repo list are embedded as constants.

import Anthropic from "@anthropic-ai/sdk";
import { execSync } from "node:child_process";
import { writeFileSync, mkdirSync, existsSync, readFileSync } from "node:fs";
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
function getArg(args: string[], flag: string): string | undefined {
  const idx = args.indexOf(flag);
  return idx !== -1 ? args[idx + 1] : undefined;
}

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

function buildPrompt(opts: {
  labName: string;
  repo: string;
  ctxA: string;
  ctxB: string;
  extraContext: string;
}): string {
  return (
    `You are reviewing an A/B experiment between two AI coding agents. ` +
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
    `Format your response as a markdown document suitable for saving as a project artifact.`
  );
}

// ── Main ──────────────────────────────────────────────────────────────────
async function main() {
  const args = process.argv.slice(2);

  if (args.includes("--help") || args.includes("-h")) {
    console.log(`Usage: bun run scripts/summarize.ts [OPTIONS]

Options:
  --repo <name>     Target repo (default: first repo in lab)
  --model <id>      Claude model ID (default: $ANTHROPIC_MODEL or claude-sonnet-4-6)
  --context <path>  Path to a file prepended to the prompt as evaluation criteria
  --output <path>   Write summary to this file (default: scratch/summary-<ts>.md)
  --help            Print this help and exit

Environment:
  ANTHROPIC_API_KEY   Required. Standard Anthropic SDK env var.
  ANTHROPIC_MODEL     Override the default model (current: ${MODEL}).

Repos in this lab: ${REPOS.join(", ") || "(none)"}`);
    process.exit(0);
  }

  const repo = getArg(args, "--repo") ?? REPOS[0];
  const outputFlag = getArg(args, "--output");
  const contextFile = getArg(args, "--context");
  const model = getArg(args, "--model") ?? MODEL;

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
    extraContext = `\n${readFileSync(contextFile, "utf-8")}\n\n---\n`;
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

  writeFileSync(
    outputPath,
    frontMatter + content + "\n\n---\n*Generated by repolab ab-test summarize*\n",
  );
  console.log(`\nSummary written to: ${outputPath}`);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});

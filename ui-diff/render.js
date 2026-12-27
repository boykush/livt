// Writes the stories to compare, once with the livt of each revision.
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");

const git = (...args) => execFileSync("git", args, { cwd: root, encoding: "utf8" }).trim();

export function renderBoth(branch) {
  const base = git("merge-base", branch, "HEAD");
  const work = mkdtempSync(join(tmpdir(), "livt-ui-diff-"));
  const checkout = join(work, "checkout");
  const clean = () => {
    git("worktree", "remove", "--force", checkout);
    rmSync(work, { recursive: true, force: true });
  };
  git("worktree", "add", "--quiet", "--detach", checkout, base);
  try {
    const before = join(work, "before");
    const after = join(work, "after");
    render(checkout, before);
    render(root, after);
    return { base, before, after, clean };
  } catch (error) {
    clean();
    throw error;
  }
}

// Renders the page of each story, as storybook/.storybook/render.js does, with
// the livt whose source is in source.
function render(source, out) {
  execFileSync("go", ["run", "./internal/storybook", "-o", out, "-lang", "ja"], { cwd: source, stdio: ["ignore", "ignore", "inherit"] });
}

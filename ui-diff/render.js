// Writes the pages to compare, once with the livt of each revision.
import { execFileSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dirname, "..");
const inputs = ["opportunities", "discoveries", "stories", "ubiquitous", "design-rules", "automations", "livt.yaml"];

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
    // Both read the livt repository as it is now, so what differs is what livt
    // makes of it. What a change says in the livt repository is the diff
    // preview's to show.
    render(root, root, after);
    let sameContent = true;
    try {
      render(checkout, root, before);
    } catch {
      // The change brings a file the earlier livt cannot read.
      sameContent = false;
      rmSync(before, { recursive: true, force: true });
      render(checkout, checkout, before);
    }
    return { base, before, after, sameContent, clean };
  } catch (error) {
    clean();
    throw error;
  }
}

// Renders the livt repository in content, and the component states Storybook
// shows, with the livt whose source is in source.
function render(source, content, out) {
  const stdio = ["ignore", "ignore", "inherit"];
  // A copy outside git, and a livt built without its revision, so that no page
  // names a revision and differs by that alone.
  const copy = join(out, "content");
  mkdirSync(copy, { recursive: true });
  for (const input of inputs) {
    if (existsSync(join(content, input))) cpSync(join(content, input), join(copy, input), { recursive: true });
  }
  const livt = join(out, "livt");
  execFileSync("go", ["build", "-buildvcs=false", "-o", livt, "."], { cwd: source, stdio });
  execFileSync(livt, ["build", "-o", join(out, "pages", "site")], { cwd: copy, stdio });
  if (existsSync(join(source, "internal/storybook"))) {
    execFileSync("go", ["run", "./internal/storybook", "-o", join(out, "pages", "storybook"), "-lang", "ja"], { cwd: source, stdio });
  }
}

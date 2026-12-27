// Shows how a change alters the look of livt's components: draws Storybook's
// stories with the livt of two revisions, and puts a picture of each that looks
// different beside the one it had before.
//
//   node ui-diff.js [base]    from where HEAD left base (origin/main) to the working tree
//
// Writes out/index.html, the whole report, and out/comment.md, the part of it
// that fits a pull request comment. There is no comment.md when nothing changed.
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { compare } from "./compare.js";
import { renderBoth } from "./render.js";
import { comment, report, summary } from "./report.js";

const out = resolve(import.meta.dirname, "out");
rmSync(out, { recursive: true, force: true });
mkdirSync(join(out, "img"), { recursive: true });

const rendered = renderBoth(process.argv[2] ?? "origin/main");
try {
  const result = { ...rendered, ...(await compare(rendered.before, rendered.after, join(out, "img"))) };
  writeFileSync(join(out, "index.html"), report(result));
  const { changed, added, removed } = result;
  if (changed.length + added.length + removed.length > 0) writeFileSync(join(out, "comment.md"), comment(result));
  console.log(`${summary(result)}: ${join(out, "index.html")}`);
} finally {
  rendered.clean();
}

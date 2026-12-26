// Writes what compare.js found, as a page and as a pull request comment.

// How many pages a comment pictures. The report has them all.
const inComment = 6;

const escape = (text) => text.replace(/[&<>"]/g, (c) => `&#${c.charCodeAt(0)};`);
const pages = (n) => `${n} page${n === 1 ? "" : "s"}`;

const count = (kinds) => kinds.reduce((sum, { alike }) => sum + 1 + alike.length, 0);

export function summary({ changed, added, removed }) {
  const parts = [`${pages(count(changed))} ${count(changed) === 1 ? "looks" : "look"} different`];
  if (added.length > 0) parts.push(`${count(added)} new`);
  if (removed.length > 0) parts.push(`${removed.length} gone`);
  return parts.join(", ");
}

const otherContent = "The livt of the base cannot read this branch's livt repository, so each side renders its own, and what the two say differs too.";

// {{report}} and {{images}} stand for addresses known once the report is
// published.
export function comment(result) {
  const { base, changed, added, removed, sameContent } = result;
  const lines = [`**[UI diff]({{report}}/index.html)**: ${summary(result)}, from ${base}.`, ""];
  if (!sameContent) lines.push(otherContent, "");

  const shown = [...changed, ...added];
  for (const { path, shots, alike } of shown.slice(0, inComment)) {
    const { screen, before, after } = shots[0];
    const image = (side, file) => `<img src="{{images}}/${encodeURI(file)}" alt="${escape(`${path}, ${side}`)}">`;
    const notes = [];
    if (!before) notes.push("new");
    if (screen === "narrow") notes.push("on a narrow screen only");
    if (alike.length > 0) notes.push(`and ${alike.length} more like it`);
    lines.push(`<details open><summary>${[`<code>${escape(path)}</code>`, ...notes].join(", ")}</summary>`, "");
    if (before) lines.push("| Before | After |", "| --- | --- |", `| ${image("before", before)} | ${image("after", after)} |`);
    else lines.push(image("after", after));
    lines.push("", "</details>", "");
  }
  if (shown.length > inComment) lines.push(`${shown.length - inComment} more are pictured in [the report]({{report}}/index.html).`, "");
  if (removed.length > 0) lines.push(`Gone: ${removed.map((path) => `\`${path}\``).join(", ")}`, "");
  return lines.join("\n");
}

export function report(result) {
  const { base, changed, added, removed, sameContent } = result;
  const figure = (caption, ...files) =>
    `<figure><figcaption>${caption}</figcaption><a href="${encodeURI(files[0])}">${files.map((file) => `<img loading="lazy" src="${encodeURI(file)}" alt="">`).join("")}</a></figure>`;
  const shot = ({ screen, before, after, cut }) => `<h3>${screen} screen</h3>
<div class="shot">${before ? figure("Before", before) : ""}${figure("After", after)}${before ? figure("What differs", before, after) : ""}</div>
${cut ? "<p>The page goes on below what is pictured.</p>" : ""}`;
  const section = ({ path, shots, alike }) => `<section>
<h2>${escape(path)}</h2>
${shots.map(shot).join("\n")}
${alike.length > 0 ? `<details><summary>${alike.length} more like it</summary>${list(alike)}</details>` : ""}
</section>`;
  const list = (paths) => `<ul>${paths.map((path) => `<li>${escape(path)}</li>`).join("")}</ul>`;
  const part = (title, html) => (html ? `<h1>${title}</h1>\n${html}` : "");
  return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>UI diff</title>
<style>
body { font: 16px/1.5 system-ui, sans-serif; margin: 2rem; color: #1f2937; }
section { border-top: 1px solid #d1d5db; margin-top: 2rem; }
h2 { font-size: 1.1rem; overflow-wrap: anywhere; }
h3 { font-size: .9rem; font-weight: 600; }
.shot { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 1rem; align-items: start; }
figure { margin: 0; }
figure a { display: block; position: relative; isolation: isolate; border: 1px solid #d1d5db; }
img { display: block; width: 100%; }
/* One picture over the other, leaving black what the two share. */
img + img { position: absolute; top: 0; mix-blend-mode: difference; }
</style>
</head>
<body>
<h1>UI diff</h1>
<p>${summary(result)}, from ${escape(base)}.${sameContent ? "" : ` ${otherContent}`}</p>
${changed.map(section).join("\n")}
${part("New", added.map(section).join("\n"))}
${part("Gone", removed.length > 0 ? list(removed) : "")}
</body>
</html>
`;
}

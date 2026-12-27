// Writes what compare.js found, as a page and as a pull request comment.

// How many stories a comment pictures. The report has them all.
const inComment = 6;

const escape = (text) => text.replace(/[&<>"]/g, (c) => `&#${c.charCodeAt(0)};`);

export function summary({ changed, added, removed }) {
  const parts = [`${changed.length} ${changed.length === 1 ? "story looks" : "stories look"} different`];
  if (added.length > 0) parts.push(`${added.length} new`);
  if (removed.length > 0) parts.push(`${removed.length} gone`);
  return parts.join(", ");
}

// {{report}} and {{images}} stand for addresses known once the report is
// published.
export function comment(result) {
  const { base, changed, added, removed } = result;
  const lines = [`**[UI diff]({{report}}/index.html)**: ${summary(result)}, from ${base}.`, ""];

  const shown = [...changed, ...added];
  for (const { story, shots } of shown.slice(0, inComment)) {
    const { screen, before, after } = shots[0];
    const image = (side, { file, width }) => `<img src="{{images}}/${encodeURI(file)}" width="${width}" alt="${escape(`${story}, ${side}`)}">`;
    const notes = [];
    if (!before) notes.push("new");
    if (screen === "narrow") notes.push("on a narrow screen only");
    lines.push(`<details open><summary>${[`<code>${escape(story)}</code>`, ...notes].join(", ")}</summary>`, "");
    if (before) lines.push("| Before | After |", "| --- | --- |", `| ${image("before", before)} | ${image("after", after)} |`);
    else lines.push(image("after", after));
    lines.push("", "</details>", "");
  }
  if (shown.length > inComment) lines.push(`${shown.length - inComment} more are pictured in [the report]({{report}}/index.html).`, "");
  if (removed.length > 0) lines.push(`Gone: ${removed.map((story) => `\`${story}\``).join(", ")}`, "");
  return lines.join("\n");
}

export function report(result) {
  const { base, changed, added, removed } = result;
  const figure = (caption, { file }) =>
    `<figure>${caption ? `<figcaption>${caption}</figcaption>` : ""}<a href="${encodeURI(file)}"><img loading="lazy" src="${encodeURI(file)}" alt=""></a></figure>`;
  // A story as it is on both screens has one picture, and no screen to tell.
  const shot = ({ screen, before, after }, _index, shots) => `${shots.length > 1 || screen === "narrow" ? `<h3>${screen} screen</h3>` : ""}
<div class="shot">${before ? figure("Before", before) + figure("After", after) : figure("", after)}</div>`;
  const section = ({ story, shots }) => `<section>
<h2>${escape(story)}</h2>
${shots.map(shot).join("\n")}
</section>`;
  const part = (title, html) => (html ? `<h1>${title}</h1>\n${html}` : "");
  return `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>UI diff</title>
<style>
body { font: 16px/1.5 system-ui, sans-serif; margin: 2rem; color: #1f2937; }
section { border-top: 1px solid #d1d5db; margin-top: 1.5rem; }
h2 { font-size: 1.1rem; overflow-wrap: anywhere; }
h3 { font-size: .9rem; font-weight: 600; }
.shot { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; align-items: start; }
figure { margin: 0; }
img { display: block; max-width: 100%; border: 1px solid #d1d5db; box-sizing: border-box; }
</style>
</head>
<body>
<h1>UI diff</h1>
<p>${summary(result)}, from ${escape(base)}.</p>
${changed.map(section).join("\n")}
${part("New", added.map(section).join("\n"))}
${part("Gone", removed.length > 0 ? `<ul>${removed.map((story) => `<li>${escape(story)}</li>`).join("")}</ul>` : "")}
</body>
</html>
`;
}

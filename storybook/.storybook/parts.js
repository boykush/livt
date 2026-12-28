// The parts of the site a Foundations page shows its material on, as markup for
// Sample. Each repeats the class names of the template named beside it, but is only a
// likeness: a component's own page runs the template itself.

// The colour of each kind: its sticky, its row in a list, and its small mark. text is
// the size and weight on the sticky, where they are not text-sm alone.
export const kinds = {
  opportunity: { name: "オポチュニティ", sticky: "bg-orange-100 border-orange-400", mark: "bg-orange-400" },
  storyMap: { name: "ユーザーストーリーマップ", sticky: "bg-purple-100 border-purple-400", mark: "bg-purple-400" },
  step: { name: "ユーザータスク", sticky: "bg-blue-100 border-blue-400", text: "text-sm font-semibold" },
  story: { name: "ストーリー", sticky: "bg-yellow-100 border-yellow-400", row: "border-l-yellow-400", mark: "bg-yellow-400" },
  rule: { name: "ルール", sticky: "bg-blue-100 border-blue-400", text: "text-base font-semibold", row: "border-l-blue-400", mark: "bg-blue-400" },
  provisionalRule: { name: "仮ルール", sticky: "bg-sky-50 border-sky-300", text: "text-base font-semibold", row: "border-l-sky-300", mark: "bg-sky-300" },
  example: { name: "具体例", sticky: "bg-green-100 border-green-400", row: "border-l-green-400", mark: "bg-green-400" },
  question: { name: "疑問点", sticky: "bg-red-100 border-red-400", row: "border-l-red-400", mark: "bg-red-400" },
  term: { name: "ユビキタス言語", sticky: "bg-pink-100 border-pink-400", mark: "bg-pink-400" },
  designRule: { name: "デザインルール", sticky: "bg-teal-50 border-teal-400", row: "border-l-teal-400", mark: "bg-teal-400" },
};

// The kinds a livt URI names, in the order Colour shows them.
export const resources = ["opportunity", "storyMap", "story", "rule", "provisionalRule", "example", "question", "term", "designRule"];

// _sticky.html, _story_card.html, _resource_link.html
export const sticky = (kind, text = kinds[kind].name, look = "") =>
  `<div class="w-[180px] ${kinds[kind].sticky} border-l-4 p-3 rounded shadow ${kinds[kind].text ?? "text-sm"} text-gray-800 ${look}">${text}</div>`;

// _list_item.html, tasks.html
export const row = (kind, text = kinds[kind].name, look = "") =>
  `<div class="bg-white rounded-lg border border-gray-200 border-l-4 ${kinds[kind].row} px-5 py-4 text-base font-medium text-gray-900 ${look}">${text}</div>`;

export const mark = (kind) => `<span class="inline-block shrink-0 w-2.5 h-2.5 rounded-sm ${kinds[kind].mark}"></span>`;

// opportunities.html
export const opportunityCard = (name = kinds.opportunity.name) => `
<div class="rounded-xl border border-orange-200 bg-white shadow-sm overflow-hidden">
  <div class="flex items-center gap-2 px-4 py-2.5 border-b border-orange-100 bg-orange-50">${mark("opportunity")}<span class="text-sm font-semibold text-orange-900">${name}</span><span class="ml-auto text-orange-400 text-sm">&rarr;</span></div>
  <div class="px-4 py-3 text-sm text-gray-700">注文したあとに予定が変わった人が、店に電話をかけている。</div>
</div>`;

// _sidebar.html. The boards and the tasks have a mark only when given one.
export const menu = (extra = "") => {
  const entry = (text, dot) => `<div class="flex items-center gap-2.5 px-3 py-2">${dot}${text}</div>`;
  const extraMark = extra ? `<span class="inline-block w-2.5 h-2.5 rounded-sm ${extra}"></span>` : "";
  return `
<div class="w-60 bg-white border border-gray-200 px-3 py-3 text-sm text-gray-600">
  ${entry("ボード", extraMark)}
  <div class="border-t border-gray-200 mx-3 my-2"></div>
  ${entry("オポチュニティ", mark("opportunity"))}${entry("ストーリー", mark("story"))}${entry("ユビキタス言語", mark("term"))}
  <div class="border-t border-gray-200 mx-3 my-2"></div>
  ${entry("タスク", extraMark)}
</div>`;
};

// diff.html
const statuses = {
  added: ["追加", "bg-green-100 text-green-800"],
  changed: ["変更", "bg-amber-100 text-amber-800"],
  withdrawn: ["廃止", "bg-red-100 text-red-800"],
};
export const status = (became) =>
  `<span class="shrink-0 text-[11px] font-semibold rounded px-1.5 py-0.5 ${statuses[became][1]}">${statuses[became][0]}</span>`;

// diff.html: one change, as it was and as it is.
export const change = (became, before, after) => {
  const side = (label, html) => `
    <div class="bg-white border border-gray-200 rounded-lg p-4"><div class="mb-3 text-xs font-semibold text-gray-600">${label}</div>${html || `<div class="border border-dashed border-gray-300 rounded px-3 py-3 text-sm text-gray-500">なし</div>`}</div>`;
  return `
<div>
  <div class="mb-3">${status(became)}</div>
  <div class="grid grid-cols-2 gap-5 items-start">${side("変更前", before)}${side("変更後", after)}</div>
</div>`;
};

// _icons.html
const iconTest = `<svg width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="shrink-0"><path d="M9.5 1.75H4.25a1 1 0 0 0-1 1v10.5a1 1 0 0 0 1 1h7.5a1 1 0 0 0 1-1V4.5Z"/><path d="M9.5 1.75V4.5h3.25"/><path d="M6.6 7.3v4.4L10.2 9.5Z" fill="currentColor"/></svg>`;

// _automation_chip.html
export const testChip = `<span class="inline-flex items-center gap-1 rounded-sm px-1 bg-violet-100 text-violet-700 ring-1 ring-inset ring-violet-200 font-mono text-[10px] font-normal">${iconTest}order_test.go:12</span>`;

// What to do beside what to avoid.
export const compare = (right, wrong) => {
  const side = (sign, face, { text, html }) =>
    `<div><div class="mb-3 flex gap-2 text-sm font-semibold text-gray-800"><span class="${face}">${sign}</span>${text}</div>${html}</div>`;
  return `<div class="grid grid-cols-2 gap-x-8 mb-8 last:mb-0">${side("○", "text-gray-500", right)}${side("避ける", "text-gray-500", wrong)}</div>`;
};

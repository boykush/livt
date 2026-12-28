// The parts of the site the Foundations pages show their materials on, as markup
// for Sample. Each repeats the class names of the template named beside it, but is
// only a likeness: a component's own page runs the template itself.

// The colour of each kind: its sticky, its row in a list, and its small mark. text is
// the size and weight on the sticky, where they are not text-sm alone.
export const kinds = {
  opportunity: { name: "オポチュニティ", sticky: "bg-orange-100 border-orange-400", mark: "bg-orange-400" },
  storyMap: { name: "ユーザーストーリーマップ", sticky: "bg-purple-100 border-purple-400", mark: "bg-purple-400" },
  activity: { name: "アクティビティ", sticky: "bg-indigo-100 border-indigo-400", text: "text-base font-semibold" },
  step: { name: "ユーザータスク", sticky: "bg-blue-100 border-blue-400", text: "text-sm font-semibold" },
  story: { name: "ストーリー", sticky: "bg-yellow-100 border-yellow-400", row: "border-l-yellow-400", mark: "bg-yellow-400" },
  rule: { name: "ルール", sticky: "bg-blue-100 border-blue-400", text: "text-base font-semibold", row: "border-l-blue-400", mark: "bg-blue-400" },
  provisionalRule: { name: "仮ルール", sticky: "bg-sky-50 border-sky-300", text: "text-base font-semibold", row: "border-l-sky-300", mark: "bg-sky-300" },
  example: { name: "具体例", sticky: "bg-green-100 border-green-400", row: "border-l-green-400", mark: "bg-green-400" },
  question: { name: "疑問点", sticky: "bg-red-100 border-red-400", row: "border-l-red-400", mark: "bg-red-400" },
  term: { name: "ユビキタス言語", sticky: "bg-pink-100 border-pink-400", mark: "bg-pink-400" },
  designRule: { name: "デザインルール", sticky: "bg-teal-50 border-teal-400", row: "border-l-teal-400", mark: "bg-teal-400" },
  domainRule: { name: "ドメインルール", sticky: "bg-slate-100 border-slate-400", row: "border-l-slate-400", mark: "bg-slate-400" },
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

// board.html, _page_heading.html
export const boardFrame = (html, name = "注文を取り消す", look = "") => `
<div>
  <div class="mb-1.5 text-sm font-semibold text-gray-700">${name}</div>
  <div class="w-max max-w-full bg-white p-5 ${look}" style="border:1px solid #d1d5db;border-radius:2px">${html}</div>
</div>`;

export const board = (html, look = "") => `<div class="relative bg-gray-100 p-6 ${look}">${html}</div>`;

// _sidebar.html and the header of a list page
export const listPage = (html, { title = "ストーリー", look = "" } = {}) => `
<div class="relative flex border border-gray-200 bg-gray-50 ${look}">
  <div class="w-40 shrink-0 bg-white border-r border-gray-200 p-3 text-xs text-gray-600">
    <div class="px-2 pb-3 text-base font-bold text-gray-900 tracking-tight">livt</div>
    <div class="px-2 py-1.5">ボード</div>
    <div class="flex items-center gap-2 px-2 py-1.5">${mark("opportunity")}オポチュニティ</div>
    <div class="flex items-center gap-2 px-2 py-1.5 rounded-lg bg-yellow-50 text-yellow-900 font-medium">${mark("story")}ストーリー</div>
    <div class="flex items-center gap-2 px-2 py-1.5">${mark("term")}ユビキタス言語</div>
  </div>
  <div class="flex-1 min-w-0">
    <div class="bg-white border-b border-gray-200 px-6 py-3 text-lg font-semibold text-gray-800">${title}</div>
    <div class="px-6 py-5">${html}</div>
  </div>
</div>`;

// _filter.html
export const chips = `
<div class="flex items-center gap-2 text-xs">
  <span class="mr-1 font-semibold text-gray-400">オポチュニティ</span>
  <span class="rounded-full border px-3 py-1 text-white bg-orange-600 border-orange-600">すべて</span>
  <span class="rounded-full border px-3 py-1 text-orange-700 bg-orange-50 border-orange-200">onboarding</span>
</div>`;

// _resource_link.html
export const button = (text = "オポチュニティ") =>
  `<span class="inline-flex items-center gap-1.5 text-sm font-medium px-4 py-2 rounded-lg border bg-orange-50 text-orange-700 border-orange-200"><span>${text}</span><span>&rarr;</span></span>`;

// _page_heading.html
export const pageSubject = (name = "注文を取り消したい") => `
<div class="border-l-4 rounded shadow px-5 py-4 ${kinds.story.sticky}">
  <div class="text-2xl font-bold leading-snug text-yellow-900">${name}</div>
  <div class="mt-2 font-mono text-xs text-yellow-800">cancel-an-order</div>
</div>`;

// board.html
export const legendPanel = `
<div class="w-max bg-white border border-gray-300 rounded-lg shadow-lg px-4 pt-4">
  <div class="flex items-center gap-4 text-xs text-gray-500 mb-4">
    ${["story", "rule", "example", "question"]
      .map((kind) => `<span class="flex items-center gap-1"><span class="inline-block w-3 h-3 ${kinds[kind].sticky} border-l-2 rounded-sm"></span>${kinds[kind].name}</span>`)
      .join("")}
  </div>
</div>`;

export const boardWithLegend = `
<div class="relative h-64 overflow-hidden bg-gray-100">
  <div class="bg-white border-b border-gray-200 px-6 py-3 flex items-center text-sm text-gray-600"><span class="text-xl font-bold text-gray-900 tracking-tight">livt</span><span class="ml-auto">&#9662; 凡例</span></div>
  <div class="absolute right-6 top-11 z-10">${legendPanel}</div>
  <div class="p-6">${boardFrame(`<div class="flex gap-4">${sticky("rule")}${sticky("rule")}${sticky("question")}</div>`)}</div>
</div>`;

// _board_tile.html
export const boardTile = (look = "border-gray-300") => `
<div class="w-56">
  <div class="border rounded-lg bg-gray-100 h-28 p-4 flex gap-2 ${look}">
    <div class="flex-1 bg-white border border-gray-300 p-2"><div class="w-6 h-4 ${kinds.story.sticky} border-l-2"></div></div>
    <div class="flex-1 bg-white border border-gray-300 p-2"><div class="w-6 h-4 ${kinds.rule.sticky} border-l-2"></div></div>
  </div>
  <span class="block mt-2.5 text-[15px] font-semibold text-gray-900">注文</span>
</div>`;

// _search.html
const lens = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" class="shrink-0"><circle cx="7" cy="7" r="4.75"/><path d="M10.6 10.6 14 14"/></svg>`;
const cross = `<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" class="shrink-0"><path d="M3.5 3.5l9 9M12.5 3.5l-9 9"/></svg>`;

export const searchButton = `
<span class="inline-flex w-52 items-center gap-2.5 h-9 pl-3 pr-2.5 border border-gray-300 rounded-lg bg-white text-sm text-gray-600">${lens}検索<kbd class="ml-auto border border-gray-300 rounded px-1.5 text-[11px] leading-4 font-sans">⌘K</kbd></span>`;

export const searchWindow = `
<div class="w-[26rem] overflow-hidden rounded-xl bg-white text-gray-900 shadow-2xl">
  <div class="flex items-center gap-3 h-[60px] px-4 text-gray-500">${lens}<span class="flex-1 text-base text-gray-900">取り消し</span>${cross}</div>
  <div class="border-t border-gray-200 p-2">
    <div class="rounded-lg px-3 py-2 bg-gray-100"><span class="flex items-center gap-1.5 text-xs text-yellow-800">${mark("story")}ストーリー</span><span class="block text-[15px] leading-6 font-medium">注文を取り消したい</span></div>
    <div class="rounded-lg px-3 py-2"><span class="flex items-center gap-1.5 text-xs text-blue-700">${mark("rule")}ルール</span><span class="block text-[15px] leading-6 font-medium">発送前なら取り消しできる</span></div>
  </div>
  <div class="border-t border-gray-200 bg-gray-50 px-4 py-2 text-xs text-gray-600">Esc 閉じる</div>
</div>`;

export const pageWithSearch = `
<div class="relative overflow-hidden">
  ${listPage(`<div class="space-y-3">${row("story", "注文を取り消したい")}${row("story", "届け先を変えたい")}${row("story", "注文の履歴を見たい")}</div>`, { look: "h-80" })}
  <div class="absolute inset-0 bg-gray-900/35"></div>
  <div class="absolute inset-x-0 top-6 flex justify-center">${searchWindow}</div>
</div>`;

const icon = (size, stroke, paths) =>
  `<svg width="${size}" height="${size}" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="${stroke}" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" class="shrink-0">${paths}</svg>`;

// _icons.html
export const icons = {
  test: icon(12, 1.5, '<path d="M9.5 1.75H4.25a1 1 0 0 0-1 1v10.5a1 1 0 0 0 1 1h7.5a1 1 0 0 0 1-1V4.5Z"/><path d="M9.5 1.75V4.5h3.25"/><path d="M6.6 7.3v4.4L10.2 9.5Z" fill="currentColor"/>'),
  issue: icon(12, 1.5, '<circle cx="8" cy="8" r="6.1"/><circle cx="8" cy="8" r="1.4" fill="currentColor" stroke="none"/>'),
  page: icon(14, 1.5, '<rect x="1.75" y="2.5" width="12.5" height="11" rx="1.5"/><path d="M1.75 5.75h12.5M4.5 8.5h5M4.5 11h3"/>'),
};

// _automation_chip.html
export const testChip = `<span class="inline-flex items-center gap-1 rounded-sm px-1 bg-violet-100 text-violet-700 ring-1 ring-inset ring-violet-200 font-mono text-[10px] font-normal">${icons.test}order_test.go:12</span>`;
export const issueChip = `<span class="inline-flex items-center gap-1 rounded-sm px-1 border border-dashed border-current text-gray-500 font-mono text-[10px] font-normal">${icons.issue}shop#34</span>`;

// Examples one under another: where it is on the site and the class names at the
// left, the part itself at the right.
export const examples = (...rows) => `
<div class="grid grid-cols-[12rem_minmax(0,1fr)] gap-x-6 gap-y-8 items-start">
  ${rows
    .map(
      ({ where, values = [], html }) => `
  <div>
    <div class="text-sm font-semibold text-gray-800">${where}</div>
    ${[values].flat().map((value) => `<code class="block mt-1 text-xs font-mono text-gray-500">${value}</code>`).join("")}
  </div>
  <div class="min-w-0">${html}</div>`,
    )
    .join("")}
</div>`;

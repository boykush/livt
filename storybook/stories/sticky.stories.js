// One sticky of a board, for each kind of livt resource read on the board itself.
// A sticky with a mark that opens its page is in page-link.stories.js, and one that
// moves the board in sticky-link.stories.js.
// The pages are written from the site's own templates
// (internal/builder/components_resource.go), where the states are listed.
export default { title: "Components/Sticky" };

export const Rule = { name: "ルール", args: { page: "sticky/rule.html" } };
export const ProposedRule = { name: "仮ルール", args: { page: "sticky/proposed-rule.html" } };
export const Example = { name: "具体例", args: { page: "sticky/example.html" } };
export const Question = { name: "疑問点", args: { page: "sticky/question.html" } };
export const Terms = { name: "用語", args: { page: "sticky/terms.html" } };
export const UndefinedTerm = { name: "用語集にない用語", args: { page: "sticky/undefined-term.html" } };
export const OpenedByURL = { name: "URLで直接開いた", args: { page: "sticky/opened-by-url.html#rule-R-01" } };

// One sticky of a board, for each kind of livt resource read on the board itself.
// A sticky that leads to another page is in resource-link.stories.js.
// The pages are written from the site's own templates
// (internal/builder/components_resource.go), where the states are listed.
export default { title: "Components/Sticky" };

export const Rule = { name: "ルール", args: { page: "sticky/rule.html" } };
export const ProposedRule = { name: "提案中のルール", args: { page: "sticky/proposed-rule.html" } };
export const Example = { name: "具体例", args: { page: "sticky/example.html" } };
export const Question = { name: "疑問点", args: { page: "sticky/question.html" } };
export const Terms = { name: "用語", args: { page: "sticky/terms.html" } };
export const UndefinedTerm = { name: "用語集にない用語", args: { page: "sticky/undefined-term.html" } };
export const DesignRule = { name: "デザインルール", args: { page: "sticky/design-rule.html" } };
export const DomainRule = { name: "ドメインルール", args: { page: "sticky/domain-rule.html" } };

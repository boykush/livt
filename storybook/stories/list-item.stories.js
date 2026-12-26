// One item of a list, for each kind of livt resource.
// The pages are written from the site's own templates
// (internal/builder/components_resource.go), where the states are listed.
export default { title: "Components/List item" };

export const Story = { name: "ストーリー", args: { page: "list-item/story.html" } };
export const RuleWithExamples = { name: "実例マッピングのルール", args: { page: "list-item/rule-with-examples.html" } };
export const OpenQuestion = { name: "タスクの疑問点", args: { page: "list-item/open-question.html" } };
export const ProposedRule = { name: "タスクの提案中のルール", args: { page: "list-item/proposed-rule.html" } };
export const UnautomatedRule = { name: "タスクの未自動化のルール", args: { page: "list-item/unautomated-rule.html" } };
export const DesignRule = { name: "デザインルール", args: { page: "list-item/design-rule.html" } };
export const DomainRule = { name: "ドメインルール", args: { page: "list-item/domain-rule.html" } };

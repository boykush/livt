// The livt resources that changed, one picked from the list and compared. The
// pages are written from the site's own templates
// (internal/builder/components_diff.go), where the states are listed.
export default { title: "Diff components/Resource diff" };

export const SeveralResources = { name: "いくつかのlivtリソースが変わった", args: { page: "resource-diff/several-resources.html" } };
export const InAPullRequest = { name: "PRのレビューで開いている", args: { page: "resource-diff/in-a-pull-request.html" } };
export const ACanvas = { name: "オポチュニティキャンバスが変わった", args: { page: "resource-diff/a-canvas.html" } };
export const AStoryMap = { name: "ユーザーストーリーマップが変わった", args: { page: "resource-diff/a-story-map.html" } };
export const AProvisionalRuleAgreed = { name: "仮ルールが合意された", args: { page: "resource-diff/a-provisional-rule-agreed.html" } };

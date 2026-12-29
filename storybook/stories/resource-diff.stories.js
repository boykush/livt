// The livt resources that changed, one picked from the list and compared. The
// pages are written from the site's own templates
// (internal/builder/components_diff.go), where the states are listed.
export default { title: "Diff components/Resource diff" };

export const SeveralResources = { name: "いくつかのlivtリソースが変わった", args: { page: "resource-diff/several-resources.html" } };
export const InAPullRequest = { name: "PRのレビューで開いている", args: { page: "resource-diff/in-a-pull-request.html" } };

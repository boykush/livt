// The Markdown body of a livt resource on the two sides of a diff. The pages are
// written from the site's own templates (internal/builder/components_body.go),
// where the states are listed.
export default { title: "Diff components/Body text diff" };

export const ChangedLine = { name: "行が変わった", args: { page: "body-text-diff/changed-line.html" } };
export const AddedLink = { name: "リンクが加わった", args: { page: "body-text-diff/added-link.html" } };
export const ChangedDiagram = { name: "図が変わった", args: { page: "body-text-diff/changed-diagram.html" } };

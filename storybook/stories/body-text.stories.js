// The Markdown body of a livt resource, on its own page and on the two sides of a
// diff. The pages are written from the site's own templates
// (internal/builder/components_body.go), where the states are listed.
export default { title: "Components/Body text" };

export const Text = { name: "文章", args: { page: "body-text/text.html" } };
export const Diagram = { name: "図", args: { page: "body-text/diagram.html" } };
export const DiagramThatCannotBeDrawn = { name: "描けない図", args: { page: "body-text/diagram-that-cannot-be-drawn.html" } };
export const ChangedLine = { name: "差分：行が変わった", args: { page: "body-text/changed-line.html" } };
export const ChangedDiagram = { name: "差分：図が変わった", args: { page: "body-text/changed-diagram.html" } };

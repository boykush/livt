// The Markdown body of a livt resource on its own page. The two sides of a diff are
// in body-text-diff.stories.js. The pages are written from the site's own templates
// (internal/builder/components_body.go), where the states are listed.
export default { title: "Components/Body text" };

export const Text = { name: "文章", args: { page: "body-text/text.html" } };
export const Link = { name: "リンク", args: { page: "body-text/link.html" } };
export const Diagram = { name: "図", args: { page: "body-text/diagram.html" } };
export const DiagramThatCannotBeDrawn = { name: "描けない図", args: { page: "body-text/diagram-that-cannot-be-drawn.html" } };

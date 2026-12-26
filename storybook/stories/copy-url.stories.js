// The control that copies a livt resource's URL. The pages are written from the
// site's own template (internal/builder/components.go), where the states are
// listed.
export default { title: "Components/Copy URL" };

export const InAList = { name: "一覧やページの中", args: { page: "copy-url/in-a-list.html" } };
// The key is too long for the sticky and is cut short.
export const OnASticky = { name: "付箋の隅", args: { page: "copy-url/on-a-sticky.html" } };
// A phone shows the icon alone.
export const InTheBar = { name: "ページの上の帯", args: { page: "copy-url/in-the-bar.html" } };

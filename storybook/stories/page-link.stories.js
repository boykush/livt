// The mark on a sticky that opens a page outside the board. The pages are written
// from the site's own templates (internal/builder/components_resource.go), where
// the states are listed.
export default { title: "Components/Page link" };

export const OnEachSticky = { name: "付箋の種類ごと", args: { page: "page-link/on-each-sticky.html" } };
export const PointedAtAndFocused = { name: "ふつう、マウスを乗せたとき、キーボードで選んだとき", args: { page: "page-link/pointed-at-and-focused.html" } };
export const NoPage = { name: "ページがないとき", args: { page: "page-link/no-page.html" } };

// The side menu alone. The pages are written from the site's own template
// (internal/builder/components.go), where the states are listed.
export default {
  title: "Components/Side menu",
  parameters: { docsHeight: "560px" },
};

export const EveryKind = { name: "すべての種類がある", args: { page: "side-menu/every-kind.html" } };
// Example mappings and stories only, and no task left.
export const SomeKinds = { name: "一部の種類だけがある", args: { page: "side-menu/some-kinds.html" } };
// The home page is a search box already, so the menu has none.
export const OnTheHomePage = { name: "ホームを開いている", args: { page: "side-menu/on-the-home-page.html" } };
export const NothingYet = { name: "まだ何もない", args: { page: "side-menu/nothing-yet.html" } };

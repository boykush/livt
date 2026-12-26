// The side menu alone. The pages are written from the site's own template
// (internal/builder/patterns.go), where the states are listed.
// What the pattern is for, and the design rule it keeps, are on its page,
// move-between-lists.mdx.
export default {
  title: "Functional patterns/Move between lists",
  args: { repository: "patterns" },
  parameters: { docsHeight: "560px" },
};

export const EveryKind = { name: "すべての種類がある", args: { page: "move-between-lists/every-kind.html" } };
// Example mappings and stories only, and no task left.
export const SomeKinds = { name: "一部の種類だけがある", args: { page: "move-between-lists/some-kinds.html" } };
export const NothingYet = { name: "まだ何もない", args: { page: "move-between-lists/nothing-yet.html" } };

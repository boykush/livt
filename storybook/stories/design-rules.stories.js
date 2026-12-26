// Design rules: the one page that lists them.
export default { title: "Design rules", args: { page: "design-rules.html" } };

// Two interfaces. One rule has a purpose, a behavior and places that refer to
// it; one has a purpose only; one is a name alone, kept at both interfaces.
export const ByInterface = { name: "インターフェースごとに並ぶ", args: { repository: "shop" } };
// No design rule: the page says so, and the sidebar does not lead to it.
export const None = { name: "デザインルールがない", args: { repository: "empty" } };

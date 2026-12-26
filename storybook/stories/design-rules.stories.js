// Design rules: the one page that lists them, by interface.
export default { title: "Design rules", args: { page: "design-rules.html" } };

// Two interfaces. One rule has a purpose, a behavior and places that refer to
// it; one has a purpose only; one is a name alone.
export const ByInterface = { args: { repository: "shop" } };
// No design rule: the page says so, and the sidebar does not lead to it.
export const None = { args: { repository: "empty" } };

// Design rules: the page that lists them, and a board whose rule stands in
// for one.
export default { title: "Design rules", args: { repository: "shop" } };

// Two interfaces. One rule is cited by a test of its own, one is kept by a
// story's rule, and one has neither.
export const ByInterface = { args: { page: "design-rules.html" } };
// A sticky standing in for a design rule, and one naming a rule nobody wrote.
export const OnABoard = { args: { page: "mapping/confirm-total-before-ordering.html" } };
// No design rule: the page says so, and the sidebar does not lead to it.
export const None = { args: { repository: "empty", page: "design-rules.html" } };

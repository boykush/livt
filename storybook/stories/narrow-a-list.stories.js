// The filter bar alone, above a few plain cards to narrow. The pages are
// written from the site's own template (internal/builder/patterns.go), where
// the states are listed.
// What the pattern is for, and the design rule it keeps, are on its page,
// narrow-a-list.mdx.
export default { title: "Functional patterns/Narrow a list", args: { repository: "patterns" } };

export const ByOpportunity = { args: { page: "narrow-a-list/by-opportunity.html" } };
export const ByContext = { args: { page: "narrow-a-list/by-context.html" } };
export const ByInterface = { args: { page: "narrow-a-list/by-interface.html" } };
// Enough values for the bar to wrap.
export const ManyValues = { args: { page: "narrow-a-list/many-values.html" } };

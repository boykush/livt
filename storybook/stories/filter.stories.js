// The filter bar alone, above a few plain cards to narrow. The pages are
// written from the site's own template (internal/builder/components.go), where
// the states are listed.
export default { title: "Components/Filter" };

export const ByOpportunity = { name: "オポチュニティで絞り込む", args: { page: "filter/by-opportunity.html" } };
export const ByContext = { name: "文脈で絞り込む", args: { page: "filter/by-context.html" } };
export const ByInterface = { name: "インターフェースで絞り込む", args: { page: "filter/by-interface.html" } };
// More values than the bar shows, so the rest are folded.
export const ManyValues = { name: "値が多い", args: { page: "filter/many-values.html" } };

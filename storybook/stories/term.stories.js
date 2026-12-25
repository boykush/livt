// The page of one term, one state per story.
export default { title: "Ubiquitous language/Term", args: { repository: "shop" } };

// In a context, with three domain rules, on boards of every kind.
export const SeveralDomainRules = { args: { page: "term/sales/price.html" } };
export const NoDomainRules = { args: { page: "term/sales/discount.html" } };
export const InNoContext = { args: { page: "term/customer.html" } };
export const UsedOnNoBoard = { args: { page: "term/warehouse/stock.html" } };

// One rule no line names yet, and one named two ways.
export const DomainRulesToPutRight = { args: { repository: "rules-to-put-right", page: "term/sales/price.html" } };

// The page of one term, one state per story.
export default { title: "Ubiquitous language/Term", args: { repository: "shop" } };

// In a context, on boards of every kind, with three domain rules: one that two
// example mappings stand on, one that one does, and one that none does.
export const SeveralDomainRules = { name: "ドメインルールが複数ある", args: { page: "term/sales/price.html" } };
export const NoDomainRules = { name: "ドメインルールがない", args: { page: "term/sales/discount.html" } };
export const InNoContext = { name: "文脈に属さない", args: { page: "term/customer.html" } };
export const UsedOnNoBoard = { name: "どのボードでも使われていない", args: { page: "term/warehouse/stock.html" } };

// One rule no line names yet, and one named two ways.
export const DomainRulesToPutRight = { name: "直す必要のあるドメインルールがある", args: { repository: "rules-to-put-right", page: "term/sales/price.html" } };

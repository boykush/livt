// The glossary with the domain rules an implementation reported, one state per
// repository in fixtures/.
export default { title: "Ubiquitous language/Domain rules", args: { page: "ubiquitous.html" } };

export const SeveralRulesUnderATerm = { args: { repository: "several-rules-under-a-term" } };
export const NoRules = { args: { repository: "no-rules" } };
export const ARuleUnderTwoTerms = { args: { repository: "a-rule-under-two-terms" } };

// Unnamed, named twice, pointing at no term, and pointing at one the glossary
// does not define.
export const RulesToPutRight = { args: { repository: "rules-to-put-right" } };

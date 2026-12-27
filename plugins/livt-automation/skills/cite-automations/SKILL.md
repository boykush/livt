---
name: cite-automations
description: Place the livt:automates citations in an implementation repository's tests — which test cites a rule, which cites an example, and where the line sits — so the livt repository's board reads what the tests cover. Use while writing or changing a test that automates a rule or an example, or to sweep a repository's tests for rules that have become citable; in nested tests every level carries its citation, and in flat tests a rule is cited once all of its examples are. The marker and what livt collects are livt's; this skill holds the placement convention livt ships as a default.
---

You **cite automations** — the claim a test makes, at the automate station of the delivery ring.

What automates a rule or an example, usually a test, says so on a comment line: the marker `livt:automates` and one livt URI. livt collects those lines and nothing else, and the livt repository's board reads a rule or an example as automated when some citation names it. Your job is to put the citations where they belong, so what the board says is what the code holds to.

## Language

Answer in the language the user is using, not this skill's English. Test code, comments, and livt URIs stay as the repository already writes them.

## livt's and Yours

- **livt's** — what a citation is: the marker and one livt URI on a comment line, in your language's comment syntax. A test citing several points carries several lines, and a URI without the marker is a reference, not a claim.
- **This skill's** — where the lines go. livt never reads the structure around them, so this is only the default livt ships. A repository's `AGENTS.md` or its own skill wins.

Read the rule over the livt MCP server before citing: the rule's resource lists its examples, each with its own `uri`, and marks retired ones. Quote the `uri` the server returns; never assemble one from a bare `R-02`, which exists in every mapping.

## Where Citations Go

Rules and examples are claimed separately: livt never counts a rule as automated because its examples are.

**One test case per example.** Each example gets a test case of its own, with its citation on the line directly above, nested or flat. The case's name is yours to choose.

**A provisional or closed item is not cited**: a rule whose `status` is `proposed`, `rejected` or `retired`, or a retired example.

The snippets are in Go only for illustration, and write livt URIs with `{placeholders}`, which livt never collects.

### Nested tests — every level carries its citation

When the framework lets a block wrap a rule's cases (`describe`/`it`, `t.Run`, nested classes, `context` blocks, …), cite the rule on the block and each example on its case:

```go
// livt:automates livt://mapping/{story_key}/rule/{rule_id}
func TestLateOrdersAreRefused(t *testing.T) {
	// livt:automates livt://mapping/{story_key}/rule/{rule_id}/example/{example_id}
	t.Run("an order after the deadline is refused", func(t *testing.T) { … })
	// livt:automates livt://mapping/{story_key}/rule/{rule_id}/example/{example_id}
	t.Run("an order at the deadline is accepted", func(t *testing.T) { … })
}
```

### Flat tests — the rule once all its examples are cited

With no block around a rule's cases, the rule's own citation waits until every **live** example of it is cited in **this repository's** tests. Citations reported from other implementation repositories are theirs. Until then leave the rule uncited: a rule with one example uncovered is not automated, and the board should say so.

Then add the rule's line where a reader of its cases will meet it, such as near the top of a file that holds them, or above their group. When they are spread over files, cite it where each group lives. Avoid the same URI above every case, or several times within a few lines.

```go
package checkout

// livt:automates livt://mapping/{story_key}/rule/{rule_id}

// livt:automates livt://mapping/{story_key}/rule/{rule_id}/example/{example_id}
func TestAnOrderAfterTheDeadlineIsRefused(t *testing.T) { … }

// livt:automates livt://mapping/{story_key}/rule/{rule_id}/example/{example_id}
func TestAnOrderAtTheDeadlineIsAccepted(t *testing.T) { … }
```

When a rule you once cited gains an example no test here cites, leave the rule's citation where it is: the new example's sticky shows the gap on the board. Cite the example when a test covers it, and mention the gap in your report.

### A rule with no examples

A test that checks it cites it directly, nested or flat.

### A rule a type or a proof guarantees

Where breaking the rule would not compile, or not prove, the citation goes on that type or proof, and no test is needed. The same holds for an example it settles by itself. A type that only carries the data guarantees nothing: that rule needs a test.

## A Rule That Names Domain Rules

A rule's resource may carry `domain_rules`: the domain rules the story stands on, each by `key` with the `names` the implementation gives it. The domain code promises them and its unit tests hold them.

On such a rule a citation claims that **the behaviour goes through those domain rules**, not only that the outcome is right: a screen that copies the judgement shows the wrong number the day the domain rule changes, and a passing test cannot tell the two apart. So before citing, read the code under test, not only the test:

- **It goes through, and the test's data makes the domain rule matter** — cite. For a rule "show the number of remaining rules" standing on "a rejected or retired rule no longer counts as unfinished", five rules with one retired, shown as "of 4", is such data. Five live rules are not.
- **It goes through, but no data meets the domain rule** — add that data to the test, then cite.
- **The judgement is copied in place** — do not cite, even though the outcome is right. Say so in your report, and recommend routing the code through the domain first.
- **A key comes back with no `names`** — no report holds that domain rule yet, or the key is mistyped. Say so in your report instead of citing.

Going through means reaching the code that carries the domain rule's `livt:domain-rule` line (`list_domain_rules` gives its places), directly or through the result of an API that code backs. A frontend in a repository of its own goes through the domain when it shows what that API returned and decides nothing itself.

One case that meets the domain rule is enough. The cases it tells apart belong to the domain's unit tests; do not repeat them in the story's tests, and do not ask the livt repository for an example per case.

You judge this and livt does not check it.

## Output

Marker lines that follow the convention above, in the working tree for the repository's normal review. Don't edit the livt repository or its `automations/` reports, which are collected from your tests. Report the rules you newly cited, any cited rule with an example no test here covers yet, and any rule you left uncited because its behaviour does not go through a domain rule it names.

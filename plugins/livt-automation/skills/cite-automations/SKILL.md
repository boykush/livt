---
name: cite-automations
description: Place the livt:automates citations in an implementation repository's tests — which test cites a rule, which cites an example, and where the line sits — so the livt repository's board reads what the tests cover. Use while writing or changing a test that automates a rule or an example, or to sweep a repository's tests for rules that have become citable; in nested tests every level carries its citation, and in flat tests a rule is cited once all of its examples are. The marker and what livt collects are livt's; this skill holds the placement convention livt ships as a default.
---

You **cite automations** — the claim a test makes, at the automate station of the delivery ring.

A test that automates a rule or an example says so on a comment line: the marker `livt:automates` and one livt URI. livt collects those lines and nothing else, and the livt repository's board reads a rule or an example as automated when some test cites it. Your job is to put the citations where they belong, so what the board says is what the tests do.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation and write your report in the language they are using. Test code, comments, and livt URIs stay as the repository already writes them.

## livt's and Yours

- **livt's** — what a citation is. The marker and one livt URI on a comment line, in your language's comment syntax; a URI without the marker is a reference, not a claim; one URI per line, so a test citing several points carries several lines. The server's instructions over MCP carry this; don't restate a different spelling.
- **This skill's** — where the lines go. livt's scan reads lines and URIs and never the structure around them, so placement is a convention of the side that writes the tests. This is the one livt ships as the default. Where a repository's `AGENTS.md` or its own skill says otherwise, that wins.

Read the rule over the livt MCP server before citing: the rule's resource lists its examples, each with its own `uri`, and marks retired ones. Quote the `uri` the server returns; never assemble one from a bare `R-02`, which exists in every mapping.

## Where Citations Go

The snippets below are in Go only for illustration: the convention is the same in any language and framework, with the line written in that language's comment syntax. They write livt URIs with `{placeholders}`, which livt never collects; in a real test each is the `uri` the server returned. Rules and examples are claimed separately. Citing a rule says a test checks the rule itself; citing an example says a test checks that example. Neither stands for the other on livt's side: the scan and the board never count a rule as automated because its examples are.

### One test case per example

Each example gets a test case of its own, and its citation sits on the line directly above that case, nested or flat. The case's name is yours to choose; the citation, not the name, is what ties it to the example. So from the board, an example's chip leads to the one case that checks it, and from the test file, the line above a case names the one example it checks. livt's scan would accept one test citing several examples; this convention does not use that.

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

When each test stands alone with no block around a rule's cases, there is nowhere for the rule's own citation to sit. Each example's case cites its example, and the rule waits:

1. Read the rule over MCP and list its **live** examples — retired ones do not count, and a rule whose `status` is `proposed` is not agreed yet, so it is not cited at all.
2. Find which of those examples **this repository's** tests cite, by their marker lines. Citations reported from other implementation repositories are theirs; a rule line here claims that the tests here cover it.
3. When every live example is cited here, add the rule's citation — but don't write it again and again close together. Each example's livt URI already names its rule, so a reader on any case can find it; the rule's own line only has to claim the rule. Where it goes is a judgment, not a formula. One line near the top of a file that holds the rule's cases is one way:

```go
package checkout

// livt:automates livt://mapping/{story_key}/rule/{rule_id}

// livt:automates livt://mapping/{story_key}/rule/{rule_id}/example/{example_id}
func TestAnOrderAfterTheDeadlineIsRefused(t *testing.T) { … }

// livt:automates livt://mapping/{story_key}/rule/{rule_id}/example/{example_id}
func TestAnOrderAtTheDeadlineIsAccepted(t *testing.T) { … }
```

A line above the group of the rule's cases, when they sit together, is another. What to avoid is the same URI above every case, or several times within a few lines of itself. When the rule's cases are spread over files, cite it where each group lives.

Until then, leave the rule uncited — a rule with one example uncovered is not automated, and the board should say so.

### A rule with no examples

A test that checks it cites it directly, nested or flat.

## A Rule That Names Domain Rules

A rule's resource may carry `domain_rules`: the domain rules the story stands on, each by `key` with the `names` the implementation gives it. They are premises. The story did not decide them and its examples do not restate them; the domain code promises them and its unit tests hold them.

On such a rule a citation claims more than a right outcome. It claims **the behaviour goes through those domain rules**. A screen that copies the judgement shows the same number today and the wrong one the day the domain rule changes, and a passing test cannot tell the two apart. So before citing, read the code under test, not only the test:

- **It goes through, and the test's data makes the domain rule matter** — cite. For a rule "show the number of remaining rules" standing on "a rejected or retired rule no longer counts as unfinished", five rules with one retired, shown as "of 4", is such data. Five live rules are not: the domain rule is never met.
- **It goes through, but no data meets the domain rule** — add that data to the test, then cite.
- **The judgement is copied in place** — do not cite, even though the outcome is right. Leave the rule uncited, say so in your report, and recommend routing the code through the domain first. The board then reads the rule as unautomated, which is true.

Going through means reaching the code that carries the domain rule's `livt:domain-rule` line (`list_domain_rules` gives its places), directly or through the result of an API that code backs. A frontend in a repository of its own goes through the domain when it shows what that API returned and decides nothing itself.

One case that meets the domain rule is enough. The cases the domain rule tells apart, such as rejected, retired, proposed and no status, belong to the domain's unit tests; do not repeat them in the story's tests, and do not ask the livt repository for an example per case.

A key that comes back with no `names` is one no report holds yet: the rule was named in the mapping before the implementation's line was collected, or the key is mistyped. You cannot go through a rule you cannot find, so say so in your report instead of citing.

You judge this and livt does not check it. A rule that names no domain rule is cited as it always was.

## Design Rules

A design rule is a rule kept at one interface the product is used through, whatever concept is on it. It lives in the livt repository and has a livt URI with the interface in it, `livt://design-rule/{interface}/{key}`; `list_design_rules` returns them. Read the ones of the interface before adding a screen, a tool or a command to it. Where the claim goes depends on what keeps the rule.

- **A shared part keeps it for every screen** — one filter all the lists use, one function every command reports through. Cite the design rule itself, once, on the test of that part:

  ```
  // livt:automates livt://design-rule/gui/filter-keeps-its-state-in-the-url
  ```

  A story whose rule stands in for that design rule then needs no second check of the behaviour. Its test shows that the screen uses the shared part, and cites the story's rule.
- **Each screen keeps it in its own way** — "never by colour alone" is a stamp here and an icon there. Nothing shared can be tested once, so the design rule itself is not cited. A rule of an example mapping stands in for it (its resource carries `design_rule`), with that screen's examples, and is cited like any other rule.

Do not cite a design rule from a test of one screen that happens to keep it: the claim on a design rule says the rule holds wherever that part is used. A design rule with no citation is not a task, and the board does not count it as unautomated.

When the same behaviour is copied on several screens instead of shared, say so in your report and recommend sharing it first. A claim per copy would read as kept until the day one copy changes.

## The Inference Stays Here

Counting a rule as automated because its examples all are is a judgment, and it is yours: you make it and write it down as a citation, where a reviewer sees it in the diff. livt never makes it for you. Don't ask for the scan to infer it, and don't count a rule automated on the board's behalf.

When a rule you once cited this way has gained an example no test here cites, leave the rule's citation where it is: taking it off would make you chase every later change to the mapping, and you only see this repository. The gap stays visible anyway, because the new example's sticky on the livt repository's board carries no citation of its own. Cite the new example when a test covers it, and mention the gap in your report.

## What NOT to Do

- Don't let one test case cite several examples; give each its own case.
- Don't cite a rule in a flat test before every live example of it is cited in this repository.
- Don't cite a proposed rule, or a retired rule or example.
- Don't cite a rule that names domain rules when the code under test copies their judgement instead of going through them, or before the test's data meets them.
- Don't repeat in a story's tests the cases a domain rule's own unit tests hold.
- Don't write a bare ID or a deployed URL where the livt URI goes, and don't put two URIs on one line.
- Don't edit the livt repository or its `automations/` reports: the report is collected from your tests, never written by hand.

## Output

Test files whose marker lines follow the convention above, in the working tree for the repository's normal review. Report the rules you newly cited, any cited rule with an example no test here covers yet, and any rule you left uncited because its behaviour does not go through a domain rule it names.

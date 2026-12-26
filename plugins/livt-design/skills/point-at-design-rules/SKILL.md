---
name: point-at-design-rules
description: Point at a design rule from an implementation repository with the livt:design-rule mark — in the Storybook story, the component or the test that has to do with the rule, whichever suits it — so livt can list where the rule is applied. A reference, not automation. Use while building or changing a screen, tool or command that a design rule of its interface covers, or when asked where a design rule is applied.
---

You **point at design rules** from the code that has to do with them.

A design rule is a rule the product keeps at an interface it is used through, such as a GUI, an MCP server or a CLI. It is written in the livt repository. A comment line in the implementation says "this place has to do with that rule", livt collects those lines, and the rule's page lists them.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation and write your report in the language they are using. Code and comments stay in the repository's own language.

## livt's and Yours

- **livt's** — what a reference is: one comment line, in your language's comment syntax, holding the marker and one design rule's livt URI.
- **This skill's** — which place carries the line. livt reads lines and never the code around them, so placement is a convention of the side that writes the code. This is the default livt ships. Where a repository's `AGENTS.md` or its own skill says otherwise, that wins.
- **The team's** — the rules themselves. They are added in the livt repository, with the `write-design-rule` skill, and never from here.

## The Mark

```
// livt:design-rule livt://design-rule/{design_rule_key}
```

- One livt URI of a design rule follows the marker, and nothing else. A line that points at anything else is warned about and left out.
- The snippet writes `{placeholders}`, which livt never collects. A line with a curly brace is read as a template.
- Quote the `uri` that `list_design_rules` returns. Do not build one by hand.

## A Reference Is Not Automation

A reference says the place has to do with the rule. It does not claim the rule is kept, livt gives a design rule no automation status, and a rule nothing points at is not marked as missing anything.

So the two marks never mix:

- `livt:automates` takes a rule or an example of an example mapping, and claims a test automates it. It does not take a design rule; livt leaves such a line out with a warning.
- `livt:design-rule` takes a design rule, and claims nothing.

A test that checks a design rule still points at it with `livt:design-rule`.

## Before Building: Read the Interface's Rules

Before adding a screen, a tool or a command, call `list_design_rules` on the livt MCP server with the interface you are working on, and read the rules: each has its `interfaces`, a `name`, a `purpose`, and where it has them, `behaviors`. Build so that they hold. If the server has no such tool or none is connected, say in your report that the rules were not read.

## Where the Line Goes

Put it where a reader would look to see the rule applied. Which place that is depends on the rule:

| The rule is kept by | Point from |
|---|---|
| A shared component every screen uses | That component, or its story in the component catalogue (Storybook) |
| Behaviour a story of the catalogue shows | That story |
| Behaviour the catalogue cannot show, such as what a URL carries | The code that does it, or the test that checks it |
| Each screen, tool or command, in its own way | Each of those places |

- Prefer the place that keeps the rule for many over each of its users. Code that only uses a shared component which keeps the rule needs no line.
- One line per place is enough. Put it in the comment directly above what it is about.
- Several places may point at one rule. That is the point of collecting them.
- A rule kept at several interfaces is still one rule. Code they share needs one line, not one for each interface.

## When the Code Does Not Keep the Rule

Do not point at a rule from code that goes against it. Say what differs and let the user decide: change the code, or take the difference to the team as a question about the rule.

## When No Rule Fits

Do not write a rule from here, and do not point at one that only nearly fits. If the same decision about the interface keeps being made with no rule for it, tell the user it may be a candidate; adding it is the team's decision in the livt repository.

## What NOT to Do

- Don't put a design rule's URI on a `livt:automates` line, or a mapping rule's URI on a `livt:design-rule` line.
- Don't mark every use of a shared component.
- Don't describe the rule in the comment. Its name is in the livt repository, and a copy goes stale.
- Don't edit the livt repository's `automations/` reports: they are collected from the code.
- Don't change code only to have somewhere to put a line.

## Checking the Lines

If the `livt` command is installed, run `livt automations .` in the repository. It lists what livt read under `design_rule_references` and warns about lines it could not. A version without this mark lists nothing, so an empty result there says nothing about your lines.

## Output

Marked lines in the working tree, for the repository's normal review. Report each line with the rule it points at, and anything left for the user: a rule the code does not keep, a decision that may be a candidate, or rules that could not be read.

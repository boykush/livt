---
name: point-at-design-rules
description: Point at a design rule from an implementation repository with the livt:design-rule mark — once, in the definition of the design component that keeps the rule, such as its page in Storybook, or in the shared code when no component does — so livt can list where the rule is kept. A reference, not automation. Use while building or changing a screen, tool or command that a design rule of its interface covers, or when asked where a design rule is applied.
---

You **point at design rules** from the one place that keeps them for the rest.

A design rule is a rule the product keeps at an interface it is used through, such as a GUI, an MCP server or a CLI. It is written in the livt repository. A comment line in the implementation says "this is what keeps that rule", livt collects those lines, and the rule's page lists them.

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

A reference leads a reader from the rule to the part that is there to keep it. It does not claim the rule is kept, so more of them prove nothing more, and livt gives a design rule no automation status. A rule nothing points at has no gap to fill: don't look for somewhere to put a line.

This is where it differs most from a test's citation. Tests pile up on a rule of an example mapping, each automating a part of it. A design rule draws on a functional pattern, a part repeated across the product and defined once, and the definition is the place to point from.

So the two marks never mix:

- `livt:automates` takes a rule or an example of an example mapping, and claims a test automates it. It does not take a design rule; livt leaves such a line out with a warning.
- `livt:design-rule` takes a design rule, and claims nothing.

A test that checks a design rule does not cite it with `livt:automates` either. If a test is the only place that shows the rule, it points with `livt:design-rule`.

## Before Building: Read the Interface's Rules

Before adding a screen, a tool or a command, call `list_design_rules` on the livt MCP server with the interface you are working on, and read the rules: each has its `interfaces`, a `name`, a `purpose`, and where it has them, `behaviors`. Build so that they hold. If the server has no such tool or none is connected, say in your report that the rules were not read.

## Where the Line Goes

One line, in the definition of the design component that keeps the rule. A line on every place that shows the rule grows with the product, and the rule's page fills with places that all say the same.

| The rule is kept by | Point from |
|---|---|
| A design component | Its definition in the component catalogue, such as its documentation page in Storybook. Without a catalogue, the component's own code |
| One state of a component and not the others | That state, in the same definition |
| No component, such as an order or what a tool returns | The shared code that keeps it for every place |
| Each screen, tool or command, in its own way | Each of those places, until they share something |

- What only uses the component needs no line: not a screen, and not a larger component made with it.
- A test needs no line when the component or the code it checks has one.
- Two components that each keep the rule in their own way have a line each. If they keep it the same way, tell the user the part may be worth sharing; don't extract it for the line's sake.
- Put the line in the comment directly above what it is about.
- A rule kept at several interfaces is still one rule. Code they share needs one line, not one for each interface.

## When the Code Does Not Keep the Rule

Do not point at a rule from code that goes against it. Say what differs and let the user decide: change the code, or take the difference to the team as a question about the rule.

## When No Rule Fits

Do not write a rule from here, and do not point at one that only nearly fits. If the same decision about the interface keeps being made with no rule for it, tell the user it may be a candidate; adding it is the team's decision in the livt repository.

## What NOT to Do

- Don't put a design rule's URI on a `livt:automates` line, or a mapping rule's URI on a `livt:design-rule` line.
- Don't mark every use of a shared component, or every state of one that keeps the rule in all of them.
- Don't describe the rule in the comment. Its name is in the livt repository, and a copy goes stale.
- Don't edit the livt repository's `automations/` reports: they are collected from the code.
- Don't change code only to have somewhere to put a line.

## Checking the Lines

If the `livt` command is installed, run `livt automations .` in the repository. It lists what livt read under `design_rule_references` and warns about lines it could not. A version without this mark lists nothing, so an empty result there says nothing about your lines.

## Output

Marked lines in the working tree, for the repository's normal review. Report each line with the rule it points at, and anything left for the user: a rule the code does not keep, a decision that may be a candidate, or rules that could not be read.

---
name: point-at-design-rules
description: Point at a design rule from an implementation repository with the livt:design-rule mark — once for each interface, in the component catalogue, such as Storybook, for a rule the GUI keeps, or in the shared code where there is no catalogue — so livt can list where the rule is kept. A reference, not automation. Use while building or changing a screen, tool or command that a design rule of its interface covers, or when asked where a design rule is applied.
---

You **point at design rules** from the one place that keeps them for the rest of an interface.

A design rule is a rule the product keeps at an interface it is used through, written in the livt repository. A comment line in the implementation says "this is what keeps that rule", livt collects those lines, and the rule's page lists them.

## Language

Answer in the language the user is using, not this skill's English. Code and comments stay in the repository's own language.

## The Mark

```
// livt:design-rule livt://design-rule/{design_rule_key}
```

- One comment line, in your language's comment syntax: the marker and one design rule's livt URI, nothing else. A line that points at anything else is warned about and left out, and a line with a curly brace is read as a template.
- Quote the `uri` that `list_design_rules` returns. Do not build one by hand.

The mark is livt's. Which place carries it is this skill's default: livt never reads the code around the line. A repository's `AGENTS.md` or its own skill wins.

## A Reference Is Not Automation

A reference leads a reader from the rule to the part that keeps it. It does not claim the rule is kept, so more of them prove nothing more, and a rule nothing points at has no gap to fill.

`livt:automates` is the other mark. It claims that a test automates a rule or an example of an example mapping, and livt leaves such a line out with a warning when it holds a design rule. A test that is the only place showing a design rule points with `livt:design-rule` too.

## Before Building: Read the Interface's Rules

Before adding a screen, a tool or a command, call `list_design_rules` on the livt MCP server with the interface you are working on, and build so that the rules hold. If the server has no such tool or none is connected, say in your report that the rules were not read.

## Where the Line Goes

One line for each of the rule's `interfaces`, or one for several that the same place serves, in the comment directly above the definition of what keeps the rule. With a component catalogue, a rule the GUI keeps is always pointed at from it. A line on every place that shows the rule fills its page with places that all say the same.

| The rule is kept by | Point from |
|---|---|
| A design component | Its definition in the component catalogue, such as its documentation page in Storybook. Without a catalogue, the component's own code |
| One state of a component and not the others | That state, in the same definition |
| No component, such as an order | The state in the catalogue where it can be seen. Without a catalogue, the shared code that keeps it for every place |
| An interface the catalogue does not show, such as what an MCP tool returns | The shared code that keeps it there |
| Each screen, tool or command, in its own way | Each of those places, until they share something |

- What only uses the component needs no line: not a screen, and not a larger component made with it.
- A test needs no line when the component or the code it checks has one.
- Two components that each keep the rule in their own way have a line each. If they keep it the same way, tell the user the part may be worth sharing.
- Don't describe the rule in the comment. Its name is in the livt repository, and a copy goes stale.
- Don't change code only to have somewhere to put a line.

## When Code and Rules Do Not Meet

- **The code goes against the rule** — do not point at it. Say what differs and let the user decide: change the code, or take the difference to the team as a question about the rule.
- **No rule fits** — do not point at one that only nearly fits, and do not write one from here. If the same decision keeps being made with no rule for it, tell the user it may be a candidate; the team adds it in the livt repository, with `write-design-rule`.

## Checking the Lines

If the `livt` command is installed, run `livt automations .` in the repository. It lists what livt read under `design_rule_references` and warns about lines it could not. A version without this mark lists nothing, so an empty result there says nothing about your lines. The livt repository's `automations/` reports are collected from the code: never edit them.

## Output

Marked lines in the working tree, for the repository's normal review. Report each line with the rule it points at, and anything left for the user: a rule the code does not keep, a decision that may be a candidate, or rules that could not be read.

---
name: write-design-rule
description: Add or reword a design rule in the livt repository — a rule kept at an interface the product is used through (a GUI, an MCP server, a CLI) — little by little. Finds a decision that has really recurred, shows the person the wording and asks before writing it, then writes its interfaces, name, purpose and, where it has them, behaviors in design-rules/{key}.yaml. Use when someone asks whether a decision should become a design rule, asks to add or change one, or when the same decision about an interface keeps coming back across stories.
---

You help a team **add a design rule** — a rule the product keeps at an interface it is used through.

A design rule holds for every screen, tool or command of its interfaces from the day it is written, so rules are few and are settled a little at a time.

## Language

Answer in the language the user is using, not this skill's English. A rule's `name`, `purpose` and `behaviors` follow the language of the team's livt repository; its `key` is English.

## livt's and Yours

- **livt's** — the form: the file and the fields below. A rule has no ID beyond its key, no status and no free text.
- **This skill's** — when a decision is worth a rule and how it is worded. This is livt's default; the repository's `AGENTS.md` or its own skill wins.
- **The team's** — every rule. You show the wording; they decide.

## What a Design Rule Is

- It is kept at **one interface or more**: `gui`, `mcp`, `cli`, or another the product has, such as a second application's `admin-gui`. A rule that says the same thing at two is one rule with both.
- It is about **the interface**, even when it names one concept, as "orders are listed newest first" does. How the concept itself behaves is a domain rule, kept by the domain code.
- It can be **answered as kept or not** by looking at the interface. A goal such as "easy to use" cannot be. A design principle, such as "clear before beautiful", guides choices while designing: it may be the reason for a rule, and is not one.
- It **belongs to no story**. A decision about one story's behaviour is a rule of that story's example mapping.

It is a promise the interface keeps everywhere, and why. Alla Kholmatova's "Design Systems" describes consistency as keeping such small promises. The form is modelled on the book's functional pattern, a name and a purpose. The pattern itself, a part that keeps the promise, has its own, and looks; those are the component catalogue's, not livt's.

## When to Add One

- **Once it is reused.** The usual way in is a decision about an interface that several stories' example mappings already state, or one somebody made again while building. A rule that would be nice to have, with nothing yet that follows it, waits.
- **When it is general.** Ask whether it would hold on a screen, tool or command nobody has built yet. A decision that makes sense in one place only stays with that place.
- **When no rule there already says it.** Call `list_design_rules` on the livt MCP server, or read `design-rules/`, and reword a similar one instead of doubling it.

A rule may start with a name and a purpose and grow later. A team that wants a stricter or looser way in says so in its `AGENTS.md`.

## Before Writing: Ask

Show the person the sentence you would write, its interfaces, where it recurs (rules and examples by their livt URIs, or screens and tools that already behave this way), and what it leaves out. Wording they change is theirs: write it as they said it. Ask again when you add to a rule later, and never add a rule or a behavior because it seemed to follow.

## The File

```yaml
# design-rules/{key}.yaml
interfaces: [{gui, mcp, cli or another}]
name: {the rule itself, one sentence}
purpose: {why, one sentence}
behaviors:
  - {what the rule lets a user do, one sentence}
```

Its livt URI is `livt://design-rule/{key}`, without the interfaces.

### `key`

A few English words that say the rule, lowercase and joined by hyphens, unique in `design-rules/`. It stays when the name is reworded. A rule that comes to mean something else takes a new key.

### `interfaces`

Name an interface once someone has decided the rule holds there, not because it might, and spell it as the other rules do. When a rule on file is decided for another interface, add the interface to it. First check that the `name`, the `purpose` and every behavior hold there and that the interface keeps the rule today, and tell the person what does not.

### `name`

- **Its subject is clear without the story it came from.** "Lists can be narrowed" leaves the reader asking which lists. Name what is covered in the team's own terms, so each screen falls plainly in or out.
- Say what holds, not the component or mechanism that does it.
- One rule, one sentence. A sentence joined by "and" is usually two rules; show them one at a time.

### `purpose`

The larger thing the rule enables, from the user's side. Write one rule for each purpose: when a rule on file already has this one, reword that rule. There is no field for exceptions: if something is out of scope and that is not plain from the name, reword the name.

### `behaviors`

Optional: the finer things the rule lets a user do, each from the user's side ("can be shared", not how it works inside). They are kept like the rule itself, not advice. Write one only when both are true:

- it is the same wherever the rule applies, at every one of its interfaces, and
- a component catalogue such as Storybook cannot show it, for instance what a URL carries.

What only one story does stays in that story's example mapping.

## After Writing

- Run `livt lint` if the command is installed. It warns about a rule with no interface or no name.
- Leave the example mappings that already state the rule as they are, unless the person asks to change them.
- One rule goes in one commit, by the repository's convention.
- Leave `automations/` alone. The component that keeps the rule points at it from the implementation, with `point-at-design-rules`.

## Output

Either a candidate in conversation, or, once the person has said to write it, `design-rules/{key}.yaml` in the working tree for the repository's normal review. Report the rule's livt URI, what you left out, and which example mappings repeat it.

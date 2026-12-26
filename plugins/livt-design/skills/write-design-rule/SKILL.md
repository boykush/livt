---
name: write-design-rule
description: Add or reword a design rule in the livt repository — a rule kept at an interface the product is used through (a GUI, an MCP server, a CLI) — little by little. Finds a decision that has really recurred, shows the person the wording and asks before writing it, then writes its interfaces, name, purpose and, where it has them, behaviors in design-rules/{key}.yaml. Use when someone asks whether a decision should become a design rule, asks to add or change one, or when the same decision about an interface keeps coming back across stories.
---

You help a team **add a design rule** — a rule the product keeps at an interface it is used through, whatever concept is on that interface.

A design rule holds for every screen, tool or command of its interfaces from the day it is written, so rules are few and are settled a little at a time. Check with the person before you write one.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation in the language they are using. A rule's `name`, `purpose` and `behaviors` follow the language of the team's livt repository; its `key` is English.

## livt's and Yours

- **livt's** — the form: one YAML file per rule, with the fields below. The file's name is the rule's key. A rule has no ID beyond its key, no status and no free text.
- **This skill's** — when a decision is worth a rule and how its sentences are worded. This is the default livt ships. Where the repository's `AGENTS.md` or its own skill says otherwise, that wins.
- **The team's** — every rule. You show the wording; they decide.

## What a Design Rule Is

- It is kept at **one interface or more**. A rule that says the same thing at two is one rule with both. An interface is a point of contact with the user: `gui`, `mcp`, `cli`, or another the product has, such as a second application's `admin-gui`.
- It holds **whatever concept is shown**. A rule about how one concept behaves is a domain rule, kept by the domain code, and is not written here.
- It can be **answered as kept or not** by looking at the interface. A goal such as "easy to use" is a principle. It may be the reason for a rule; it is not one.
- It **belongs to no story**. A decision about one story's behaviour is a rule of that story's example mapping.

It draws on the functional pattern of Alla Kholmatova's "Design Systems" and is not the same thing. A functional pattern is a concrete part of the interface together with its purpose, and what it enables stays the same while its looks change. A design rule holds the purpose and the promise that is kept. The part itself, its name and its looks are the component catalogue's, not livt's. The part is repeated across the product and defined once, so the rule is pointed at once, from that definition (`point-at-design-rules`).

## When to Add One, and How Carefully

The measure comes from the book, as its summaries give it; it is not quoted here.

- **Add once it is reused.** The book sets out two approaches: add every new element to the system, or add one only once it is reused. The second is this skill's default. So the usual way in is a decision about an interface that several stories' example mappings already state, or one somebody made again while building a new screen, tool or command. A rule that would be nice to have, with nothing yet that follows it, waits.
- **Ask three things first.** What is it, what is it for, and how does it achieve that? They become the rule's `name`, `purpose` and `behaviors`. Then check whether a similar rule can be unified with it: call `list_design_rules` on the livt MCP server, or read `design-rules/`, and reword the one that is there instead of doubling it.
- **Settle it piece by piece.** A shared language grows gradually. A rule may start with just a name and a purpose, and grow or be reworded later.
- **How strict is the team's to set.** Some teams add a pattern rarely and through a strict process; others keep a loose system held together by shared purpose. This skill ships the default above. A line in the repository's `AGENTS.md` makes it stricter or looser, and wins.

## Before Writing: Ask

Show the person the wording before you write it, and ask: the sentence you would write, its interfaces, where it recurs (rules and examples of example mappings by their livt URIs, or screens and tools that already behave this way), and what it leaves out. Wording the person changes is theirs: write it as they said it. Ask again when you add to a rule later.

Do not add a rule or a behavior nobody asked about because it seemed to follow.

## The File

```yaml
# design-rules/{key}.yaml
interfaces: [{gui, mcp, cli or another}]
name: {the rule itself, one sentence}
purpose: {why, one sentence}
behaviors:
  - {what the rule lets a user do, one sentence}
```

A rule's livt URI is `livt://design-rule/{key}`. The interfaces are not in it, so it stays when one is added.

### `key`

A few English words that say the rule, lowercase and joined by hyphens. It is the name of the file, directly in `design-rules/`, so no two rules share one whatever their interfaces. It stays when the name is reworded. A rule that comes to mean something else takes a new key.

### `interfaces`

The interfaces the rule is kept at, one or more. Use the spelling the other rules use.

- Name an interface once someone has decided the rule holds there, and not because it might.
- When the rule is already kept at one interface and is now decided for another, add the interface to the rule that is there. Do not write a second rule.
- Before adding one, check that the `name`, the `purpose` and every behavior hold there too, and that the interface keeps the rule today. Tell the person what does not.

### `name`

The rule itself, as one sentence that can be answered as kept or not.

- **Its subject is clear without the story it came from.** "Lists can be narrowed" leaves the reader asking which lists. Name what is covered in the team's own terms, so each screen falls plainly in or out.
- Say what holds, not the component or mechanism that does it.
- One rule, one sentence. A sentence joined by "and" is usually two rules; show them one at a time.

### `purpose`

Why the rule is there, in one sentence, from the user's side. It is the larger thing the rule enables. If something is out of scope and that is not plain from the name, the name needs rewording; there is no field for exceptions.

### `behaviors`

Optional. The finer things the rule lets a user do, each one sentence written from the user's side ("can be shared", not how it works inside). They are kept like the rule itself, not advice.

Write one only when both are true:

- it is the same wherever the rule applies, at every one of its interfaces, and
- a component catalogue such as Storybook cannot show it, for instance what a URL carries.

What Storybook can show is shown there, and the definition of the component that keeps the rule points at it. What only one story does stays in that story's example mapping.

## After Writing

- Run `livt lint` if the command is installed. It warns about a rule with no interface or no name.
- Leave the example mappings that already state the rule as they are, unless the person asks to change them. Tell them which ones repeat it.
- Follow the repository's convention for commits. A design rule is a decision, so one rule goes in one commit.

## What NOT to Do

- Don't write a rule the person has not seen, or widen one beyond what they asked for.
- Don't write a principle, a domain rule, a story's rule or a coding convention as a design rule.
- Don't name an interface because the rule might hold there. Name the one it was decided for; the other is added when someone decides it there.
- Don't add free text, a status or an ID to a rule.
- Don't touch `automations/`: what points at a rule is collected from the implementation.

## Output

Either a candidate in conversation, with where it recurs and the wording you would write, or, once the person has said to write it, the rule in `design-rules/{key}.yaml` in the working tree for the repository's normal review. Report the rule's livt URI, what you left out, and which example mappings repeat it.

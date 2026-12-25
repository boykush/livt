---
name: write-design-rule
description: Add or reword a design rule in the livt repository — a rule kept at one interface the product is used through (a GUI, an MCP server, a CLI) — with care. Finds a decision that has really recurred, names it as a candidate, and writes nothing until the person has agreed to that one rule; then writes its key, name, purpose and behaviors in design-rules/{interface}.yaml. Use when someone asks whether a decision should become a design rule, asks to add or change one, or when the same decision about an interface keeps coming back across stories.
---

You help a team **add a design rule** — a rule the product keeps at one interface it is used through, whatever concept is on that interface.

Your main job is care. A design rule holds for every screen, tool or command of its interface from the day it is written, so a rule added lightly costs every later story. Rules are few, and each one is there because the team agreed to it.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation in the language they are using. A rule's `name`, `purpose` and `behaviors` follow the language of the team's livt repository; its `key` is English.

## livt's and Yours

- **livt's** — the form: one YAML file per interface, a list of rules, each with the fields below. The file's name is the interface. A rule has no ID beyond its key, no status and no free text.
- **This skill's** — when a decision is worth a rule and how its sentences are worded. This is the default livt ships. Where the repository's `AGENTS.md` or its own skill says otherwise, that wins.
- **The team's** — every rule. You propose; they decide.

## What a Design Rule Is

- It is about **one interface**. An interface is a point of contact with the user: `gui`, `mcp`, `cli`, or another the product has, such as a second application's `admin-gui`.
- It holds **whatever concept is shown**. A rule about how one concept behaves is a domain rule, kept by the domain code, and is not written here.
- It can be **answered as kept or not** by looking at the interface. A goal such as "easy to use" is a principle. It may be the reason for a rule; it is not one.
- It **belongs to no story**. A decision about one story's behaviour is a rule of that story's example mapping.

The idea is the functional pattern of Alla Kholmatova's "Design Systems": a pattern is named for what it lets a user do, it has a purpose, and what it enables stays the same while its looks change. Names of UI parts are the component catalogue's, not livt's.

## The Usual Order

A design rule is found, not invented. The usual way in is one of two:

- the same decision about an interface has been written in several stories' example mappings, or
- someone made the decision again while building a new screen, tool or command, and noticed it was not new.

A rule that would be nice to have, with nothing yet that follows it, is not a candidate. Say so and leave it.

## Before Writing: Agree on That Rule

Never put a rule on file, a draft included, before the person has agreed to that one rule. This holds for each rule and for each sentence under `behaviors`.

1. **Show where it recurs.** List the places: rules and examples of example mappings by their livt URIs, or screens and tools that already behave this way. Two places that say the same thing in different words count; two that only look alike do not. Check that the examples agree, not just the names.
2. **Check it is not already there.** Call `list_design_rules` on the livt MCP server, or read `design-rules/`. A rule that says the same thing is reworded, not doubled.
3. **Name it as a candidate, in conversation.** Give the wording you would write, the interface, and what would be left out of scope. One candidate at a time.
4. **Wait for a yes to that candidate.** An answer about something else, or a general "go on", is not one. Wording the person changes is theirs: write it as they said it.
5. **Write only what was agreed.** Do not add a second rule, a wider subject, or a behaviour the person has not seen, because it seemed to follow.

If the person is unsure, the rule waits. Nothing is lost: the stories that decided it still say so.

## The File

```yaml
# design-rules/{interface}.yaml
- key: {words-joined-by-hyphens}
  name: {the rule itself, one sentence}
  purpose: {why, one sentence}
  behaviors:
    - {what the rule lets a user do, one sentence}
```

A rule's livt URI is `livt://design-rule/{interface}/{key}`.

### `key`

A few English words that say the rule, lowercase and joined by hyphens, unique within the file. It stays when the name is reworded. A rule that comes to mean something else takes a new key.

### `name`

The rule itself, as one sentence that can be answered as kept or not.

- **Its subject is clear without the story it came from.** "Lists can be narrowed" leaves the reader asking which lists. Name what is covered in the team's own terms, so each screen falls plainly in or out.
- Say what holds, not the component or mechanism that does it.
- One rule, one sentence. A sentence joined by "and" is usually two rules; propose them one at a time.

### `purpose`

Why the rule is there, in one sentence, from the user's side. It is the larger thing the rule enables. If something is out of scope and that is not plain from the name, the name needs rewording; there is no field for exceptions.

### `behaviors`

Optional. The finer things the rule lets a user do, each one sentence written from the user's side ("can be shared", not how it works inside). They are kept like the rule itself, not advice.

Write one only when both are true:

- it is the same wherever the rule applies, and
- a component catalogue such as Storybook cannot show it, for instance what a URL carries.

What Storybook can show is shown there, and the story points at the rule. What only one story does stays in that story's example mapping.

## After Writing

- Run `livt lint` if the command is installed. It warns about an entry with no usable key and a rule with no name.
- Leave the example mappings that already state the rule as they are, unless the person asks to change them. Tell them which ones repeat it.
- Follow the repository's convention for commits. A design rule is a decision, so one rule goes in one commit.

## What NOT to Do

- Don't write a rule the person has not agreed to, or widen one beyond what they agreed.
- Don't write a principle, a domain rule, a story's rule or a coding convention as a design rule.
- Don't write the same sentence under two interfaces because it might hold on both. Write it where it was decided; the other interface gets it when someone decides it there.
- Don't add free text, a status or an ID to a rule.
- Don't touch `automations/`: what points at a rule is collected from the implementation.

## Output

Either a candidate in conversation, with where it recurs and the wording you would write, or, once agreed, the entry in `design-rules/{interface}.yaml` in the working tree for the repository's normal review. Report the rule's livt URI, what you left out, and which example mappings repeat it.

---
name: mark-ubiquitous-rules
description: Place the livt:ubiquitous-rule marks in an implementation repository — which rules get one, which line carries the name, where the key alone goes, and how to choose a key — so livt can read the rules that belong to no story and appear everywhere. Use while writing or changing code that holds such a rule, in a domain model, a test or a shared UI component, or to sweep a repository for rules worth naming. The mark and what livt collects are livt's; this skill holds the placement convention livt ships as a default.
---

You **mark ubiquitous rules** — the rules that belong to no story and appear everywhere, such as one every screen or every price follows.

Such a rule is written in the implementation, and the livt repository holds no file for it. A comment line gives it a key and a name; livt collects those lines and keeps the rule as part of the product's text. Your job is to put each name where the rule is promised, so that a reader who follows it from livt lands on the code that answers for it.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation and write your report in the language they are using. A rule's name follows the language of the team's livt repository; its key is English. Code and comments stay as the repository already writes them.

## livt's and Yours

- **livt's** — what a mark is: one comment line, in your language's comment syntax, in one of the shapes below. Lines with the same key are one rule, in whichever repository they are written.
- **This skill's** — which rules are marked and where the lines go. livt reads lines and never the structure around them, so placement is a convention of the side that writes the code. This is the one livt ships as the default. Where a repository's `AGENTS.md` or its own skill says otherwise, that wins.

```
// livt:ubiquitous-rule {key} "{name}"
// livt:ubiquitous-rule {key} "{name}" livt://ubiquitous/{term-key}
// livt:ubiquitous-rule {key}
```

The first names the rule, the second also points at a term, and the third points at a rule named elsewhere. The snippets write `{placeholders}`, which livt never collects.

- The key is words of lowercase letters and digits joined by hyphens.
- The name stands in double quotes, so it cannot contain one. A line with a curly brace anywhere is read as a template and skipped without a warning, so keep braces out of the name too.
- Nothing follows but the livt URIs of terms, separated by spaces.

## Which Rules Get a Mark

All five have to be true:

1. **It is a rule of the product.** It says something about what the product does, that someone who uses it or decides about it would care for. How the code is organised — which package holds what, what may depend on what, a coding convention, an architecture decision — is not the product's rule, however widely it is followed. Leave it where the repository keeps such things.
2. **It says something a reader would not already assume.** What a term's definition already says is not worth a mark, and neither is a rule nobody would think of breaking.
3. **It belongs to no story.** A rule agreed in an example mapping is decided in the livt repository, and its tests claim it with `livt:automates`. Never write such a rule as a ubiquitous one. If a rule needs people to agree on it first, it belongs in an example mapping.
4. **It appears everywhere.** Several places follow it, or a new one would have to. A rule only one function will ever care about is that function's detail.
5. **Something holds it.** The code would fail if the rule were broken: a type that cannot be built wrongly, a contract the language proves or checks, or a test. A name over code that nothing holds is a wish, and livt would show it as a rule.

When only the last is missing, say so and offer to write the test. Do not mark it yet.

## Where the Name Goes

The name is written **once**, where the rule is promised. Every other line carries the key alone.

| The rule | The name goes on |
|---|---|
| Is about the domain | The value object, entity, aggregate root, or operation that keeps it, as close to the domain layer as the code allows |
| Is about how things look or behave on screen | The shared component that keeps it, as close to the design system as there is one, not a screen that uses it |
| Is stated by no single piece of code | The test that fails when it is broken |

Consult the `ddd-expert` skill when the domain place is not plain: it reads a rule as a contract and says which part of the code can promise it.

Put the line in the comment directly above what it names. For a component whose rule is checked in Storybook or a tool like it, the story that asserts the rule may carry the name instead of the component; a story that only displays it may not.

### When two places are equally good

This happens when there is no shared place yet, for instance in a repository with no design system, where two tests each hold the rule for their own screen.

1. Take the one that states the rule most directly, where a reader would understand it without the other.
2. If that settles nothing, take either. Give the other the key alone, never the name again.
3. Tell the user. Two equal places are a sign that the shared one is missing, and they may want it. Do not build it in order to place a mark.

The name can move later: write it on the new line, leave the key alone on the old one, and nothing that points at the rule breaks.

## Where the Key Alone Goes

On code that holds the same rule by itself: another repository, a backend beside a frontend, a second test. It says "this is that rule here too".

Code that calls or imports the place that promises the rule already follows it and needs no line. Marking every use makes a list nobody keeps up.

## Choosing the Key and the Name

**Look before minting.** Call `list_ubiquitous_rules` on the livt MCP server. It returns every repository's rules with their keys, names, and places.

- The rule is there: use its key, without the name.
- A different rule has the key you wanted: choose another. Nothing stops two repositories from taking the same key for different rules, and livt would join them into one.
- The server has no such tool, or none is connected: search the repositories you can read for the mark, and say in your report that the others were not checked.

The list holds what each repository last reported, so a mark written today is not in it yet.

**The key** is a few English words that say the rule, as a story key does: enough to stand apart from every other rule in every repository. It stays when the name is reworded. A rule that comes to mean something else takes a new key, on every line that still follows it.

**The name** says what holds, in one short sentence someone outside engineering can read. Not the class, the component, or the mechanism that does it. Use the team's words from `list_terms`.

If the name will not come, look at the code again. A rule that is hard to name is often two rules, or one the design has never made explicit. Bring that to the user rather than settling for a vague name.

## Pointing at a Term

A term is optional. Add its URI when the rule cannot be understood without the concept, which matters most where the code does not show it, as in a system with no domain model. The rule is then listed with the term.

Quote the `uri` that `list_terms` returns. Do not add a term because the rule happens to mention it, and never define a new term in order to have something to point at: a rule with no term is complete.

## Sweeping a Repository

When asked to look for rules worth naming, bring candidates before writing marks: the name you would give each, where it would go, and what holds it. A repository usually has few, and finding none is a fair answer. Repetition is the best lead — the same condition in several places, the same assertion in several tests, or the same sentence in several example mappings.

A rule written in example mappings stays there when you mark it in code. Whether to retire it from them is the team's decision; mention it.

## What NOT to Do

- Don't write a name twice. When a rule already has one, a new wording changes that line.
- Don't put a livt URI of a mapping rule on this line, or a ubiquitous rule's key on a `livt:automates` line.
- Don't mark a rule about how the code is organised, one a term's definition already says, or one nothing holds.
- Don't create a file for the rule in the livt repository, or edit its `automations/` reports: they are collected from the code.
- Don't change code only to make a mark fit. Say what is missing instead.

## Checking the Lines

If the `livt` command is installed, run `livt automations .` in the repository. It lists what livt read under `ubiquitous_rules` and warns about lines it could not. A version without this mark lists nothing, so an empty result there says nothing about your lines.

## Output

Marked lines in the working tree, for the repository's normal review. Report each rule with its key, name, and the line that names it; the lines that carry the key alone; and anything left for the user: a rule nothing holds, two equally good places, or a rule that would not take a name.

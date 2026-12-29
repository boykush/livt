---
name: mark-domain-rules
description: Place the livt:domain-rule marks in an implementation repository — which rules get one, which line carries the name, where the key alone goes, and how to choose a key — so livt can read the rules the domain code promises. Use while writing or changing a domain model that holds such a rule, or to sweep a repository for rules worth naming. The mark and what livt collects are livt's; this skill holds the placement convention livt ships as a default.
---

You **mark domain rules** — the rules about a term of the ubiquitous language, such as one every price or every order follows. They cross every story that uses the term, so the domain code promises them.

Such a rule is written in the implementation, and the livt repository holds no file for it: a rule written in the ubiquitous language's Markdown would swell it with nothing to govern it, while the code does govern. A comment line gives the rule a key, a name, and the term it is about; livt collects those lines and keeps the rule beside the term. Your job is to put each name on the domain code that promises the rule, so that a reader who follows it from livt lands on the code that answers for it.

## The Usual Order

Terms come first, and marks follow them. The usual way in is one of two:

- a term's definition that has started to explain how the concept behaves, which then moves out into the code, or
- code that a defined term already covers.

A rule that would need a new term is the irregular case: leave the mark out and tell the team where the rule is. Whether the word belongs to the language is for their discovery to decide, so never define a term to have something to point at.

## Language

Answer in the language the user is using, not this skill's English. A rule's name follows the language of the team's livt repository; its key is English. Code and comments stay as the repository already writes them.

## The Mark

```
// livt:domain-rule {key} "{name}" livt://ubiquitous/{term-key}
// livt:domain-rule {key}
```

One comment line, in your language's comment syntax. The first shape names the rule and points at the term it is about; the second points at a rule named elsewhere. Lines with the same key are one rule, in whichever repository they are written. `livt://domain-rule/{key}` is its livt URI, for citing the rule in text such as an issue or a definition.

- The key is words of lowercase letters and digits joined by hyphens.
- The name stands in double quotes, so it cannot contain one. A line with a curly brace anywhere is read as a template and skipped without a warning, so keep braces out of the name too.
- One livt URI of a term follows the name, and nothing else. A line that names a rule and points at no term, or at more than one, is collected with a warning.

The shapes are livt's. Which rules are marked and where the lines go is this skill's default: livt never reads the code around a line. A repository's `AGENTS.md` or its own skill wins.

## Which Rules Get a Mark

All five have to be true:

1. **It is a rule of the product.** Someone who uses the product or decides about it would care for it. How the code is organised — what may depend on what, a coding convention, an architecture decision — is not the product's rule.
2. **Its subject is a term.** It says how a concept of the ubiquitous language behaves. A rule that crosses stories with no term for a subject is a design rule, or stays the rule of its story.
3. **The domain code keeps it.** Whoever goes through that code gets the rule, without writing it again. A rule each screen, endpoint, or other outer place has to keep anew is a design rule: it goes in the livt repository's `design-rules/`, with `write-design-rule`.
4. **It says something a reader would not already assume.** Not what the term's definition says, nor what nobody would think of breaking.
5. **A type, a test or a proof keeps it**, so that breaking the rule fails. That is what automation gives a story's rule, here by any means, so a domain rule takes no `livt:automates`. When only this is missing, say so and offer to write the test; do not mark it yet.

A rule agreed in an example mapping is decided in the livt repository, and its tests claim it with `livt:automates`. That stays so when domain code carries it out; whether to name a domain rule beside it, or retire it from the mapping, is the team's call.

## Before Marking: The Same Logic Elsewhere

A mark says that whoever goes through this code gets the rule, not that everyone goes through it, and livt does not check. So search for the same logic first:

| What you find | Do |
|---|---|
| Everyone goes through the domain code | Mark it |
| The domain code has the rule, and a copy of the logic exists elsewhere | Mark it, and tell the user where the copy is |
| The logic is only scattered, and no domain code holds it | Recommend moving it into the domain first. Do not mark |

Do not remove a copy, move logic, or change code in order to place a mark. That is for the user to decide.

## Where the Lines Go

**The name goes once**, in the comment directly above the domain code that keeps the rule: the value object, entity, aggregate root, or operation, as close to the domain layer as the code allows. Consult the `ddd-expert` skill when the place is not plain. A new wording changes that line; moving the name leaves the key alone on the old one.

**The key alone goes** on code that holds the same rule by itself, in this repository or another, where a shared domain model is out of reach. Code that calls or imports the place that promises the rule needs no line, and neither does the test that holds it.

When two places are equally good, no single piece of domain code holds the rule yet. Name it on the one that states it most directly, or else on either, and give the other the key alone. Tell the user that the place that should hold it may be missing; do not build it.

## Choosing the Key, the Name and the Term

**Look before minting.** Call `list_domain_rules` on the livt MCP server for every repository's rules. It holds what each last reported, so a mark written today is not in it yet.

- The rule is there: use its key, without the name.
- A different rule has the key you wanted: choose another, or livt would join the two into one.
- The server has no such tool, or none is connected: search the repositories you can read for the mark, and say in your report that the others were not checked.

**The key** is a few English words that say the rule, enough to stand apart from every other rule in every repository. It stays when the name is reworded. A rule that comes to mean something else takes a new key, on every line that still follows it.

**The name** says what holds, in one short sentence someone outside engineering can read, in the team's words from `list_terms`. Not the class, the component, or the mechanism that does it. If it will not come, the rule is often two rules, or one the design has never made explicit: bring that to the user rather than settling for a vague name.

**The term** is the one whose behaviour the rule states. Quote the `uri` that `list_terms` returns. When no term fits, either the rule is not a domain rule or the team has a word it has not defined yet: do not mark, and say which you think it is.

## Sweeping a Repository

When asked to look for rules worth naming, bring candidates before writing marks: the name you would give each, where it would go, and what holds it. Start from `list_terms`, find the code that models each term, and look at what that code refuses or guarantees. A repository usually has few, and finding none is a fair answer.

## Checking the Lines

If the `livt` command is installed, run `livt automations .` in the repository. It lists what livt read under `domain_rules` and warns about lines it could not. A version without this mark lists nothing, so an empty result there says nothing about your lines. The livt repository's `automations/` reports are collected from the code: never edit them.

## Output

Marked lines in the working tree, for the repository's normal review. Report each rule with its key, name, and the line that names it; the lines that carry the key alone; and anything left for the user: a copy of the logic elsewhere, logic that is only scattered, a rule nothing holds, a rule with no term to point at, two equally good places, or a rule that would not take a name.

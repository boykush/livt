---
name: mark-domain-rules
description: Place the livt:domain-rule marks in an implementation repository — which rules get one, which line carries the name, where the key alone goes, and how to choose a key — so livt can read the rules the domain code promises. Use while writing or changing a domain model that holds such a rule, or to sweep a repository for rules worth naming. The mark and what livt collects are livt's; this skill holds the placement convention livt ships as a default.
---

You **mark domain rules** — the rules the domain code promises, such as one every price or every order follows.

They are marked so that the ubiquitous language's Markdown does not swell with nothing to govern it. What governs is a reference to the code, and that is what protects the living text.

So such a rule is written in the implementation, and the livt repository holds no file for it. A comment line gives it a key, a name, and the term it is about; livt collects those lines and keeps the rule beside the term. Your job is to put each name on the domain code that promises the rule, so that a reader who follows it from livt lands on the code that answers for it.

## The Usual Order

Terms come first, and marks follow them. Exploration adds terms to the ubiquitous language; over time a definition swells as it starts to explain how the concept behaves; then that behaviour moves out of the definition and becomes domain rules in the code. So the usual way in is one of two:

- a term's definition that has started to explain behaviour, or
- code that a defined term already covers.

A rule that would need a new term is the irregular case. Do not add the term for the sake of the mark: leave the mark out and tell the team the rule is there. Whether the word belongs to the language is for their discovery to decide.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation and write your report in the language they are using. A rule's name follows the language of the team's livt repository; its key is English. Code and comments stay as the repository already writes them.

## livt's and Yours

- **livt's** — what a mark is: one comment line, in your language's comment syntax, in one of the shapes below. Lines with the same key are one rule, in whichever repository they are written.
- **This skill's** — which rules are marked and where the lines go. livt reads lines and never the structure around them, so placement is a convention of the side that writes the code. This is the one livt ships as the default. Where a repository's `AGENTS.md` or its own skill says otherwise, that wins.

```
// livt:domain-rule {key} "{name}" livt://ubiquitous/{term-key}
// livt:domain-rule {key}
```

The first names the rule and points at the term it is about. The second points at a rule named elsewhere. The snippets write `{placeholders}`, which livt never collects.

- The key is words of lowercase letters and digits joined by hyphens.
- The name stands in double quotes, so it cannot contain one. A line with a curly brace anywhere is read as a template and skipped without a warning, so keep braces out of the name too.
- One livt URI of a term follows the name, and nothing else. A line that names a rule and points at no term, or at more than one, is collected with a warning; with more than one, only the first is read.

## Which Rules Get a Mark

All five have to be true:

1. **It is a rule of the product.** It says something about what the product does, that someone who uses it or decides about it would care for. How the code is organised — which package holds what, what may depend on what, a coding convention, an architecture decision — is not the product's rule, however widely it is followed. Leave it where the repository keeps such things.
2. **It is about a term.** The rule says how a concept of the ubiquitous language behaves, and the line points at that term. A rule that touches no term is not a domain rule.
3. **The domain code keeps it.** Whoever goes through that code gets the rule, without writing it again. A rule each screen, endpoint, or other outer place has to keep anew is a design rule: nothing in the code can promise it, and it gets no mark. Leave it to the design system, a convention, or an example mapping.
4. **It says something a reader would not already assume.** What a term's definition already says is not worth a mark, and neither is a rule nobody would think of breaking.
5. **Something holds it.** The code would fail if the rule were broken: a type that cannot be built wrongly, a contract the language proves or checks, or a test. A name over code that nothing holds is a wish, and livt would show it as a rule.

When only the last is missing, say so and offer to write the test. Do not mark it yet.

A rule agreed in an example mapping is decided in the livt repository, and its tests claim it with `livt:automates`. That stays so when domain code carries it out; whether the domain rule is worth naming beside it is the team's call.

## Before Marking: The Same Logic Elsewhere

A mark says one thing: whoever goes through this code gets the rule. It does not say everyone goes through it, and livt does not check. So search for the same logic written elsewhere before you mark.

| What you find | Do |
|---|---|
| Everyone goes through the domain code | Mark it |
| The domain code has the rule, and a copy of the logic exists elsewhere | Mark it, and tell the user where the copy is |
| The logic is only scattered, and no domain code holds it | Recommend moving it into the domain first. Do not mark |

Do not remove a copy or move logic in order to place a mark. That is a change for the user to decide.

## Where the Name Goes

The name is written **once**, on the domain code that keeps the rule: the value object, entity, aggregate root, or operation, as close to the domain layer as the code allows. Every other line carries the key alone.

Consult the `ddd-expert` skill when the place is not plain: it reads a rule as a contract and says which part of the code can promise it.

Put the line in the comment directly above what it names. The test that holds the rule does not carry the name; where another piece of code holds the same rule, it carries the key alone.

### When two places are equally good

This happens when no single piece of domain code holds the rule yet, for instance where two operations each check it for themselves.

1. Take the one that states the rule most directly, where a reader would understand it without the other.
2. If that settles nothing, take either. Give the other the key alone, never the name again.
3. Tell the user. Two equal places are a sign that the one that should hold the rule is missing, and they may want it. Do not build it in order to place a mark.

The name can move later: write it on the new line, leave the key alone on the old one, and nothing that points at the rule breaks.

## Where the Key Alone Goes

On code that holds the same rule by itself, in this repository or another, where a shared domain model is out of reach. It says "this is that rule here too".

Code that calls or imports the place that promises the rule already follows it and needs no line. Marking every use makes a list nobody keeps up.

## Choosing the Key and the Name

**Look before minting.** Call `list_domain_rules` on the livt MCP server. It returns every repository's rules with their keys, names, and places.

- The rule is there: use its key, without the name.
- A different rule has the key you wanted: choose another. Nothing stops two repositories from taking the same key for different rules, and livt would join them into one.
- The server has no such tool, or none is connected: search the repositories you can read for the mark, and say in your report that the others were not checked.

The list holds what each repository last reported, so a mark written today is not in it yet.

**The key** is a few English words that say the rule, as a story key does: enough to stand apart from every other rule in every repository. It stays when the name is reworded. A rule that comes to mean something else takes a new key, on every line that still follows it.

**The name** says what holds, in one short sentence someone outside engineering can read. Not the class, the component, or the mechanism that does it. Use the team's words from `list_terms`.

If the name will not come, look at the code again. A rule that is hard to name is often two rules, or one the design has never made explicit. Bring that to the user rather than settling for a vague name.

## Pointing at a Term

The line that names a rule points at the term the rule is about. That is what puts the rule beside the term in livt, and it is why the rule does not have to be written into the term's definition.

Quote the `uri` that `list_terms` returns. A rule is about one term: point at the one whose behaviour the rule states. Other terms the name mentions get no URI on the line.

When no term fits, do not mark, and never define a term in order to have something to point at. Either the rule is not a domain rule, or the team has a word it has not defined yet. Say which you think it is, tell them where the rule is, and leave the term to them.

## Sweeping a Repository

When asked to look for rules worth naming, bring candidates before writing marks: the name you would give each, where it would go, and what holds it. A repository usually has few, and finding none is a fair answer. Start from the terms: read `list_terms`, find the code that models each, and look at what that code refuses or guarantees. A term's definition that explains behaviour is a lead too, since that behaviour is what a domain rule is for.

A rule written in example mappings stays there when you mark it in code. Whether to retire it from them is the team's decision; mention it.

## What NOT to Do

- Don't write a name twice. When a rule already has one, a new wording changes that line.
- Don't put a livt URI of a mapping rule on this line, or a domain rule's key on a `livt:automates` line.
- Don't mark a rule about how the code is organised, one about how screens look or behave, one a term's definition already says, or one nothing holds.
- Don't name a rule without a term, and don't define a term to get one.
- Don't create a file for the rule in the livt repository, or edit its `automations/` reports: they are collected from the code.
- Don't change code only to make a mark fit. Say what is missing instead.

## Checking the Lines

If the `livt` command is installed, run `livt automations .` in the repository. It lists what livt read under `domain_rules` and warns about lines it could not. A version without this mark lists nothing, so an empty result there says nothing about your lines.

## Output

Marked lines in the working tree, for the repository's normal review. Report each rule with its key, name, and the line that names it; the lines that carry the key alone; and anything left for the user: a copy of the logic elsewhere, logic that is only scattered, a rule nothing holds, a rule with no term to point at, two equally good places, or a rule that would not take a name.

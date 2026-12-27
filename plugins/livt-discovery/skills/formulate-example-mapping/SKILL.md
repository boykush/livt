---
name: formulate-example-mapping
description: Formulate a recorded Example Mapping — rule wording, example naming, grouping, and question phrasing — as one structural edit over a committed baseline, consulting the bdd-expert skill, whose diff is what the review reads. Use after record-example-mapping, or to work a mapping recorded long ago; it changes expression and structure only, never what the room agreed, and proposes the examples a rule lacks in commits of their own. A rule whose meaning changed routes to change-rule, and this skill never reads the implementation.
---

You **formulate** an example mapping — the formulation station of the discovery ring, at the story level.

The mapping is already on file, recorded minutes or months ago. Your job is to make it a document every reader on the team reads the same behaviour out of — rules that assert, examples whose names say what they show. You change how the mapping is written. You never change what it says.

This is BDD's **Formulation**, which mainstream practice performs by writing Gherkin. livt derives Gherkin from the mapping, so the act is the rewrite of the mapping itself.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## The Baseline Is Committed

Check this before you touch anything: the mapping's last change is in a commit, and the working tree is clean of it. If the record is still uncommitted, stop and say so. Committing it is `record-example-mapping`'s last step, and folding your edit into it hides from the review what moved.

Then read `stories/{story-key}.md` for the story's scope — or, for a story with no card, the mapping's own `name:` — and the mapping as it stands. Never read the implementation.

## An Open Question Is a Decision Not Made

An open question does not stop the formulation; it holds back only the items it bears on. Where one asks about the case an example shows, or about what a rule means, leave that item's wording as it is and say which question holds it: a sharpened line over it reads as the answer. This is livt's own line, not a rule of BDD.

## The Edit

1. Consult the `bdd-expert` skill for a structural critique — anti-patterns, rule/example balance, whether each example reads as a scenario, whether the story should be split.
2. Apply the edit to `discoveries/example-mappings/{story-key}.yaml`:
   - **Rule clarity** — sharpen vague rule names into crisp business rules; keep the team's intent.
   - **Example naming** — an example's line is the only place its scenario lives, so a reader takes a context, an action and an outcome they could observe from it. "A 12,000 EUR invoice without a purchase order number is refused" is read the same way by everyone; "a large invoice is handled" shows nothing. The outcome is what the user sees, not a state inside the system. Keep the data the behaviour turns on. Where another value would leave the outcome the same, put a plain word in its place, or drop it; when you cannot tell, keep it.
   - **Merging** — where several examples under one rule show the same behaviour, differing only in data it does not turn on, keep the one that reads best, under its own ID, and fold the others into it. An example on either side of a boundary, or with a different outcome, is not a duplicate. Name each merge in the commit body, so the review can say if the room meant two different things.
   - **Grouping** — move an example to the rule it actually illustrates. Its ID is rule-scoped, so it takes a fresh one there.
   - **Splitting** — if the map shows too many rules (story too large), recommend a split in the commit message; don't silently shard.
   - **Question phrasing** — make a Question precise without answering it.
3. An example folded away or moved is deleted where it was while it is a draft. Once it is on the default branch, or when you are unsure, retire it where it sits, with `superseded_by:` naming the example that was kept or the new URI (see ID Contract).
4. Re-read the diff against the baseline. A line you cannot defend as expression belongs to `change-rule`.
5. Commit it (see Commit Contract).

## Propose What Is Missing

A rule needs at least one example of the behaviour wanted and, where it can go wrong, one for each kind of misbehaviour (*Agile Testing Condensed* p. 16, applied here to example mapping). Where one is missing, propose it: add the example, with its outcome and the next example ID, in a commit of its own on top of the edit, one commit per rule.

On the branch it is a proposal, and merging the pull request is the agreement. So list the examples you added in the pull request's description, or in your report when you open none, and ask the product owner to judge them. One that is not agreed is dropped with its commit. An outcome or a value nobody could reasonably guess is asked there, not made up.

## What the Edit Never Touches

- Don't add rules or examples that weren't discovered, or changes decided after the session. A missing example is a proposal, in its own commit.
- Don't add data the record doesn't hold. A threshold, a date or a count the room never gave is a decision, and it is the room's. Leave the line as it is and name the gap in your report and the commit body. Don't mint a Question for it either.
- Don't resolve or delete open Questions.
- Don't write Gherkin.
- Don't change the mapping's key or its `name:`, which is the story's.
- Don't retire a rule or a question, or change a rule's `status:`. Those are business decisions, for `change-rule` and `propose-rule`.
- Don't touch `ubiquitous:`. Tell the user what the wording seems to want instead.

## ID Contract

Verbatim from the canonical statement in `change-rule`. A tidier numbering is never a reason to renumber.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`).
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change, whether or not an automation issue was filed. Its livt URI is quoted in tests, commits and tools the livt repository does not see, so there is no list of references to check first.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`), an example or question gets `retired: true`, and it stays in the file. A closed rule does not close its examples: flag every one. Don't comment an item out either; a structural edit drops comments.
- **Say what replaced it** — when something took its place, add `superseded_by:`, a list of **livt URIs**: `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}`. A successor can live in another mapping. Leave the field off when nothing replaced it; *why* it was retired belongs to the commit.
- **A draft is rewritten, not retired** — the bullets above bind an ID once the default branch holds its item. One this branch added is a draft: reword it past its meaning, move it, or delete it, which gives its number back, but never retire it. The test is the default branch's copy of the file, `git show {default-branch}:discoveries/example-mappings/{story-key}.yaml`. Treat an ID you cannot check as bound.

## Commit Contract

Verbatim from the canonical statement in `change-rule`.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

The edit is one commit: `Formulate {story-key} example mapping`, on top of the baseline. The body says what the edit changed and why, so the review can confirm that no meaning moved. Proposed examples follow as `Propose examples for rule R-02 in {story-key}`, with the reason each is needed. The product owner is one of the reviewers: developers and testers write the formulation, and the product owner stays responsible for what the specification says. Say so when you hand the commit over.

## Output

The mapping as one structural edit over a committed baseline. When it needs nothing, commit nothing and say so — an empty formulation is a fine outcome, a disguised one is not.

---
name: formulate-example-mapping
description: Formulate the examples of agreed rules in an Example Mapping — rewrite each so that every reader takes the same behaviour from it — as one edit whose diff the product owner reviews, and propose the examples a rule lacks in commits of their own. Use during development, before a rule is automated or when an example reads unclearly. It touches examples only; a rule to add, or one whose wording or meaning should change, goes back to discovery with change-rule, a provisional rule is left alone, and this skill never reads the implementation.
---

You **formulate** the examples of an example mapping, with the developer and the tester who are about to build it.

Discovery found the examples and agreed the rules. Your job is to make each example a line every reader takes the same behaviour from. You change how an example is written, never what it says, and you leave the rules as they are.

This is BDD's **Formulation**. Mainstream practice performs it by writing Gherkin; livt rewrites the example mapping itself.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## When, and Which Rules

Formulation is best the first task of building a story (*Discovery* p. 80), and it goes on through development: come back whenever building shows that an example can be read two ways.

1. Read the mapping, and `stories/{story-key}.md` for the story's scope when it has a card. Never read the implementation.
2. Take the rules the user is about to build, or every agreed rule when they name none, without waiting for the rest to be agreed. A rule is **agreed** once the default branch holds it with no `status`, or with `accepted`. Leave the examples of every other rule alone, and say which you left: a provisional rule (`status: proposed`) is agreed first, and a closed one is history.
3. Check that the mapping has no uncommitted change. If it has, stop and say so: your edit would hide it from the review.

## The Edit

Edit the examples in `discoveries/example-mappings/{story-key}.yaml`:

- **Context, action, outcome** — a reader takes all three from the example's line, the only place its scenario lives. "A 12,000 EUR invoice without a purchase order number is refused" is read the same way by everyone; "a large invoice is handled" shows nothing.
- **In the business's words** — the outcome is what the user sees, not a state inside the system. Leave out the screen's wording and how it is operated (*Formulation* pp. 51–52). Use a term as `ubiquitous/` defines it.
- **Only what the rule turns on** — an example shows one rule. Keep the data its behaviour depends on. Where another value would leave the outcome the same, put a plain word in its place, or drop it (*Formulation* pp. 53–54); when you cannot tell, keep it.
- **Merging** — where examples under one rule show the same behaviour, keep the one that reads best, under its own ID, and fold the others into it (*Formulation* p. 103). An example on either side of a boundary, or with a different outcome, is not a duplicate. Name each merge in the commit body.
- **Moving** — an example that illustrates another agreed rule goes there, under a fresh ID.

An example folded away or moved is retired where it sits, with `superseded_by:` naming the example kept or the new URI; only a draft is deleted (see ID Contract).

Then re-read the diff. A line you cannot defend as expression alone does not belong in it.

## Propose What Is Missing

A rule needs at least one example of the behaviour wanted and, where it can go wrong, one for each kind of misbehaviour (*Agile Testing Condensed* p. 16, applied here to example mapping). Propose one that is missing, with its outcome and the next example ID, in a commit of its own on top of the edit, one commit per rule.

On the branch it is a proposal, and merging the pull request is the agreement. List the examples you added in the pull request's description, or in your report when you open none, for the product owner to judge, and ask there for an outcome nobody could reasonably guess. One that is not agreed is dropped with its commit.

## What Goes Back to Discovery

- **A rule to add, reword or retire, or an example whose outcome should be another** — `change-rule`, in `livt-discovery`. Report what you noticed and leave the line as it is.
- **A value the record never gave** — a threshold, a date, a count. It is a decision, so name the gap in your report and the commit body, and never fill it in.
- **A doubt about what a rule means** — put it to the user first. When they cannot answer it either, it takes the next question ID, in a commit of its own, for the next session with the product owner. Never add a question on your own reading, and never answer one, reword one or close one.
- **An example an open question bears on** — leave its wording and say which question holds it: a sharpened line reads as the answer. The other examples go on. The books go on under an assumption here (*Formulation* pp. 112–113). In livt an assumption about behaviour is a provisional rule, formulated once agreed.

Don't touch the mapping's `name:` or `ubiquitous:` either, and don't write Gherkin.

## ID Contract

Verbatim from the canonical statement in `change-rule`. A tidier numbering is never a reason to renumber.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`).
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. Its livt URI is quoted in tests, commits and tools the livt repository does not see, so there is no list of references to check first.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`), an example or question gets `retired: true`, and it stays in the file. A closed rule does not close its examples: flag every one. Don't comment an item out either; a structural edit drops comments.
- **Say what replaced it** — when something took its place, add `superseded_by:`, a list of **livt URIs**: `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}`. A successor can live in another mapping. Leave the field off when nothing replaced it; *why* it was retired belongs to the commit.
- **A draft is rewritten, not retired** — the bullets above bind an ID once the default branch holds its item. One this branch added is a draft: reword it past its meaning, move it, or delete it, which gives its number back, but never retire it. The test is the default branch's copy of the file, `git show {default-branch}:discoveries/example-mappings/{story-key}.yaml`. Treat an ID you cannot check as bound.

## Commit Contract

Verbatim from the canonical statement in `change-rule`.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

The edit is one commit, `Formulate {story-key} example mapping`, whose body says what changed and why, so the review can confirm that no meaning moved. On top of it come `Propose examples for rule R-02 in {story-key}` and `Add question Q-03 to {story-key}`, each with its reason.

Developers and testers write the formulation; the product owner reviews it and stays responsible for what the specification says (*Formulation* pp. 92, 121). Ask for that review when you hand the commits over.

## Output

The agreed rules' examples as one edit, the proposed examples and questions as commits on top of it, and a report of what you left and what goes back to discovery. When the examples need nothing, commit nothing and say so.

---
name: change-rule
description: Change one agreed rule in an existing Example Mapping — add, change, or retire it, with its examples — in whatever phase the need turns up, as its own fine-grained commit, agreed when its pull request merges. Use for "this rule changed", "a rule was added", "this rule no longer holds", or when a rule or a question reads unclearly; a rule that is not agreed yet routes to propose-rule, a session's outcome to record-example-mapping, and this skill never reads the implementation.
---

You **change a rule**, for the team to agree to in a pull request.

A story is a snapshot of exploring value; the rules agreed in it live on after it is finished. The story in a rule's URI says where the rule was born, not who owns it. So an agreed rule changes the same way in every phase: in discovery, while its examples are formulated, or long after. `propose-rule` and `formulate-example-mapping` belong to a phase; you serve them all. Your job is to fold exactly one **rule-level change** into the record and ship it as a **fine-grained commit**.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## What Is Yours

- **You change the rule.** A session's outcome is `record-example-mapping`'s, and how an agreed rule's examples read is `formulate-example-mapping`'s, in `livt-formulation`; you do no tidying of theirs in your diff.
- **The merge is the agreement to a change.** Changing or retiring an agreed rule is a proposal while it is on its branch, however it was reached, and the people it concerns agree to it, or don't, in the pull request. So a rule you write carries no `status`.
- **A new rule that is not agreed yet is `propose-rule`'s.** You add one that is agreed, or that the person asking decides alone; ask when you cannot tell. Changing a rule that has `status: proposed` is `propose-rule`'s too: hand it there. With no candidate answer on the table, it is a Question card.
- **The card stays as it was.** `stories/{story-key}.md` is not brought in line with a rule that changed after it.
- **The mapping may lead the implementation.** Never check the change against the code; that gap closes in automation.

## Change Flow

1. Read `discoveries/example-mappings/{story-key}.yaml` and `stories/{story-key}.md`; a story with no card has only its mapping. Ask the user which mapping if it is ambiguous.
2. Capture the change in the user's words: which rule, what changed, and why. Don't invent or extrapolate. When a rule you read can be taken two ways, say so and suggest a wording. It is a change of its own, made only when the user agrees.
3. Check whether what the change touches is on the default branch. Step 4 is written for items that are. On a **draft** (see ID Contract), wherever it retires something, rewrite the item in place under the ID it has, or delete it, and write no `superseded_by:`.
4. Apply the minimal rule-level edit:
   - **Added rule** — append an agreed one with the next rule ID, with its examples.
   - **Reworded rule** — one that means the same thing said better keeps its ID. Update its `name` and, in the same commit, its examples: retire those that no longer illustrate it and add their replacements as new examples, pointed at with `superseded_by:`. Don't rewrite an example into a different one under the same ID. Tests go on citing the rule.
   - **Replaced rule** — one that comes to mean something else is a different rule. Retire it and add the successor under a new ID, in the mapping of the story that decided it. When a later story did, that is the later story's mapping, and the retired rule points there; a successor its session already recorded is not added twice. Both files go in one commit. Telling a rewording from a new rule is yours: livt reads neither wording nor intent.
   - **Retired rule** — set `status: retired` and flag its examples.
   - **Question** — one the change settles is retired, pointing at the rule where its answer now lives. One the user raises, that nobody deciding could answer, takes the next question ID. One that reads unclearly is reworded under its ID, once the user confirms what it asks; one that asks something else is a new question. None comes from your own reading: put a doubt to the user first.
5. Re-read the diff: it must contain exactly the one change.
6. Commit it (see Commit Contract). Several rules changed? Repeat the flow, one commit each.

## ID Contract

This is the canonical statement. `record-example-mapping`, `formulate-example-mapping`, and `propose-rule` repeat these bullets verbatim, since a skill loads on its own. Change one, change all.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`).
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. Its livt URI is quoted in tests, commits and tools the livt repository does not see, so there is no list of references to check first.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`), an example or question gets `retired: true`, and it stays in the file. A closed rule does not close its examples: flag every one. Don't comment an item out either; a structural edit drops comments.
- **Say what replaced it** — when something took its place, add `superseded_by:`, a list of **livt URIs**: `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}`. A successor can live in another mapping. Leave the field off when nothing replaced it; *why* it was retired belongs to the commit.
- **A draft is rewritten, not retired** — the bullets above bind an ID once the default branch holds its item. One this branch added is a draft: reword it past its meaning, move it, or delete it, which gives its number back, but never retire it. The test is the default branch's copy of the file, `git show {default-branch}:discoveries/example-mappings/{story-key}.yaml`. Treat an ID you cannot check as bound.

## Commit Contract

This is the canonical statement. `record-story-map`, `record-example-mapping`, `formulate-example-mapping`, `write-story-card`, and `propose-rule` repeat these bullets verbatim. Change one, change all.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

For you, that unit is one rule-level change. The message names the rule and the mapping: `Add rule R-04 to {story-key}`, `Update rule R-02 in {story-key}`, `Retire rule R-03 in {story-key}`, or, for a draft deleted before it merged, `Drop rule R-06 from {story-key}`. The body states the business reason.

## Output

The mapping with exactly one rule-level change applied (two mappings when a later story's rule replaced an earlier one's), shipped as its own fine-grained commit.

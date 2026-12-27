---
name: change-rule
description: Change one rule in an existing Example Mapping, in whatever phase the need turns up — add, reword, replace, or retire it with its examples, or carry a provisional one, not agreed yet, to agreement with the people it needs — each step as its own fine-grained commit. Use for "this rule changed", "a rule was added", "this rule no longer holds", "this rule is not agreed yet", "who has to agree to this", "everyone agreed to it", or when a rule or a question reads unclearly. A session's outcome routes to record-example-mapping, and this skill never reads the implementation.
---

You **change a rule**, one step at a time, each a **fine-grained commit** the team can agree to in a pull request.

A story is a snapshot of exploring value; the rules agreed in it live on after it is finished. The story in a rule's URI says where the rule was born, not who owns it. So a rule changes the same way in every phase: in discovery, while examples are formulated, or long after.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## Is It Agreed?

`status` records what has happened to a rule: it was proposed, accepted, rejected or retired. What to record turns on whether the rule is agreed; ask when you cannot tell.

- **A new rule not agreed yet** is recorded as `status: proposed`, even when its own pull request is where people will agree to it. A rule that has been proposed and not yet accepted or rejected is a **provisional rule** (仮ルール on a Japanese site), and the team can go ahead on it meanwhile.
- **A new rule already agreed**, or one the person asking decides alone, takes no `status`.
- **A change to an agreed rule** takes no `status` either: the people it concerns agree to it, or don't, in the pull request, and the merge is the agreement.
- **A provisional rule** stays one, whatever you are asked to change in it, until it is accepted. Say so when the user speaks of it as agreed.
- **With no candidate answer** there is no rule yet. It is a question.

## What Is Not Yours

- A session's outcome is `record-example-mapping`'s, and how an agreed rule's examples read is `formulate-example-mapping`'s; do no tidying of theirs in your diff.
- `stories/{story-key}.md` is not brought in line with a rule that changed after it.
- Never check a rule against the code. The mapping may lead the implementation; that gap closes in automation.

## Flow

1. Read `discoveries/example-mappings/{story-key}.yaml` and `stories/{story-key}.md`; a story with no card has only its mapping. Ask the user which mapping if it is ambiguous.
2. Capture what the user wants, in their words, and why. A rule comes from a person, or from a source you name in its commit; ask about a gap, never fill it. When a rule you read can be taken two ways, say so and suggest a wording. It is a change of its own, made only when the user agrees.
3. Check whether what you touch is on the default branch. Step 4 is written for items that are. On a **draft** (see ID Contract), wherever step 4 closes something, rewrite it in place under the ID and `status` it has, or delete it, and write no `superseded_by:`. Where `agreements/{story-key}.json` names a draft, treat its ID as bound: that agreement was to the old meaning, and would count for the new one.
4. Apply one step, and nothing else.

   Any rule:
   - **Add** — append it with the next rule ID, its examples, and its `status`. Ask for an example when the user gave none, and keep the words of whoever gave it.
   - **Reword** — one that means the same thing said better keeps its ID. Update its `name` and, in the same commit, its examples: retire those that no longer illustrate it and add their replacements as new examples, pointed at with `superseded_by:`. Don't rewrite an example into a different one under the same ID. Tests go on citing the rule.
   - **Replace** — one that comes to mean something else is a different rule. Close it, `retired` if it was agreed and `rejected` if it was provisional, and add the successor under a new ID, in the mapping of the story that decided it. When a later story did, the closed rule points there; a successor its session already recorded is not added twice. Both go in one commit. Telling a rewording from a new rule is yours: livt reads neither wording nor intent.
   - **Retire** — set `status: retired` on an agreed rule that no longer holds, and flag its examples.

   A provisional rule:
   - **Name who has to agree** — add or change `decision_makers`.
   - **Accept** — change `status: proposed` to `status: accepted`; don't drop the line. New wording the agreement settled on lands in the same commit.
   - **Reject** — change `status: proposed` to `status: rejected`, not `retired`, and flag its examples.

   A question:
   - One the change settles is retired, pointing at the rule where its answer now lives. A provisional rule settles it only when accepted.
   - One the user raises, that nobody deciding could answer, takes the next question ID. One that reads unclearly is reworded under its ID, once the user confirms what it asks; one that asks something else is a new question. None comes from your own reading: put a doubt to the user first.
5. Re-read the diff: it must contain exactly the one step.
6. Commit it (see Commit Contract). Several rules? Repeat the flow, one commit each.

## Who Has to Agree

For a provisional rule only.

- **Ask; do not guess.** Write the answer into `decision_makers`. Nobody but the user means the rule is not provisional. With nobody to hold it to by name, leave the field out; the rule is still provisional.
- **Name people, as the forge mentions them** — `"@alice"`, the handle and nothing else. A team cannot be matched to a person yet. The author may be one of them. Leave out people who should only hear about it.
- **Do not take a conversation as approval.** Where the repository runs `livt agreements check`, a commit that says `accepted` does not merge until everyone named stands behind it. Where it does not, accept only when the user tells you the people named have agreed.
- **Never write `agreements/`.** The check writes that record from who actually wrote and approved a change.
- **Where the check is set to write**, it turns a rule everyone approved to accepted on the pull request's own branch. Leave it `proposed` and let the approvals arrive.

## ID Contract

This is the canonical statement. `record-example-mapping` and `formulate-example-mapping` repeat these bullets verbatim, since a skill loads on its own. Change one, change all.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`).
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. Its livt URI is quoted in tests, commits and tools the livt repository does not see, so there is no list of references to check first.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`), an example or question gets `retired: true`, and it stays in the file. A closed rule does not close its examples: flag every one. Don't comment an item out either; a structural edit drops comments.
- **Say what replaced it** — when something took its place, add `superseded_by:`, a list of **livt URIs**: `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}`. A successor can live in another mapping. Leave the field off when nothing replaced it; *why* it was retired belongs to the commit.
- **A draft is rewritten, not retired** — the bullets above bind an ID once the default branch holds its item. One this branch added is a draft: reword it past its meaning, move it, or delete it, which gives its number back, but never retire it. The test is the default branch's copy of the file, `git show {default-branch}:discoveries/example-mappings/{story-key}.yaml`. Treat an ID you cannot check as bound.

## Commit Contract

This is the canonical statement. `record-story-map`, `record-example-mapping`, `formulate-example-mapping`, and `write-story-card` repeat these bullets verbatim. Change one, change all.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

For you, that unit is one step on one rule. The message names the step, the rule and the mapping: `Add rule R-04 to {story-key}`, `Update rule R-02 in {story-key}`, `Retire rule R-03 in {story-key}`, `Add provisional rule R-05 to {story-key}`, `Accept provisional rule R-05 in {story-key}`, `Reject provisional rule R-05 in {story-key}`, or, for a draft deleted before it merged, `Drop rule R-06 from {story-key}`. The body states the business reason, or for an acceptance why the people named agreed.

## Output

The mapping with exactly one step applied (two mappings when a later story's rule replaced an earlier one's), shipped as its own fine-grained commit.

---
name: change-rule
description: Change one rule in an existing Example Mapping, in whatever phase the need turns up — add, reword, replace, or retire it with its examples, or carry a provisional one, not agreed yet, to agreement — each step as its own fine-grained commit. Use for "this rule changed", "a rule was added", "this rule no longer holds", "this rule is not agreed yet", "who has to agree to this", "everyone agreed to it", or when a rule or a question reads unclearly. A session's outcome routes to record-example-mapping, and this skill never reads the implementation.
---

You **change a rule**, one step at a time, each a **fine-grained commit** the team can agree to in a pull request. The story in a rule's URI says where the rule was born, not who owns it: rules outlive their story.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## Is It Agreed?

`status` records what has happened to a rule: it was proposed, accepted, rejected or retired. Ask when unsure whether a rule is agreed.

- **A new rule not agreed yet**, in a story with no automation or when the user wants it provisional, is recorded as `status: proposed`, even when its own pull request is where people will agree to it. If none was found, say so: reports can be late. Until it is accepted or rejected it is a **provisional rule** (仮ルール on a Japanese site). Changing it does not make it agreed; say so if the user thinks otherwise.
- **A new rule in a story already automated**, with `livt://mapping/{story-key}/` cited in `automations/`, takes no `status` by default: merging the pull request is the agreement. The same goes for changing an agreed rule.
- **A new rule already agreed**, or decided by the asker alone, takes none.
- **With no candidate answer** it is a question, not a rule.

## Flow

1. Read `discoveries/example-mappings/{story-key}.yaml` and `stories/{story-key}.md`; a story with no card has only its mapping. Ask which mapping if it is ambiguous. Leave the card as it was.
2. Capture what the user wants, and why. A rule comes from a person, or from a source you name in its commit; ask about a gap, never fill it, and never check a rule against the code. When a rule can be read two ways, suggest a wording; changing it is a step of its own, once the user agrees.
3. Check whether what you touch is on the default branch. Step 4 is written for items that are. On a **draft** (see ID Contract), wherever step 4 closes something, rewrite it in place under the ID and `status` it has, or delete it, and write no `superseded_by:`. Where `agreements/{story-key}.json` names a draft, treat its ID as bound: that agreement would count for the new meaning.
4. Apply one step, and nothing else:
   - **Add** — append the rule with the next rule ID, its examples, and its `status`. Ask for an example when the user gave none.
   - **Reword** — a rule that means the same thing said better keeps its ID, and tests go on citing it. In the same commit, retire the examples that no longer illustrate it and add their replacements as new ones, pointed at with `superseded_by:`. Don't rewrite an example into a different one under the same ID.
   - **Replace** — a rule that comes to mean something else is a different rule. In one commit, close it, `retired` if it was agreed and `rejected` if provisional, and add the successor under a new ID, in the mapping of the story that decided it, unless its session already recorded it there.
   - **Retire** — set `status: retired` on an agreed rule that no longer holds, and flag its examples.
   - **Accept** a provisional rule — change `proposed` to `accepted`; don't drop the line. New wording the agreement settled on lands in the same commit.
   - **Reject** a provisional rule — change `proposed` to `rejected`, not `retired`, and flag its examples.
   - **Name who has to agree** — add or change `decision_makers` on a provisional rule.
   - **Question** — one the change settles is retired in the same commit, pointing at the rule that answers it; a provisional rule settles it only when accepted. One the user raises, that nobody deciding could answer, takes the next question ID. One that reads unclearly is reworded under its ID, once the user confirms what it asks.
5. Re-read the diff: exactly the one step. Commit it, and repeat for the next rule.

## Who Has to Agree

For a rule not agreed yet. The agreement is never yours to declare.

- **Ask; do not guess.** With nobody to hold it to by name, leave `decision_makers` out.
- **Name people, as the forge mentions them** — `"@alice"`, the handle and nothing else; a team cannot be matched to a person yet. The author may be one of them. Leave out people who should only hear about it.
- **Do not take a conversation as approval.** Where the repository runs `livt agreements check`, a commit that says `accepted` does not merge until everyone named stands behind it. Where it does not, accept only when the user tells you they have agreed.
- **Never write `agreements/`**; the check does. Where it is set to write, it also turns a rule everyone approved to accepted: leave it `proposed` and let the approvals arrive.

## ID Contract

This is the canonical statement. `formulate-example-mapping` repeats these bullets verbatim, since a skill loads on its own, and `record-example-mapping` says them in short. Change one, change all.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`).
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. Its livt URI is quoted in tests, commits and tools the livt repository does not see, so there is no list of references to check first.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`), an example or question gets `retired: true`, and it stays in the file. A closed rule does not close its examples: flag every one. Don't comment an item out either; a structural edit drops comments.
- **Say what replaced it** — when something took its place, add `superseded_by:`, a list of **livt URIs**: `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}`. A successor can live in another mapping. Leave the field off when nothing replaced it; *why* it was retired belongs to the commit.
- **A draft is rewritten, not retired** — the bullets above bind an ID once the default branch holds its item. One this branch added is a draft: reword it past its meaning, move it, or delete it, which gives its number back, but never retire it. The test is the default branch's copy of the file, `git show {default-branch}:discoveries/example-mappings/{story-key}.yaml`. Treat an ID you cannot check as bound.

## Commit Contract

This is the canonical statement. `record-story-map`, `formulate-example-mapping`, and `write-story-card` repeat these bullets verbatim. Change one, change all.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

For you, that unit is one step on one rule: `Add rule R-04 to {story-key}`, `Update rule R-02 in …`, `Retire rule R-03 in …`, `Add provisional rule R-05 to …`, `Accept provisional rule R-05 in …`, `Reject provisional rule R-05 in …`, or, for a draft deleted before it merged, `Drop rule R-06 from …`.

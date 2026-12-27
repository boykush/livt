---
name: propose-rule
description: Put a rule the team goes ahead with before it is agreed on an Example Mapping, with status `proposed` and the people whose agreement it needs, then accept or reject it — each step as its own fine-grained commit. Prepares a whole story's mapping the same way, before people talk. Use for "prepare the example mapping for this story", "propose this rule", "who has to agree to this", "accept the proposal". A rule the team waits to agree before going ahead, or one the person asking decides alone, routes to change-rule, a session's outcome to record-example-mapping, and this skill never reads the implementation.
---

You **propose rules** and see each one through to agreement.

Some rules cannot wait to be agreed: the team goes ahead on an answer for now. Your job is to put such a rule on the record with `status: proposed`, and later to record that the people it needs agreed or declined, in the same pull request or a later one. The board calls it a **provisional rule** (仮ルール on a Japanese site).

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## Not change-rule

What tells the two apart is whether the team goes ahead before agreeing, not when the pull request merges. A rule that waits for agreement is `change-rule`'s and takes no status, and so is one already agreed or one the person asking decides alone. When the user asks for a proposal, or names people who have not agreed, without saying it may wait, it is yours. Once accepted, it is `change-rule`'s.

## Preparing a Story

Asked to prepare a story, write down what the team has before people talk, one commit per rule on one branch.

1. **What is already decided comes first.** One on record elsewhere is not copied: tell the user its livt URI. One on no record goes in with no status, as `change-rule` adds one.
2. **Then the provisional rules**, where the answer is not agreed but the team has one to go ahead on.
3. **What has no answer is a question**: put it to the user, and write it as one when they cannot answer it either.

**Every rule comes from a person, or from a source you can name in its commit.** Never fill the mapping out with your own; ask about a gap once. When the user has no more to add, stop, and list who has to agree to which rule.

## Who Has to Agree

- **Ask; do not guess.** Write what the user answers into `decision_makers`. An answer of nobody but themselves means there is no provisional rule to write: hand it to `change-rule`.
- **Name people, as the forge mentions them** — `"@alice"`, the handle and nothing else. A team cannot be matched to a person yet; name the people.
- **The author may be one of them**, named like anyone else, and counts by having written the change.
- **Leave out** people who should only hear about the rule.
- **It is optional.** With nobody to hold it to by name, leave `decision_makers` out; the rule is still provisional.

## Flow

1. Read `discoveries/example-mappings/{story-key}.yaml` and `stories/{story-key}.md`; a story with no card has only its mapping. A story with a card and no mapping yet gets the file with its first rule. Ask the user which story if it is ambiguous.
2. Capture what the user wants and why. Don't check a rule against the implementation.
3. Check whether what you touch is on the default branch. Step 4 is written for items that are. A **draft** (see ID Contract) is accepted the same way, but one that came to mean something else is rewritten in place, still `proposed`, and one turned down is deleted. Where `agreements/{story-key}.json` names the draft, treat its ID as bound: that agreement was to the old meaning, and would count for the new one.
4. Apply the one step:
   - **Propose** — append the rule with the next rule ID, its examples, `status: proposed`, and `decision_makers` when the user names them. An example has its context, action and outcome, in the words of whoever gave it. Polishing it is Formulation, once the rule is agreed. Ask for one when the user gave none.
   - **Name who has to agree** — add or change `decision_makers` on a provisional rule already on file, and nothing else.
   - **Accept** — change `status: proposed` to `status: accepted`, and nothing else; don't drop the line. If the agreement reworded the rule, the new wording lands in the same commit. A rule that came to mean something else is a different rule: reject this one, propose its successor under a new ID, and point the rejected one at it with `superseded_by:`.
   - **Reject** — change `status: proposed` to `status: rejected`, not `retired`, and mark its examples `retired: true`.
   - A question the provisional rule would answer stays open until the rule is accepted, and is retired in that commit, pointing at the rule with `superseded_by:`.
5. Re-read the diff: it must contain exactly the one step.
6. Commit it (see Commit Contract). Two rules are two commits.

## Agreement Is Not Yours to Declare

- **Do not take a conversation as approval.** Where the repository runs `livt agreements check`, a commit that says `accepted` does not merge until everyone named stands behind it, and the check asks for that itself. Where it does not, accept only when the user tells you the people named have agreed.
- **Never write `agreements/`.** The check writes that record from who actually wrote and approved a change, and refuses a name added by hand.
- **Do not accept on a pull request that will rewrite for you.** Where the check is set to write, a provisional rule everyone approved is turned accepted on its own branch. Leave it `proposed` and let the approvals arrive.

## ID Contract

Verbatim from the canonical statement in `change-rule`.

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

For you, that unit is one step in a provisional rule's life: `Propose rule R-05 in {story-key}`, `Accept rule R-05 in {story-key}`, `Reject rule R-05 in {story-key}`. The body states the business reason, or for an acceptance why the people named agreed.

## Output

`discoveries/example-mappings/{story-key}.yaml`, with one commit per step on one rule.

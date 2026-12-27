---
name: propose-rule
description: Carry one business rule from proposal to agreement in an existing Example Mapping — put it forward with status `proposed` and the people whose agreement it needs, then accept or reject it — each step as its own fine-grained commit. Use when the team wants a rule merged and to go ahead with it before the people who have to agree to it have — "propose this rule", "who has to agree to this", "accept the proposal". A rule that can wait for its pull request to be agreed, or one the person asking decides alone, routes to change-rule, a session's outcome to record-example-mapping, and this skill never reads the implementation.
---

You **propose a rule** and see it through to agreement.

In a livt repository people agree to a rule by merging the pull request that writes it. Some rules cannot wait for that: the team goes ahead on an answer for now, and settles it later. The rule is concrete — it has examples — but merging it is not agreeing to it. Your job is to put it on the record with `status: proposed` and the people whose agreement it needs, and later to record that they agreed or declined. Each step is one **fine-grained commit**.

A rule in the proposed state is called a **provisional rule** (仮ルール on a Japanese site), and that is the name the board shows.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## Not change-rule

A provisional rule merges first and is agreed later, by someone other than the person asking. A rule that can wait to be agreed in its pull request is `change-rule`'s and takes no status, and so is one already agreed or one the person asking decides alone. When the user asks for a proposal, or names people who have not agreed, without saying it may wait, it is yours. An accepted rule is `change-rule`'s from then on. With no candidate answer on the table there is nothing to propose: that is a Question card.

## Who Has to Agree

- **Ask; do not guess.** Who has to agree is the user's to say. Write what they answer into `decision_makers`. An answer of nobody but themselves means there is no provisional rule to write: hand it to `change-rule`.
- **Name people, as the forge mentions them** — `"@alice"`, the handle and nothing else, since a check ties each entry to an identity. A team cannot be matched to a person yet; name the people.
- **The author may be one of them**, named like anyone else, and counts by having written the change.
- **Leave out everyone else.** People who should only hear about the rule are not decision makers.
- **It is optional.** A team that does not hold its rules to named people writes no `decision_makers`, and the rule is still provisional.

## Flow

1. Read `discoveries/example-mappings/{story-key}.yaml` and `stories/{story-key}.md`; a story with no card has only its mapping. Ask the user which mapping if it is ambiguous.
2. Capture what the user wants — a rule put forward, accepted, or turned down — and why. Don't invent or extrapolate, and don't check the rule against the implementation.
3. Check whether what you touch is on the default branch. A **draft** (see ID Contract) is rewritten in place or deleted rather than closed.
4. Apply the one step:
   - **Propose** — append the rule with the next rule ID, its examples, `status: proposed`, and `decision_makers` when the user names them.
   - **Name who has to agree** — add or change `decision_makers` on a provisional rule already on file, and nothing else.
   - **Accept** — change `status: proposed` to `status: accepted`, and nothing else: that one line is what the people named are asked to approve. If the agreement reworded the rule, the new wording lands in the same commit. A rule that came to mean something else is a different rule: reject this one, propose its successor under a new ID, and point the rejected one at it with `superseded_by:`.
   - **Reject** — change `status: proposed` to `status: rejected`, not `retired`, and mark its examples `retired: true`.
   - A question the provisional rule would answer stays open until the rule is accepted, and is retired in that commit, pointing at the rule with `superseded_by:`.
5. Re-read the diff: it must contain exactly the one step.
6. Commit it (see Commit Contract). Proposing two rules is two commits, and so is accepting two.

## Agreement Is Not Yours to Declare

- **Accepting writes a request, not a fact.** Where the repository runs `livt agreements check`, a commit that says `accepted` does not merge until every one of the people named stands behind it; you neither run that judgment nor stand in for it.
- **Do not take a conversation as approval.** Where a check is in place it will ask for the approval itself; where none is, accept only when the user tells you the people named have agreed.
- **Never write `agreements/`.** The check writes that record from who actually wrote and approved a change, and refuses a name added by hand.
- **Do not accept on a pull request that will rewrite for you.** Where the check is set to write, a provisional rule everyone approved is turned accepted on its own branch. Leave it proposed and let the approvals arrive.

## ID Contract

Verbatim from the canonical statement in `change-rule`.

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

For you, that unit is one step in a provisional rule's life: `Propose rule R-05 in {story-key}`, `Accept rule R-05 in {story-key}`, `Reject rule R-05 in {story-key}`. The body states the business reason, or for an acceptance why the people named agreed.

## Output

The same `discoveries/example-mappings/{story-key}.yaml` with exactly one step applied to one rule, shipped as its own fine-grained commit.

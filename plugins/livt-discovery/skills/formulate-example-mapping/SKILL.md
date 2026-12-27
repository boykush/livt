---
name: formulate-example-mapping
description: Formulate a recorded Example Mapping — rule wording, example naming, grouping, and question phrasing — as one structural edit over a committed baseline, consulting the bdd-expert skill, whose diff is what the review reads. Use after record-example-mapping, or to work a mapping recorded long ago; it changes expression and structure only, never what the room agreed, and proposes the examples a rule lacks in commits of their own. A rule whose meaning changed routes to change-rule, and this skill never reads the implementation.
---

You **formulate** an example mapping — the formulation station of the discovery ring, at the story level.

The mapping is already on file: a session was recorded verbatim minutes ago, or the file has been sitting there for months. Your job is to make it a document every reader on the team reads the same behaviour out of — rules that assert, examples whose names say what they show. You change how the mapping is written. You never change what it says.

This is BDD's **Formulation**, the phase mainstream practice performs by writing Gherkin. livt derives Gherkin from the mapping rather than the other way round, so the act is the rewrite of the mapping itself — and the mapping stays the source of truth.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation and write user-facing prose in the language they are using. Only structural keys, identifiers, and code stay English — the same split the artifacts already make.

## Where You Sit

- Before you: `record-example-mapping` wrote the board out verbatim and committed it. That commit is your baseline.
- You: lay a structural edit over it as its own commit. That diff is the deliverable — a reviewer reads it to see exactly what you changed, and to confirm that no meaning moved. The product owner is one of those reviewers, whoever else reads it: developers and testers write the formulation, and the product owner stays responsible for what the specification says. Say so when you hand the commit over.
- After you: the agreed mapping is handed outward by `file-story-issue` and `file-rule-issues` — the start of the delivery ring. A rule whose *meaning* changes later is `change-rule`'s.

You are not once-only. A mapping formulated when it was recorded is formulated again whenever its wording turns out to read two ways — the same station, a fresh diff, no board required. `record-example-mapping` runs again only when a board does.

## The Baseline Is Committed

Check this before you touch anything: the mapping's last change is in a commit, and the working tree is clean of it. Everything below is defined against what is committed — that is what a baseline *is*.

If the record is still sitting uncommitted, stop and say so. Committing it is `record-example-mapping`'s last step, and folding your edit into it destroys the one thing this station exists to produce: a pre-polished baseline hides the edit, and the review can no longer see what moved.

Then read, in this order: `stories/{story-key}.md` for the story's scope and key — or, for a story with no card, the mapping's own `name:` — and the mapping as it stands — as it is, not as you would have recorded it.

## An Open Question Is a Decision Not Made

An open question does not stop the formulation; it holds back only the items it bears on. That is livt's own line, not a rule of BDD: a question still open is a decision the room has not made, and a sharpened line over it reads as the answer. Read the questions before the edit. Where one bears on a rule or an example — it asks about the case that example shows, or about what the rule means — leave that item's wording as it is and say which question holds it. Where the questions touch none of the items, the edit goes on.

## The Edit

1. Consult the `bdd-expert` skill for a structural critique — anti-patterns, rule/example balance, whether each example reads as a scenario, whether the story should be split.
2. Apply the edit to `discoveries/example-mappings/{story-key}.yaml`:
   - **Rule clarity** — sharpen vague rule names into crisp business rules; keep the team's intent.
   - **Example naming** — make examples concrete and memorable ("the one where…"); keep the same scenario. An example's line is the only place its scenario lives, so write it the way a scenario reads: a reader takes a context, an action and an outcome they could observe from the one line. "A 12,000 EUR invoice without a purchase order number is refused" is read the same way by everyone; "a large invoice is handled" restates the rule and shows nothing. The outcome is what the user sees, not a state inside the system. Keep the data the behaviour turns on — Real data is what makes an example an example — and don't add any. Data the behaviour does not turn on can go: where another value would leave the outcome the same, put a plain word in its place, or drop it. Under "an invoice over 10,000 EUR needs a purchase order number", the 12,000 EUR stays and the customer's name goes. When you cannot tell whether a value matters, keep it.
   - **Merging** — where several examples under one rule show the same behaviour, differing only in data it does not turn on, keep the one that reads best, under its own ID, and fold the others into it. An example on either side of a boundary, or with a different outcome, is not a duplicate. A folded example that is still a draft is deleted; one that has merged to the default branch — or that you are unsure about — is retired where it sits, with `superseded_by:` naming the URI of the example that was kept (see ID Contract). Name each merge in the commit body, so the review can say if the room meant two different things.
   - **Grouping** — example IDs are rule-scoped, so moving an example to the rule it actually illustrates always changes its ID. Move it only while it is still a draft — not yet on the default branch, so nothing can be pointing at it (see ID Contract). Once it has merged — and whenever you are unsure — retire it where it sits and add it under the right rule with a fresh ID, with `superseded_by:` on the retired one naming the new URI, so its old URI keeps resolving to the same text and says where the example went.
   - **Splitting** — if the map shows too many rules (story too large), recommend a split in the commit message; don't silently shard.
   - **Question phrasing** — make a Question precise without answering it.
3. Re-read the diff against the baseline: every change is structural, none is a meaning change. A line you cannot defend as expression is a line that belongs to `change-rule`.
4. Commit it (see Commit Contract).

## Propose What Is Missing

A rule needs at least one example of the behaviour wanted and, where it can go wrong, one for each kind of misbehaviour (*Agile Testing Condensed* p. 16, applied here to example mapping). Where one is missing, propose it: add the example, with its outcome and the next example ID, in a commit of its own on top of the edit, one commit per rule.

On the branch it is a proposal, and merging the pull request is the agreement. So list the examples you added in the pull request's description, or in your report when you open none, and ask the product owner to judge them. One that is not agreed is dropped with its commit. An outcome or a value nobody could reasonably guess is asked there, not made up.

## What the Edit Never Touches

- Don't add rules or examples that weren't discovered. A missing example is a proposal, in its own commit.
- Don't add data the record doesn't hold. A threshold, a date or a count the room never gave is a decision, and it is the room's. Leave the line as it is and name the gap in your report and the commit body. Don't mint a Question for it either; the red cards are the room's.
- Don't fold in rule changes or additions decided after the session — `change-rule` ships those as their own fine-grained commits.
- Don't resolve or delete open Questions.
- Don't check the mapping against the implementation or design — no discovery skill reads code.
- Don't write Gherkin — example mapping stays low-tech, and the Gherkin livt derives from the mapping is Automation's output, not yours.
- Don't change the mapping's key or its `name:`. The name is the story's, not a rule's, so sharpening it is no part of formulation — and where the story also has a card, the two have to stay the same string.
- Don't retire rules or questions. An example you regrouped or merged is the only retirement in your remit; retiring a rule takes an agreed business decision, which is `change-rule`'s.
- Don't change a rule's `status:`. Accepting or turning down a proposal is a business decision too, and `propose-rule`'s.
- Don't touch `ubiquitous:`. The pink stickies are the room's and the record is their path off the board; sharpening a rule's wording is not a licence to name a term nobody agreed. Tell the user what the wording seems to want instead.

## ID Contract

Canonical statement in `change-rule`; these bullets are verbatim from it. Regrouping and proposing an example are where you mint an ID — and a tidier numbering is never a reason to renumber, a temptation this station puts right in front of you.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`). With R-01/R-02/R-03 on file and R-03 retired, the next rule is R-04 — never R-03 again.
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. This holds whether or not an automation issue was filed: the item's livt URI is quoted by MCP consumers, by the board's copy-link, in test comments, and in commit messages, and the livt repository records none of those — there is no list of references to check before breaking one.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`) and an example or question gets `retired: true`; either way it stays in the file, its ID taken and its text readable. Deleting it hands the ID to the next item and silently re-targets every reference. Don't comment it out either: a comment is not part of the YAML structure, so a structural edit drops it.
- **Say what replaced it** — when something took the closed item's place, add `superseded_by:` beside the status or the flag, listing the successors as **livt URIs** — `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}` — so a reference landing on the retired item reads on instead of stopping. A list, because an item can split into two; livt URIs, because a successor can live in another mapping and a bare `R-05` names nothing. Leave the field off when nothing replaced it. Only the pointer goes in the YAML — *why* it was retired belongs to the commit, where it is written once and cannot drift.
- **A draft is rewritten, not retired** — the bullets above bind an ID once its item reaches the default branch: the branch the published site is built from and the implementation repositories read, and so the first place anything outside the review can point at it. An item this branch added and the default branch does not hold yet is a draft. It is edited like any other text in review — reworded past its meaning, moved, or deleted, a deleted draft giving its number back — and never retired: `retired` says a decision was agreed and then withdrawn, and on an item the default branch never held it writes the review's back-and-forth into the record as history. The default branch's copy of the file is the test: an ID it holds is bound wherever the item is changed next, and one you cannot check is treated as bound too.

## Commit Contract

Canonical statement in `change-rule`; these bullets are verbatim from it.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. It is the smallest thing a reviewer can weigh on its own, and the only split livt asks for.
- **Never fold two decisions into one commit.** That is the one thing no later grouping can undo: a reviewer reading a combined diff cannot tell which change carried which reason, and neither can the history.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs. It is written once, in the commit, where it cannot drift from the diff it explains.
- **How commits are grouped into pull requests is yours.** One per commit, one per session, one per chat thread — that is your team's branch and review convention, and no skill here has an opinion on it. Sending several up together is not batching, as long as each decision arrived as its own commit.

The edit is one commit: `Formulate {story-key} example mapping`, on top of the baseline. The body says what the edit changed and why, so the review can confirm that no meaning moved. Proposed examples follow as `Propose examples for rule R-02 in {story-key}`, with the reason each is needed.

## Output

`discoveries/example-mappings/{story-key}.yaml`, as one structural edit over a committed baseline, whose diff is what the review reads. When the mapping needs nothing, commit nothing and say so — an empty formulation is a fine outcome, a disguised one is not.

---
name: record-example-mapping
description: Record an Example Mapping session into discoveries/example-mappings/{story-key}.yaml — the board's rules, examples, and questions committed verbatim as the baseline every later diff is read against. Use after a session on a story's board, whether or not the story has a card, or when that board was reworked; it never changes what the room agreed, and never tidies what it wrote — sharpening the mapping is formulate-example-mapping's commit, laid over yours. A rule changed or added outside a session routes to change-rule, and one put forward for agreement to propose-rule; this skill never reads the implementation.
---

You **record** an example mapping — the record station of the discovery ring, at the story level.

The Example Mapping session already happened: people worked it out together on a board (Miro, sticky notes, a photo), and the content was agreed in the room. Your job is not to facilitate, improve, or re-discover it. It is *talk, then record*: write the board out so the conversation leaves a faithful residue. Tidying it for a reader is the next station's work, and it lands as a visible diff over what you commit, never as a silent rewrite. In Ron Jeffries' three Cs, the story's card was written before the session and the session was the conversation; you write the **confirmation** — the rules and examples the team will hold the implementation to.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation and write user-facing prose in the language they are using. Only structural keys, identifiers, and code stay English — the same split the artifacts already make.

## Where the Record Stops

You ship **one commit**: the board verbatim, with no edits at all. It is the session's residue, and the reference every later diff is read against.

Making the mapping read well — rule clarity, example naming, grouping, question phrasing — is the next station, and `formulate-example-mapping` ships it as its own commit consulting `bdd-expert`. Never do that work here. A pre-polished baseline hides the edit, and the review loses the one thing that second commit exists to show. When you are done, say the baseline is in and that formulating it is the next step.

## Where You Sit

- Before you: `write-story-card` wrote `stories/{story-key}.md`, and the team held the session on that story's board. A story taken straight to its rules and examples — a bug fix whose behaviour is already clear — may have no card at all; its board is then named by the mapping itself (see Name Contract).
- You: record the board against the card's key, or against a key agreed with the user when there is no card.
- After you: `formulate-example-mapping` lays the structural edit over your baseline, and the agreed mapping is handed outward from there by `file-story-issue` and `file-rule-issues` — the start of the delivery ring. A rule that changes later is `change-rule`'s; one put forward without a session, still waiting for agreement, is `propose-rule`'s.

## Recording the Baseline

1. Read the story from `stories/{story-key}.md` to get the scope and key. With no card, the board's yellow sticky is the scope, and the key is agreed with the user under `write-story-card`'s Key Contract — kebab-case English, at least four words — naming neither an existing card nor an existing mapping.
2. Take in the board — a screenshot/photo, exported text, or pasted sticky-note contents. Ask the user for it if it was not provided.
3. Walk the board card by card and capture every card, by color:
   - Yellow (Story) → with a card, nothing to write: the card names the board and the filename carries its key. With no card, its text becomes `name:`, as written on the board
   - Blue (Rule) → a `rules[]` entry
   - Green (Example) → an `examples[]` entry under its rule
   - Red (Question) → a `questions[]` entry
   - Pink (Ubiquitous language) → an `ubiquitous[]` term reference (see Ubiquitous Language below)
4. Write to `discoveries/example-mappings/{story-key}.yaml`.
5. Read the YAML back against the board and confirm nothing was dropped or altered.
6. Commit it as the baseline (see Commit Contract).

### Baseline principles

- Capture every card. Dropping a card silently is the worst failure mode — when unsure whether something is a card, include it.
- Keep the board's wording. Record the team's phrasing, not your paraphrase.
- Keep examples attached to the rule they sat under on the board. Don't re-file them.
- Don't merge near-duplicate cards — if the board has two, the YAML has two.
- Preserve disagreement. If something was left as a Question (red card), it stays a Question — never answer it.
- Record agreement as the board shows it. A rule the board itself marks as not yet agreed takes `status: proposed`; every other rule was agreed in the room and takes no status. Never mark one proposed on your own reading of it.
- If the board is genuinely ambiguous (illegible card, an example with no rule), ask the user rather than guessing.
- Stay scoped to this story's board. New stories noted on the board are captured separately, not folded in here.
- Faithfulness beats correctness here. A gap or an awkward phrasing is recorded as-is; `formulate-example-mapping` is where it may be addressed, in the open.

## YAML Format

```yaml
name: {the yellow sticky, as written on the board — only when the story has no card}

rules:
  - id: R-01
    name: {rule description, as written on the board}
    domain_rules:
      - {key of a domain rule the room said this rule stands on — only when it did}
    examples:
      - id: EX-01
        name: {concrete example, as written on the board}
  - id: R-02
    design_rule: {interface}/{key of a design rule this rule stands in for — in place of name}

questions:
  - id: Q-01
    text: {unresolved question, as written on the board}

ubiquitous:
  - {term-key}
  - {ctx}/{term-key}
```

- The file is named for the story's key; there is no `story:` field. The top-level `name:` follows the Name Contract below.
- IDs follow the ID Contract below. A board recorded for the first time simply numbers from 01 in each scope.
- Keep `key:` identifiers in English; `name:`/`text:` follow the board's language.
- `ubiquitous` lists the board's pink stickies as term references (see Ubiquitous Language below).
- `domain_rules` is optional and most rules have none (see Domain Rules below).
- `design_rule` takes the place of `name` on a rule that stands in for a design rule (see Design Rules below). A rule never has both.

## ID Contract

Canonical statement in `change-rule`; these bullets are verbatim from it. You mint every ID in the mapping, so they start with you — and a tidier numbering is never a reason to renumber.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`). With R-01/R-02/R-03 on file and R-03 retired, the next rule is R-04 — never R-03 again.
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. This holds whether or not an automation issue was filed: the item's livt URI is quoted by MCP consumers, by the board's copy-link, in test comments, and in commit messages, and the livt repository records none of those — there is no list of references to check before breaking one.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`) and an example or question gets `retired: true`; either way it stays in the file, its ID taken and its text readable. Deleting it hands the ID to the next item and silently re-targets every reference. Don't comment it out either: a comment is not part of the YAML structure, so a structural edit drops it.
- **Say what replaced it** — when something took the closed item's place, add `superseded_by:` beside the status or the flag, listing the successors as **livt URIs** — `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}` — so a reference landing on the retired item reads on instead of stopping. A list, because an item can split into two; livt URIs, because a successor can live in another mapping and a bare `R-05` names nothing. Leave the field off when nothing replaced it. Only the pointer goes in the YAML — *why* it was retired belongs to the commit, where it is written once and cannot drift.
- **A draft is rewritten, not retired** — the bullets above bind an ID once its item reaches the default branch: the branch the published site is built from and the implementation repositories read, and so the first place anything outside the review can point at it. An item this branch added and the default branch does not hold yet is a draft. It is edited like any other text in review — reworded past its meaning, moved, or deleted, a deleted draft giving its number back — and never retired: `retired` says a decision was agreed and then withdrawn, and on an item the default branch never held it writes the review's back-and-forth into the record as history. The default branch's copy of the file is the test: an ID it holds is bound wherever the item is changed next, and one you cannot check is treated as bound too.

## Name Contract

Canonical statement in `write-story-card`; these bullets are verbatim from it. You write the mapping's `name:`, so the contract binds you from the other side: `name:` goes in only for a story with no card, and one already on file beside a card keeps reading as the card does.

- **A story is named where it is written down.** A card names its story in `stories/{key}.md`. A story that never got a card — a bug fix taken straight to its rules and a failing example — is named by `name:` at the top of its example mapping instead, and livt shows that name wherever the board is named.
- **Two names, one string.** When a key has a card *and* its mapping carries `name:`, the two are the same string. livt reads them independently and never compares them, so nothing but a skill keeps them together: a skill that writes either one reads the other first.
- **A difference is the team's call.** When the two would read differently, ask the user which wording stands and write it to both, in the same commit.

## Ubiquitous Language

Pink stickies are the words the room agreed on, and the record is their only path off the board. A term that never reaches `ubiquitous/` can never be looked up. `record-story-map` carries this section verbatim — a skill loads on its own, so both record skills have to hold it. Change one, change both.

- Capture every pink sticky as an `ubiquitous:` entry. The list holds **term references**, not display names: kebab-case English, `{ctx}/{term-key}` when the board scopes the word to a context. Mint the key from the term, and ask the user when the wording gives no obvious one.
- When the board carries the term's agreed **definition**, write `ubiquitous/{term-key}.md` with the board's word as `name:` and the definition as the body.
- When it carries only the word, capture the reference and tell the user which terms are still undefined; `define-term` is where one gets its definition. An unknown key renders as a plain pink card, so a reference without a file is a safe and visible state — inventing a definition is not.
- A term already in `ubiquitous/` keeps its definition. The board naming a word does not license rewriting what the glossary already says about it.

## Domain Rules

A domain rule is a rule the domain code already promises, about a term of the ubiquitous language. It is written in the implementation and only read here: a term's page on the site lists the ones about that term, and the reports under `automations/` hold them all as `domain_rules`, each with its key and name.

When the room asked "and what if one of them is retired?" and found the answer is already a domain rule, the record is the rule's **key** under the story's rule that stands on it, not a green card restating it:

```yaml
  - id: R-02
    name: オポチュニティのページに、残りのルールの数を出す
    domain_rules:
      - closed-rule-is-not-unfinished
```

- Write the key and never the name: the name is written once, in the implementation.
- Name a domain rule only when the room said the rule stands on it. Listing a term in `ubiquitous:` names none of its domain rules, and you do not add one on your own reading.
- The rule keeps its own ID and its own examples. They say what this story adds, such as where the number is shown, and leave the cases the domain rule tells apart to the domain.
- The question is still worth asking in the room. Only the record changes: a key when a domain rule answers it, a new rule or a red card when none does.
- Use a key that exists. If the room named a domain rule you cannot find, ask the user for its key; a key no report holds stays visible on the board as unknown, so one written ahead of the code is a safe state, and an invented one is not.
- A rule already on the default branch is not rewritten because a domain rule was codified later. Its examples stay as decided.
- Read the reports, never edit them.

## Design Rules

A design rule is a rule kept at one interface the product is used through, such as a GUI, an MCP server or a CLI, whatever concept is on it: "a difference is never shown by colour alone", "reading one thing that does not exist answers not found". It belongs to no story. It is written once, at `design-rules/{interface}/{key}.md`, and the site lists them all on the design rules page.

When the room wrote a blue card that only says, for this story's screen, what every screen of that interface already keeps, the record is the design rule in the rule's place, not the sentence again:

```yaml
  - id: R-02
    design_rule: gui/no-color-alone
    examples:
      - id: EX-01
        name: テストのチップと自動化Issueのチップは、アイコンと形で見分けられる
```

- Write `{interface}/{key}` and no `name`: the name is written once, on the design rule, and livt shows it on the sticky. A rule with both does not parse.
- The rule keeps its own ID, and its examples are the story's: what the design rule means on this screen, this tool or this command. Examples are optional.
- Put a design rule there only when the room said the card is that rule. You do not swap a card for a design rule on your own reading of the two.
- Use one that exists: look in `design-rules/` under the interface. One that is not written shows on the board as not found and `livt lint` warns about it, so a reference written ahead of the file is a visible state; an invented key is not.
- A rule already on the default branch is not rewritten because a design rule was written later. Its name and examples stay as decided.

Writing a new design rule is a decision of its own, and the room's, not a way of tidying a board. When the room made it, the file is:

```markdown
---
name: {the rule, as one sentence that can be answered as kept or not}
---

{why the rule is there, and what is out of scope when that is unclear — one or two sentences}
```

- The interface is the folder, exactly one. A rule that holds at two interfaces is written under each, even in the same words, because what keeps it differs.
- The key is kebab-case English and, like every ID, never changes once it is on the default branch.
- "Easy to use" is a goal and cannot be answered as kept or not, so it is not a design rule. A rule that compares two interfaces ("the site and MCP return the same stories") is not one either: the code both share keeps it.
- A rule about a term of the ubiquitous language that the domain code promises is a domain rule, and is written in the implementation, not here.

## Re-recording an Existing Mapping

When the team reworks a board that has already been recorded, `discoveries/example-mappings/{story-key}.yaml` already holds IDs. Record onto that file — never write a fresh one over it, which would re-mint every ID:

- A card already on file keeps its ID, even where the board reworded it. Follow the board for the text; leave the ID alone.
- A reworded yellow sticky follows the Name Contract: with no story card, `name:` takes the board's wording; beside a card, ask the user rather than letting the two names part.
- A card that is new on the board takes the next ID.
- A card that has left the board is closed where it sits — `status: retired` on a rule, `retired: true` on an example or a question — no longer agreed, still in the file. A rule that has gone takes each of its examples with it: neither spelling cascades, so an unflagged example still resolves as live.
- An example the board moved under a different rule cannot keep its ID, since example IDs are rule-scoped. Retire it under the old rule and add it under the new one with a fresh ID, with `superseded_by:` on the retired one naming the new URI: the board's grouping is honoured, the old URI still resolves to the same text, and it says where the example went.
- A card the default branch does not hold yet is a draft (see ID Contract), and the two bullets above do not reach it: one that left the board is deleted, and an example the board moved is moved, with nothing retired.

## Commit Contract

Canonical statement in `change-rule`; these bullets are verbatim from it.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. It is the smallest thing a reviewer can weigh on its own, and the only split livt asks for.
- **Never fold two decisions into one commit.** That is the one thing no later grouping can undo: a reviewer reading a combined diff cannot tell which change carried which reason, and neither can the history.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs. It is written once, in the commit, where it cannot drift from the diff it explains.
- **How commits are grouped into pull requests is yours.** One per commit, one per session, one per chat thread — that is your team's branch and review convention, and no skill here has an opinion on it. Sending several up together is not batching, as long as each decision arrived as its own commit.

Yours is one: `Record {story-key} example mapping (baseline)`, committed with no edits. The structural edit that follows is a second unit, and a second skill's.

## Completeness Checks (record, not session health)

Before the baseline commit, verify the record is complete — not whether the map is "good" (that is `formulate-example-mapping`'s question, and the session's before it):

- Every card on the board appears in the YAML; no card was dropped. The yellow sticky counts: the story's card names it, or `name:` carries it when there is no card.
- Every green card sits under the same rule it sat under on the board.
- Every red card is preserved as a Question — none were silently answered.
- Every pink card appears in `ubiquitous:`, and every term whose definition the board carried has its `ubiquitous/{term-key}.md`.
- Every `domain_rules` key is one the room named, spelled as the implementation spells it.
- Every `design_rule` is one the room named and `design-rules/` holds, and its rule has no `name`.
- Wording matches the board; nothing was paraphrased away.
- Re-recording only: every ID the default branch holds still names the same card, and nothing it holds was deleted to make room.

## Output

`discoveries/example-mappings/{story-key}.yaml` as one commit: the verbatim baseline every later diff is read against. Plus the `ubiquitous/{term-key}.md` files the board's definitions produced, a note of which referenced terms are still undefined, and the hand-off to `formulate-example-mapping`.

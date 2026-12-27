---
name: record-example-mapping
description: Record an Example Mapping session into discoveries/example-mappings/{story-key}.yaml — the board's rules, examples, and questions committed verbatim as the baseline every later diff is read against. Use after a session on a story's board, whether or not the story has a card, or when that board was reworked; it never changes what the room agreed, and never tidies what it wrote. Rewriting the examples once development starts is formulate-example-mapping, in livt-formulation. Outside a session, an agreed rule to add or change routes to change-rule, and one not agreed yet to propose-rule; this skill never reads the implementation.
---

You **record** an example mapping — what the conversation about one story decided, as text.

The Example Mapping session already happened: people worked it out together on a board (Miro, sticky notes, a photo), and the content was agreed in the room. Write the board out so the conversation leaves a faithful residue: the **confirmation** of Ron Jeffries' three Cs, the rules and examples the team will hold the implementation to.

You ship **one commit**: the board verbatim, with no edits at all. A pre-polished baseline hides every later edit from the review. When you are done, say the baseline is in, and which questions it leaves open.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## Where You Sit

- Before you: `write-story-card` wrote `stories/{story-key}.md`, and the team held the session. A story taken straight to its rules and examples, such as a bug fix, may have no card.
- After you: once the rules are agreed and development starts, `formulate-example-mapping`, in `livt-formulation`, rewrites their examples. A rule that changes later is `change-rule`'s, and so is retiring another story's rule that this board decided differently; one not agreed yet is `propose-rule`'s when no session put it on the board.

## Recording the Baseline

1. Read `stories/{story-key}.md` for the scope and key. With no card, the board's yellow sticky is the scope, and the key is agreed with the user: kebab-case English, at least four words, naming neither an existing card nor an existing mapping.
2. Take in the board — a screenshot/photo, exported text, or pasted sticky-note contents. Ask the user for it if it was not provided.
3. Walk the board card by card and capture every card, by color:
   - Yellow (Story) → with a card, nothing to write. With no card, its text becomes `name:`
   - Blue (Rule) → a `rules[]` entry
   - Light blue, or however the board marks a rule not agreed yet (Provisional rule) → a `rules[]` entry with `status: proposed`
   - Green (Example) → an `examples[]` entry under its rule
   - Red (Question) → a `questions[]` entry
   - Pink (Ubiquitous language) → an `ubiquitous[]` term reference
4. Write to `discoveries/example-mappings/{story-key}.yaml`.
5. Read the YAML back against the board. Every card is there, under the rule it sat under, in the board's wording.
6. Commit it (see Commit Contract).

### Baseline principles

- Dropping a card silently is the worst failure mode: when unsure whether something is a card, include it.
- Record the team's phrasing, not your paraphrase, and don't merge near-duplicates. A gap or an awkward phrasing is recorded as-is.
- A red card stays a Question; never answer it.
- Only the board's own mark makes a rule `proposed`, never your reading; every other new rule takes no status. One already on file as `proposed` keeps it: accepting it is `propose-rule`'s.
- If the board is ambiguous (illegible card, an example with no rule), ask the user rather than guessing.
- New stories noted on the board are captured separately, not folded in here.
- Never check the board against the implementation.

## YAML Format

```yaml
name: {the yellow sticky, as written on the board — only when the story has no card}

rules:
  - id: R-01
    name: {rule description, as written on the board}
    domain_rules: # optional
      - {key of a domain rule the room said this rule stands on}
    design_rules: # optional
      - {key of a design rule the room said this rule rests on}
    examples:
      - id: EX-01
        name: {concrete example, as written on the board}

questions:
  - id: Q-01
    text: {unresolved question, as written on the board}

ubiquitous:
  - {term-key}
  - {ctx}/{term-key}
```

The file is named for the story's key; there is no `story:` field.

## Domain Rules and Design Rules

A rule can point, by **key**, at rules written elsewhere that it stands on. A **domain rule** is promised by the domain code, about a term; the reports under `automations/` hold them as `domain_rules`, each with its key and name. A **design rule** is kept at an interface (GUI, MCP, CLI) whatever the story; it is written in `design-rules/{key}.yaml`, and `list_design_rules` returns them all.

- Point only where the room said so. Listing a term in `ubiquitous:` names none of its domain rules, and you add no reference on your own reading.
- Write the key, never the other rule's name. The rule keeps its own name, ID and examples.
- When the room asked "and what if one of them is retired?" and found a domain rule answers it, record the key and not a green card restating it. The examples say what this story adds and leave the cases the domain rule tells apart to the domain.
- Use a key that exists. If you cannot find the one the room named, ask the user; one written ahead of its rule stays visible on the board as unknown, and an invented one is not a safe state.
- A rule already on the default branch is not rewritten because a domain rule was codified later.
- Never edit the reports, and write no design rule from here: that is `write-design-rule` in `livt-design`.

## ID Contract

Verbatim from the canonical statement in `change-rule`. A board recorded for the first time numbers from 01 in each scope.

- **Numbering** — a new ID is one past the highest ever used in its scope, **retired IDs included**. Rules and questions are numbered within the story (`R-NN`, `Q-NN`), examples within their rule (each rule starts from `EX-01`).
- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. Its livt URI is quoted in tests, commits and tools the livt repository does not see, so there is no list of references to check first.
- **Retire, don't delete** — a rule that no longer holds gets a closed `status` (`rejected` or `retired`), an example or question gets `retired: true`, and it stays in the file. A closed rule does not close its examples: flag every one. Don't comment an item out either; a structural edit drops comments.
- **Say what replaced it** — when something took its place, add `superseded_by:`, a list of **livt URIs**: `livt://mapping/{story-key}/rule/{rule-id}`, the same followed by `/example/{example-id}`, or `livt://mapping/{story-key}/question/{question-id}`. A successor can live in another mapping. Leave the field off when nothing replaced it; *why* it was retired belongs to the commit.
- **A draft is rewritten, not retired** — the bullets above bind an ID once the default branch holds its item. One this branch added is a draft: reword it past its meaning, move it, or delete it, which gives its number back, but never retire it. The test is the default branch's copy of the file, `git show {default-branch}:discoveries/example-mappings/{story-key}.yaml`. Treat an ID you cannot check as bound.

## Name Contract

Verbatim from the canonical statement in `write-story-card`.

- **A story is named where it is written down**: by its card, `stories/{key}.md`, or, when it never got one, by `name:` at the top of its example mapping.
- **Two names, one string.** When a key has a card *and* its mapping carries `name:`, the two are the same string. livt never compares them, so a skill that writes either one reads the other first.
- **A difference is the team's call.** Ask the user which wording stands and write it to both, in the same commit.

## Ubiquitous Language

Pink stickies are the words the room agreed on, and the record is their only path off the board. `record-story-map`, in `livt-product-discovery`, carries this section verbatim. Change one, change both.

- Capture every pink sticky as an `ubiquitous:` entry, a **term reference** and not a display name: kebab-case English, `{ctx}/{term-key}` when the board scopes the word to a context. Ask the user when the wording gives no obvious key.
- When the board carries the term's agreed **definition**, write `ubiquitous/{term-key}.md` with the board's word as `name:` and the definition as the body.
- When it carries only the word, never invent a definition. A reference without a file is a safe and visible state; tell the user which terms are still undefined, and that `define-term`, in `livt-discovery`, is where one gets its definition.
- A term already in `ubiquitous/` keeps its definition.

## Re-recording an Existing Mapping

When the team reworks a board already recorded, record onto the file that is there. A fresh one written over it would re-mint every ID.

- A card already on file keeps its ID, even where the board reworded it. Follow the board for the text.
- A reworded yellow sticky follows the Name Contract.
- A card that is new on the board takes the next ID.
- A card that has left the board is retired where it sits.
- An example the board moved under a different rule is retired under the old rule and added under the new one with a fresh ID, with `superseded_by:` on the retired one naming the new URI.
- A draft (see ID Contract) that left the board is deleted, and one the board moved is moved, with nothing retired.

Before committing, check that every ID the default branch holds still names the same card.

## Commit Contract

Verbatim from the canonical statement in `change-rule`.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

Yours is one: `Record {story-key} example mapping (baseline)`.

## Output

`discoveries/example-mappings/{story-key}.yaml` as one commit, plus the `ubiquitous/{term-key}.md` files the board's definitions produced, and a note of which referenced terms are still undefined.

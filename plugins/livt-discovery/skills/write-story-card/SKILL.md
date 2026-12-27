---
name: write-story-card
description: Write a story's card — create stories/{story-key}.md for a story candidate on a User Story Map and stamp the key back onto that candidate — so the story can go into its own conversation, an Example Mapping. Use when the team picks a candidate for detailed discovery, conceives a story that sits on no map, or gives a card to a story that so far lived only as a named example mapping; it registers the card and changes no meaning. Rules and examples route to record-example-mapping.
---

You **write a story's card** — what opens the conversation about it.

A User Story Map holds story candidates hanging under the backbone, most of them by `name:` alone. When the team picks one to take into its own **conversation** (an Example Mapping), it gets a **card**: `stories/{story-key}.md`, with a stable key the map records. This is the Card of Ron Jeffries' three Cs — a reminder of a conversation still to come, not a requirement. `record-example-mapping` writes the rules and examples afterwards, against the card's key.

You take a candidate as it stands. Reframing a story or restructuring the map is the map's own change: `record-story-map`, in `livt-product-discovery`.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and other prose follow the livt repository's language. The card's body follows the map's language.

## Card Flow

1. Identify the source map, `discoveries/usm/{opportunity-key}.yaml`, and the candidate, by its `name:`. If either is ambiguous, ask the user.
2. Decide the story **key** (see Key Contract). Ask the user if they have a preferred key; otherwise propose one from the candidate's intent. When a preferred key is under four words, propose it extended rather than writing it as given.
3. Check the preconditions before writing anything:
   - the candidate appears **exactly once** in the map (refuse if it is not unique),
   - the candidate has **no `key:` yet** (refuse if it already has a card),
   - `stories/{key}.md` **does not already exist**,
   - if `discoveries/example-mappings/{key}.yaml` **already exists**, confirm with the user that the card is for the story that mapping was about, and read its `name:` — the Name Contract applies.
4. Create `stories/{key}.md`:
   - frontmatter `name:` = the candidate's name, verbatim from the map, unless the Name Contract settles another wording.
   - optionally a story body in **As a / I want / So that** form (persona / goal / benefit) — all three together or none.
   - nothing else. Links, context and a declaration of where the work will be tracked are the team's to add.
5. Write the same `key:` back onto the matching candidate in the map. Touch only that one line — preserve the order, structure, indentation, and wording of everything else in the file.
6. Read both files back, then commit (see Commit Contract).

## Standalone Stories

When a story is conceived directly, with no candidate on a map, create `stories/{key}.md` from a name given by the user, following the same key and body rules, and skip the map write-back. A story that so far lived only as a named example mapping takes that mapping's key and, unless the user says otherwise, its `name:`.

Ask which opportunity it serves, and write that opportunity's key as `opportunity:` in the frontmatter: with no map to join it, that is what puts the story under its opportunity. No map needs drawing for that. A card written from a map takes no `opportunity:`.

## Key Contract

- Keys are kebab-case **English**: lowercase letters, digits, hyphens.
- Keys have **at least four words**, counted between the hyphens. Every story shares one flat namespace that only grows, and it is the short keys that collide: `search-site` fits every story about searching the site. Four words name the action, what it acts on, and what sets this story apart, as `search-site-by-text` does. Filler like `the` or `feature` does not count.
- A key is never renamed and never reused, since livt URIs cite it. One already on file keeps its words, however few.

## Name Contract

This is the canonical statement. `record-example-mapping` repeats these bullets verbatim, since a skill loads on its own. Change one, change both.

- **A story is named where it is written down**: by its card, `stories/{key}.md`, or, when it never got one, by `name:` at the top of its example mapping.
- **Two names, one string.** When a key has a card *and* its mapping carries `name:`, the two are the same string. livt never compares them, so a skill that writes either one reads the other first.
- **A difference is the team's call.** Ask the user which wording stands and write it to both, in the same commit.

## Commit Contract

Verbatim from the canonical statement in `change-rule`.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

For you, that unit is the card: `Write story card {key}` pairs the new `stories/{key}.md` with the one-line `key:` addition to the map and, when the Name Contract changed the mapping, its one-line `name:` change.

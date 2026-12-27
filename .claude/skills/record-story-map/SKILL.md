---
name: record-story-map
description: Record a User Story Mapping session into discoveries/usm/{opportunity-key}.yaml as two commits — the board as it stands, committed verbatim as the baseline, then a structural edit consulting the usm-expert skill, whose diff is what the review reads. Use after a story-mapping session, or when a mapped board was reworked; it never changes what the room agreed. A story's card routes to write-story-card and a rule-level change to change-rule, both in livt-discovery.
---

You **record** a story map — what product discovery decided, as text.

The mapping session already happened: people built the map together on a board (Miro, sticky notes, a photo), and the narrative was worked out in the room. Your job is not to facilitate, challenge scope, or re-discover the journey. It is what Patton calls *talk, then record*: write the board out, then tidy its structure where that helps a reader, as a visible diff.

## Language

Answer in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and other prose follow the livt repository's language.

## Two Commits

1. **Baseline** — the board verbatim, committed with no edits at all.
2. **Edit** — structure only, consulting the `usm-expert` skill. A reviewer reads this diff to see exactly what the record changed, and to confirm that no meaning moved.

Never fold the edit into the baseline: that hides it from the review. When the board needs nothing, the record is the baseline alone — an empty edit is a fine outcome, a disguised one is not.

You end at the map. A candidate gets its card, and its `key:` on the map, when the team picks it to develop: that is `write-story-card`, in `livt-discovery`. You never touch the example mappings.

## Recording the Baseline

1. Take in the board — a screenshot/photo, exported text, or pasted sticky-note contents. Ask the user for it if it was not provided.
2. Walk the backbone left to right and capture, in order:
   - **Activities** (top row) → `activities[]`
   - **User tasks** (second row, under each activity) → `steps[]`
   - **Story cards** (hanging below a task) → `stories[]` under that step, top-to-bottom as on the board
   - **Release slices** (the horizontal dividers cutting across the whole board) → `releases[]`, top-to-bottom. Every card sitting above a divider takes that slice's `release:`; one below every divider takes none
   - **Pink stickies** → `ubiquitous:` term references (see Ubiquitous Language)
3. Write to `discoveries/usm/{opportunity-key}.yaml` (see Key Contract).
4. Read the YAML back against the board: every card is there, under the task it sat under, in the board's order and wording, with every slice and pink sticky.
5. Commit it as the baseline (see Commit Contract).

### Key Contract

- **The file is named by the opportunity's key**: `discoveries/usm/{key}.yaml` is the map of `opportunities/{key}.md`, and the filename is the whole join. The map's livt URI is `livt://story-map/{key}`.
- **An opportunity has one map.** A file already at that key is the map being reworked. Record onto it.
- **No opportunity file yet?** Agree the key with the user: kebab-case English, naming the opportunity the journey serves rather than the journey. The opportunity file can come later under the same key.
- **The map's `name:` is its title.** Write the board's own name there.

### Baseline principles

- Order is meaning in a story map: keep every card's position.
- Record the team's phrasing, not your paraphrase, and don't merge near-duplicates. An awkward seam or a thin column is recorded as-is.
- Assign a `key:` only when the board clearly intends a stable identifier; otherwise capture the story with `name:` alone.
- If the board is ambiguous, ask the user rather than guessing.

## Editing the Structure

1. Consult the `usm-expert` skill for a structural critique.
2. Apply the edit to the YAML:
   - **Narrative flow** — sharpen activity and task names so the backbone reads left-to-right as a coherent user journey.
   - **Granularity** — lift a too-detailed task up or break a too-big one down so the backbone stays at a consistent level.
   - **Story framing** — phrase stories as user-valuable units; keep the same intent.
   - **Ordering** — fix backbone or priority order only where the board's order was clearly an artifact of the room, not a decision.
3. Re-read the diff against the baseline: every change is structural, none is a scope change.
4. Commit it as the edit.

The edit never touches:

- What was mapped: don't add activities, tasks, or stories.
- Releases and priorities the team decided. Raise a concern in the edit commit's message instead.
- Keys: don't mint a `key:` the baseline did not intend; a key comes with the story's card.

## YAML Format

```yaml
name: {map name}

activities:
  - key: {activity-key}
    name: {activity name}
    steps:
      - key: {step-key}
        name: {user task name}
        stories:
          - name: {story card, as written on the board}
          - key: {story-key}
            name: {story card with a stable key}
            release: {release-id}

releases:
  - id: {release-id}
    name: {slice name, as written on the board}

ubiquitous:
  - {term-key}
  - {ctx}/{term-key}
```

A card without a `key:` can still carry a `release:`.

## Ubiquitous Language

Pink stickies are the words the room agreed on, and the record is their only path off the board. `record-example-mapping`, in `livt-discovery`, carries this section verbatim. Change one, change both.

- Capture every pink sticky as an `ubiquitous:` entry, a **term reference** and not a display name: kebab-case English, `{ctx}/{term-key}` when the board scopes the word to a context. Ask the user when the wording gives no obvious key.
- When the board carries the term's agreed **definition**, write `ubiquitous/{term-key}.md` with the board's word as `name:` and the definition as the body.
- When it carries only the word, never invent a definition. A reference without a file is a safe and visible state; tell the user which terms are still undefined, and that `define-term`, in `livt-discovery`, is where one gets its definition.
- A term already in `ubiquitous/` keeps its definition.

## Commit Contract

Verbatim from the canonical statement in `change-rule`.

- **The commit is livt's unit.** One decision per commit — a rule-level change, a record's baseline, the structural edit on top of it, a story's card. Never fold two into one: a reviewer could not tell which change carried which reason, and no later grouping undoes it.
- **The message carries the why.** The subject names what changed; the body states the reason a reviewer weighs.
- **How commits are grouped into pull requests is the team's**, by its own branch and review convention.

For you, those units are `Record {opportunity-key} story map (baseline)` and, on top of it, `Edit {opportunity-key} story map structure`, whose body says what the edit changed and why.

## Output

`discoveries/usm/{opportunity-key}.yaml` as the commits above, plus the `ubiquitous/{term-key}.md` files the board's definitions produced, and a note of which referenced terms are still undefined.

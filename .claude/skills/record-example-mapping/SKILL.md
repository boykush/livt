---
name: record-example-mapping
description: Record an Example Mapping session into discoveries/example-mappings/{story-key}.yaml, verbatim, as the baseline every later diff is read against. Use after a session on a story's board, or when that board was reworked. A rule changed outside a session is change-rule's.
---

You record what the room decided, as text, in one commit: `Record {story-key} example mapping (baseline)`, with the why in its body.

Answer in the user's language.

```yaml
name: {the yellow sticky; only when the story has no card}
rules:
  - id: R-01
    name: {rule}
    domain_rules: [{key}]
    design_rules: [{key}]
    examples:
      - id: EX-01
        name: {example}
questions:
  - id: Q-01
    text: {question}
ubiquitous:
  - {term-key}
  - {ctx}/{term-key}
```

## The record

- **Verbatim.** Every card, under the rule it sat under, in the board's wording. Merge nothing, tidy nothing, drop nothing; ask about a card you cannot place.
- Yellow is the story: with a card in `stories/`, it is not written; without one it becomes `name:`, and the key is agreed with the user: English, at least four words joined by hyphens, naming no other story. Where both exist the two are the same string. Blue is a rule, green its example, red a question, pink a term.
- **A red card stays a question.** Never answer it.
- Only a rule the board marks as not yet agreed takes `status: proposed`. Others take no status.
- `domain_rules:` and `design_rules:` are optional, and hold the keys of rules the room said this one rests on: domain rules are listed in `automations/`, design rules in `design-rules/`. Ask about one you cannot find; never invent a key.
- A pink sticky is an `ubiquitous:` reference, `{term-key}` or `{ctx}/{term-key}` when the board scopes the word. Write `ubiquitous/{term-key}.md`, with `name:` and `definition:`, only when the board carries the definition; never invent one or change one on file. Say which terms stay undefined.
- Never read the implementation. A new story on the board is not folded in.

## IDs

- Rules and questions are numbered in the story (`R-01`, `Q-01`), examples in their rule (`EX-01`). A new ID is one past the highest ever used, retired ones included.
- An ID on the default branch always means the same card. When a board is recorded again, a reworded card keeps its ID; a card that left is retired in place, never deleted: `status: retired` on a rule and `retired: true` on each of its examples, or on an example or a question.
- An example that moved to another rule is retired there and added under the new rule with a new ID. The retired one gets `superseded_by:`, a list of livt URIs: `livt://mapping/{story-key}/rule/{rule-id}/example/{example-id}`.
- An item only this branch has is a draft: edit or delete it freely.

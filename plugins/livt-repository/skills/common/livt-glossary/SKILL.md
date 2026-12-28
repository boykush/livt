---
name: livt-glossary
description: What livt's own words mean — livt repository, livt URI, story card, discovery, formulation, automation, rule, provisional rule (仮ルール), domain rule, design rule, codification. Use when someone asks about one, and before deciding which of them something is or where it belongs, also in the middle of another livt skill, since livt's meaning may differ from the usual one. The words of the user's own product are in their `ubiquitous/`, not here.
---

Run this before you use the word, a familiar one too:

```bash
livt help glossary
```

It prints each word with its definition and livt's domain rules about it, in English, or in Japanese where the locale is (`LC_ALL=ja_JP.UTF-8`): set it to get the words a Japanese team uses. Answer in the user's language, with the meaning given there. If the word is not there, say that livt gives it no meaning of its own.

If there is no `livt` command, or it answers `Unknown help topic`, tell the user that a newer livt has the glossary. Go on with what livt's skills say, call any other meaning the usual one and not livt's, and leave installing livt to the user.

The glossary describes livt, not the user's product: never copy it into the user's `ubiquitous/`.

---
name: define-term
description: Define a term of the ubiquitous language with the team, one word at a time, in ubiquitous/{term-key}.md. Use when a board references a term nobody has defined, or a definition is unclear, long, or no longer how the team speaks. A rule is change-rule's.
---

The definition is the team's. You ask, tidy, and write.

Answer in the user's language, and write in the glossary's.

- **Define only a word with a role of its own in this product.** One used as the trade uses it, or naming a part of the screen or the code, needs none: once the team agrees, take it off the boards' `ubiquitous:` lists.
- **Read first** every use on the boards and cards, and every definition that mentions the word. Ask one or two questions about where they disagree before showing a draft.
- **Add nothing.** Say which words in the draft are yours.
- **Write the file only once the person has said yes to the text as it stands.** Undefined is a safe state.
- **The definition is `definition: |` in the frontmatter**: up to 200 characters (`livt lint`), with when the thing begins and ends. Without it, the body is the definition.
- **The explanation is the body**: optional, any length, diagrams included, only what helps people understand the concept.
- **Behaviour the code has becomes a domain rule.** Describing it may help understanding, but a copy of the code breaks easily. Move it, like any rule in the definition, to the domain code when it holds in every story using the term (`mark-domain-rules`), or to its story's example mapping (`change-rule`).
- **One home for each explanation.** What another definition already explains is a link, `[{name}](livt://ubiquitous/{term-key})`. A change to another definition's meaning is a decision of its own: raise it.
- The key a board already references is the key to use. A term sits at the top, and in `ubiquitous/{ctx}/` only when it would be misread outside that context.
- One term, one commit, with the references that had to move and the reason.

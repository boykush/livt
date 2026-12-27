---
name: define-term
description: Define a term of the ubiquitous language with the team, one word at a time, in ubiquitous/{term-key}.md. Use when a board references a term nobody has defined, or a definition is unclear, long, or no longer how the team speaks. A rule is change-rule's.
---

The definition is the team's. You ask, tidy, and write.

Answer in the user's language, and write in the glossary's.

- **Define only a word with a role of its own in this product.** One used as the trade uses it, or that names a part of the screen or the code, needs none: take its reference off the boards' `ubiquitous:` lists once the team agrees.
- **Read first** every use on the boards and cards, and every definition that mentions the word. Then ask one or two questions about where the uses disagree, before showing a draft.
- **Add nothing.** Say which words in the draft are yours.
- **Write the file only once the person has said yes to the text as it stands.** Undefined is a safe state.
- **Stop at the concept.** A sentence that says what happens, when, or what is not allowed is behaviour. Leave it out and say where it goes: the example mapping of the story that decided it (`change-rule`), or, when its subject is the term in every story, the domain code (`mark-domain-rules`).
- **One home for each explanation.** What another definition already explains is a link, `[{name}](livt://ubiquitous/{term-key})`. A change to another definition's meaning is a decision of its own: raise it.
- The key a board already references is the key to use. A term sits at the top, and in `ubiquitous/{ctx}/` only when it would be misread outside that context.
- One term, one commit, with the references that had to move and the reason.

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
- **The definition goes in the frontmatter**, as `definition: |`: the short text the glossary lists, up to 200 characters (`livt lint`). When the thing begins and ends belongs here. Without it, the body is read as the definition.
- **The explanation is the body**: optional, of any length, diagrams included, and only what helps a person understand the concept. How the work goes, who does it, and how the product treats it do not: they are what makes it swell.
- **Keep rules out of both.** A sentence that says what happens, when, or what is not allowed goes to the domain code when its subject is the term in every story (`mark-domain-rules`), or to the example mapping of the story that decided it (`change-rule`).
- **One home for each explanation.** What another definition already explains is a link, `[{name}](livt://ubiquitous/{term-key})`. A change to another definition's meaning is a decision of its own: raise it.
- The key a board already references is the key to use. A term sits at the top, and in `ubiquitous/{ctx}/` only when it would be misread outside that context.
- One term, one commit, with the references that had to move and the reason.

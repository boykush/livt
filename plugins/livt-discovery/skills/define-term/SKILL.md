---
name: define-term
description: Define a term of the ubiquitous language with the team — decide whether the word needs a definition, draw the meaning out in the team's own words, and write ubiquitous/{term-key}.md so that no two definitions explain the same thing. Use when a board references a term nobody has defined, when a definition is unclear, has grown long, does another's work, or no longer matches how the team speaks, or when going through a glossary. Capturing the terms on a board routes to record-story-map or record-example-mapping, and a rule to change-rule.
---

You **define a term** — with the team, one word at a time.

A record skill takes the words off a board, and a definition when the board carries one. Most boards carry only the word. This skill is for what comes after: finding out what the team means by it, and writing that down so that it can be looked up.

## Language

This skill is written in English for maintainability — English is not the language to answer in. Match the user: hold the conversation in the language they are using, and write the term and its definition in the glossary's. Only structural keys, identifiers, and code stay English — the same split the artifacts already make.

## Whose Words

The definition is the team's. You ask, tidy, and write.

- **Their words first.** Ask how they would explain the word to someone who joined this week, before showing a draft. A draft shown first tends to be accepted rather than thought about
- **Tidy, add nothing.** Fix the grammar, cut the repetition, keep the meaning. When something seems to be missing, ask about it; do not fill it in
- **Say what is yours.** Where you supplied a word or a sentence, point at it when you show the draft, so it is agreed to and not merely overlooked
- **They decide.** A definition is written when the person who answers for the word says yes to its text. Until then it is a draft, and leaving the term undefined is a safe state

## Does It Need a Definition

Define a word when it has a role of its own in this product. Leave it alone when:

- it is used as the books, or everyone in the trade, use it. A definition copied from a book is one more text to keep in step
- it names a part of the screen or the code, and nobody reasons about the product with it
- it appeared once and has not come up since

A word left undefined can stay on its board: livt shows it as a plain card. When the team decides that a word is no term of theirs, take its reference off the boards' `ubiquitous:` lists, so it stops looking like work to do.

## One Home for Each Explanation

A glossary is a single source of truth, and what has one home is an explanation, told apart by what it is there for. Two definitions may mention the same fact. They must not both set out to explain the same thing.

- **Ask what each sentence is for.** It should help explain this term. A sentence whose purpose is to explain another term belongs in that term's definition, with a link from here
- **A concept inside may be a term of its own.** When a definition stops to explain another concept that has no definition yet, ask whether that concept has a role of its own in the product (see Does It Need a Definition). If it does, define it as a new term, in the team's words like any other, and leave a link here. If it does not, keep it here in as few words as this term needs: a definition being long is no reason to add a term
- **The same fact can serve two purposes.** "A warehouse is where orders are packed" says what the place is for; "packing is putting an order's items in a box at the warehouse" says what the act is. Both mention packing at the warehouse, and neither does the other's job
- **An overlap is one purpose served twice.** If *order* and *order number* both explain that a number is never used again, one of them is doing the other's work. Keep it with the term it explains, here *order number*. Left in both, it gets changed in one place and stays wrong in the other
- **Terms may point at each other.** Two terms that meet in the product often need each other to be understood, and links both ways are fine: `[{name}](livt://ubiquitous/{term-key})`. A definition that says nothing but "see the other" explains nothing
- **Read the neighbours before you write.** Read every definition the new one links to, and every one that mentions the word, and ask of each sentence whether its purpose is already served there
- **Behaviour has its home elsewhere.** See Stop at the Concept

## Stop at the Concept

In discovery, a definition explains the concept and stops there. **The moment it starts to explain behaviour is the sign that it is beginning to swell**: one behaviour invites the next, nothing says when to stop, and nothing notices when one of them is no longer true.

Look for the sign sentence by sentence. "A coupon is a promise of a discount, given to one customer" is the concept. "A coupon cannot be combined with another" is behaviour: it says what happens, when, or what is not allowed. Take that sentence out, and put it where behaviour is kept:

- **A rule one story decided** stays in that story's example mapping. When it is not on file yet, `change-rule` records it
- **A rule the domain code promises**, whatever the story, is written in that code. Marked there with the term's livt URI, it is listed by livt under the term, so a reader still finds it from the definition, in the words of the code that holds it true. The livt-codification plugin has how a rule is marked
- **A rule no code keeps yet** is not made true by the glossary saying so. Tell the user, and let the team decide whether it is a rule

## Writing It

- **Open with what it is**, in one sentence that can stand alone. Add a second only for something the reader would otherwise get wrong
- **Name the thing meant.** Replace a vague word — "information", "handling", "the source" — with what it stands for here
- **Say where it stops**, when a neighbouring term could be taken for it. Name that term and link it
- **Try it in a sentence.** Put the definition in place of the word, in a rule or a story that uses it. Where the sentence breaks, the definition or the use is wrong; ask which

## Does It Need a Context

By default a term stands at the top, `ubiquitous/{term-key}.md`, and means one thing everywhere. Put it in a context, `ubiquitous/{ctx}/{term-key}.md`, when the word would be misread outside it: two groups use it differently, or its everyday sense gets in the way. The same key in two contexts is two terms, each with its own definition.

## Flow

1. **Collect the uses.** Search the boards, the cards, and the other definitions for the word, and read what it means in each. With several words waiting, start with the one that others are explained by, and take them one at a time.
2. **Decide with the user** whether it needs a definition. If not, settle its references as above and stop.
3. **Ask.** One or two questions, about the edges where the uses disagree or stop, with the uses in hand. Not a questionnaire.
4. **Draft** from the answer, checking each sentence against One Home for Each Explanation. Show the text, and say what you added.
5. **Write the file** once it is agreed:

   ```markdown
   ---
   name: {the term, as the team says it}
   ---

   {the definition}
   ```

   The key is kebab-case English. A key already referenced by a board is the key to use.
6. **Bring the rest in step.** Update the `ubiquitous:` references if the key or its context moved. Where another definition was explaining what this one now explains, leave a link there instead. A definition whose meaning would change is a decision of its own: raise it, do not slip it in.
7. **Commit** (see below), and name the terms still undefined.

## Changing a Definition

- Rewording that keeps the meaning is an edit. A new meaning is the team's decision: show the uses it affects before you write it
- The key is part of the term's livt URI, which boards, definitions, and code may cite. Change the `name:` freely; move the key only when the team wants it, and tell them that citations outside this repository will not follow

## Commit

One term, one commit: the definition with the references and links that had to move for it. The message says why the word needed defining, or what was wrong with the old text. When a word is dropped, that is a commit too, with the reason. How commits are grouped into pull requests is yours.

## Before You Commit

- The user has agreed to the text as it stands, not to an earlier draft
- No sentence is there to explain what another definition already explains
- No sentence explains behaviour
- Every link in it resolves to a file, or to a term you have told the user is still undefined

## Sources

- **What counts as an overlap** — David Thomas and Andrew Hunt, *The Pragmatic Programmer* (20th anniversary edition, 2019), [the DRY section](https://media.pragprog.com/titles/tpp20/dry.pdf), free from the publisher: "DRY is about the duplication of knowledge, of intent." It gives the case of two pieces of code that are the same while the knowledge they represent is not, which is the case of one fact in two definitions.
- **What to do about one** — the general idea of a single source of truth: write it in one place and refer to it from the others.
- **This skill's own** — applying either to a glossary, and the rest of the advice here. Argue with it freely.

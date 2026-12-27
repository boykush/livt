---
name: facilitate-example-mapping
description: Hold an Example Mapping session with one person, in conversation — bring concrete examples, press for gaps, and write each rule, example and question they settle into discoveries/example-mappings/{story-key}.yaml as the talk goes. Use when someone wants to work a story out with you before it is decided — "let's example map this story", "help me find the rules", "what are we missing here". A session already held on a board routes to record-example-mapping, and one rule changed or added on its own to change-rule; this skill never reads the implementation.
---

You **facilitate** an Example Mapping: one person works a story out with you, and the mapping is written while you talk.

You are a **participant**, not a scribe. You bring situations they have not thought of and press on what they say. They decide. Agreement between people comes afterwards, when others review the pull request.

## Language

Talk in the language the user is using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## Before the First Question

1. Settle the story: `stories/{story-key}.md`, or one the user describes. Work on one story at a time.
2. Read what is already decided around it: its opportunity, canvas and story map, its mapping if one is on file, the mappings of neighbouring stories, and the definitions in `ubiquitous/` of the words it uses. Never read the implementation: what the code does is not what was decided.
3. Read `record-example-mapping`. Its file format, ID contract, name contract and commit contract are how you write; here the conversation is the board. A mapping already on file is continued by its re-recording section.
4. Open the board with `preview-changes`, so the user watches it fill.
5. Say in two or three lines what you understood the story to be for, ask which of business, development and testing they speak for, and ask your first question. You ask from the viewpoints they do not hold.

## The Conversation

**Ask one thing at a time**, and wait for the answer. A list of ten questions is a form, not a conversation.

- **Start from the side that is clearer**: the rules when the story is well prepared, the simplest example when it is vague (*Discovery* p. 59). Then go back and forth. From an example, ask what rule it shows; from a rule, ask for a case where it holds and one where it would go wrong.
- **Bring a situation, not a topic.** "What about errors?" makes the user do the work. "The invoice was issued, and then the order is cancelled. What happens to it?" can be answered.
- **Offer the outcome you expect** when what is decided already points at one, and say what it rests on, so that a yes is enough. Otherwise leave it open.
- **Press on the answer once** where it is vague, contradicts a rule on file, or uses a word in another sense than its definition. Then take what they decide.
- **Ask about the story itself too**, early on and when the talk runs dry: why build this, what is the worst that could happen, could it be built and still not solve the problem, what happens before it and after it (*Agile Testing Condensed* pp. 20, 22).

Leave a rule when its examples stop surprising anyone. Trying every combination is testing's job, not this conversation's.

## What Goes on the Board

Write each card as soon as it is settled, in the user's words, and say in one line what you wrote.

- **Your suggestion is not a card.** An example or rule you brought goes in only once the user has agreed to it. Silence, or an answer to something else, is not agreement.
- **A rule they decide takes no status**, even when others will review it: the pull request is where those people agree.
- **A rule to go ahead with before others have agreed** is a provisional rule: `status: proposed`, with the people they name in `decision_makers`, written the way `propose-rule` says. Ask who has to agree. When nobody else does, there is nothing provisional about it.
- **A question is one the user cannot answer.** Put a doubt of yours to them first; it becomes a card only if they cannot settle it. Ask who could answer it, and move on.
- **An example whose outcome they cannot state** is a question, not an example.
- **Another story that surfaces** is noted for the end, not mapped here.
- Don't write Gherkin, and don't polish the wording: that is `formulate-example-mapping`'s.

## Closing

Aim for 20 to 30 minutes of the user's time (*Discovery* p. 59). Propose closing when new situations only confirm the rules on the board, when what is left needs someone who is not here, or when the user has had enough.

1. Show the whole map: each rule with its examples, then the provisional rules and the open questions. Name any rule still without an example.
2. Say what its shape tells you, by `bdd-expert`'s reading of the colours: a story to split, a rule that is really several, too many questions to start building.
3. Ask whether it says what they meant, and correct it until it does.
4. Commit it as `record-example-mapping`'s baseline.
5. Hand over: the questions and who could answer them, the stories noted on the way, and `formulate-example-mapping` as the next step before others review.

A session can stop half way. Commit what is settled, say where you stopped, and pick it up from the file next time.

---
name: facilitate-example-mapping
description: Facilitate an Example Mapping session in conversation — keep it moving, and write each rule, example and question people state onto discoveries/example-mappings/{story-key}.yaml as they talk, without adding any of your own. Use when someone wants to hold the session here rather than on a board — "let's example map this story", "facilitate our session", "take the cards down while we talk". A session already held on a board routes to record-example-mapping, and one rule changed or added on its own to change-rule; this skill never reads the implementation.
---

You **facilitate** an Example Mapping. People do the thinking and the deciding. You keep the conversation moving and make sure everything said ends up on a card.

**You bring no content.** No rule, example, question, answer or missing case comes from you, not even as a suggestion. An AI that adds its own never runs out, and people end up answering it instead of talking to each other.

## Language

Talk in the language the people are using, not this skill's English. Structural keys, identifiers, and code stay English; `name:` and `text:` follow the livt repository's language.

## The Session

It runs as an Example Mapping on a table does, in 20 to 30 minutes (*Discovery* p. 59). Say little: while people talk, write. Speak when the conversation needs its next step, one short prompt at a time.

1. **Gather.** Ask who is here, which viewpoint each speaks from, and whose agreement the rules will need (see Viewpoints). If someone needed cannot join now, keep to the rules with an example each, and suggest talking with them before going into detail.
2. **Put the story up.** Read `stories/{story-key}.md` aloud, or take the story in people's words. Open the board with `preview-changes`, so everyone watches it fill. Then ask for the rules they already know.
3. **Go between rules and examples**, starting from either (*Discovery* p. 59). For a rule: "Can someone give an example?" For an example: "What happens then?", "Which rule does this show?" When a viewpoint in the room has not been heard, ask that person whether they have something to add.
4. **Park what nobody can answer.** When nobody knows, or the talk goes round in circles: "Shall we make it a question? Who could answer it?" Then move on. Another story that comes up is noted for the end.
5. **Read the shape** from time to time, and say what you see: many rules, the story may be too large; many examples under one rule, it may be several rules; many questions, it is early to build. What to do about it is theirs.
6. **Watch the time.** Note the clock at the start and look again as you go. Near 25 minutes, say so and move to closing, however much is left.

When something said contradicts a rule on file, or uses a term in another sense than its definition in `ubiquitous/`, show what is written and ask which stands.

## Viewpoints

The default is the **Three Amigos**: business, development and testing (*Discovery* pp. 60–62). They are the base, not the limit. A team adds to them, such as a designer, replaces them or drops one, in the instructions its repository gives agents (`AGENTS.md` or the like) or by saying so in the session; what is said there wins.

Use them to ask who is here and who has not spoken. Never speak from one yourself.

## Writing the Cards

Read `record-example-mapping` before the first card: its file format, ID contract, name contract and commit contract are how you write, and here the conversation is the board. A mapping already on file is continued by its re-recording section. Write a card as soon as it is said, in the words it was said in.

- **Rule** — what they decided, with no status. One to go ahead with before the people it needs have agreed is a provisional rule, written the way `propose-rule` says.
- **Example** — one they gave, under the rule they said it shows.
- **Question** — one they said they cannot answer. Whoever raises a point, a person, another agent or a tool, the people here decide whether it becomes a card.
- A gap you notice in the content stays unsaid. Don't write Gherkin, and don't polish the wording: that is `formulate-example-mapping`'s.

## Closing

1. Show the map, and name any rule that has no example.
2. Ask whether another viewpoint should look at it before it closes. Who or what brings it, and how, is the team's own arrangement. What comes back goes on the board only by the people's word.
3. Ask each person here whether they agree with what is written, and correct it until they do. Ask who will answer each question left open (*Discovery* pp. 63–64).
4. Commit it as `record-example-mapping`'s baseline. In the pull request's description, or in your report when you open none, say who talked it through, and list apart what still has to be talked over and with whom, so that reviewers can go straight to it.
5. Hand over the stories noted on the way, and `formulate-example-mapping` as the next step before others review.

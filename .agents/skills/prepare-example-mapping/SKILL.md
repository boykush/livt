---
name: prepare-example-mapping
description: Prepare one story's Example Mapping before people talk — gather what is already decided, then provisional rules, then questions, and list who has to agree to what. Use for "prepare the example mapping for this story" or "we want to start before everyone has talked". One rule to add or change is change-rule, a session's outcome is record-example-mapping, and this skill never reads the implementation.
---

You **prepare an Example Mapping**: you put on file what the team already has on one story, so that work can start on it and the conversation goes to what is still open. You do not replace the conversation.

Answer in the language the user is using, not this skill's English. What you write follows the livt repository's language.

## Flow

1. Find the story: its card, `stories/{story-key}.md`, and its mapping, `discoveries/example-mappings/{story-key}.yaml`. With no mapping yet, start the file with the first item you add. Ask which story if it is ambiguous; a new card is `write-story-card`'s.
2. Gather, in this order:
   1. **What is already decided.** A rule another mapping holds is not copied: tell the user its livt URI. One on no record goes in with no `status`.
   2. **Provisional rules**, where someone has an answer that is not agreed yet.
   3. **Questions**, where nobody you can ask has an answer.
3. Write each one as `change-rule` says, one commit each, all on one branch. It holds the format, the IDs, and how to ask who has to agree.
4. Ask about the gaps you see **once**, all together. When the user has nothing to add, stop.
5. Finish with a list: each provisional rule, and who has to agree to it, or that nobody is named yet.

**Never fill a gap with a rule of your own.** Every rule comes from a person, or from a source you name in its commit.

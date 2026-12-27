---
name: file-story-issue
description: File a story-level issue from the livt repository to where the story's work is tracked — carrying the story body and backpointers, deduped against the story frontmatter's own record, with the created URL written back there. The backpointers, the write-back, and the dedupe are livt's; the tracker, the template, and the tool that files are the team's. Use when a story's context should be handed to an implementation repository, with or without rule issues; rule-level automation issues route to file-rule-issues.
---

You **file a story issue** — the file station of the delivery ring, at the story level.

A story gives its rules their context — the persona, the goal, the benefit. Your job is to hand that context to the team's tracker as one **story-level issue**, which then acts as the parent of the story's rule-level automation issues, wherever they were filed. A story issue with no rule issues is a supported state, not a missing half. It is a pointer: never check out or read the implementation repositories.

## Language

Answer in the language the user is using, not this skill's English. Issue bodies follow the livt repository's language; `key:` identifiers, code, and tool commands stay English.

## The Record Contract

Verbatim from the canonical statement in `file-rule-issues`, since a skill loads on its own. Change one, change both.

- **The record lives in the livt repository.** A rule's `issues:` and a story's frontmatter `issues:` hold the automation issues filed for them, neither stored in a tracker nor derived from one.
- **`issues:` holds issue URLs and nothing else** — no PR links, no test links. A URL pasted in by hand counts exactly as one a skill filed.
- **Dedupe reads the record, never the tracker.** An item is unfiled in a destination when its `issues:` holds no URL there, and a URL there never blocks filing to another. No tracker search, no reading of a tracker's parent/child graph.
- **The write-back is the filing.** An issue created and not recorded did not happen, so the created URL is appended to `issues:` before you are done — a **working-tree edit only**, no commit and no PR, touching nothing else in the file.

The singular `issue:` some stories carry is **unrelated free metadata**. Never read it for dedupe, never edit it, never migrate it into `issues:`.

## Yours and the Team's

Yours are the record above and the **backpointers**: the livt URI of the story, and the `spec_version`.

Everything else is the team's: the destination, the tool that files, the template, the labels, the fields, and whether the tracker can link a parent to a child at all. The story's frontmatter `repos:` declares its implementation repositories (`owner/repo`), and their tracker is the default destination; when the user names another — a separate repository, a project board, another tracker — file there instead. The livt repository itself is a valid destination.

This skill ships no tracker knowledge on purpose. Use the tool the user side provides, fill the tracker's own issue template where it has one, and where a team has wrapped this station in a skill of its own, that skill owns the shape of the issue — you own what the record says about it.

## Inputs

- **story-key** (required). A mapping whose story has no card has no story to file; its rules go out on their own through `file-rule-issues`.
- **Destination** — the story's `repos:` by default; with several declared, or a tracker the user names, confirm which one(s). Ask when `repos:` is missing and the user named none.

## Filing Flow

1. Read `stories/{story-key}.md` — frontmatter and body — and `discoveries/example-mappings/{story-key}.yaml` if it exists, for its rules' `issues:`.
2. Dedupe per **story × destination** against the record.
3. Record the revision of the livt repository: `git rev-parse --short HEAD`.
4. Compose the issue (see Issue Content) and file it with the tool the team uses — a tracker's CLI or MCP server. With no tool that reaches the destination, hand the composed body to the user and take the created URL back; the record treats it exactly as one you filed.
5. **Adopt the rule issues already filed**: every issue URL in the mapping's rules' `issues:` becomes a child of the new story issue, once, however many rules share it. Leave out those whose own destination already records a story issue, which is their parent, and those that also cover rules of another story, which have no single parent. Rule issues filed later attach themselves.
6. Write the created URL back to the story's frontmatter `issues:`, creating the list if absent.

Attempt each link even when the two issues sit in different repositories, and report what came back. GitHub takes one, through the `addSubIssue` GraphQL mutation. A tracker without such links, or one that refuses, skips the step; the record needs none of it.

## Issue Content

The body carries the story verbatim — the As a / I want / So that text as written, in the story's language — and then the backpointers, which are exact:

```markdown
## livt repository

- story: `livt://story/{story-key}`
- spec_version: `{short rev}`
```

If you know the living document URL (where `livt build` output is published), add its story page — `{living-doc-url}/story/{story-key}.html` — below as a convenience. It never replaces the URI; don't block filing on finding it. Around that block the shape is the team's.

## Output

The story issue in the chosen destination, and `stories/{story-key}.md` in the working tree with the created URL. Report what was filed, which rule issues were adopted, what was skipped and why, and that the write-back is uncommitted. Rule-level issues are `file-rule-issues`'s: don't file them from here.

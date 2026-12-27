---
name: file-rule-issues
description: File automation issues for the business rules of an agreed example mapping to where the story's work is tracked — grouped into issues as the team decides, deduped per rule against the mapping's own record, with each created URL written back to every rule it covers. Also records an issue someone else cut against the rules it covers. Holds the canonical statement of livt's record contract. The backpointers, the write-back, and the dedupe are livt's; the tracker, the template, and the tool that files are the team's. Use when agreed rules are ready to hand to implementation repositories for test-driven automation; give a story-key to file all unfiled rules, or add rule-ids for some. Story-level issues route to file-story-issue.
---

You **file rule issues** — the file station of the delivery ring, at the rule level.

After a story's example mapping is agreed, its business rules wait to be automated — as native tests in the implementation repositories. Your job is to send each rule there as an **automation issue**: a pointer carrying the rule, its examples, and backpointers to the livt repository. The issue is the entire handoff: never check out or read the implementation repositories.

## Language

Answer in the language the user is using, not this skill's English. Issue bodies follow the livt repository's language; `key:` identifiers, code, and tool commands stay English.

## The Record Contract

This is the canonical statement. `file-story-issue` repeats all but the last bullet verbatim, since a skill loads on its own. Change one, change both.

- **The record lives in the livt repository.** A rule's `issues:` and a story's frontmatter `issues:` hold the automation issues filed for them, neither stored in a tracker nor derived from one.
- **`issues:` holds issue URLs and nothing else** — no PR links, no test links. A URL pasted in by hand counts exactly as one a skill filed.
- **Dedupe reads the record, never the tracker.** An item is unfiled in a destination when its `issues:` holds no URL there, and a URL there never blocks filing to another. No tracker search, no reading of a tracker's parent/child graph.
- **The write-back is the filing.** An issue created and not recorded did not happen, so the created URL is appended to `issues:` before you are done — a **working-tree edit only**, no commit and no PR, touching nothing else in the file.
- **Filing is not automating.** Whether a rule is automated is answered by the tests citing it, not by an issue opened here or closed over there.

## Yours and the Team's

Yours are the record above and the **backpointers**: the livt URIs of every rule and live example in the issue, and the `spec_version`.

Everything else is the team's: the destination, the tool that files, the template, the labels, the fields, and whether the tracker can link a parent to a child at all. The story's frontmatter `repos:` declares its implementation repositories (`owner/repo`), and their tracker is the default destination; when the user names another — a separate repository, a project board, another tracker — file there instead. The livt repository itself is a valid destination.

This skill ships no tracker knowledge on purpose. Use the tool the user side provides, fill the tracker's own issue template where it has one, and where a team has wrapped this station in a skill of its own, that skill owns the shape of the issue — you own what the record says about it.

The issue unit is the team's too: one rule, several rules of a story, or rules across stories, as one change can carry them. When nothing says how to group, file one issue per rule.

## Inputs

- **Rules** — a **story-key**, and optionally **rule-ids**. With only a story-key you file every rule not yet filed to a destination. Rules from several stories can be named together.
- **Grouping** (optional) — which rules share an issue.
- **An existing issue** (optional) — a URL someone else cut, and the rules it covers. You record it and file nothing (see Recording an Existing Issue).
- **Destination** — the story's `repos:` by default. Ask when it is missing, or the story has no card to declare it, and the user named none.
- **Living document URL** (optional) — the base URL where this project's `livt build` output is published (often in the repo's README or Pages workflow). Never block filing on finding it.

## Filing Flow

1. Read `discoveries/example-mappings/{story-key}.yaml` and `stories/{story-key}.md` for each story named, and resolve the destination(s).
2. Select the rules to file, keeping only agreed ones — `status: accepted`, or no `status` at all. A `proposed`, `rejected` or `retired` rule has nothing to automate. Then dedupe each **rule × destination** pair against the record: a rule already covered there, by its own issue or a grouped one, is not filed again.
3. Group the remaining rules into issues.
4. Record the revision of the livt repository: `git rev-parse --short HEAD`.
5. Compose each issue (see Issue Content) and file it with the tool the team uses — a tracker's CLI or MCP server. With no tool that reaches the destination, hand the composed body to the user and take the created URL back; the record treats it exactly as one you filed.
6. Where the story records a story issue, attach the new issue under it (see Parent Linking).
7. Write the created URL back to the `issues:` of every rule the issue covers, creating the list if absent.

## Issue Content

The body carries each rule and its live examples — quoted verbatim, in the mapping's language, retired examples left out — and then the backpointers, which are exact:

```markdown
## livt repository

- rule: `livt://mapping/{story-key}/rule/{rule-id}`
  - examples: `livt://mapping/{story-key}/rule/{rule-id}/example/{example-id}`, …
  - living document: {living-doc-url}/mapping/{story-key}.html#rule-{rule-id}
- story: `livt://story/{story-key}`
- spec_version: `{short rev}`
```

- An issue covering several rules repeats the `rule:` entry for each, and a `story:` line for each story they come from.
- Every reference is a **livt URI**, never a bare id: rule and example ids restart in every mapping. The implementation repository carries these URIs on into its tests.
- The living document anchor is a convenience beside the URI and never replaces it. No site published? Drop that line. No story card? Drop the `story:` line.

Above that block the shape is the team's, or a plain heading naming the rules and a list of each one's examples when nothing is prescribed.

## Recording an Existing Issue

An issue cut outside this skill — an engineer's implementation task, a ticket from planning — is recorded, not refiled: append its URL to the `issues:` of each rule it covers. A rule not agreed gets no URL, and one already holding it is left as it is. You create no issue and edit none, so its body may lack the backpointers; say so in the report.

## Parent Linking

The parent is the story issue recorded in the frontmatter `issues:` of the story the rule was born in: the one in this destination when there is one, otherwise the one recorded elsewhere; with several elsewhere and none here, ask which. An issue covering rules of several stories has no single parent; it stands alone unless the user names one. No story issue, or a link the tracker lacks or refuses → the rule issue stands alone, which is a supported state. Suggest `file-story-issue` for a missing story issue; don't file one from here.

Attempt the link even when the two issues sit in different repositories, and report what came back. GitHub takes one, through the `addSubIssue` GraphQL mutation.

## IDs Are Forever

You never mint, move or retire an ID. The one you quote is safe to quote because of this contract, verbatim from the canonical statement in `change-rule`:

- **Immutability** — an ID, once used, keeps pointing at the same thing. Never renumber, never reuse, and never move an item to where its ID would change. This holds whether or not an automation issue was filed: the item's livt URI is quoted by MCP consumers, by the board's copy-link, in test comments, and in commit messages, and the livt repository records none of those — there is no list of references to check before breaking one.

## Output

The issues filed, and the mapping YAML in the working tree with every created or recorded URL. Report each issue with the rules it covers and whether it was linked to a parent, the rule × destination pairs skipped and why, and that the write-back is uncommitted.

# livt-repository

Skills for **writing a livt repository**, where a product's text is kept: from deciding what to build, through the conversation about each story, to the examples development builds against.

Install it in the livt repository. The repository your code lives in has [livt-implementation](../livt-implementation/README.md) instead.

## Where it sits

```
product discovery ─▶ discovery ─▶ formulation ─▶ automation
 what to build        a story's     its examples,    in the implementation
                      rules         made clear       repository
                         ▲              │
                         └──────────────┘  a rule to add or change
```

The skills are grouped by the phase they serve, and `skills/` has one folder for each. No phase needs the one before it: a team that keeps no canvas or story map starts at discovery, with a story straight from a request or a bug.

Discovery happens with people on a board (Miro, sticky notes, paper). These skills start where the board ends, and none of them reads the implementation.

## Skills

### Product discovery

Deciding what is worth building. It ends where a release slice is cut.

- **`/opportunity-expert`** — Jeff Patton's Opportunity Canvas: framing an opportunity, keeping verifiable facts apart from assumptions about value, and supporting the decision of whether to take it on at all, including the decision not to.
- **`/usm-expert`** — Jeff Patton's User Story Mapping: narrative flow, backbone structure, release slicing, and story scope.
- **`/record-story-map`** — record a User Story Mapping session into `discoveries/usm/{opportunity-key}.yaml`, the one map of the opportunity it serves, as a verbatim baseline plus a structural edit consulting `usm-expert`.

### Discovery

BDD's Discovery: how one story should behave, held as an Example Mapping, and the rules it leaves behind.

- **`/write-story-card`** — create `stories/{story-key}.md` for a story picked to develop, and stamp the key back onto the map, so its own conversation can be held and recorded against it. A story taken straight to its examples, such as a bug fix, can go without one: its mapping carries the name instead.
- **`/prepare-example-mapping`** — before people talk, put on file what the team already has on one story: what is decided, then provisional rules to go ahead on, then questions. It ends with who has to agree to what, and adds no rule of its own.
- **`/record-example-mapping`** — record a session into `discoveries/example-mappings/{story-key}.yaml`: rules, examples, questions, and terms, the board verbatim. It never changes what the room agreed. Re-recording a reworked board keeps every ID.
- **`/bdd-expert`** — Behaviour-Driven Development as its community teaches it: the three phases, Matt Wynne's Example Mapping, and Gherkin syntax.

### Formulation

- **`/formulate-example-mapping`** — during development, rewrite the examples of the agreed rules you are about to build so that every reader takes the same behaviour from them, as one edit for the other roles to review. Examples a rule lacks are proposed in commits of their own. Rules are left as they are. Mainstream BDD formulates by writing Gherkin; in livt the example mapping is itself the specification.

### Design rules

The rules a product keeps at an interface it is used through, such as a GUI, an MCP server or a CLI. A design rule belongs to no story and is not a rule of an example mapping. The component that keeps it points at it from the implementation, with livt-implementation's `/point-at-design-rules`.

- **`/write-design-rule`** — add or reword one in `design-rules/{key}.yaml`. It looks for a decision that has really recurred, shows the wording and asks before writing it. A rule may start with a name and a purpose and grow later.
- **`/design-system-expert`** — consult on principles, functional and perceptual patterns, naming, and when a pattern earns its place. It cites Alla Kholmatova's "Design Systems" by page, and says which of its advice is not the book's.

### Common to every phase

- **`/change-rule`** — add, reword, replace or retire a rule, with its examples, each step as its own fine-grained commit. A change to an agreed rule is agreed in the pull request, and merging it is the agreement. A new rule that is not agreed yet goes on file as a provisional rule, with `status: proposed` and the people whose agreement it needs, so the team can go ahead on it meanwhile; the same skill records that they agreed or turned it down. It rewords an unclear question too.
- **`/define-term`** — define a term of the ubiquitous language in the team's own words, or decide that it needs no definition. No two definitions set out to explain the same thing.
- **`/preview-changes`** — serve the livt site with the diff of the current branch and open it in a browser, from the start of the work, so every edit is read as livt renders it. It is the one skill here that names platforms, because how a browser gets opened is a fact about each of them.

## What these skills teach, and what they leave to you

- **livt's** — the YAML each record writes, and the contracts: IDs (numbering past retired ones, immutability, retire-don't-delete, `superseded_by`, all binding from the merge to the default branch), keys, names, and the line between what a record may change and what only an agreed decision may. `change-rule` holds the canonical statement of the ID and commit contracts, and `write-story-card` that of the name contract; the skills that repeat them do so verbatim. This half moves when livt moves.
- **The practice's** — Patton on opportunities and story maps; Jeffries' three Cs, North on BDD, Wynne on Example Mapping; Nagy and Rose's [The BDD Books](https://bddbooks.com/) and [Keep your scenarios BRIEF](https://cucumber.io/blog/bdd/keep-your-scenarios-brief/) on formulation; Kholmatova on design systems. The expert skills are that knowledge and nothing else, worth reading even without livt, and they name their sources so the summary can be traded for the original.
- **Yours** — every rule and every word; the board, the session and who pairs on what; how the review is run, and how commits are grouped into pull requests. livt's unit of change is the commit, and no skill here assumes a board tool: a session held on paper records the same way.

Every skill here is a plain [Agent Skill](https://agentskills.io) — no subagents, no hooks, no slash-command-only behaviour — so they work in any conformant runtime.

## Holding accepted rules to the people they name

A rule may name the people whose agreement it needs as `decision_makers`. `livt agreements check` holds a change to them — its `--help` says how — and it speaks to no forge: who wrote and who approved a pull request reaches it as a file. On GitHub that file is written by an action livt ships, which also reports the answer as a commit status:

```yaml
name: agreements

on:
  pull_request_target:
    types: [opened, reopened, synchronize]
  pull_request_review:
    types: [submitted, dismissed]

permissions: {}

jobs:
  check:
    runs-on: ubuntu-latest
    permissions:
      contents: read # checkout, and fetch the base to compare against
      pull-requests: read # who wrote it, who approved it
      statuses: write # the answer
    steps:
      - uses: actions/checkout@v7
        with:
          ref: ${{ github.event.pull_request.head.sha }}
          persist-credentials: false

      - uses: boykush/livt/actions/agreements@<commit-sha> # <livt release>
        with:
          token: ${{ github.token }}
          livt-version: <livt release> # omit to install the newest
```

Require the status `livt/agreements` in the branch's ruleset and a rule naming decision makers cannot be merged as accepted without them. The check runs on a review as well as on a push, and on a review taken back, because any of the three can change the answer; it is one status under one name so that the last answer replaces the one before it.

The checkout is the pull request's head rather than the merge commit: the status is written against that commit, and the action refuses a tree at any other. Nothing in the head is executed — livt parses the mappings and the record, and that is all it does with them.

With `write: true` the action also commits to the pull request's branch: who stood behind each rule the pull request touches goes into `agreements/{story-key}.json`, so an approval given here still counts on a later pull request, and a provisional rule everyone has agreed to is rewritten accepted. That needs a token of your own with Contents write — a push `GITHUB_TOKEN` signs starts no workflow run, so the commit it left would never be checked — and it is skipped on a fork's pull request, whose branch is not yours to push to. Leave it off and people accept a proposal by editing its status themselves; the check holds that edit to the same people.

The events above are one choice, not a requirement. The action takes the pull request's number from the event when the event names one, and from `pull-request` when it does not, and reads everything else back from the forge by that number. So where a token that can push is issued only to a workflow running from the default branch — which `pull_request_review` is not — the check can run from `workflow_run` instead, after an unprivileged workflow woken by the review: resolve the number there, check out that pull request's head, and pass `pull-request`.

What stays yours is the trigger, the ruleset, and the token. An action can ship steps, never the events that wake it.

## Install

```
/plugin marketplace add boykush/livt
/plugin install livt-repository@livt-claude-code-plugins
/plugin install livt-docs@livt-claude-code-plugins
```

For Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-repository@livt-codex-plugins
codex plugin add livt-docs@livt-codex-plugins
```

[livt-docs](../livt-docs/README.md) is recommended beside this plugin: it lets your agent look up what livt's own words mean, such as a provisional rule. It is a plugin apart because it connects to an MCP server outside your machine, and everything here works without it.

### With apm

To pin the plugin as an [apm](https://github.com/microsoft/apm) dependency instead, name a tag in your `apm.yml`. Each version of the plugin is tagged `livt-repository--v<version>` when it lands on `main`, apart from livt's own `v*` releases:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-repository#livt-repository--v<version>
```

## Coming from 8.1

livt's plugins are now one for each kind of repository. Skill names are the same, except that `/propose-rule` is part of `/change-rule`; a call that spells out the plugin, such as `/livt-discovery:change-rule`, takes the new plugin's name.

| Was | Now |
|-----|-----|
| `livt-product-discovery`, `livt-discovery`, `livt-formulation` | **livt-repository** |
| `livt-automation`, `livt-codification` | [livt-implementation](../livt-implementation/README.md) |
| `livt-design`: `/write-design-rule`, `/design-system-expert` | **livt-repository** |
| `livt-design`: `/point-at-design-rules` | [livt-implementation](../livt-implementation/README.md) |

- **Claude Code** — update the marketplace (`/plugin marketplace update livt-claude-code-plugins`) and start Claude Code again: your settings move to the new names by themselves, except for `livt-design`, which is dropped because its skills went to both. If a plugin you need is not listed afterwards, install it as above.
- **Codex** — remove the old plugins and add the new one.
- **apm** — change both the path and the tag. The old tags stay, so a pin keeps resolving to what it did.

`/formulate-example-mapping` changed with the move:

| Was | Now |
|-----|-----|
| Run right after the record | Run during development, on rules already agreed |
| Reworded rules, examples and questions | Rewrites examples only; a rule's wording is `/change-rule`'s |
| Recommended splitting a story | Left to discovery |

Coming from an older version? The steps up to 8.1 are in [livt-discovery's README at 8.1](https://github.com/boykush/livt/blob/livt-discovery--v8.1.0/plugins/livt-discovery/README.md#coming-from-4x).

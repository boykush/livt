# livt-formulation

One skill for BDD's **Formulation** in a livt repository: during development, it rewrites the examples of agreed rules so that every reader takes the same behaviour from them.

## Where it sits

```
discovery ─▶ formulation ─▶ automation
    ▲             │
    └─────────────┘  a rule to add or change, a question nobody can answer
```

| | Where it is used | What it changes |
|---|---|---|
| [livt-discovery](../livt-discovery/README.md) | the livt repository | rules, provisional rules, questions, and the examples found with them |
| **livt-formulation** | the livt repository | the examples of agreed rules |
| [livt-automation](../livt-automation/README.md) | an implementation repository | tests that cite the rules |

Discovery agrees the rules in a conversation, and formulating there would slow it down. Formulation starts with development and goes on through it. Developers and testers write it, and the product owner reviews it. That is why it is a plugin apart, though it writes in the same repository: install both there.

Mainstream BDD formulates by writing Gherkin. In livt the example mapping is itself the specification, so the act is rewriting its examples.

## What it teaches, and what it leaves to you

- **The practice's** — Gáspár Nagy and Seb Rose, [The BDD Books](https://bddbooks.com/) (*Discovery*, *Formulation*), whose page numbers in the skill are the ones printed in the Japanese editions, and Seb Rose, [Keep your scenarios BRIEF](https://cucumber.io/blog/bdd/keep-your-scenarios-brief/). When you want more than the summary, go there.
- **livt's** — that rules are formulated as they are agreed, a provisional one only after that, and the ID and commit contracts, whose canonical statement is `change-rule`'s in livt-discovery.
- **Yours** — who pairs on it, how the product owner's review is run, and how commits are grouped into pull requests.

## Skills

- **`/formulate-example-mapping`** — rewrite the examples of the agreed rules you are about to build, as one edit for the product owner to review. Examples a rule lacks are proposed in commits of their own, and merging the pull request is the agreement. Rules are left as they are: one to add or change goes back to `/change-rule`.

## Install

```
/plugin marketplace add boykush/livt
/plugin install livt-formulation@livt-claude-code-plugins
```

For Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-formulation@livt-codex-plugins
```

### With apm

To pin the plugin as an [apm](https://github.com/microsoft/apm) dependency instead, name a tag in your `apm.yml`. Each version of the plugin is tagged `livt-formulation--v<version>` when it lands on `main`, apart from livt's own `v*` releases:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-formulation#livt-formulation--v<version>
```

## Coming from livt-discovery 8.1

The skill was in livt-discovery until 8.1. Its name is the same, and this is what changed:

| Was | Now |
|-----|-----|
| Run right after the record | Run during development, on rules already agreed |
| Reworded rules, examples and questions | Rewrites examples only; a rule's wording is `/change-rule`'s |
| Recommended splitting a story | Left to discovery |
| Consulted `bdd-expert` | Carries what it needs |

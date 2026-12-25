# livt-ubiquitous

Skills for a product's **ubiquitous language**: what its words mean, where each meaning holds, and where in the code a rule belongs.

## Where it sits

The other three plugins follow the flow of BDD: [livt-discovery](../livt-discovery/README.md) records what the conversations decide, [livt-delivery](../livt-delivery/README.md) carries it to the implementation, and [livt-automation](../livt-automation/README.md) ties the tests back to it. The ubiquitous language belongs to no step of that flow. A term is defined in the livt repository and used in the code, and it outlives the story that first needed it.

So this plugin is for both sides. Install it in the livt repository to review a glossary, and in an implementation repository to name code in the team's terms, decide where a rule goes, and mark the rules that appear everywhere. There, livt-automation connects the livt MCP server the terms are read from.

## What it teaches, and what it leaves to you

- **The practice's** — Evans on Domain-Driven Design and Meyer on Design by Contract. It is advice to consult, nothing livt checks, and it names its sources so the summary can be traded for the original.
- **livt's** — what a ubiquitous rule's mark is: the marker `livt:ubiquitous-rule`, a key, a name on the one line that names the rule, and the terms it points at. Lines with one key are one rule, across repositories.
- **`mark-ubiquitous-rules`', as a default** — which rules are marked and where the lines go. Your own `AGENTS.md` or skill overrides it.
- **Yours** — the words and what they mean. The skill reviews a definition and asks questions; the team decides it.

## Skills

- **`/ddd-expert`** — consult on a term's definition, on whether a word needs a context of its own, and on which part of an implementation can promise a rule. `mark-ubiquitous-rules` consults it, and it can be asked directly.
- **`/mark-ubiquitous-rules`** — mark, in an implementation repository, the rules that belong to no story and appear everywhere: the name once, where the rule is promised, and the key alone wherever else it is held. Needs a livt that collects the mark.

## Install

```
/plugin marketplace add boykush/livt
/plugin install livt-ubiquitous@livt-claude-code-plugins
```

For Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-ubiquitous@livt-codex-plugins
```

### With apm

To pin the plugin as an [apm](https://github.com/microsoft/apm) dependency instead, name a tag in your `apm.yml`. Each version of the plugin is tagged `livt-ubiquitous--v<version>` when it lands on `main`, apart from livt's own `v*` releases:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-ubiquitous#livt-ubiquitous--v<version>
```

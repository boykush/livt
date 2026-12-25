# livt-ubiquitous

Skills for the **ubiquitous language** in an implementation repository: how the code speaks the team's terms, where in the code a rule belongs, and how livt gets to read the rules that appear everywhere.

## Where it sits

This plugin is installed in an implementation repository, as [livt-automation](../livt-automation/README.md) is. The two answer different questions. livt-automation follows the flow of BDD and ties tests to the rules a story decided; this one is about the language and the rules that belong to no story. livt-automation also connects the livt MCP server the terms are read from, so install both.

The terms are defined in the livt repository, and nothing here writes them.

## What it teaches, and what it leaves to you

- **The practice's** — Evans on Domain-Driven Design and Meyer on Design by Contract. It is advice to consult, nothing livt checks, and it names its sources so the summary can be traded for the original.
- **livt's** — what a ubiquitous rule's mark is: the marker `livt:ubiquitous-rule`, a key, a name on the one line that names the rule, and the terms it points at. Lines with one key are one rule, across repositories.
- **`mark-ubiquitous-rules`', as a default** — which rules are marked and where the lines go. Your own `AGENTS.md` or skill overrides it.
- **Yours** — the words and what they mean. A name or a definition that does not fit is raised with the team, which decides it.

## Skills

- **`/ddd-expert`** — consult on naming code in the team's terms, on where one model ends and another begins, and on which part of the code can promise a rule. `mark-ubiquitous-rules` consults it, and it can be asked directly.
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

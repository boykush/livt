# livt-codification

Skills for the **ubiquitous language** in an implementation repository: how the code speaks the team's terms, where in the code a rule belongs, and how livt gets to read the rules the domain code promises. Codification is that last part: livt keeps those rules, written in the implementation, as living text of the product, so the glossary does not have to hold them.

## Where it sits

This plugin is installed in an implementation repository, as [livt-automation](../livt-automation/README.md) is. The two answer different questions. livt-automation follows the flow of BDD and ties tests to the rules a story decided; this one is about the language and the rules the domain model keeps. livt-automation also connects the livt MCP server the terms are read from, so install both.

The terms are defined in the livt repository, and nothing here writes them.

## What it teaches, and what it leaves to you

- **The practice's** — Evans on Domain-Driven Design and Meyer on Design by Contract. It is advice to consult, nothing livt checks, and it names its sources so the summary can be traded for the original.
- **livt's** — what a domain rule's mark is: the marker `livt:domain-rule`, a key, and on the one line that names the rule, a name and the term it is about. Lines with one key are one rule, across repositories.
- **`mark-domain-rules`', as a default** — which rules are marked and where the lines go. Your own `AGENTS.md` or skill overrides it.
- **Yours** — the words and what they mean. A name or a definition that does not fit is raised with the team, which decides it.

## Skills

- **`/ddd-expert`** — consult on which part of the code can promise a rule, on naming code in the team's terms, and on whether one word has come to need two models. `mark-domain-rules` consults it, and it can be asked directly.
- **`/mark-domain-rules`** — mark, in an implementation repository, the rules the domain code promises: the name once, on the code that keeps the rule, with the term it is about, and the key alone wherever else it is held. Needs a livt that collects the mark.

## Install

```
/plugin marketplace add boykush/livt
/plugin install livt-codification@livt-claude-code-plugins
```

For Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-codification@livt-codex-plugins
```

### From livt-ubiquitous

The plugin was first published as `livt-ubiquitous`. In Claude Code, update the marketplace (`/plugin marketplace update livt-claude-code-plugins`): your settings then move to the new name by themselves. If the plugin is not listed afterwards, run the install command above. In Codex, remove `livt-ubiquitous` and add `livt-codification`. An apm dependency changes both the path and the tag; the tag `livt-ubiquitous--v7.3.0` stays, so a pin on it keeps resolving to what it did.

### With apm

To pin the plugin as an [apm](https://github.com/microsoft/apm) dependency instead, name a tag in your `apm.yml`. Each version of the plugin is tagged `livt-codification--v<version>` when it lands on `main`, apart from livt's own `v*` releases:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-codification#livt-codification--v<version>
```

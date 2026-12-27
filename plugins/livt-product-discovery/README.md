# livt-product-discovery

Skills for **product discovery** in a livt repository: deciding what to build, with the Opportunity Canvas and User Story Mapping, and keeping that decision as text.

## Where it sits

```
opportunity ─▶ story map ─▶ release slices ─▶ a story picked to develop
```

It ends where a release slice is cut. When a story is picked, the conversation about how it should behave is BDD's Discovery, an Example Mapping, and [livt-discovery](../livt-discovery/README.md) is the plugin for that. The two share a word and not a purpose: this one asks what is worth building, that one how a chosen story behaves. Each works without the other.

Mapping happens with people on a board (Miro, sticky notes, paper). The record starts where the board ends.

## What it teaches, and what it leaves to you

- **livt's** — the YAML the record writes, a map filed under its opportunity's key, and the commit contract, whose canonical statement is `change-rule`'s in livt-discovery.
- **The practice's** — Jeff Patton on opportunities and story maps. The expert skills are that knowledge and nothing else, and name their sources, so the summary can be traded for the original.
- **Yours** — the board, the session, and your own branch and review conventions.

## Skills

- **`/record-story-map`** — record a User Story Mapping session into `discoveries/usm/{opportunity-key}.yaml`, the one map of the opportunity it serves: backbone (activities, user tasks), story cards, release slices, and the board's ubiquitous terms, as a verbatim baseline plus a structural edit consulting `usm-expert`.
- **`/opportunity-expert`** — Jeff Patton's Opportunity Canvas: framing an opportunity, keeping verifiable facts apart from assumptions about value, and supporting the decision of whether to take it on at all, including the decision not to.
- **`/usm-expert`** — Jeff Patton's User Story Mapping: narrative flow, backbone structure, release slicing, and story scope.

## Install

```
/plugin marketplace add boykush/livt
/plugin install livt-product-discovery@livt-claude-code-plugins
```

For Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-product-discovery@livt-codex-plugins
```

### With apm

To pin the plugin as an [apm](https://github.com/microsoft/apm) dependency instead, name a tag in your `apm.yml`. Each version of the plugin is tagged `livt-product-discovery--v<version>` when it lands on `main`, apart from livt's own `v*` releases:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-product-discovery#livt-product-discovery--v<version>
```

## Coming from livt-discovery 8.1

The three skills were in livt-discovery until 8.1. They do what they did.

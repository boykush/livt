# livt-design

Skills for **design rules**: the rules a product keeps at an interface it is used through, such as a GUI, an MCP server or a CLI, whatever concept is on it. A design rule belongs to no story. It is written in the livt repository, and the design component that keeps it points at it.

Noticing a decision that recurs, settling its wording, writing it, and pointing at it from a component is one activity, so both ends of it are in this plugin.

## Where it sits

This plugin is installed on both sides. Each skill that writes is used on one:

| Skill | Used in | What it changes |
|---|---|---|
| `write-design-rule` | the livt repository | `design-rules/{key}.yaml` |
| `point-at-design-rules` | an implementation repository | one comment line per rule, in the component's definition or the shared code |
| `design-system-expert` | either | nothing; it is asked for advice |

It is apart from the skills of BDD. A design rule is not a rule of an example mapping, pointing at one is not automation, and nothing here touches `livt:automates`. In an implementation repository, [livt-automation](../livt-automation/README.md) connects the livt MCP server the design rules are read from, so install it too.

## What it teaches, and what it leaves to you

- **The practice's** — Kholmatova's "Design Systems": a functional pattern is named for what it lets a user do, has a purpose, and is added to the system only when it has earned its place. It is advice to consult, and it is named so the summary can be traded for the book.
- **livt's** — what a design rule is on file: one YAML file named by its key, holding the `interfaces` it is kept at, a `name` that is the rule itself, a `purpose`, and optional `behaviors`. And what a reference is: the marker `livt:design-rule` followed by the rule's livt URI.
- **These skills', as a default** — when a decision is worth a design rule, and which place points at one. Your own `AGENTS.md` or skill overrides it.
- **Yours** — every rule. A skill shows a candidate and its wording and asks before writing it; rules are settled a little at a time.

## Skills

- **`/write-design-rule`** — add or reword a design rule in the livt repository. It looks for a decision that has really recurred, shows the wording and asks before writing it. A rule may start with a name and a purpose and grow later. Needs a livt that reads `design-rules/{key}.yaml`.
- **`/point-at-design-rules`** — point at a design rule once, from the definition of the design component that keeps it, such as its page in Storybook, or from the shared code when no component does. Needs a livt that collects the mark.
- **`/design-system-expert`** — consult on principles, functional and perceptual patterns, naming, how strict a system should be, and when a pattern earns its place. It says which of its advice rests on the author's own text and which on readers' summaries of the book.

## Install

```
/plugin marketplace add boykush/livt
/plugin install livt-design@livt-claude-code-plugins
```

For Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-design@livt-codex-plugins
```

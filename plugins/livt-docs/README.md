# livt-docs

Let your coding agent look up what livt's own words mean. livt gives some words a meaning of its own, such as a provisional rule or a domain rule, and an agent that has never read it falls back on the usual one.

This plugin connects your agent to `https://livt-mcp.boykush.com/mcp`, a public, read-only MCP server that returns livt's glossary and the domain rules about its terms. Install it in any repository where you use livt, next to the plugins you already have. Definitions are in Japanese, as livt's own livt repository is; the agent answers in your language.

It does not cover how to start or how each file is written: [Reference](https://boykush.github.io/livt/reference.html) says where those are.

## Setup

```
/plugin marketplace add boykush/livt
/plugin install livt-docs@livt-claude-code-plugins
```

With Codex:

```bash
codex plugin marketplace add boykush/livt
codex plugin add livt-docs@livt-codex-plugins
```

With [apm](https://github.com/microsoft/apm), name a tag in your `apm.yml`:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-docs#livt-docs--v<version>
```

## The server

It is run by livt's author, boykush. It needs no sign-in and comes with no uptime promise.

- **What it serves.** Two tools, `list_terms` and `list_domain_rules`. Neither takes an argument. Any other tool, and any resource, is refused.
- **What it records.** The time, the method, the tool's name and the outcome of a request. It records no arguments, and nothing of a request to read a resource.
- **When it is off.** Every night, from about 01:30 to 07:00 Japan time (16:30 to 22:00 UTC), at times until 10:00.
- **Which version it answers for.** The latest livt release.

This is not your own livt repository. To read that one, use [livt-implementation](../livt-implementation/README.md), whose server runs on your machine; the two can be installed together.

To run it yourself instead: clone boykush/livt at the release you use, and add `livt mcp --root <the clone>` to your agent under the name `livt-docs`.

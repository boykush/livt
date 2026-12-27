livt's plugins are now one for each kind of repository: `livt-repository` for the livt repository, `livt-implementation` for the repository your code lives in. `/change-rule` also does what `/propose-rule` did, and a new plugin, `livt-docs`, lets your agent look up what livt's own words mean.

> [!NOTE]
> **Design rules and domain rules are still at a trial stage**, as in v0.27.0. Their formats, marks and look may change in a coming release, domain rules more so. A livt repository that uses neither is not affected.

| If you use | What changed | What to do |
| --- | --- | --- |
| 🛠️ The `livt` binary | Only what `livt mcp` says of domain rules and design rules | ⬆️ [Update](https://github.com/boykush/livt/blob/v0.28.0/README.md#getting-started), no hurry |
| 📁 Your livt repository | Nothing | ✅ Nothing |
| 🧩 `livt-discovery` | ⚠️ Now part of `livt-repository`. `/propose-rule` is gone, and `/formulate-example-mapping` works differently | ⬆️ Move to 9.0.0 (see Upgrading) |
| 🧩 `livt-automation`, `livt-codification` | ⚠️ Now `livt-implementation` | ⬆️ Move to 9.0.0 (see Upgrading) |
| 🧩 `livt-design` | ⚠️ Gone. Its skills are in the two plugins above | ⬆️ Move to 9.0.0 (see Upgrading) |

## ✨ Highlights

### ⚠️ One plugin for each kind of repository

The plugins were split by activity, while the skills hand over to each other across activities. Now you install by the repository you work in.

| Before | Now |
| --- | --- |
| `livt-discovery` | `livt-repository` |
| `livt-automation`, `livt-codification` | `livt-implementation` |
| `livt-design`: `/write-design-rule`, `/design-system-expert` | `livt-repository` |
| `livt-design`: `/point-at-design-rules` | `livt-implementation` |

`livt-product-discovery` and `livt-formulation`, which were on `main` between two releases, are part of `livt-repository` too. The skills keep their names, except for `/propose-rule` below. A call that spells out the plugin takes the new one: `/livt-discovery:change-rule` is now `/livt-repository:change-rule`.

More: [livt-repository](https://github.com/boykush/livt/blob/v0.28.0/plugins/livt-repository/README.md), [livt-implementation](https://github.com/boykush/livt/blob/v0.28.0/plugins/livt-implementation/README.md)

### ⚠️ `/change-rule` also does what `/propose-rule` did

The two differed by one question, whether the rule is agreed. `/change-rule` now asks it first.

| Before | Now |
| --- | --- |
| `/propose-rule` to put a rule on file before it is agreed | `/change-rule`, which records it as a provisional rule |
| `/propose-rule` to record that it was agreed or turned down | `/change-rule` |

A new rule that is not agreed yet takes `status: proposed`, even when its own pull request is where people agree to it. The values of `status` are the same, and so is what is already on file.

More: [change-rule](https://github.com/boykush/livt/blob/v0.28.0/plugins/livt-repository/skills/common/change-rule/SKILL.md)

### ⚠️ `/formulate-example-mapping` runs during development

| Before | Now |
| --- | --- |
| Run right after the record | Run during development, on rules already agreed |
| Reworded rules, examples and questions | Rewrites examples only. For a rule or a question, use `/change-rule` |

It still proposes the examples a rule lacks.

More: [formulate-example-mapping](https://github.com/boykush/livt/blob/v0.28.0/plugins/livt-repository/skills/formulation/formulate-example-mapping/SKILL.md)

### 📖 `livt-docs`: what livt's own words mean

livt gives some words a meaning of its own, such as a provisional rule or a domain rule. This plugin lets your agent look them up, and is recommended beside `livt-repository`. It is a plugin apart because it connects to a public, read-only MCP server at `livt-mcp.boykush.com`. The other two work without it. The server is off at night in Japan, about 16:30 to 22:00 UTC, and the definitions are in Japanese.

More: [livt-docs](https://github.com/boykush/livt/blob/v0.28.0/plugins/livt-docs/README.md), with what the server records and how to run it yourself

### 🎁 Also in this release

- ✂️ `/record-example-mapping` and `/define-term` are about a quarter of their length, so they take less of your agent's context.
- 📚 `/design-system-expert` rests on the whole of Kholmatova's "Design Systems" and cites it by page.

## ⬆️ Upgrading

### 🛠️ The livt binary

[Update](https://github.com/boykush/livt/blob/v0.28.0/README.md#getting-started). Nothing in your livt repository has to change, and `LIVT_MCP_URL` works as before.

### 🧩 Claude Code

```bash
claude plugin marketplace update livt-claude-code-plugins
```

Then restart Claude Code. `livt-discovery` becomes `livt-repository`, and `livt-automation` and `livt-codification` become `livt-implementation`, by themselves. `claude plugin list` shows them at 9.0.0. Install what is missing, such as after `livt-design` alone, and the new `livt-docs`:

```bash
claude plugin install livt-repository@livt-claude-code-plugins
claude plugin install livt-implementation@livt-claude-code-plugins
claude plugin install livt-docs@livt-claude-code-plugins
```

If you had `livt-design`, it is switched off but stays in the list. To take it off:

```bash
claude plugin uninstall livt-design@livt-claude-code-plugins
```

### 🧩 Codex

Refresh the marketplace, remove each old plugin you have, and add the new ones you need:

```bash
codex plugin marketplace upgrade livt-codex-plugins
codex plugin remove livt-discovery@livt-codex-plugins
codex plugin add livt-repository@livt-codex-plugins
codex plugin add livt-implementation@livt-codex-plugins
codex plugin add livt-docs@livt-codex-plugins
```

### 🧩 apm

Change both the path and the tag in `apm.yml`. The old tags stay, so a pin keeps resolving.

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-repository#livt-repository--v9.0.0
```

**Full Changelog**: https://github.com/boykush/livt/compare/v0.27.1...v0.28.0

## Changelog
### ✨ Features
* 96a2d3e06b0c61595c3b47d84c42f7eb2118593b feat(livt-discovery): let change-rule reword an unclear question or rule
* 0ddcaaf8a221e4e7c0ca95a96036669d2f9a9c5a feat(livt-discovery): prepare a story with provisional rules in propose-rule
* 0e4d18c32bb2ad7908f41566123b90f3d6304054 feat(livt-discovery): record a provisional rule's light blue sticky
* 9451670d4f110dab60ef1069b2662c7ddf7045eb feat(livt-discovery): split propose-rule from change-rule by agreement
* d7505f3184ba367cb8a9e167c799df8ae33b0e99 feat(livt-repository)!: let change-rule carry provisional rules too
* c28c2f001546ee78f9e0bc5f03e11745baa344f4 feat(plugins)!: give formulation a plugin of its own, livt-formulation
* dc21c7fa78fc290be66705698f98c3839b6b2cc6 feat(plugins)!: move product discovery out of livt-discovery
* c9df52fbf79ea615511c932babcbcc544b9423f3 feat(plugins)!: one plugin for each kind of repository
* 8abecb780305205c9829039f95c4c75baf529a40 feat(plugins): add livt-docs, which looks up what livt's words mean
### 🐛 Bug fixes
* e70675bd817ece6116a0f6d5b9c7e55db944bbc4 fix(plugins): bring the skills in line with the glossary
### 📚 Documentation
* d0178c3e0761e34518cc387768c65f7cedd45467 docs(livt-design): correct the name and title of a cited article
* 18b8779a09121df4810d1adb277a151b3796ae57 docs(livt-design): ground design-system-expert in the book itself
* 7e09968de764bac340176799ccb4ddd193e93d8a docs(livt-design): say what a design rule takes from the book
* 099ba43a90f3daba078a14996e3ac98fc20ea131 docs(livt-discovery): say change-rule is common to every phase
* 9b0f29eff88d227c75532427b796da7aa8466750 docs(livt-repository): say opportunity-expert is for writing too
* 1347005972eed3a7ef91b4b28f3acaacd824fdb6 docs(plugins): point at livt-docs from the other two plugins
* adce9f0a023c4ff8c6ab4cd46283b40f69f8ec28 docs(plugins): recommend livt-docs beside livt-repository
* 3f036d3c22e7e893693bd0eee25b7bcd27922df9 docs: add rule R-05 to carry-proposals-to-agreement-with-skill
* f841c0f0b3b8ff1b3d9755b0cf93a2d89fee76e4 docs: add rule R-06 to carry-proposals-to-agreement-with-skill
* e255fe572b1497e8caaff347ffa8026bd800e21f docs: add rule R-07 to carry-proposals-to-agreement-with-skill
* 359bb2c7737cf662432856fd21b9fe30a1dc187f docs: add rule R-07 to carry-proposals-to-agreement-with-skill
* 68e9e0e2d1cdde43b22d524e2b77cb41aedfed3f docs: cite Matt Wynne on the problem of 律速する意思決定
* 67d6cda57061588abc1f41cfac65db9f0a2f779e docs: decide provisional rules by agreement in carry-proposals-to-agreement-with-skill
* 4ba97cfc49bd9dc5e08ab54892c15f61bfc589a1 docs: keep formulation out of the session on the story maps
* 4ad80f17e3522320379cbbfa5076a96fadb005aa docs: name design-rules/ among the livt repository's directories
* 0f22907ef2b8e5b4a3a30dc0d9bf2d3c5a578091 docs: open the review of a formulation to the other roles
* 7bebb6321bd12c92d2c6db0b9f6064dadbd6f7a3 docs: replace rule R-01 of carry-proposals-to-agreement-with-skill
* 3c15aaca9de7bd63e29e5cc7a9528b0e38dfbbae docs: say R-05 EX-02 of propose-rule-before-agreement is about a merged rule
* d0ee9206c35c8083d9fc6bf9510930e273b3c8dc docs: say that formulation rewrites the examples
* 95435c57692a27d61b4a9738520c092f527c7043 docs: say that formulation starts from the agreed rules
* 89812b80a56a7321eebae8988054230d6ca51891 docs: say that tests are not the only way to keep a domain rule
* 0f87f7b5e0dfbb2866f86c661b18c2d41a4fbcb8 docs: shorten the definition of 定式化
* 58633350269281c7a653095a70d23f76c969be1c docs: stop equating a design rule with a pattern's purpose
* 22ef8d20324712faa06a8a524b9401e56a5ad46e docs: tell apart unmerged proposals in R-02 of carry-proposals-to-agreement-with-skill
### 🔧 Maintenance
* d15f31407b4d3b2e2895094d9bcc2f39cb64df20 chore(plugins): bump the plugins to 9.0.0
* df54156b3d56ea1a2df2cb0df20ce7f79f179b12 chore: collect automations from boykush/livt
* 9e5e0dbe3dfb522810bd29957a601ad56437cec8 refactor(livt-repository): cut change-rule to what cannot be guessed
* 5d9370a6d4997604d9166fd224fa35e28b3e293b refactor(livt-repository): cut two skills to what a model cannot guess
* 82bac6cc288de93df9374dabcbfe7fe2dedd84aa refactor(livt-repository): leave preparing a story to a change of its own

---
All artifacts are listed in `checksums.txt` (SHA-256) and carry a
Sigstore-signed [build provenance attestation](https://github.com/boykush/livt/attestations).
Verify before running:

```bash
gh attestation verify <artifact> --repo boykush/livt
```



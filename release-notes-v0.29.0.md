`livt help glossary` now says what livt's own words mean, so the plugin `livt-docs` is gone. A term can have a short definition and a longer explanation, Mermaid diagrams in Markdown bodies are drawn, and stickies and links have a new look.

> [!IMPORTANT]
> **Update livt everywhere before the plugins**, your CI included. The skills of 10.0.0 write a term's definition in a place that v0.28.0 and earlier do not read: they show such a term with no definition.

> [!NOTE]
> **Design rules and domain rules are still at a trial stage**, as in v0.28.0. Their formats, marks and look may change in a coming release, domain rules more so. A livt repository that uses neither is not affected.

| If you use | What changed | What to do |
| --- | --- | --- |
| 🛠️ The `livt` binary | `livt help glossary`, terms with an explanation, Mermaid diagrams, a livt URI for domain rules, a new look. `livt lint` warns about definitions sooner | ⬆️ [Update](https://github.com/boykush/livt/blob/v0.29.0/README.md#getting-started), before the plugins |
| 📁 Your livt repository | A term can have a `definition` in its frontmatter. Files you have read as before, unless a term already has that key | ✅ Nothing, in most cases (see Upgrading) |
| 🧩 `livt-docs` | ⚠️ Gone. `/livt-glossary` in `livt-repository` takes its place | ⬆️ Remove it (see Upgrading) |
| 🧩 `livt-repository` | `/livt-glossary` is new. `/change-rule` and `/define-term` work differently | ⬆️ Update to 10.0.0 |
| 🧩 `livt-implementation` | `/point-at-design-rules` points once for each interface | ⬆️ Update to 10.0.0 |

## ✨ Highlights

### ⚠️ `livt-docs` is gone: use `livt help glossary`

livt gives some words a meaning of its own, such as a provisional rule or a domain rule. The meanings are now built into the binary, so there is no server to connect to, and they are always those of the livt you have.

| Before | Now |
| --- | --- |
| The plugin `livt-docs`, connected to `livt-mcp.boykush.com` | `/livt-glossary` in `livt-repository`, which runs `livt help glossary` |
| Definitions in Japanese | English, or Japanese where the locale is |
| Your agent only | You too, in a terminal |

The names of livt's domain rules are in Japanese in both languages. In a repository without `livt-repository`, run `livt help glossary` yourself or tell your agent to.

More: [livt-glossary](https://github.com/boykush/livt/blob/v0.29.0/plugins/livt-repository/skills/common/livt-glossary/SKILL.md)

### ⚠️ `/change-rule` no longer makes every new rule provisional

A rule added late, to be agreed in its own pull request, was recorded as `status: proposed`. Now it depends on the story.

| A new rule that is not agreed yet | Before | Now |
| --- | --- | --- |
| In a story with nothing automated | `proposed` | `proposed` |
| In a story that a test already cites in `automations/` | `proposed` | No `status`: merging the pull request is the agreement |
| In any story, when you ask for a provisional rule | `proposed` | `proposed` |

Rules already on file stay as they are.

More: [change-rule](https://github.com/boykush/livt/blob/v0.29.0/plugins/livt-repository/skills/common/change-rule/SKILL.md)

### 📖 A term can have an explanation beside its definition

Write the short definition in the frontmatter, and the body is then an explanation of any length:

```markdown
---
name: Order
definition: |
  What a customer has asked us to deliver, from checkout until it arrives.
---

Anything that helps people understand the concept, diagrams included.
```

A term without `definition` reads as before: its body is the definition. The glossary lists definitions only and cuts each at three lines; the term's page has both texts in full. Over MCP the definition is still `body`, and the term resource adds `explanation`.

More: [define-term](https://github.com/boykush/livt/blob/v0.29.0/plugins/livt-repository/skills/common/define-term/SKILL.md)

### 📏 `livt lint` warns about a definition from 200 characters

The limit was 250. A repository that sets none may see new warnings, which still never fail the command. An explanation has no limit. To keep the old limit, set it in `livt.yaml`:

```yaml
lint:
  definition_length: 250
```

More: `livt lint --help`

### 📊 Mermaid diagrams are drawn

A `mermaid` code block in an opportunity, a story or a term is now a diagram, on the diff page too. A page with a diagram loads the library from `cdn.jsdelivr.net`. Where that is blocked, or Mermaid cannot read the diagram, the code stays as it was.

### 🔗 Domain rules have a livt URI

`livt://domain-rule/{key}` can be read with `livt resolve` and over MCP, linked from a Markdown body, and copied as a URL from the term's page. With `--diff`, a domain rule that was added, changed or retired in the collected reports is on the diff page too. A mark that only moved to another line or file is not. The marks in your code are written as before.

More: [mark-domain-rules](https://github.com/boykush/livt/blob/v0.29.0/plugins/livt-implementation/skills/codification/mark-domain-rules/SKILL.md)

### 🎨 Stickies and links look different

- Stickies on a board have a full fill and a corner coming away, in place of a pale fill with a coloured edge. A user task is white, no longer the blue of a rule, and a domain rule is a pale pink.
- Automation is violet, written straight on the sticky.
- A link to a livt resource in a text is underlined in the colour of its kind. A chevron on a sticky, a label or a button leads to another page of livt, and ↗ leads out of livt.

More: [the live demo](https://boykush.github.io/livt/demo/)

### 🎁 Also in this release

- ✂️ The diff page folds every unchanged line of a Markdown body behind a count, where it used to fold only six or more in a row.
- 🔍 With `--diff`, an added, changed or removed design rule is on the diff page as an item of its own, before beside after, and the design rules page marks it.
- 💬 With `--pull-request`, the link from a changed item to its pull request opens the first line that changed, where it used to open the line of the item's name. A rule that only a collected report changed no longer has a link that led nowhere.
- 🧭 The example mapping's label on a story's card now leads to the mapping.
- 🧩 `/point-at-design-rules` points once for each interface a rule is kept at. Where you have a component catalogue such as Storybook, a rule your GUI keeps is always pointed at from there.

## ⬆️ Upgrading

### 🛠️ The livt binary

[Update](https://github.com/boykush/livt/blob/v0.29.0/README.md#getting-started), wherever livt runs: on each machine and in CI.

| In your livt repository | Before | Now |
| --- | --- | --- |
| `definition` in a term's frontmatter | Ignored | The definition; the body is its explanation |
| `lint.definition_length` when not set | 250 | 200 |

If a term already has a `definition` key for a use of your own, rename the key.

### 🧩 Claude Code

```bash
claude plugin marketplace update livt-claude-code-plugins
claude plugin update livt-repository@livt-claude-code-plugins
claude plugin update livt-implementation@livt-claude-code-plugins
```

Then restart Claude Code. `claude plugin list` shows them at 10.0.0, and `livt-docs` is dropped by itself.

### 🧩 Codex

```bash
codex plugin marketplace upgrade livt-codex-plugins
codex plugin remove livt-docs@livt-codex-plugins
```

Until you remove it, `livt-docs` stays connected to the public server.

### 🧩 apm

Take `livt-docs` out of `apm.yml`, and move the others to the new tag:

```yaml
dependencies:
  apm:
    - boykush/livt/plugins/livt-repository#livt-repository--v10.0.0
```

**Full Changelog**: https://github.com/boykush/livt/compare/v0.28.0...v0.29.0

## Changelog
### ✨ Features
* 4d2725b09063b5032c6d307c6516433f6fb95d97 feat(livt-repository): write a term's definition and explanation apart
* 91747cd6130cc79c277ad6a98e4264d44de7d631 feat(plugins)!: look livt's words up from livt-repository, and drop livt-docs
* a2f20e139e6a10ae0d54910a9afba3af7c24f3c7 feat(plugins): say what a term's explanation is for in define-term
* 1ec0591f45f22f0f5da7a82fc59d17289eed3d11 feat(storybook): show the resource diff as a pull request's review reads it
* 946bf842ad5807602369acd637b218a19ae0eee2 feat: colour a link in a text by the kind of resource it points at
* f6a133437420b62117ca82b6c6c038179cc9fb03 feat: compare design rules in the diff
* 2807fb6f565ce1614bd384d7d7da7d66e737ddc2 feat: draw the Mermaid diagrams of a Markdown body
* c8ce3f0c560274764f8467d111edd90a011851b1 feat: give a link its mark by where it leads
* 9db252bff75e63b6c3a6418809c0a16153f67014 feat: give domain rules a livt URI
* 44baf4a9f33fbc5eabc98f26582e9ca58082a572 feat: give domain rules a paler shade of the terms' pink
* b0e0b98f43f7ffa27657a863fae58974ecc22c30 feat: lead to a domain rule with a chevron, not a kind's underline
* b3ab46c74f067c03469a3739919be212d75a7e49 feat: leave unchanged body lines out of the diff
* d1a292e84afd0560c3ed5a3be913b8e00de754c3 feat: let a term have an explanation beside its definition
* addf116bb5ed90c8d7cc3b1b1eabf956127d27d5 feat: make a domain rule a livt resource, compared in the diff
* c30c5bbdb599da2cfa2fa750d8b8d72b62d4993c feat: make stickies look stuck on the board
* d206fcdfad9d657115a25c495370748074825e7c feat: say what livt's own words mean with livt help glossary
* 826d04221e22d2cdfcd6b81e7eaed857c11bbe32 feat: show a link in Storybook's body text
* f6837ae7d71ac7790faaeed671f92ddeeef115c5 feat: show automation in GitHub's merged violet, on a white chip
* 9eb52e36929896ede9252e95d051c6ea285f67d4 feat: show livt's glossary in the language of the locale
* 2403037c4c739fe6f975eb54b1c792e50acb8311 feat: underline domain rule, design rule and rule names as link text
* a6a0549c6c50ce5788fd1320540170d98392d85e feat: warn about a term's definition from 200 characters
* 83a590c685aa6aa82fc98641d94bee75af01077d feat: write a sticky's tests and issues straight on it
### 🐛 Bug fixes
* b3bb71211a4a4d3e392e2cb23e030797a37e0b05 fix(livt-repository): add a rule to an automated story without making it provisional
* c8a2bec366c25ce07770fbe8f3dcf93f991a6008 fix(livt-repository): let the user make a rule provisional in any story
* b94cc5c6560a07efab09a5ff8243ea715427d5dc fix: give the user task a white sticky, apart from the rule's blue
* bff617f0e6df540c933525940c689faebc9a3337 fix: open a line the pull request changed from a sticky of the diff
* 4b40378ae10aa3f2272f895617f0efdebccd93a2 fix: preview the diff of a pull request that changes only design rules
### 📚 Documentation
* cb0e11fbf0355b6a2c022916775f3b9a637b1273 docs(livt-implementation): point at every GUI design rule from the catalogue
* 6f239d4a6ba2fa525f5ffbbca9f767b887041acd docs(plugins): discourage behaviour in a term's explanation
* 30bb6723113d91764fb11140c9d59f5510ca879b docs(plugins): keep define-term as short as it was
* d01aa99947d4b205732fb0a31a6bfacf6d6f2b82 docs(plugins): lean towards leaving behaviour out of an explanation
* 94c7840f78aae47bf8951ece9689cd7abfc3b47a docs(plugins): let behaviour stand in an explanation until it is a domain rule
* f606622fb8a2042b25df0ca0618470722ecbb16a docs(plugins): say why behaviour leaves a term's explanation
* 7823644427446e29bb3bc3b2897da0dc0dabd627 docs(storybook): date the opportunities in the state about their order only
* 93fd7920c01c87be7cefe41188330d0dd03e4dcb docs(storybook): draw the stickies under a sample with the site's own card
* 58cef0548bfb526bed76462adbebd8148e783ca8 docs(storybook): drop the Elevation page
* 152cc5070531f18979249ed41992d85c1b0530b5 docs(storybook): drop the Layout page
* 44a0c9a52261a710c2efacbf5bf03770abec9754 docs(storybook): drop the Spacing page
* 789c230b87ffb44b7df40685b389fb05ac1c7926 docs(storybook): drop the Typography page
* 2948caeb55e6739f83a0efddd15c59fb62952229 docs(storybook): give a body's diff a component of its own
* 53de455efa9b1c61608781f251c9b02d6697f46f docs(storybook): keep the Colour page to colours
* 9e32f0b97ce532cdad885cf8a0791a0b3fed7ab4 docs(storybook): let the board frame take its own height
* d89d0c610d8eb22a274be9b8b706f3d82ec0bb13 docs(storybook): point at opportunities-newest-first from Filter
* 22a42d2a9040a10a5a2630c0bb46b19887f2d8e2 docs(storybook): record what livt's colours are for, on the Colour page only
* 959020787c8474380917283a0d63427298d5ea61 docs(storybook): say where the resources' colours come from
* 9ea8165a25358f95815b8d6f4044801f35ce298d docs(storybook): show a Markdown body as a component
* 02ae95fc3117e16873db79248570e3cb37e64fff docs(storybook): show each Foundations sample on the part of the site it is from
* 8ae8ffd49643a50f442c0a05f9126df207816725 docs(storybook): show the board frame the boards really draw
* 8546cf0fa3fddfd28d92fe57ab2982c1c7f5fc20 docs: add design rule diff-stickies-open-their-line-for-a-comment
* 7bb1714cb1d9f46380719fd0ad59ed81e9c29166 docs: add design rule diffs-omit-unchanged-body-text
* 2ec98ae46cd901301853e1f004d290cc097d7207 docs: add design rule livt-resource-diffs-are-compared-one-at-a-time
* 150e3d93be1d3e611b3cba357a354596a4abe035 docs: add design rule livt-resources-can-be-linked-from-body-text
* 0e7a2602cf895f2b6e7f634697f38e535955b6ed docs: add design rule mermaid-is-shown-as-a-diagram
* e5a0b156450ba4b13aebc5754f9bcd66d02b9a7c docs: add example EX-05 to rule R-10 of review-diff-between-revisions
* 1003ea5237191efffae5e9c1c6f9df4d7f1e5158 docs: add rule R-05 to read-each-term-on-its-own-page
* 82eee41bdc2e15cd3cb0d7c5e1827397c58f31d5 docs: add rule R-06 to read-each-term-on-its-own-page
* be6bc1c81d6b25f158f38afd67becb96333954b6 docs: add rule R-07 to warn-about-long-term-definitions
* 287489ea2007ac0ca136e6e7c0b36fbb93ec6b30 docs: add rule R-09 to point-at-domain-rules-from-example-mappings
* 7076299fcd3989ba83bef7677fd672b488236c17 docs: add rule R-11 to review-diff-between-revisions
* 321e91b979e2a05edb12511b752245a8c2e42398 docs: add rule R-12 to review-diff-between-revisions
* f705907f7a4795166288cd836e55afb7f6f96763 docs: call it link text, in a body and in a table alike
* 5b03ef07baf4f3fc51f8c5c86d1850fe6a98d7fa docs: give design rule livt-resources-can-be-linked-from-body-text a purpose
* f5978158c64306098c2725a8375523adeee0e3af docs: give design rule mermaid-is-shown-as-a-diagram the purpose of explaining
* 2219d0a45b0207794f7a84b293497d6c1bb51dbe docs: give the diff's components a group of their own in Storybook
* c5f0993e4470f1a6de9229fc46a86c5ac250b326 docs: keep only what ストーリーカード is in its definition
* 6518f1a930a3ce2605bd7d34aff7f35eb48b3873 docs: keep only what 定式化 is in its definition
* 2b17cb39d7bb412bbc061abbae4cfa53e8036c5a docs: keep only what 発見 is in its definition
* 5dcb6bb39bcc4d932f791434a8576211dd20c5a1 docs: keep the limit off explanations in R-01 of warn-about-long-term-definitions
* 4f1bbc3ebb987b10db428a340c2f52b6116f89d7 docs: leave explanations out of the list in R-16 of automate-from-master-in-impl-repos
* 674fd29a115c113810a292b51db2ec8193fca093 docs: leave only BDD's Formulation in the explanation of 定式化
* 68405bdbded9b4c3b90c6a6143f35b5d109599ce docs: leave only the three Cs in the explanation of ストーリーカード
* 47126b98c21023ad5b4fdd63b90ff72b6bc5e61d docs: move each term's definition to the frontmatter
* 775974b151ae5c7708fc1125eb90e92f1b4b9fda docs: name the explanation in R-05 of link-artifacts-from-body-text
* b6afb87bd71ce8d9a05ceee9992588d84576ebf8 docs: narrow rule R-03's unchanged lines to YAML resources
* 19e5bde7071120f4af5030a6d30b2eccf855ee62 docs: point at a design rule once for each interface it is kept at
* 85cb8f1a3fd0fd6f121045a81d7dc9ca1d4d409c docs: put livt's own glossary into English
* 9fbee2203241cd26817772e6875cd4f1a3e8ee58 docs: put the whole text of デザインルール back in its definition
* 7f82839da0b4785dbef62e2e236bfb63120e2e23 docs: put the whole text of ユビキタス言語 back in its definition
* 2ccd4c3b39070e22ce72e7f8df4579b5539999cc docs: put the whole text of ルール back in its definition
* 9437da76a6af29ff6af6524698173b8e59436778 docs: put the whole text of 実装リポジトリ back in its definition
* 3b32f8996a937fc4100650ef3c28459baa736450 docs: put the whole text of 発見 back in its definition
* 76635b9148cf8e6ac8758435e1cccf7f9aeb81db docs: read a term's explanation as a resource in R-11 of automate-from-master-in-impl-repos
* bf67ba194d18f96ca960f314bb958e2c7d6b4d56 docs: replace rule R-05 of carry-proposals-to-agreement-with-skill
* 94062ec0eb27a9628f0af7868a2927e2d56a8d0d docs: replace rule R-06 of warn-about-long-term-definitions
* c5975f734795b05685f99f3e472843f75c1196dc docs: replace rule R-09 of point-at-domain-rules-from-example-mappings
* 8ad012c958afde4a2d6f225c9eb27c534e053a1e docs: replace rule R-10 of point-at-domain-rules-from-example-mappings
* 9dc1a934f1cc8d93c5548b839931733a79892624 docs: reword design rule diffs-omit-unchanged-body-text's purpose
* 1f1d56ba9ce1ae7cb1e49211f9911c6d917f3047 docs: reword design rule livt-resources-can-be-linked-from-body-text's purpose
* d6f4bbf4afcfa76725564b55df5619143a4f4cf5 docs: reword design rule mermaid-is-shown-as-a-diagram's purpose
* 1ced7a4a3e4d0bbcb05994bb36963cfb85269d98 docs: say a domain rule's livt URI in mark-domain-rules
* 0d0e1c89ba778558fb901dd352b85aac209c2bfb docs: say livt URI in design rule livt-resources-can-be-linked-from-body-text's purpose
* 3eac76dd6e73d60f28f7d8439c03e8b11d6f0905 docs: split ストーリーカード into its definition and explanation
* 3ea6ab5f99dd368fe01e172f84dfbcfe4fea30bb docs: split デザインルール into its definition and explanation
* 0a50eeb9d6eac16f11df4b0ec95a1e0ffa3ea2de docs: split ユビキタス言語 into its definition and explanation
* d40e4f6c145261903024b607e9b0e044d98a163e docs: split ルール into its definition and explanation
* a02af62c98f099610480184cabae116b933c9c7e docs: split 定式化 into its definition and explanation
* 89c67c9c5c426d394046c6249f61dda66d707ff0 docs: split 実装リポジトリ into its definition and explanation
* 1022a3975129faf47e19c77bdbf4633bf39436ed docs: split 機能パターン into its definition and explanation
* 9387c5c336a2665062390918958915997c855889 docs: split 発見 into its definition and explanation
* 6175daa800df2f70d66875d1d334010850ba5006 docs: update rule R-08 in carry-proposals-to-agreement-with-skill
### 🔧 Maintenance
* e2e65d61f7777c91b1688397fb205cf613a1be63 Merge remote-tracking branch 'origin/main' into claude/project-thread-alsyvm
* a391b4f984d09987e61e08e1e3fc3df01bfe359d apm を 1.0.2 に上げて apm.lock.yaml を更新する (#735)
* 4d25d1279216dff02ce2b05e0adbad7eacefdb07 chore(plugins): bump the plugins to 10.0.0
* 2bd97680c72d15d51e591c92bafd8242e54ce879 chore: collect automations from boykush/livt
* 269b4dcabbf8511c5deb85c480a86c01c780cf48 chore: collect automations from boykush/livt
* 2be3de47a9609368a103f6942f169bde7bf9558e chore: collect automations from boykush/livt
* 60fe31ed90a85a92d6ced08baca0662c64ce9d7b chore: collect automations from boykush/livt
* d87d875faaedafe4c52e980e28d8e1bf46cee02b chore: collect automations from boykush/livt
* adee8662365b1b0c1a75def638f42e3bcbfa793d chore: collect automations from boykush/livt
* c75e6eaf390fa7315d500e4e5e12050a8edaf9e8 chore: collect automations from boykush/livt
* b8e399f86a8643caf2a8c620ddd8fa833ebcae94 chore: collect automations from boykush/livt
* 137b1af46997edc986589b4cc66fb94572d91e53 chore: collect automations from boykush/livt
* e67b4057851536971e548fc8a37ca4edd76391f4 chore: collect automations from boykush/livt
* 5ed568aec282ef6e2b03d2fee59e0df08174a114 chore: collect automations from boykush/livt
* 2beb5555d8c6c6bbe5ae9827ad72089dcf3be4e5 chore: collect automations from boykush/livt
* 44682e20aef30492af98e1696b4a19222c2c5000 revert: take the livt URI of domain rules back out
* 2462fff39dd04f8d744ec03dfe67b447ea9cff0a test: cite the example of a sticky with no line to comment on
* ec4284db60589f7241dc8a0a28b5356ab4038a13 test: drop the diff tests' exception for domain rules

---
All artifacts are listed in `checksums.txt` (SHA-256) and carry a
Sigstore-signed [build provenance attestation](https://github.com/boykush/livt/attestations).
Verify before running:

```bash
gh attestation verify <artifact> --repo boykush/livt
```

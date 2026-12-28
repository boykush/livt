# AGENTS.md

livt turns a livt repository — opportunities, story maps, example mappings, ubiquitous language, design rules — into a living document (static site, CLI, MCP server). The repo dogfoods itself: `opportunities/`, `discoveries/`, `stories/`, `ubiquitous/`, and `design-rules/` hold a real livt repository describing livt, rendered by livt.

Setup, checks, and the conventional-commit rule are in [CONTRIBUTING.md](CONTRIBUTING.md); this file adds only what is specific to working here. Run `mise run check` before pushing.

## Language

Two languages, split by what the text *is* — not by who wrote it.

**English** — everything that is the tool or the process:

- PR titles and bodies, commit subjects and bodies, issues
- Go code and its comments, `docs/content/en/` (the docs site's English text), `plugins/*/skills/**`
- `internal/glossary/en/` — livt's own glossary in English, translated from `ubiquitous/`
- Every identifier: `key:`, `id:`, `release:`, file names, branch names

**Japanese** — the prose of the livt repository itself:

- `opportunities/*.md` — `name:` and the opportunity's statement
- `stories/*.md` — `name:` and the user-story body
- `discoveries/**/*.yaml` — `name:` and `text:`
- `ubiquitous/**/*.md` — `name:` and the definition
- `design-rules/*.yaml` — `name:`, `purpose:` and `behaviors:`
- `internal/i18n/ja.go` — the Japanese chrome catalog. Go code holding Japanese by design; its keys, like every identifier, stay English
- `docs/content/ja/` — the docs site's Japanese text, written in Japanese rather than translated from `docs/content/en/`. Code, identifiers and names stay as they are
- `storybook/` — writing that lives only in Storybook: the text of a component's page (`*.mdx`), each story's `name:`, the toolbar's labels, and the made-up resources its states show (`internal/builder/components_resource.go`). What depends on the implementation, a component's name and its group included, stays English

The livt repository's language is not a rule livt imposes. The skills say prose follows the language the user is speaking — see any `## Language` section under `plugins/*/skills/`. *This* livt repository happens to be Japanese, and stays that way for consistency.

Consequences worth stating:

- Quoting the livt repository inside English text keeps the Japanese verbatim. A commit body naming a story map writes 協働ディスカバリー, not a translation of it.
- What livt renders *of itself* — nav labels, headings, empty states — follows `lang:` in [livt.yaml](livt.yaml), which this repository sets to `ja`, matching the artifacts the site renders. That is a per-repository setting and not a property of livt, whose own default is `en`. So a string the site shows is never a literal in a template or in `internal/domain/`: it goes in `internal/i18n/en.go` and is owed a translation in `ja.go`, and the templates reach it with `{{t "…"}}`. The one exception is the wordmark and its tagline — livt's own name and slogan, English wherever livt is named.
- `ja.go`, `docs/content/ja/` and `ubiquitous/` name the same things and must agree. A term renamed in one is renamed in the others, or a board ends up labelled 具体例 above a glossary that calls it 実例 — the drift ubiquitous language exists to prevent, on the site whose job is to show it.
- `ubiquitous/` is where a term is defined, and `internal/glossary/en/` only translates it: nothing is added or left out there. A change to a term is owed in its English in the same pull request, and the maintainer reads the two side by side. `mise run test` fails when a term's English is missing or was written for an earlier wording, and names the `translates:` value to set once it is brought up to date.
- A change to one language's text in `docs/content/` is owed in the other, written in that language rather than translated; [CONTRIBUTING.md](CONTRIBUTING.md#docs) has the steps.

[CONTRIBUTING.md](CONTRIBUTING.md) welcomes issues and pull requests "in English or Japanese". That is an invitation to human contributors, and it stands. The rules above govern agents working in this repo.

## Documentation

- **`docs/` never restates what livt already says elsewhere.** Each kind of detail has one home, beside what it describes — [Reference](docs/content/en/reference.md) says where — and a change in behaviour updates that home in the same diff, never a page in `docs/`.
- **The top page holds the why of livt as a whole.** Its canvas is the one place that why is written. The problems under it are recorded one at a time as opportunities, each with its canvas and story map, and the page does not list them: a list there fell behind once, still naming two opportunities after a third was taken on.
- **`docs/site/` is rendered from `docs/content/`.** A change to what the site says is a change to the text, rendered by the [render-site](.apm/skills/render-site/SKILL.md) skill in the same commit.
- **Explaining what livt does starts from the example mapping that decided it** — the files, or `go run . resolve livt://mapping/{story-key}` — cited by livt URI. Code that disagrees with it is a gap to report, not a document to update.

## Commits and PRs

- livt repository changes (`opportunities/`, `discoveries/`, `stories/`, `ubiquitous/`, `design-rules/`) ship as `docs:`. The branch prefix mirrors the type: `docs/…`, `feat/…`, `fix/…`.
- Before writing or rewriting a file of the livt repository, read the installed skill for that kind of file and follow it — for an opportunity and its canvas that is `opportunity-expert`. What the maintainer said is material for the structure the skill gives, not text to copy in.
- The body explains **why** the change is right — the diff already says what changed. Wrap at ~80 columns.
- One rule-level change per commit: `docs: add rule R-11 to file-automation-issues-to-impl-repos`. The ID and commit contracts live in [change-rule/SKILL.md](plugins/livt-repository/skills/common/change-rule/SKILL.md) — a filed rule ID is immutable.
- No rule here is recorded as `status: proposed`. Every decision in this repository is the maintainer's alone, so there is nobody for a provisional rule to wait on: a rule goes on file once the maintainer has decided it, and not before. What [change-rule](plugins/livt-repository/skills/common/change-rule/SKILL.md) says of provisional rules is for a team, and is not used here.
- How those commits are grouped into a PR is this repository's call, not livt's: a session's worth of work ships as one PR on one branch, however many commits it took. Never fold two decisions into one commit to make that grouping tidier.
- A commit automating a rule cites it by livt URI: `Automates livt://mapping/{story-key}/rule/{rule-id}.` A bare `R-02` exists in every mapping file and so identifies nothing.
- A skill goes in the folder of the phase it serves, `plugins/{plugin}/skills/{phase}/{skill}/`, named by the glossary's key where the phase is a term, and in `common/` when it serves every phase. Claude Code finds only the folders listed under `skills` in `.claude-plugin/plugin.json`, so a new folder is added there too; Codex and apm look inside `skills/` by themselves.
- A plugin's version moves in a commit of its own, merged last — after the changes it covers and immediately before the release tag, so the plugins carry one number per release rather than one per pull request (`plugins/*/.claude-plugin/plugin.json`, `plugins/*/.codex-plugin/plugin.json` and `.claude-plugin/marketplace.json`, which they share; a plugin's two manifests always carry the same version). The marketplace serves them by path, so merging is releasing, and every hour between a breaking change and its bump is an hour of skills labelled with a number they have outgrown: keep that window inside the release, and never cut a release without closing it. Once the bump is on `main`, `.github/workflows/plugin-tags.yml` tags each plugin `<plugin>--v<version>` for apm users; those tags are not product releases, and `release.yml` keeps GoReleaser on the `v*` tags.

# Contributing to livt

Thanks for your interest in contributing! Issues and pull requests are welcome, in English or Japanese.

## Development setup

Tools and tasks are managed with [mise](https://mise.jdx.dev/):

```bash
git clone https://github.com/boykush/livt.git
cd livt
mise install
```

`mise install` installs the pinned toolchain (Go, golangci-lint, ...) and, via the `postinstall` hook, the [hk](https://hk.jdx.dev/) pre-commit hooks — so the same checks run locally and in CI.

## Checks and tests

Every CI check is a mise task (see `.mise.toml`):

```bash
mise run check   # fmt + vet + lint + tidy + build + test
mise run test    # go test -race ./...
```

The skills under `plugins/` are checked by eval cases instead, one directory per case under `plugins/*/evals/`:

```bash
mise run eval    # every case, three runs each
```

A run is a model call billed to your account, and its answer can differ from one run to the next, so the suites are not part of `mise run check`. A grader that checks an example cites it on a `livt:automates` line in its frontmatter, the way a Go test does in a comment. A run's shell commands are sandboxed, and on macOS the sandbox cannot run the git that Xcode ships: `proposes-two-rules` and `reproposes-a-changed-rule` need a commit to go through, fail there, and cite nothing until they have passed somewhere git runs.

## Storybook

```bash
mise run storybook    # http://localhost:6006
```

The Storybook of `main` is published at <https://boykush.github.io/livt/storybook/>.

It shows the site's pages state by state. Each story names a page that `livt build` wrote, so what it shows is the real template: editing one, or a fixture, builds the pages again and reloads the story.

To add a state, put a small livt repository in `storybook/fixtures/{name}/`, laid out as any other and holding only the files the state needs, then name it in `storybook/stories/*.stories.js`:

```js
export const NoDomainRules = { name: "ドメインルールがない", args: { repository: "shop", page: "term/sales/discount.html" } };
```

`page` is the path in the built site. The repository `livt` is the one at the root of this checkout. Every story can be read in both of the site's languages from the toolbar.

A functional pattern, a part of the site that lets its reader do one thing, can also be shown alone, state by state. List its states in `PatternStates` in `internal/builder/patterns.go`, which runs the pattern's own template, and name them in a story with the repository `patterns`:

```js
export const ByOpportunity = { name: "オポチュニティで絞り込む", args: { repository: "patterns", page: "narrow-a-list/by-opportunity.html" } };
```

Name a pattern by what it lets the reader do, as "narrow a list", and not by what it is.

What depends on the implementation is in English: a pattern's name and the group it sits in, export names, keys and file names. Writing that lives only in Storybook is in Japanese: the text of a pattern's page and each story's `name`. Storybook makes a story's link from the export name, so rewording `name` breaks no link.

## UI diff

A pull request that changes livt's code gets a comment picturing each page that looks different, before and after, and a link to the whole report. To see the same before pushing:

```bash
mise run ui-diff    # writes ui-diff/out/index.html
```

It renders this repository's own site, and the states Storybook lists, with the livt of the merge base and with yours, at the width of a desktop and of a phone, in Japanese. Both read the livt repository as your branch has it, so what differs is the look and not what the pages say. A state that neither the site nor Storybook shows is not compared: add it to Storybook to have it pictured from then on.

The comment never fails a check. A pull request from a fork gets no comment, since its token cannot write one: the report is the `ui-diff` artifact of the workflow's run.

## Docs

The documentation site is plain HTML in `docs/site/`, in English and in Japanese, and Pages publishes it as it is. It says why livt exists and when it fits. Every other detail has a home of its own, beside what it describes; [Reference](docs/content/en/reference.md) says where.

What the site says is its text: one Markdown file per page in `docs/content/en/` and `docs/content/ja/`, each language written in its own language rather than translated from the other. A change edits the text, then renders the HTML from it with the [render-site](.apm/skills/render-site/SKILL.md) skill, and the two go in one commit. `mise run check` fails when a page no longer shows its text.

To look at the site:

```bash
python3 -m http.server --directory docs/site
```

## Commits and pull requests

- Use conventional-commit style titles (`feat:`, `fix:`, `docs:`, ...) — the release changelog is grouped by them.
- Target `main`; CI must pass.

## Releasing (maintainers)

Releases are built by [GoReleaser](https://goreleaser.com/) in the [release workflow](.github/workflows/release.yml), which runs the full checks, publishes platform binaries and `checksums.txt` to GitHub Releases, and signs a build provenance attestation for every artifact (see [SECURITY.md](SECURITY.md)).

```bash
git tag v0.x.y
git push origin v0.x.y
```

The published notes are GoReleaser's changelog, grouped by commit type. Once the release is up, the [`enrich-release-notes`](.apm/skills/enrich-release-notes/SKILL.md) skill writes the part above it for people who use livt — who is affected, what to do, how to upgrade — and publishes it after you approve the draft.

Dry-run the release build locally without publishing:

```bash
mise run snapshot
```

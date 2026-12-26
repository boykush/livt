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

It shows the parts of the site that livt's [design rules](design-rules/) apply to, and grows with the rules: a part joins when a rule applies to it. A whole page has no story; the [demo](https://boykush.github.io/livt/demo/) and `livt serve` show those. A rule about something no single part shows, such as an order that data is read in, is pointed at from the code that keeps it instead.

The menu groups parts as Alla Kholmatova's *Design Systems* does. Each one so far is a **functional pattern**, a part that lets its reader do one thing. Name a pattern by what it lets the reader do, as "narrow a list", and not by what it is.

To add a pattern:

1. List its states in `PatternStates` in `internal/builder/patterns.go`, which runs the pattern's own template. Editing the template then reloads the story.
2. Name the states in `storybook/stories/{pattern}.stories.js`. `page` is `{pattern}/{state}.html`:

   ```js
   export const ByOpportunity = { name: "オポチュニティで絞り込む", args: { page: "narrow-a-list/by-opportunity.html" } };
   ```

3. Write what it is for in `storybook/stories/{pattern}.mdx`, and point at the design rule from there with `livt:design-rule`. Show the rule by its name, imported from `design-rule:{key}`, rather than copying its wording.

Every story can be read in both of the site's languages from the toolbar.

What depends on the implementation is in English: a pattern's name and the group it sits in, export names, keys and file names. Writing that lives only in Storybook is in Japanese: the text of a pattern's page and each story's `name`. Storybook makes a story's link from the export name, so rewording `name` breaks no link.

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

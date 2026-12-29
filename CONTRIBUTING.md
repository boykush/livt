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

The menu has three groups. Foundations and Components are after the [Digital Agency Design System](https://design.digital.go.jp/dads/); Diff components are livt's own. The groups are settled; what goes in them is added over time.

- **Foundations** — the materials every component is made from: Colour, Icons, Layout, Corner, Elevation, Link text. Each has a page in `storybook/stories/foundations/` with a few samples of what the site uses today. Where livt has a reason of its own for a look, the page opens with that purpose; what is common knowledge, or Tailwind's to settle, is left out, and a look with nothing else to say has no page: type and spacing are such looks. A sticky's fills, corner and shadow, and the underline of link text that points at a livt resource or a domain rule, have one home, the theme in `internal/builder/templates/_theme.html`, which the site and the samples both read. The other samples repeat the templates' class names, so a change to one is owed in the other until those values have a home there too.
- **Components** — the parts the site's pages share, in one flat list: Board frame, Body text, Copy URL, Filter, List item, Page link, Page subject, Resource link, Search, Side menu, Sticky, Sticky link. A livt resource is shown as a list item or as a sticky, and the states of those two are the kinds of resource. What a resource says in Markdown is body text on the resource's own page. A link to a resource is a resource link: a chip in a list, a button on a page. A board has two of its own: a sticky link moves within the board, a sticky beside what it is about, and a page link opens a page of livt from a sticky, a small icon of a page on it. How they and the links out of livt are told apart is in Foundations, under Icons. What a page is about is said once: by the title on a board's frame, outside it and so not among its stickies, and by the page subject on any other page.
- **Diff components** — the parts that show two versions of a livt resource compared: Body text diff. They are apart because the diff is an interface of its own, `gui-diff` in a design rule's `interfaces`, where Components are for `gui`. A name here ends in "diff", so that it tells the part from the one in Components without its group.

Only the classification is borrowed; the looks are livt's own. To choose between the two: a single material goes in Foundations, and anything that puts materials together, such as a sticky, is a component, or a diff component where it is used only to compare. Add only what is used in more than one place, and name it by its role and not by its looks: `story`, not `yellow`. The names are the language the project shares when it talks about the UI.

Foundations and components are told apart by what a thing is made of. What the interface promises wherever it is used, and why, is a [design rule](design-rules/) in livt. A component points at the design rules it keeps and does not restate them. It may point at several or at none. A rule is pointed at once for each interface it is kept at, from the component that keeps it there, and not from the components or pages that use that one.

A whole page has no story; the [demo](https://boykush.github.io/livt/demo/) and `livt serve` show those.

To add a component:

1. List its states in `ComponentStates` in `internal/builder/components.go`, which runs the component's own template. Editing the template then reloads the story.
2. Name the states in `storybook/stories/{component}.stories.js`. `page` is `{component}/{state}.html`:

   ```js
   export const ByOpportunity = { name: "オポチュニティで絞り込む", args: { page: "filter/by-opportunity.html" } };
   ```

3. Give it a page, `storybook/stories/{component}.mdx`, with its states. For a design rule the component keeps, put one `livt:design-rule` mark, the rule's `purpose`, and its `name` as a link, both imported from `design-rule:{key}` rather than copied. Where a second component keeps it for another interface, the name is enough. They go under the component's name, or beside a state when only that state shows the rule. A component made with another that keeps the rule says nothing of it: List item and Sticky carry Copy URL, and only Copy URL has the mark. A design rule the GUI keeps is always pointed at from here: one no component keeps, such as an order, goes beside the state where it can be seen. For an interface Storybook does not show, such as `mcp`, the mark is in the code that keeps the rule there and not in its tests: `opportunities-newest-first` is on Filter and in `internal/domain/opportunity_order.go`. Leave out what livt or the code already says.

Every story can be read in both of the site's languages from the toolbar.

What depends on the implementation is in English: a component's name and the group it sits in, export names, keys and file names. Writing that lives only in Storybook is in Japanese: the text of a component's page and each story's `name`. Storybook makes a story's link from the export name, so rewording `name` breaks no link.

## UI diff

A pull request that changes livt's code gets a comment picturing each of Storybook's stories that looks different, before and after, and a link to the whole report. It is there to show a reviewer how a component's look was changed, not to catch a change nobody meant. To see the same before pushing:

```bash
mise run ui-diff    # writes ui-diff/out/index.html
```

It draws the stories with the livt of `main` and with yours, in Japanese, at the width of a desktop. The site's own pages and the Foundations pages are not compared: to have a look pictured, give it a story.

The comment never fails a check. A pull request from a fork gets no comment, since its token cannot write one: the report is the `ui-diff` artifact of the workflow's run.

## Docs

The documentation site is plain HTML in `docs/site/`, in English and in Japanese, and Pages publishes it as it is. It says why livt exists and when it fits. Every other detail has a home of its own, beside what it describes; [Reference](docs/content/en/reference.md) says where.

What the site says is its text: one Markdown file per page in `docs/content/en/` and `docs/content/ja/`, each language written in its own language rather than translated from the other. A change edits the text, then renders the HTML from it with the [render-site](.apm/skills/render-site/SKILL.md) skill, and the two go in one commit. `mise run check` fails when a page no longer shows its text.

To look at the site:

```bash
python3 -m http.server --directory docs/site
```

## livt's own glossary

`livt help glossary` tells people who use livt what its words mean. `ubiquitous/`, its English in `internal/glossary/en/`, and the report in `automations/boykush/livt.json` are built into the binary; a Japanese locale shows the Japanese, and any other the English. There is no copy to keep, and a changed definition or domain rule reaches them with the next release.

## Commits and pull requests

- Use conventional-commit style titles (`feat:`, `fix:`, `docs:`, ...) — the release changelog is grouped by them.
- Target `main`; CI must pass.

## Releasing (maintainers)

Releases are built by [GoReleaser](https://goreleaser.com/) in the [release workflow](.github/workflows/release.yml), which runs the full checks, publishes platform binaries and `checksums.txt` to GitHub Releases, and signs a build provenance attestation for every artifact (see [SECURITY.md](SECURITY.md)).

It also pushes `ghcr.io/boykush/livt-mcp-server`, which serves this repository's own glossary and domain rules over MCP to people who use livt ([Dockerfile](Dockerfile)). A definition changed on `main` reaches them with the next release.

Run the [tag workflow](.github/workflows/tag.yml) with the version, from the Actions tab or from anywhere `gh` is signed in. It tags the head of `main`, once CI has passed there, and starts the release:

```bash
gh workflow run tag.yml -f version=v0.x.y
```

To release another commit, push the tag yourself:

```bash
git tag v0.x.y <commit>
git push origin v0.x.y
```

A published version cannot be moved to another commit: the Go module proxy keeps what it first served.

The published notes are GoReleaser's changelog, grouped by commit type. Once the release is up, the [`enrich-release-notes`](.apm/skills/enrich-release-notes/SKILL.md) skill writes the part above it for people who use livt — who is affected, what to do, how to upgrade — and publishes it after you approve the draft.

Dry-run the release build locally without publishing:

```bash
mise run snapshot
```

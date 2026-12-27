<h1 align="center">livt</h1>

<p align="center">
  <b>Your product's living text — context for AI.</b>
</p>

<p align="center">
  <a href="https://boykush.github.io/livt/">Why livt</a> |
  <a href="#getting-started">Getting Started</a> |
  <a href="https://boykush.github.io/livt/demo/">Live Demo</a>
</p>

## What is livt?

livt keeps your product's text in a repository: what your team decided about the opportunities it is working on, and its ubiquitous language. It shows what came from a board as that board, takes changes as diffs, and serves the text as context to the coding agents that build the product — so it is still readable, and still quotable, when someone implements it months later. It is not a specification of everything the product already does.

![Story Map board](docs/images/story-map.png)

[Why livt](https://boykush.github.io/livt/) says which problems it is built against and when it is the right tool.

## Getting started

Install livt. [mise](https://mise.jdx.dev/) checks the release's build provenance before installing it:

```bash
mise use "github:boykush/livt@<version>"
```

A binary from [GitHub Releases](https://github.com/boykush/livt/releases), or `go install github.com/boykush/livt@<version>`, works as well; [SECURITY.md](SECURITY.md#release-integrity) says how each release is built and how to verify it.

Then give your coding agent the skills that write a livt repository. There is one plugin for each kind of repository, and each says in its README what it is for and how to install it: [livt-repository](plugins/livt-repository/README.md) goes in the livt repository, and [livt-implementation](plugins/livt-implementation/README.md) in the repository your code lives in. [livt-docs](plugins/livt-docs/README.md) is recommended beside livt-repository: it lets the agent look up what livt's own words mean. It is apart because it connects to an MCP server outside your machine, and the others work without it.

After a session, give your agent the board — a photo, an export, or the stickies pasted as text — and ask it to record it. In the repository it wrote to, `livt serve` shows the result at http://localhost:3000.

There is no command or format reference to read: each detail lives where it cannot drift, and [Reference](https://boykush.github.io/livt/reference.html) says where.

## Contributing

Issues and pull requests are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md). For vulnerability reports, see [SECURITY.md](SECURITY.md).

## Acknowledgements

livt renders practices it did not invent. [livt and BDD](https://boykush.github.io/livt/livt-and-bdd.html) credits the people who wrote them down, and says what livt added and where it departs on purpose.

## License

[MIT](LICENSE)

In the search, each kind now has the colour it has on the rest of the site. livt's own glossary is also published as a container image, served over MCP.

| If you use | What changed | What to do |
| --- | --- | --- |
| 🛠️ The `livt` binary | The kinds in the search are coloured | ⬆️ [Update](https://github.com/boykush/livt/blob/v0.27.1/README.md#getting-started) |
| 📁 Your livt repository | Nothing | ✅ Nothing |
| 🧩 The plugins | Nothing, still 8.1.0 | ✅ Nothing |

## ✨ Highlights

### 🎨 Each kind in the search has its own colour

The choice of kind above the results was all gray. Each kind now wears the colour of its stickies and lists, there and on every result, so a rule and a story are told apart at a glance.

### 📦 livt's own glossary as an MCP image

`ghcr.io/boykush/livt-mcp-server` serves what livt means by its own words, for an agent helping someone use livt. It holds livt's glossary and domain rules, and none of its stories, example mappings or design rules. It is for `linux/amd64`, and each release updates the `release` tag.

```bash
docker run --rm --read-only -p 127.0.0.1:8080:8080 ghcr.io/boykush/livt-mcp-server:v0.27.1
```

The server then answers at `http://127.0.0.1:8080/mcp`. For your own livt repository, keep using `livt mcp`.

**Full Changelog**: https://github.com/boykush/livt/compare/v0.27.0...v0.27.1

## Changelog
### ✨ Features
* 728bcc228b3f3d1d4208d92c3dae71752ff84b5d feat: give each kind in the search its own colour
### 📚 Documentation
* fa3a46ce5a0e12cccc92d41812916bfa2d162bca docs: only point agents at the skills, without installing them
### 🔧 Maintenance
* ac659db54cd052249f1a19a26ebd3c15715f0d61 Merge remote-tracking branch 'origin/main' into claude/project-thread-14eblp
* 5b7dedf530ceaf29f25d594ce7b65a587f21d693 Merge remote-tracking branch 'origin/main' into claude/project-thread-14eblp
* 271ca86f6f97e3072b710bfa9ca41154a34a781a chore: give agents here livt's own skills for writing the livt repository
* 973e5080c67928dab46a2b61c7f2be458ef84364 chore: regenerate the skills apm installs from catalog-remote-mcp v0.3.0
* efc8b908c7593e993ad45576865572faa7a9dbb8 chore: renew the installed copy of bdd-expert
* 36bfbe83fd30fa62840e9f265851567bc932bc3f ci: push an image that serves livt's own glossary over MCP

---
All artifacts are listed in `checksums.txt` (SHA-256) and carry a
Sigstore-signed [build provenance attestation](https://github.com/boykush/livt/attestations).
Verify before running:

```bash
gh attestation verify <artifact> --repo boykush/livt
```



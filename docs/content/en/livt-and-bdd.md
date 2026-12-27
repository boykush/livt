---
title: livt and BDD - livt
---

# livt and BDD

## Where livt departs from the practice

### Formulation: the Example Mapping is the source

In mainstream BDD, developers and testers write the rules and examples up as a feature file (Gherkin), and that file becomes the source of the specification. In livt, a YAML file in Example Mapping's own format is the source, and [formulation](https://boykush.github.io/livt/demo/ubiquitous.html#bdd/formulation) is rewriting that file. A feature file, where a team wants one, would be generated from it, which livt does not do yet.

Product managers and designers can go on answering its questions and changing its rules in the Example Mapping they already know, so there is little new to learn.

<!-- figure: The practice above, livt below. Practice: Example Mapping → (written up by developers and testers) → feature file (Gherkin) (the source; developers, testers); the feature file stays with development and testing. livt: Example Mapping → (recorded, then rewritten) → YAML in Example Mapping's format (the source; the three amigos), with a dashed line on to a feature file (generated if wanted); product managers and designers join in answering its questions and changing its rules. -->

### Agreement: reached in a pull request

In the practice, a rule is agreed in the conversation. In livt, a pull request proposes a new or changed rule, and merging it is the agreement. People who were not in the conversation can join in the review, and the pull request keeps who agreed and when.

A rule the team wants to go ahead with before agreeing is merged as a [provisional rule](https://boykush.github.io/livt/demo/ubiquitous.html#bdd/provisional-rule), and agreed in a later pull request.

<!-- figure: Agreeing first above, going ahead first below. Above: pull request (a proposal) → (merged) → rule (agreed). Below: pull request for a provisional rule → (merged) → provisional rule (not agreed yet) → (agreed in a later pull request) → rule (agreed). The provisional rule is dashed. -->

### Automation: coding agents take it on

Coding agents can now take on automating what a team agreed. Following the test pyramid, one Example Mapping's rules and examples end up automated at different layers and in different languages. livt gives the agent a shape to follow and the tools to follow it, as a CLI and plugins. Tests cite rules and examples by their livt URI, and livt collects those citations into an automation report.

Automation in *Discovery* (pp. 81–82 of the Japanese edition) turns scenarios into tests that run. In livt, a type or a proof that holds a rule counts as automation too.

<!-- figure: One Example Mapping's rules and examples, cited by livt URI with `livt:automates` by a backend test (Go), a frontend test (TypeScript) and an end-to-end test; livt (`livt automations`) collects the citations and writes them out as the automation report. The tests are made up for the example. -->

### Rules: they outlive their story

*Formulation* (pp. 127–128 of the Japanese edition) has a finished story deleted and the specification organised by feature.

A user story is a snapshot of exploring value. What lives on is the rule a team agreed and automated. livt keeps the rule under the story to show which story it was born in, and the rule lives on after that story is finished.

When a later story decides differently, a new rule is born in that story, and the old one is retired and points at it. A rule about a term of the ubiquitous language crosses every story that uses the term, so the domain code promises it, as a [domain rule](https://boykush.github.io/livt/demo/ubiquitous.html#domain-rule).

## Learn it from the people who wrote it down

Most of what livt renders was worked out and published by the BDD community.

- Dan North — [Introducing BDD](https://dannorth.net/introducing-bdd/)
- Matt Wynne — [Introducing Example Mapping](https://cucumber.io/blog/bdd/example-mapping-introduction/)
- Seb Rose — [Keep your scenarios BRIEF](https://cucumber.io/blog/bdd/keep-your-scenarios-brief/)
- Gáspár Nagy, Seb Rose — [The BDD Books](https://bddbooks.com/): Discovery, Formulation (Japanese editions on Leanpub)

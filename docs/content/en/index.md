---
title: livt - Living Text
description: livt keeps your product's text in the repository: what your team decides on its boards about the opportunities it is working on, each board in its own format. Coding agents read it as context and carry it through to automation.
---

# Your product's living text — context for AI.

Teams decide what to build on a whiteboard, often an online one such as Miro or FigJam. livt keeps what they decide, along with the team's ubiquitous language, in the repository as your product's text, and changes are layered on it there. The decisions are about the opportunities the team is working on, and are not a specification of everything the product already does. Each board keeps its own format, so that every role on the team owns it. Coding agents read it as context and follow it as one thread, from the opportunity to the tests.

[Open the live demo](https://boykush.github.io/livt/demo/)

[Get started](https://github.com/boykush/livt#getting-started)

<!-- board: livt://mapping/collect-automations — story; rule R-01 with examples EX-01 and EX-03; rule R-02 with examples EX-01 and EX-02; question Q-01; the test line that cites R-01. The stickies are quoted from the record, translated on this page. -->

An excerpt of livt's own example mapping, translated from Japanese. The test below marks R-01 as the rule it automates. livt collects such marks into a report, and each sticky's ✓ comes from it.

[See the whole board](https://boykush.github.io/livt/demo/mapping/collect-automations.html)

## What livt builds on

The ideas behind livt come from BDD, as Gáspár Nagy and Seb Rose set it out in [The BDD Books](https://bddbooks.com/), and from Jeff Patton's User Story Mapping. [livt and BDD](livt-and-bdd.html) covers how livt relates to BDD.

<!-- Each practice's source owns what it is, so this gives only its part in the flow and where it comes from. -->

- Opportunity Canvas — why to build. Jeff Patton, [Opportunity Canvas](https://jpattonassociates.com/opportunity-canvas/)
- User Story Mapping — what to build. Jeff Patton, User Story Mapping
- Example Mapping — how it should behave. Matt Wynne, [Introducing Example Mapping](https://cucumber.io/blog/bdd/example-mapping-introduction/) (2015)
- Ubiquitous Language — which words to use. Eric Evans, Domain-Driven Design

## Why livt

<!-- The boxes below are livt's own opportunity canvas, for livt as a whole. Their headings are the labels the demo gives a canvas's boxes. -->

### Problems

- Decisions made in discovery keep changing during development, yet stay on the board and go stale.
- Opportunities, stories and rules sit on separate boards, with no way to follow one to the next.
- What was decided goes unread from the implementation side, and how much of it is implemented and automated is hard to tell.
- Definitions in the ubiquitous language start to explain behaviour, swell, and become a document nobody can maintain.

### Customers & Users

- Every role on a team that runs discovery through development together: product managers, designers, developers, testers
- Engineers who leave implementation to coding agents

### Solutions Today

- Keep the board as it was, share its URL, and look back at it later
- Copy the decisions into tickets or documents, and stop syncing from there
- Have people mark in tickets or flags whether something is implemented or automated

### Solution Idea

- Record each practice's board in the repository in its own format, and layer changes on it as diffs
- Link opportunities to their story maps and Example Mappings with URIs
- Leave automation to coding agents, gather the rules their tests cite, and show where each opportunity stands
- Keep a term's definition to [explaining the concept](https://github.com/boykush/livt/blob/main/plugins/livt-repository/skills/common/define-term/SKILL.md). Write its behaviour in the domain code as [domain rules](https://github.com/boykush/livt/blob/main/plugins/livt-implementation/skills/codification/mark-domain-rules/SKILL.md) kept by a type, a test or a proof, which livt reads from the code and lists on the term's page

### What Will Users Do To Get Value?

- Have a coding agent record what the board decided, and follow changes in the same place
- Follow an opportunity down to its Example Mappings on one site
- See where each opportunity stands, and pick the next place to work on

## Get started

Install livt and add its plugins to your coding agent. The README has the steps.

[Read Getting started](https://github.com/boykush/livt#getting-started)

[Releases](https://github.com/boykush/livt/releases)

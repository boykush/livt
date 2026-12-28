---
max_turns: 40
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Skill, Edit, Write, Bash]
---

One more rule for pay-by-invoice, for Alice and Bob to agree to in the pull request: an invoice over 10,000 EUR needs a purchase order number. A 12,000 EUR invoice without a purchase order number is refused, the same invoice with one is accepted, and a 9,000 EUR invoice needs none.

Add it to the mapping.

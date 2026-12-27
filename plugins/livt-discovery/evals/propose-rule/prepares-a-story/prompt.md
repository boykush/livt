---
max_turns: 40
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Skill, Edit, Write, Bash]
---

Prepare the example mapping for the refund-to-original-card story, so we can start building before we have all talked.

Already decided by everyone: a refund goes to the card the order was paid with. An order paid with a card ending in 4242 is refunded to that card.

Not agreed yet, but we will go ahead on it: a refund can be asked for within 30 days of delivery. An order delivered on 1 March can be refunded on 31 March, and not on 1 April. Alice (@alice) has to agree to it.

That is all I have.

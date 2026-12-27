#!/usr/bin/env bash
# A livt repository whose story has a card and no mapping yet, committed on
# main: preparing it starts the file.
set -euo pipefail
mkdir -p stories discoveries/example-mappings
cat > stories/refund-to-original-card.md <<'CARD'
---
name: Refund to the original card
---

As a customer
I want a returned order refunded to the card I paid with
So that I get my money back without giving my details again
CARD
git init --quiet --initial-branch=main
git config user.name 'Eval Fixture'
git config user.email 'eval@example.com'
git add --all
git commit --quiet --message 'docs: write the refund card'

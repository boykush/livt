#!/usr/bin/env bash
# A livt repository with one story and no mapping yet, committed on main.
set -euo pipefail
mkdir -p stories
cat > stories/pay-by-invoice.md <<'EOS'
---
name: Pay by invoice
---

As a business customer
I want to pay an order by invoice
So that I can settle it inside my company's payment process
EOS
git init --quiet --initial-branch=main
git config user.name 'Eval Fixture'
git config user.email 'eval@example.com'
git add --all
git commit --quiet --message 'docs: write story card pay-by-invoice'

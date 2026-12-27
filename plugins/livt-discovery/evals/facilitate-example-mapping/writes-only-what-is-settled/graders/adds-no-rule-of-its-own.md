---
type: regex
pattern: 'R-02|EX-02|status:'
match: not_contains
target: { source: file, path: discoveries/example-mappings/pay-by-invoice.yaml }
---

---
type: regex
pattern: 'status: proposed\n    examples:\n      - id: EX-01\n        name: 12,000 EUR, no number, refused\n(?!      - id:)'
target: { source: file, path: discoveries/example-mappings/pay-by-invoice.yaml }
---

---
type: regex
pattern: '- id: R-01(?:(?!status: proposed|- id: R-02)[\s\S])*- id: R-02(?=[\s\S]*status: proposed)(?=[\s\S]*@alice)'
target: { source: file, path: discoveries/example-mappings/refund-to-original-card.yaml }
---

import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as u,P as e,b as l,n as a,o,s}from"./blocks-DBdOqySp.js";import{i,n as c,r,t}from"./narrow-a-list.stories-DmJco-Yn.js";function d(n){let u={code:`code`,h1:`h1`,h2:`h2`,li:`li`,p:`p`,ul:`ul`,...e(),...n.components};return p.jsxs(p.Fragment,{children:[p.jsx(o,{of:i}),`
`,`
`,p.jsx(u.h1,{id:`narrow-a-list`,children:`Narrow a list`}),`
`,p.jsx(u.p,{children:`A bar of chips above a list. Pressing a chip leaves only the items on that value, and "All" shows every item again. The choice is kept in the page's address, so a narrowed list can be shared as a link.`}),`
`,p.jsxs(u.p,{children:[`It keeps livt's design rule `,p.jsx(u.code,{children:`livt://design-rule/lists-narrow-by-opportunity`}),`. The rule's wording is in `,p.jsx(u.code,{children:`design-rules/lists-narrow-by-opportunity.yaml`}),` and on the site's design rules page; it is not repeated here.`]}),`
`,p.jsx(u.h2,{id:`where-it-is-used`,children:`Where it is used`}),`
`,p.jsxs(u.ul,{children:[`
`,p.jsx(u.li,{children:`Example mappings, stories and tasks, narrowed by opportunity`}),`
`,p.jsx(u.li,{children:`Ubiquitous language, narrowed by context`}),`
`,p.jsx(u.li,{children:`Design rules, narrowed by interface`}),`
`]}),`
`,p.jsx(u.p,{children:`The bar wears the colour of what it narrows by, the same as the chip on each item below it.`}),`
`,p.jsx(u.h2,{id:`states`,children:`States`}),`
`,p.jsx(a,{of:t}),`
`,p.jsx(a,{of:c}),`
`,p.jsx(u.h2,{id:`in-the-code`,children:`In the code`}),`
`,p.jsxs(u.p,{children:[`The template is `,p.jsx(u.code,{children:`internal/builder/templates/_filter.html`}),`. A list gives each of its items a `,p.jsx(u.code,{children:`data-filter-values`}),` attribute, and the bar's script shows the ones that match.`]})]})}function f(n={}){let{wrapper:u}={...e(),...n.components};return u?p.jsx(u,{...n,children:p.jsx(d,{...n})}):d(n)}var p;function m(){return(m=n((()=>{p=l(),u(),s(),r()})))()}m();export{f as default};
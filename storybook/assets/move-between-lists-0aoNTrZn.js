import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as d,P as e,b as u,n as c,o,s}from"./blocks-DBdOqySp.js";import{a,i,n as l,r,t}from"./move-between-lists.stories-nZGlw1Um.js";function f(n){let d={code:`code`,h1:`h1`,h2:`h2`,p:`p`,...e(),...n.components};return m.jsxs(m.Fragment,{children:[m.jsx(o,{of:a}),`
`,`
`,m.jsx(d.h1,{id:`move-between-lists`,children:`Move between lists`}),`
`,m.jsx(d.p,{children:`The side menu: one entry for each kind of resource, with how many there are, and Tasks under a line. On a narrow screen it sits above the page instead of beside it.`}),`
`,m.jsxs(d.p,{children:[`It keeps livt's design rule `,m.jsx(d.code,{children:`livt://design-rule/side-menu-lists-only-what-exists`}),`. The rule's wording is in `,m.jsx(d.code,{children:`design-rules/side-menu-lists-only-what-exists.yaml`}),` and on the site's design rules page; it is not repeated here.`]}),`
`,m.jsx(d.p,{children:`Tasks is not a resource but a view of the example mappings, so the rule does not reach it: it stays in the menu at 0.`}),`
`,m.jsx(d.h2,{id:`where-it-is-used`,children:`Where it is used`}),`
`,m.jsx(d.p,{children:`On every list, and on the tasks and build pages.`}),`
`,m.jsx(d.h2,{id:`states`,children:`States`}),`
`,m.jsx(c,{of:t}),`
`,m.jsx(c,{of:r}),`
`,m.jsx(c,{of:l}),`
`,m.jsx(d.h2,{id:`in-the-code`,children:`In the code`}),`
`,m.jsxs(d.p,{children:[`The template is `,m.jsx(d.code,{children:`internal/builder/templates/_sidebar.html`}),`. A list left out of the menu is still written, so a link to it keeps working.`]})]})}function p(n={}){let{wrapper:d}={...e(),...n.components};return d?m.jsx(d,{...n,children:m.jsx(f,{...n})}):f(n)}var m;function h(){return(h=n((()=>{m=u(),d(),s(),i()})))()}h();export{p as default};
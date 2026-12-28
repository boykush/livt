import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as d,P as e,b as u,n as c,o,s}from"./blocks-C1mEF4wR.js";import{a,i,n as l,r,t}from"./page-link.stories-CohE4JrL.js";var f,p;function m(){return(m=n((()=>{f=`ボードに書いていない詳しいことは、付箋からそのページを開いて読める`,p=`ボードを見ながら話していて気になったことを、元の情報で確かめられるようにする。`})))()}function h(n){let d={a:`a`,h1:`h1`,h2:`h2`,h3:`h3`,li:`li`,p:`p`,ul:`ul`,...e(),...n.components};return _.jsxs(_.Fragment,{children:[_.jsx(o,{of:a}),`
`,_.jsx(d.h1,{id:`page-link`,children:`Page link`}),`
`,`
`,_.jsxs(d.p,{children:[`目的：`,p]}),`
`,_.jsxs(d.ul,{children:[`
`,_.jsx(d.li,{children:_.jsx(d.a,{href:`https://boykush.github.io/livt/demo/design-rules.html#stickies-open-the-page-with-the-details`,rel:`nofollow`,children:f})}),`
`]}),`
`,_.jsx(d.p,{children:`付箋はボードの上で読むもので、付箋そのものはリンクにしない。右上（用語では行の右端）にある小さなページの印だけがリンクで、ボードを離れて、その付箋が指すもののページを開く。`}),`
`,_.jsxs(d.p,{children:[`ボードの中で移る先や、livtの外へは使わない。違いは`,_.jsx(d.a,{href:`?path=/docs/foundations-icons--docs`,children:`Icons`}),`の「リンクの印」にある。`]}),`
`,_.jsx(d.h2,{id:`状態`,children:`状態`}),`
`,_.jsx(d.h3,{id:``,children:l.name}),`
`,_.jsx(c,{of:l}),`
`,_.jsx(d.h3,{id:`-1`,children:r.name}),`
`,_.jsx(c,{of:r}),`
`,_.jsx(d.h3,{id:`-2`,children:t.name}),`
`,_.jsx(d.p,{children:`置かない。`}),`
`,_.jsx(c,{of:t})]})}function g(n={}){let{wrapper:d}={...e(),...n.components};return d?_.jsx(d,{...n,children:_.jsx(h,{...n})}):h(n)}var _;function v(){return(v=n((()=>{_=u(),d(),s(),m(),i()})))()}v();export{g as default};
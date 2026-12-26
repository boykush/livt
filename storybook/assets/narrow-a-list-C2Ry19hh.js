import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as u,P as e,b as l,n as a,o,s}from"./blocks-C_F01x0e.js";import{i,n as c,r,t}from"./narrow-a-list.stories-mW0cAD9b.js";function d(n){let u={code:`code`,h1:`h1`,h2:`h2`,li:`li`,p:`p`,ul:`ul`,...e(),...n.components};return p.jsxs(p.Fragment,{children:[p.jsx(o,{of:i}),`
`,`
`,p.jsx(u.h1,{id:`narrow-a-list`,children:`Narrow a list`}),`
`,p.jsx(u.p,{children:`一覧の上に並ぶチップで、一覧を絞り込む。チップを押すと、その値を持つものだけが残り、「すべて」を押すと元に戻る。何で絞り込んだかはページのURLに残るので、絞り込んだ一覧をリンクで共有できる。`}),`
`,p.jsxs(u.p,{children:[`守っているデザインルールは `,p.jsx(u.code,{children:`livt://design-rule/lists-narrow-by-opportunity`}),`。ルールの文面は `,p.jsx(u.code,{children:`design-rules/lists-narrow-by-opportunity.yaml`}),` と、サイトのデザインルールのページにあり、ここには書き写さない。`]}),`
`,p.jsx(u.h2,{id:`使っている場所`,children:`使っている場所`}),`
`,p.jsxs(u.ul,{children:[`
`,p.jsx(u.li,{children:`実例マッピング、ストーリー、タスク：オポチュニティで絞り込む`}),`
`,p.jsx(u.li,{children:`ユビキタス言語：文脈で絞り込む`}),`
`,p.jsx(u.li,{children:`デザインルール：インターフェースで絞り込む`}),`
`]}),`
`,p.jsx(u.p,{children:`チップの色は、一覧の各項目に付いている同じ種類のチップとそろえている。`}),`
`,p.jsx(u.h2,{id:`状態`,children:`状態`}),`
`,p.jsx(a,{of:t}),`
`,p.jsx(a,{of:c}),`
`,p.jsx(u.h2,{id:`コードでの場所`,children:`コードでの場所`}),`
`,p.jsxs(u.p,{children:[`テンプレートは `,p.jsx(u.code,{children:`internal/builder/templates/_filter.html`}),`。一覧の側で各項目に `,p.jsx(u.code,{children:`data-filter-values`}),` 属性を付けておくと、テンプレートのスクリプトが、選んだ値に合う項目だけを表示する。`]})]})}function f(n={}){let{wrapper:u}={...e(),...n.components};return u?p.jsx(u,{...n,children:p.jsx(d,{...n})}):d(n)}var p;function m(){return(m=n((()=>{p=l(),u(),s(),r()})))()}m();export{f as default};
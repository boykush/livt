import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as d,P as e,b as u,n as c,o,s}from"./blocks-C_F01x0e.js";import{a,i,n as l,r,t}from"./move-between-lists.stories-DTjx5-h9.js";function f(n){let d={code:`code`,h1:`h1`,h2:`h2`,p:`p`,...e(),...n.components};return m.jsxs(m.Fragment,{children:[m.jsx(o,{of:a}),`
`,`
`,m.jsx(d.h1,{id:`move-between-lists`,children:`Move between lists`}),`
`,m.jsx(d.p,{children:`サイドメニュー。livtリソースの種類ごとに、一覧へのリンクと件数を並べ、線で区切った下にタスクを置く。狭い画面では、ページの横ではなく上に出る。`}),`
`,m.jsxs(d.p,{children:[`守っているデザインルールは `,m.jsx(d.code,{children:`livt://design-rule/side-menu-lists-only-what-exists`}),`。ルールの文面は `,m.jsx(d.code,{children:`design-rules/side-menu-lists-only-what-exists.yaml`}),` と、サイトのデザインルールのページにあり、ここには書き写さない。`]}),`
`,m.jsx(d.p,{children:`タスクはlivtリソースではなく、実例マッピングを別の見方で並べたもの。このルールの対象ではないので、0件でもメニューに残る。`}),`
`,m.jsx(d.h2,{id:`使っている場所`,children:`使っている場所`}),`
`,m.jsx(d.p,{children:`すべての一覧と、タスク、ビルド情報のページ。`}),`
`,m.jsx(d.h2,{id:`状態`,children:`状態`}),`
`,m.jsx(c,{of:t}),`
`,m.jsx(c,{of:r}),`
`,m.jsx(c,{of:l}),`
`,m.jsx(d.h2,{id:`コードでの場所`,children:`コードでの場所`}),`
`,m.jsxs(d.p,{children:[`テンプレートは `,m.jsx(d.code,{children:`internal/builder/templates/_sidebar.html`}),`。メニューに出ない一覧もページは作られるので、そこへのリンクは切れない。`]})]})}function p(n={}){let{wrapper:d}={...e(),...n.components};return d?m.jsx(d,{...n,children:m.jsx(f,{...n})}):f(n)}var m;function h(){return(h=n((()=>{m=u(),d(),s(),i()})))()}h();export{p as default};
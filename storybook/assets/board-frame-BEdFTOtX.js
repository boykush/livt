import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as u,P as e,b as l,n as a,o,s}from"./blocks-HdBMe-Po.js";import{i,n as c,r,t}from"./board-frame.stories-DUlv7PYU.js";function d(n){let u={h1:`h1`,h2:`h2`,h3:`h3`,p:`p`,...e(),...n.components};return p.jsxs(p.Fragment,{children:[p.jsx(o,{of:r}),`
`,p.jsx(u.h1,{id:`board-frame`,children:`Board frame`}),`
`,p.jsx(u.p,{children:`どのボードも、1つの枠に入れる。ボードの名前は、枠の左上のすぐ外に出す。固有の名前を持たないボードは、種類で呼ぶ。`}),`
`,p.jsx(u.p,{children:`付箋も凡例も枠の中に収め、枠の外にはみ出させない。`}),`
`,p.jsx(u.h2,{id:`状態`,children:`状態`}),`
`,p.jsx(u.h3,{id:``,children:t.name}),`
`,p.jsx(a,{of:t}),`
`,p.jsx(u.h3,{id:`-1`,children:c.name}),`
`,p.jsx(u.p,{children:`枠もボードと同じ幅に広がり、横に送ると中身と一緒に動く。名前は画面の左に残る。`}),`
`,p.jsx(u.p,{children:`付箋の上でも余白でも、マウスでつかんで動かせる。少しだけ動いたときはクリックとして扱い、リンクを開く。そのため、ボードの文字はなぞって選べない。ダブルクリックでは選べる。`}),`
`,p.jsx(a,{of:c})]})}function f(n={}){let{wrapper:u}={...e(),...n.components};return u?p.jsx(u,{...n,children:p.jsx(d,{...n})}):d(n)}var p;function m(){return(m=n((()=>{p=l(),u(),s(),i()})))()}m();export{f as default};
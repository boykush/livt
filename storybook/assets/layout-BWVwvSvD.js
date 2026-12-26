import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as a,P as e,b as r,o,s}from"./blocks-BZ5_vAy7.js";import{n as i,t}from"./sample-Cw1Om4XI.js";function c(n){let a={h1:`h1`,p:`p`,...e(),...n.components};return u.jsxs(u.Fragment,{children:[u.jsx(o,{title:`Foundations/Layout`}),`
`,u.jsx(a.h1,{id:`layout`,children:`Layout`}),`
`,u.jsx(a.p,{children:`一覧のページは、サイドメニューと中身の2列に分ける。768px より狭い画面では、サイドメニューが上に移る。見本は、広い画面のときの形。`}),`
`,u.jsx(t,{html:`
<div class="flex border border-gray-200 text-sm text-gray-700">
<div class="w-60 shrink-0 bg-white border-r border-gray-200 p-4">サイドメニュー<br><code class="text-xs font-mono text-gray-500">md:w-60</code></div>
<div class="flex-1 min-w-0 px-8 py-8">中身<br><code class="text-xs font-mono text-gray-500">flex-1 px-4 md:px-8 py-6 md:py-8</code></div>
</div>
`})]})}function l(n={}){let{wrapper:a}={...e(),...n.components};return a?u.jsx(a,{...n,children:u.jsx(c,{...n})}):c(n)}var u;function d(){return(d=n((()=>{u=r(),a(),s(),i()})))()}d();export{l as default};
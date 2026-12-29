import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{N as t,P as e,b as r,o,s}from"./blocks-Dp9EFHpW.js";import{n as i,t as a}from"./sample-CLz-zu2Q.js";function c(n){let t={a:`a`,h1:`h1`,h2:`h2`,li:`li`,p:`p`,strong:`strong`,ul:`ul`,...e(),...n.components};return u.jsxs(u.Fragment,{children:[u.jsx(o,{title:`Foundations/Colour`}),`
`,`
`,u.jsx(t.h1,{id:`colour`,children:`Colour`}),`
`,u.jsx(t.h2,{id:`livtリソースの色`,children:`livtリソースの色`}),`
`,u.jsxs(t.p,{children:[u.jsx(t.strong,{children:`目的`}),`：livt で重要な livtリソースを、ほかの情報より目立たせる。`]}),`
`,u.jsx(t.p,{children:`どの色を使うかは、実例マッピングなどの一般的なプラクティスに従う。ストーリーの黄、ルールの青、具体例の緑、疑問点の赤は、実例マッピングの付箋の色である。`}),`
`,u.jsx(a,{html:d([[`オポチュニティ`,`orange-400`,`sticky-opportunity`],[`ユーザーストーリーマップ`,`purple-400`,`sticky-story-map`],[`ストーリー`,`yellow-400`,`sticky-story`],[`ルール`,`blue-400`,`sticky-rule`],[`仮ルール`,`sky-300`,`sticky-provisional-rule`],[`具体例`,`green-400`,`sticky-example`],[`疑問点`,`red-400`,`sticky-question`],[`ユビキタス言語`,`pink-400`,`sticky-term`],[`デザインルール`,`teal-400`,`sticky-design-rule`]])}),`
`,u.jsxs(t.ul,{children:[`
`,u.jsx(t.li,{children:`livtリソースの色は、ドメインルールを除いて、livtリソースにだけ使う。`}),`
`,u.jsx(t.li,{children:`仮ルールは、疑問点の赤ではなく、ルールより薄い青にする。`}),`
`,u.jsx(t.li,{children:`ドメインルールは livtリソースではないが、用語に紐づくので、ユビキタス言語の桃色を薄くして使う。`}),`
`]}),`
`,u.jsx(a,{html:d([[`ドメインルール`,`pink-300`,`sticky-domain-rule`]])}),`
`,u.jsxs(t.p,{children:[`使っている部品：`,u.jsx(t.a,{href:`?path=/docs/components-sticky--docs`,children:`Sticky`}),`、`,u.jsx(t.a,{href:`?path=/docs/components-list-item--docs`,children:`List item`}),`、`,u.jsx(t.a,{href:`?path=/docs/components-side-menu--docs`,children:`Side menu`})]}),`
`,u.jsx(t.h2,{id:`差分の色`,children:`差分の色`}),`
`,u.jsxs(t.p,{children:[u.jsx(t.strong,{children:`目的`}),`：livt は Git をベースにしたツールなので、差分を Git の見せ方に近づけ、親しみを持って読めるようにする。`]}),`
`,u.jsx(a,{html:d([[`追加`,`green-300`,`green-100`],[`廃止`,`red-300`,`red-100`],[`変更`,`amber-100`]])}),`
`,u.jsx(t.p,{children:`緑は具体例、赤は疑問点の色でもある。差分では、Git と同じ意味で使う。`}),`
`,u.jsxs(t.p,{children:[`使っている部品：`,u.jsx(t.a,{href:`?path=/docs/diff-components-body-text-diff--docs`,children:`Body text diff`})]}),`
`,u.jsx(t.h2,{id:`自動化の色`,children:`自動化の色`}),`
`,u.jsxs(t.p,{children:[u.jsx(t.strong,{children:`目的`}),`：自動化は main に入ったテストで示すので、GitHub のマージ済みの紫に近づけ、親しみを持って読めるようにする。`]}),`
`,u.jsx(a,{html:d([[`自動化`,`violet-700`]])})]})}function l(n={}){let{wrapper:t}={...e(),...n.components};return t?u.jsx(t,{...n,children:u.jsx(c,{...n})}):c(n)}var u,d;function f(){return(f=n((()=>{u=r(),t(),s(),i(),d=n=>`
<div class="grid grid-cols-3 gap-x-8 gap-y-6">
  ${n.map(([n,...t])=>`
  <div class="flex items-center gap-4">
    <div class="flex shrink-0 overflow-hidden rounded border border-gray-200">${t.map(n=>`<span class="w-10 h-10 bg-${n}"></span>`).join(``)}</div>
    <div><div class="text-sm font-semibold text-gray-800">${n}</div><code class="block whitespace-nowrap text-xs font-mono text-gray-500">${t.join(`<br>`)}</code></div>
  </div>`).join(``)}
</div>`})))()}f();export{l as default,d as swatches};
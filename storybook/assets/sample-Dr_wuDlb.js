import{n}from"./rolldown-runtime-Dxh6kD9_.js";import{n as t}from"./iframe-D1iLgNF7.js";import{F as e}from"./blocks-Bw-GDZ4K.js";var r;function i(){return(i=n((()=>{r=`<script>
  tailwind.config = {
    theme: {
      extend: {
        colors: {
          sticky: {
            opportunity: "#fed2a7",
            "story-map": "#e4cafe",
            story: "#fdeb8f",
            rule: "#b6d5fd",
            "provisional-rule": "#ceeefe",
            example: "#b0f3c8",
            question: "#fcc0c0",
            term: "#fac4e1",
            "domain-rule": "#fcdced",
            "design-rule": "#b6f1e8",
            activity: "#c3ccfd",
            "user-task": "#f1f2f4",
          },
        },
      },
    },
  };
<\/script>
<style>
  .sticky-corner { border-radius: 2px; }
  .sticky-shadow { position: relative; border-bottom-right-radius: 44px 4px; }
  .sticky-shadow::after {
    content: ""; position: absolute; z-index: -1; right: 5px; bottom: 5px; width: 38px; height: 10px;
    box-shadow: 0 5px 3px rgb(0 0 0 / 0.24); transform: rotate(4deg);
  }
  body:not([data-board]) .opened-by-url:target, .frame .reached, .frame.reached .board-frame {
    box-shadow: 0 0 0 2px #fff, 0 0 0 calc(5px / var(--zoom, 1)) var(--opened, #6b7280);
  }
  body:not([data-board]) .opened-by-url:target { animation: opened-by-url 1.1s ease-out 1; }
  @keyframes opened-by-url {
    0%       { box-shadow: 0 0 0 2px #fff, 0 0 0 4px transparent; }
    30%, 65% { box-shadow: 0 0 0 2px #fff, 0 0 0 9px var(--opened, #6b7280); }
  }
  .opened-story { --opened: #ca8a04; }
  .opened-rule { --opened: #2563eb; }
  .opened-provisional-rule { --opened: #0284c7; }
  .opened-example { --opened: #16a34a; }
  .opened-question { --opened: #dc2626; }
  a.text-link { text-decoration: underline 1.5px var(--kind); text-underline-offset: 4px; }
  a.text-link:hover { text-decoration-thickness: 2.5px; }
  .text-link-opportunity { --kind: #fb923c; }
  .text-link-story-map { --kind: #c084fc; }
  .text-link-story { --kind: #facc15; }
  .text-link-rule { --kind: #60a5fa; }
  .text-link-example { --kind: #4ade80; }
  .text-link-question { --kind: #f87171; }
  .text-link-term { --kind: #f472b6; }
  .text-link-domain-rule { --kind: #f9a8d4; }
  .text-link-design-rule { --kind: #2dd4bf; }
</style>`})))()}function a({html:n}){return o.createElement(`iframe`,{title:`見本`,srcDoc:`<!DOCTYPE html><html lang="ja"><head><meta charset="UTF-8"><script src="https://cdn.tailwindcss.com"><\/script>${r}</head><body class="bg-gray-50 p-6">${n}</body></html>`,onLoad:({currentTarget:n})=>t(n,n.contentDocument.body),style:{display:`block`,width:`100%`,border:`1px solid #e5e7eb`,borderRadius:4}})}var o;function s(){return(s=n((()=>{o=e(),i()})))()}export{s as n,a as t};
// A few lines of markup on a Foundations page, in the frame a component's page
// has: the site's background and Tailwind, and nothing of Storybook's own style.
import { createElement } from "react";

export function Sample({ html, height = 160 }) {
  return createElement("iframe", {
    title: "見本",
    srcDoc: `<!DOCTYPE html><html lang="ja"><head><meta charset="UTF-8"><script src="https://cdn.tailwindcss.com"></script></head><body class="bg-gray-50 p-6">${html}</body></html>`,
    style: { display: "block", width: "100%", height, border: "1px solid #e5e7eb", borderRadius: 4 },
  });
}

// A few lines of markup on a Foundations page, in the frame a component's page
// has: the site's background, Tailwind and theme, and nothing of Storybook's own style.
import { createElement } from "react";
import theme from "livt-theme";
import { fit } from "./fit.js";

export function Sample({ html }) {
  return createElement("iframe", {
    title: "見本",
    srcDoc: `<!DOCTYPE html><html lang="ja"><head><meta charset="UTF-8"><script src="https://cdn.tailwindcss.com"></script>${theme}</head><body class="bg-gray-50 p-6">${html}</body></html>`,
    onLoad: ({ currentTarget: frame }) => fit(frame, frame.contentDocument.body),
    style: { display: "block", width: "100%", border: "1px solid #e5e7eb", borderRadius: 4 },
  });
}

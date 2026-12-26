// A few lines of markup on a Foundations page, in the frame a component's page
// has: the site's background and Tailwind, and nothing of Storybook's own style.
// The frame takes the height of its content, which changes with the window.
import { createElement } from "react";

function fit({ currentTarget: frame }) {
  const { body } = frame.contentDocument;
  const resize = () => {
    frame.style.height = `${body.offsetHeight + 2}px`;
  };
  new ResizeObserver(resize).observe(body);
  resize();
}

export function Sample({ html }) {
  return createElement("iframe", {
    title: "見本",
    srcDoc: `<!DOCTYPE html><html lang="ja"><head><meta charset="UTF-8"><script src="https://cdn.tailwindcss.com"></script></head><body class="bg-gray-50 p-6">${html}</body></html>`,
    onLoad: fit,
    style: { display: "block", width: "100%", border: "1px solid #e5e7eb", borderRadius: 4 },
  });
}

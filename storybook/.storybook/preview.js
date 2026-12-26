import { fit } from "./fit.js";

// Every story is one state of a component, on a page render.js wrote. A
// page is a whole document with its own scripts, so it goes in a frame rather
// than into the story's DOM.
export default {
  parameters: {
    layout: "fullscreen",
    controls: { disable: true },
  },
  initialGlobals: { lang: "ja" },
  globalTypes: {
    lang: {
      description: "サイトの表示に使う言語",
      toolbar: {
        title: "言語",
        icon: "globe",
        items: [
          { value: "ja", title: "日本語" },
          { value: "en", title: "English" },
        ],
        dynamicTitle: true,
      },
    },
  },
  render: ({ page }, { globals, viewMode, parameters }) => {
    const frame = document.createElement("iframe");
    frame.src = `pages/${globals.lang}/${page}`;
    frame.title = page;
    // On a documentation page a story sits among text, so it takes the height
    // of the component instead of the whole window. A component as tall as its
    // window has no height of its own, and says one: docsHeight.
    const docs = viewMode === "docs";
    const height = docs ? (parameters.docsHeight ?? "auto") : "100vh";
    frame.style.cssText = `display:block;width:100%;height:${height};border:0`;
    if (docs && !parameters.docsHeight) {
      frame.addEventListener("load", () => fit(frame, frame.contentDocument.querySelector("main")));
    }
    return frame;
  },
};

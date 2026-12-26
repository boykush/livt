// Every story is one state of a component, on a page render.js wrote. A
// page is a whole document with its own scripts, so it goes in a frame rather
// than into the story's DOM.
export default {
  parameters: {
    layout: "fullscreen",
    controls: { disable: true },
    options: {
      // The classification is in CONTRIBUTING.md. Components are in name order.
      storySort: {
        order: [
          "Foundations",
          ["Colour", "Typography", "Icons", "Layout", "Spacing", "Corner", "Elevation", "Link text"],
          "Components",
        ],
      },
    },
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
    // On a documentation page a story sits among text, so it gets a fixed
    // height instead of the whole window: docsHeight, for a taller component.
    const height = viewMode === "docs" ? (parameters.docsHeight ?? "320px") : "100vh";
    frame.style.cssText = `display:block;width:100%;height:${height};border:0`;
    return frame;
  },
};

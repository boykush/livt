// Every story is one page `livt build` wrote: the repository it was built from
// and the page's path in it. A page is a whole document with its own scripts,
// so it goes in a frame rather than into the story's DOM.
export default {
  parameters: { layout: "fullscreen", controls: { disable: true } },
  initialGlobals: { lang: "ja" },
  globalTypes: {
    lang: {
      description: "Language of the site's labels",
      toolbar: {
        title: "Language",
        icon: "globe",
        items: [
          { value: "ja", title: "日本語" },
          { value: "en", title: "English" },
        ],
        dynamicTitle: true,
      },
    },
  },
  render: ({ repository, page }, { globals, viewMode, parameters }) => {
    const frame = document.createElement("iframe");
    frame.src = `pages/${globals.lang}/${repository}/${page}`;
    frame.title = page;
    // On a documentation page a story sits among text, so it gets a fixed
    // height instead of the whole window: docsHeight, for a taller pattern.
    const height = viewMode === "docs" ? (parameters.docsHeight ?? "320px") : "100vh";
    frame.style.cssText = `display:block;width:100%;height:${height};border:0`;
    return frame;
  },
};

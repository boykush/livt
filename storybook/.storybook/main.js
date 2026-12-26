import { join, sep } from "node:path";
import { fixtures, pages, render, root } from "./render.js";

// What a page is made from. The livt repository at the root is left out: it is
// here for its volume, and `livt serve` is the way to follow an edit to it.
const sources = [join(root, "internal"), fixtures];

// The npm scripts render once before Storybook starts; this renders again when a
// source is edited.
function livtPages() {
  return {
    name: "livt-pages",
    // One reload once every page is written, rather than Vite's own on each.
    config: () => ({ server: { watch: { ignored: [`${pages}/**`] } } }),
    configureServer(server) {
      server.watcher.add(sources);
      let pending;
      server.watcher.on("all", (_event, path) => {
        if (!sources.some((source) => path.startsWith(source + sep))) return;
        clearTimeout(pending);
        pending = setTimeout(() => {
          try {
            render();
            server.ws.send({ type: "full-reload" });
          } catch (error) {
            // A template broken halfway through an edit must not end the session.
            server.config.logger.error(error.message);
          }
        }, 200);
      });
    },
  };
}

export default {
  framework: "@storybook/html-vite",
  stories: ["../stories/*.mdx", "../stories/*.stories.js"],
  addons: ["@storybook/addon-docs"],
  staticDirs: [{ from: "../pages", to: "/pages" }],
  core: { disableTelemetry: true },
  viteFinal: (config) => ({ ...config, plugins: [...(config.plugins ?? []), livtPages()] }),
};

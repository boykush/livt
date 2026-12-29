import { readFileSync } from "node:fs";
import { join, sep } from "node:path";
import { pages, render, root } from "./render.js";

// What a page is made from.
const source = join(root, "internal");

// The npm scripts render once before Storybook starts; this renders again when a
// source is edited.
function livtPages() {
  return {
    name: "livt-pages",
    // One reload once every page is written, rather than Vite's own on each.
    config: () => ({ server: { watch: { ignored: [`${pages}/**`] } } }),
    configureServer(server) {
      server.watcher.add(source);
      let pending;
      server.watcher.on("all", (_event, path) => {
        if (!path.startsWith(source + sep)) return;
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

// Gives a component's page the wording of a design rule it points at, as
// `import { name, purpose } from "design-rule:{key}"`, so the wording stays in
// design-rules/{key}.yaml alone. A key with no file fails the build.
function designRules() {
  const prefix = "design-rule:";
  return {
    name: "livt-design-rules",
    resolveId: (id) => (id.startsWith(prefix) ? `\0${id}` : undefined),
    load(id) {
      if (!id.startsWith(`\0${prefix}`)) return;
      const file = join(root, "design-rules", `${id.slice(prefix.length + 1)}.yaml`);
      this.addWatchFile(file);
      const yaml = readFileSync(file, "utf8");
      const field = (key) => {
        const value = yaml.match(new RegExp(`^${key}: *([^\\s"'|>].*)$`, "m"))?.[1].trim();
        if (!value) throw new Error(`${file}: no ${key} on one unquoted line`);
        return value;
      };
      return ["name", "purpose"].map((key) => `export const ${key} = ${JSON.stringify(field(key))};`).join("\n");
    },
  };
}

// Gives the samples of Foundations the site's own theme, as
// `import theme from "livt-theme"`, so a value stands in that template alone.
function livtTheme() {
  const file = join(source, "builder/templates/_theme.html");
  return {
    name: "livt-theme",
    resolveId: (id) => (id === "livt-theme" ? `\0${id}` : undefined),
    load(id) {
      if (id !== "\0livt-theme") return;
      this.addWatchFile(file);
      const head = readFileSync(file, "utf8").match(/<script>.*<\/style>/s)?.[0];
      if (!head) throw new Error(`${file}: no script and style`);
      return `export default ${JSON.stringify(head)};`;
    },
  };
}

export default {
  framework: "@storybook/html-vite",
  // The classification is in CONTRIBUTING.md. Within Components and Diff
  // components, the order is by name.
  storySorts: [
    {
      order: [
        "Foundations",
        ["Colour", "Icons", "Layout", "Corner", "Elevation", "Link text"],
        "Components",
        "Diff components",
      ],
      method: "alphabetical",
    },
  ],
  stories: ["../stories/**/*.mdx", "../stories/*.stories.js"],
  addons: ["@storybook/addon-docs"],
  staticDirs: [{ from: "../pages", to: "/pages" }],
  core: { disableTelemetry: true },
  viteFinal: (config) => ({ ...config, plugins: [...(config.plugins ?? []), livtPages(), designRules(), livtTheme()] }),
};

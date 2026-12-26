// Renders the pages the stories show: one per state of each component, written by
// internal/storybook from the site's own templates. The stories hold no markup
// of their own, so they cannot drift from the templates.
import { execFileSync } from "node:child_process";
import { rmSync } from "node:fs";
import { join, resolve } from "node:path";

export const root = resolve(import.meta.dirname, "../..");
export const pages = resolve(import.meta.dirname, "../pages");

export function render() {
  rmSync(pages, { recursive: true, force: true });
  for (const lang of ["ja", "en"]) {
    execFileSync("go", ["run", "./internal/storybook", "-o", join(pages, lang), "-lang", lang], {
      cwd: root,
      stdio: ["ignore", "inherit", "inherit"],
    });
  }
}

if (import.meta.filename === process.argv[1]) render();

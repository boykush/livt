// Renders the pages the stories show, by running this checkout's own
// `livt build` over each livt repository in fixtures/ and over the one at the
// root, and by writing a page per state of each single pattern. The stories hold no markup of their own, so they cannot drift from the
// templates.
import { execFileSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

export const root = resolve(import.meta.dirname, "../..");
export const fixtures = resolve(import.meta.dirname, "../fixtures");
export const pages = resolve(import.meta.dirname, "../pages");

const langs = ["ja", "en"];
const inputs = ["opportunities", "discoveries", "stories", "ubiquitous", "design-rules", "automations"];

export function render() {
  const work = mkdtempSync(join(tmpdir(), "livt-storybook-"));
  try {
    const livt = join(work, "livt");
    execFileSync("go", ["build", "-o", livt, "."], { cwd: root, stdio: ["ignore", "inherit", "inherit"] });
    rmSync(pages, { recursive: true, force: true });

    // Single patterns, a page per state, from the same templates.
    for (const lang of langs) {
      execFileSync("go", ["run", "./internal/storybook", "-o", join(pages, lang, "patterns"), "-lang", lang], {
        cwd: root,
        stdio: ["ignore", "inherit", "inherit"],
      });
    }

    const repositories = readdirSync(fixtures, { withFileTypes: true })
      .filter((entry) => entry.isDirectory())
      .map((entry) => ({ name: entry.name, dir: join(fixtures, entry.name) }));
    for (const { name, dir } of [...repositories, { name: "livt", dir: root }]) {
      for (const lang of langs) {
        // A copy, because livt reads the site's language from a livt.yaml
        // beside the inputs.
        const copy = join(work, lang, name);
        mkdirSync(copy, { recursive: true });
        for (const input of inputs) {
          if (existsSync(join(dir, input))) cpSync(join(dir, input), join(copy, input), { recursive: true });
        }
        writeFileSync(join(copy, "livt.yaml"), `lang: ${lang}\n`);
        execFileSync(livt, ["build", "-o", join(pages, lang, name)], { cwd: copy, stdio: ["ignore", "ignore", "inherit"] });
      }
    }
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

if (import.meta.filename === process.argv[1]) render();

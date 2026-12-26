// Compares two sets of pages by how they look.
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, sep } from "node:path";
import { chromium } from "playwright";
import { PNG } from "pngjs";

const screens = [
  { name: "wide", width: 1280, height: 800 },
  { name: "narrow", width: 390, height: 844 },
];
// A picture is of the rows that changed, with this much around them, and stays
// within these heights: too short and it does not say where on the page it is,
// and every push of a pull request adds its pictures to gh-pages.
const margin = 60;
const shortest = 480;
const tallest = 1600;

export async function compare(beforeDir, afterDir, images) {
  const before = readPages(beforeDir);
  const after = readPages(afterDir);
  const gone = [...before.keys()].filter((path) => !after.has(path));
  const arrived = [...after.keys()].filter((path) => !before.has(path));
  // A page that only moved looks as it did: a state of a renamed component, say.
  const untitled = (html) => html.replace(/<title>.*?<\/title>/s, "");
  const moved = new Map();
  for (const path of arrived) {
    const from = gone.find((other) => !moved.has(other) && untitled(before.get(other)) === untitled(after.get(path)));
    if (from) moved.set(from, path);
  }
  const removed = gone.filter((path) => !moved.has(path));
  const added = arrived.filter((path) => ![...moved.values()].includes(path)).map((path) => ({ path, shots: [] }));
  // A page is whole in its HTML, but for the Tailwind script both sides share,
  // so equal HTML looks the same and needs no picture.
  const candidates = [...after.keys()].filter((path) => before.has(path) && before.get(path) !== after.get(path));

  const changed = [];
  if (candidates.length + added.length > 0) {
    const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH || undefined });
    try {
      const context = await browser.newContext({ reducedMotion: "reduce" });
      await context.route(/^https?:/, serveOnce());

      await eachOf(candidates, async (path) => {
        const shots = [];
        for (const screen of screens) {
          const shot = difference(await picture(context, before.get(path), screen), await picture(context, after.get(path), screen));
          if (shot) shots.push({ screen: screen.name, ...shot });
        }
        if (shots.length > 0) changed.push({ path, shots, lines: changedLines(before.get(path), after.get(path)) });
      });
      await eachOf(added, async (page) => {
        for (const screen of screens) {
          page.shots.push({ screen: screen.name, ...whole(await picture(context, after.get(page.path), screen)) });
        }
      });
    } finally {
      await browser.close();
    }
  }

  // Pages of one kind come from one template and change alike, so one is shown
  // for them all: the one with the most lines changed, which shows the most of
  // the change.
  changed.sort((a, b) => b.lines - a.lines || a.path.localeCompare(b.path));
  return { changed: byKind(changed, images), added: byKind(added, images), removed };
}

// Lists each kind of page as the one shown and the paths of the rest, the
// states of components first: a change to one is often why the site's pages
// changed too.
function byKind(pages, images) {
  const kinds = new Map();
  for (const page of pages) {
    const kind = kindOf(page.path);
    if (kinds.has(kind)) kinds.get(kind).alike.push(page.path);
    else kinds.set(kind, { path: page.path, shots: save(page, images), alike: [] });
  }
  const order = (path) => (path.startsWith("storybook/") ? 0 : 1);
  return [...kinds.values()].sort((a, b) => order(a.path) - order(b.path) || a.path.localeCompare(b.path));
}

// Every state of a component is a kind of its own, and site/story/{key} are one.
function kindOf(path) {
  const parts = path.split("/");
  return parts[0] === "site" && parts.length > 2 ? parts.slice(0, -1).join("/") : path;
}

function readPages(dir) {
  const pages = new Map();
  for (const entry of readdirSync(join(dir, "pages"), { recursive: true })) {
    if (!entry.endsWith(".html")) continue;
    // The time of the build is on every page, and is not part of its look.
    const html = readFileSync(join(dir, "pages", entry), "utf8").replace(/\d{4}-\d\d-\d\d \d\d:\d\d/g, "2026-01-01 00:00");
    pages.set(entry.split(sep).join("/").replace(/\.html$/, ""), html);
  }
  return pages;
}

function changedLines(before, after) {
  const a = new Set(before.split("\n"));
  const b = new Set(after.split("\n"));
  return a.symmetricDifference(b).size;
}

// Fetches each script once for every page of both sides, so they are styled by
// the same one, and a failed fetch stops the run instead of passing for a change.
function serveOnce() {
  const fetched = new Map();
  return async (route) => {
    const url = route.request().url();
    if (!fetched.has(url)) {
      fetched.set(
        url,
        fetch(url).then(async (response) => {
          if (!response.ok) throw new Error(`${url}: ${response.status}`);
          return { contentType: response.headers.get("content-type") ?? undefined, body: Buffer.from(await response.arrayBuffer()) };
        }),
      );
    }
    try {
      await route.fulfill(await fetched.get(url));
    } catch {
      await route.abort();
    }
  };
}

async function picture(context, html, { width, height }) {
  const page = await context.newPage();
  try {
    await page.setViewportSize({ width, height });
    await page.setContent(html, { waitUntil: "load" });
    // Tailwind's script writes the styles after the page has loaded.
    if (html.includes("cdn.tailwindcss.com")) {
      await page.waitForFunction(() => [...document.querySelectorAll("style")].some((style) => style.textContent.includes("--tw-")));
    }
    await page.evaluate(() => document.fonts.ready);
    return PNG.sync.read(await page.screenshot({ fullPage: true, animations: "disabled" }));
  } finally {
    await page.close();
  }
}

const whole = (after) => ({ after, top: 0, bottom: after.height });

// Undefined when the two look the same. Both were drawn by one browser on one
// machine, so no pixel is let off.
function difference(before, after) {
  const width = Math.max(before.width, after.width);
  const height = Math.max(before.height, after.height);
  const a = resized(before, width, height).data;
  const b = resized(after, width, height).data;
  if (a.equals(b)) return undefined;
  const row = width * 4;
  const same = (y) => a.compare(b, y * row, (y + 1) * row, y * row, (y + 1) * row) === 0;
  let top = 0;
  while (same(top)) top++;
  let bottom = height;
  while (same(bottom - 1)) bottom--;
  return { before, after, top, bottom };
}

function resized(png, width, height) {
  if (png.width === width && png.height === height) return png;
  const canvas = new PNG({ width, height, fill: true });
  canvas.data.fill(0xff);
  PNG.bitblt(png, canvas, 0, 0, png.width, png.height, 0, 0);
  return canvas;
}

// Writes the changed part of each picture, and returns the files' names.
function save({ path, shots }, images) {
  return shots.map(({ screen, before, after, top, bottom }) => {
    const height = Math.min(Math.max(bottom - top + 2 * margin, shortest), tallest);
    const from = Math.max(0, Math.min(top - margin, Math.max(before?.height ?? 0, after.height) - height));
    const to = from + height;
    const write = (side, png) => {
      if (!png) return undefined;
      const part = new PNG({ width: png.width, height: Math.max(1, Math.min(png.height, to) - from) });
      if (from < png.height) PNG.bitblt(png, part, 0, from, part.width, part.height, 0, 0);
      const file = `${path.replaceAll("/", "--")}.${screen}.${side}.png`;
      writeFileSync(join(images, file), PNG.sync.write(part));
      return `img/${file}`;
    };
    return { screen, before: write("before", before), after: write("after", after), cut: bottom > to };
  });
}

async function eachOf(items, work) {
  const queue = [...items];
  await Promise.all(
    Array.from({ length: 4 }, async () => {
      for (let item = queue.shift(); item !== undefined; item = queue.shift()) await work(item);
    }),
  );
}

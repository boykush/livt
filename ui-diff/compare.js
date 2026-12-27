// Pictures the stories that look different between two sets of them.
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, sep } from "node:path";
import { chromium } from "playwright";
import { PNG } from "pngjs";

const screens = [
  { name: "wide", width: 1280, height: 800 },
  { name: "narrow", width: 390, height: 844 },
];
// How much of the empty page is left around a component. Less than a phone leaves
// beside it, so that a component alike on both screens gives the same picture.
const margin = 12;

export async function compare(beforeDir, afterDir, images) {
  const before = readStories(beforeDir);
  const after = readStories(afterDir);
  const gone = [...before.keys()].filter((story) => !after.has(story));
  const arrived = [...after.keys()].filter((story) => !before.has(story));
  // A story that was only renamed looks as it did.
  const untitled = (html) => html.replace(/<title>.*?<\/title>/s, "");
  const renamed = new Map();
  for (const story of arrived) {
    const from = gone.find((other) => !renamed.has(other) && untitled(before.get(other)) === untitled(after.get(story)));
    if (from) renamed.set(from, story);
  }
  const removed = gone.filter((story) => !renamed.has(story));
  const added = arrived.filter((story) => ![...renamed.values()].includes(story));
  // A story is whole in its HTML, but for the Tailwind script both sides share,
  // so equal HTML looks the same and needs no picture.
  const edited = [...after.keys()].filter((story) => before.has(story) && before.get(story) !== after.get(story));

  const result = { changed: [], added: [], removed };
  if (edited.length + added.length === 0) return result;
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH || undefined });
  try {
    const context = await browser.newContext({ reducedMotion: "reduce" });
    await context.route(/^https?:/, serveOnce());
    const pictureAll = async (stories, into) => {
      await eachOf(stories, async (story) => {
        const shots = [];
        for (const screen of screens) {
          const shot = {
            screen: screen.name,
            before: before.has(story) ? await picture(context, before.get(story), screen) : undefined,
            after: await picture(context, after.get(story), screen),
          };
          if (shot.before && alike(shot.before, shot.after)) continue;
          trim(shot);
          // Most components are as wide on a phone, and one picture says it.
          if (!shots.some((other) => alike(other.before, shot.before) && alike(other.after, shot.after))) shots.push(shot);
        }
        if (shots.length > 0) into.push({ story, shots: save(story, shots, images) });
      });
      into.sort((a, b) => a.story.localeCompare(b.story));
    };
    await pictureAll(edited, result.changed);
    await pictureAll(added, result.added);
  } finally {
    await browser.close();
  }
  return result;
}

function readStories(dir) {
  const stories = new Map();
  for (const entry of readdirSync(dir, { recursive: true })) {
    if (!entry.endsWith(".html")) continue;
    // The side menu says when the site was built, which is not part of its look.
    const html = readFileSync(join(dir, entry), "utf8").replace(/\d{4}-\d\d-\d\d \d\d:\d\d/g, "2026-01-01 00:00");
    stories.set(entry.split(sep).join("/").replace(/\.html$/, ""), html);
  }
  return stories;
}

// Fetches each script once for every story of both sides, so they are styled by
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

// Both sides were drawn by one browser on one machine, so no pixel is let off.
const alike = (a, b) => a === b || (!!a && !!b && a.width === b.width && a.height === b.height && a.data.equals(b.data));

// Cuts the empty page from around the component, alike on both sides so that
// they line up.
function trim(shot) {
  const boxes = [shot.before, shot.after].filter(Boolean).map(contents);
  const left = Math.min(...boxes.map((box) => box.left));
  const top = Math.min(...boxes.map((box) => box.top));
  const right = Math.max(...boxes.map((box) => box.right));
  const bottom = Math.max(...boxes.map((box) => box.bottom));
  for (const side of ["before", "after"]) {
    const png = shot[side];
    if (!png) continue;
    const x = Math.max(0, left - margin);
    const y = Math.max(0, top - margin);
    const part = new PNG({
      width: Math.max(1, Math.min(png.width, right + margin) - x),
      height: Math.max(1, Math.min(png.height, bottom + margin) - y),
    });
    PNG.bitblt(png, part, x, y, part.width, part.height, 0, 0);
    shot[side] = part;
  }
}

// The box around every pixel unlike the last one, which is the empty page's.
function contents({ width, height, data }) {
  const empty = data.readUInt32LE(data.length - 4);
  const box = { left: width, top: height, right: 0, bottom: 0 };
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      if (data.readUInt32LE((y * width + x) * 4) === empty) continue;
      box.left = Math.min(box.left, x);
      box.right = Math.max(box.right, x + 1);
      box.top = Math.min(box.top, y);
      box.bottom = y + 1;
    }
  }
  return box.right > 0 ? box : { left: 0, top: 0, right: width, bottom: height };
}

// Writes the pictures, and returns the files' names and widths.
function save(story, shots, images) {
  return shots.map(({ screen, before, after }) => {
    const write = (side, png) => {
      if (!png) return undefined;
      const file = `${story.replaceAll("/", "--")}.${screen}.${side}.png`;
      writeFileSync(join(images, file), PNG.sync.write(png));
      return { file: `img/${file}`, width: png.width };
    };
    return { screen, before: write("before", before), after: write("after", after) };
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

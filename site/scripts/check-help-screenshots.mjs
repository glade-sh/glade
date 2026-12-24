#!/usr/bin/env node
import { readdir, readFile, stat } from "node:fs/promises";
import { resolve } from "node:path";

const siteRoot = resolve(new URL("..", import.meta.url).pathname);
const screenshotRoot = resolve(siteRoot, "docs-src/public/help/screenshots");
const docsRoot = resolve(siteRoot, "docs-src");
const captureReadmePath = resolve(siteRoot, "HELP_SCREENSHOT_CAPTURE.md");
const minWidth = 900;
const minHeight = 500;
const maxWidth = 2200;
const maxHeight = 1500;

const required = [
  "run-one-apex-test-02-codelens.png",
  "run-one-apex-test-03-test-explorer.png",
  "debug-apex-vscode-01-breakpoint.png",
  "debug-apex-vscode-02-debug-toolbar.png",
  "debug-apex-vscode-03-variables.png",
  "anonymous-apex-scratch-01-buffer.png",
  "anonymous-apex-scratch-02-run.png",
  "local-data-environments-01-sidebar.png"
];

const articleNames = [
  "guide/editor.md",
  "guide/playground.md",
  "guide/workflows/local-data.md"
];

const articleText = (await Promise.all(articleNames.map(async (name) => {
  return readFile(resolve(docsRoot, name), "utf8");
}))).join("\n");
const captureReadme = await readFile(captureReadmePath, "utf8");

const pngFiles = new Set((await readdir(screenshotRoot)).filter((name) => name.endsWith(".png")));

for (const name of required) {
  if (!pngFiles.has(name)) {
    throw new Error(`missing required screenshot: ${name}`);
  }
  const filePath = resolve(screenshotRoot, name);
  const info = await stat(filePath);
  if (info.size < 20_000) {
    throw new Error(`screenshot is too small to be real UI evidence: ${name}`);
  }
  const dimensions = await pngDimensions(filePath);
  if (dimensions.width < minWidth || dimensions.height < minHeight) {
    throw new Error(`screenshot is too small: ${name} ${dimensions.width}x${dimensions.height}`);
  }
  if (dimensions.width > maxWidth || dimensions.height > maxHeight) {
    throw new Error(`screenshot is too large for the docs lane: ${name} ${dimensions.width}x${dimensions.height}`);
  }
  const refs = articleText.match(new RegExp(`/help/screenshots/${name.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}`, "g")) || [];
  if (refs.length !== 1) {
    throw new Error(`screenshot must be referenced exactly once: ${name} refs=${refs.length}`);
  }
  if (!captureReadme.includes(`### ${name}`)) {
    throw new Error(`missing capture recipe for screenshot: ${name}`);
  }
}

const extra = [...pngFiles].filter((name) => !required.includes(name));
if (extra.length) {
  throw new Error(`unexpected screenshot file(s): ${extra.join(", ")}`);
}

console.log(`checked ${required.length} help screenshots; target range ${minWidth}x${minHeight} to ${maxWidth}x${maxHeight}`);

async function pngDimensions(filePath) {
  const handle = await readFile(filePath);
  const signature = handle.subarray(0, 8).toString("hex");
  if (signature !== "89504e470d0a1a0a") {
    throw new Error(`not a PNG file: ${filePath}`);
  }
  const chunkType = handle.subarray(12, 16).toString("ascii");
  if (chunkType !== "IHDR") {
    throw new Error(`missing PNG IHDR chunk: ${filePath}`);
  }
  return {
    width: handle.readUInt32BE(16),
    height: handle.readUInt32BE(20)
  };
}

// Records the npm paths that contributed to the browser assets embedded by Go.
import { createHash } from "node:crypto";
import { readFileSync, writeFileSync } from "node:fs";
import { relative } from "node:path";
import type { Plugin } from "vite";

function sha256(bytes: string | Uint8Array) {
  return createHash("sha256").update(bytes).digest("hex");
}

export function bundleLicenseInventory(): Plugin {
  return {
    name: "glade-bundle-license-inventory",
    apply: "build",
    writeBundle(_options, outputs) {
      // Tailwind emits CSS in a Vite plugin, outside the JS module graph.
      const packages = new Set(["node_modules/tailwindcss"]);
      const assets: Record<string, string> = {};
      for (const [file, output] of Object.entries(outputs).sort()) {
        assets[file] = sha256(output.type === "chunk" ? output.code : output.source);
        if (output.type !== "chunk") continue;
        for (const [id, module] of Object.entries(output.modules)) {
          if (module.renderedLength === 0) continue;
          if (id.includes("vite/modulepreload-polyfill")) {
            packages.add("node_modules/vite");
          }
          const match = relative(import.meta.dirname, id)
            .replaceAll("\\", "/")
            .match(/^(node_modules\/(?:.*\/node_modules\/)?(?:@[^/]+\/)?[^/]+)\//);
          if (match) packages.add(match[1]);
        }
      }
      // Write beside the configuration. The inventory is a release input.
      const lock = readFileSync(new URL("./package-lock.json", import.meta.url));
      const evidence = { lockSHA256: sha256(lock), packages: [...packages].sort(), assets };
      writeFileSync(new URL("./bundle-license-inventory.json", import.meta.url), JSON.stringify(evidence, null, 2) + "\n");
    },
  };
}

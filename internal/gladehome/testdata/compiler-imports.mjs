// Read static imports and re-exports without executing the compiler or loading npm packages.
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { SourceTextModule } from "node:vm";

const root = new URL("../../../", import.meta.url);
const visited = new Set();

function visit(url) {
  const name = path.relative(fileURLToPath(root), fileURLToPath(url));
  if (visited.has(name)) return;
  visited.add(name);
  const module = new SourceTextModule(readFileSync(url, "utf8"), { identifier: url.href });
  for (const specifier of module.dependencySpecifiers) {
    if (specifier.startsWith("./") || specifier.startsWith("../")) {
      visit(new URL(specifier, url));
    }
  }
}

visit(new URL("third_party/lwc/compile.mjs", root));
process.stdout.write(JSON.stringify([...visited].sort()));

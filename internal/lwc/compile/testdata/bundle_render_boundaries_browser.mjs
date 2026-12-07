// Bundle render-boundaries browser replay: mounts one compiled probe per row
// on the local shell served by the Go test and returns the same DOM facts the
// native rendered-page capture recorded (org.tsv columns).
//
// stdin: {"url":..., "rows":[{"id":"rtGcb61","kind":"gcb"},...],
//         "playwrightModule":..., "executablePath":...}
// stdout: {"values":{"<id>":{...fact...}},"errors":{"<id>":"message"}}
import fs from "node:fs";
import { createRequire } from "node:module";

const config = JSON.parse(fs.readFileSync(0, "utf8"));
const { chromium } = createRequire(import.meta.url)(config.playwrightModule);
const browser = await chromium.launch({ headless: true, executablePath: config.executablePath || undefined });
const values = {};
const errors = {};
async function diagnostics(page) {
  try {
    return { title: await page.title(), body: (await page.content()).slice(0, 600) };
  } catch (_) {
    return {};
  }
}
for (const row of config.rows ?? []) {
  const page = await browser.newPage();
  try {
    await page.goto(row.url, { waitUntil: "load" });
    await page.waitForFunction((probe) => {
      function find(root, pred) {
        const el = pred(root);
        if (el) return el;
        for (const node of root.querySelectorAll("*")) {
          if (node.shadowRoot) {
            const hit = find(node.shadowRoot, pred);
            if (hit) return hit;
          }
        }
        return null;
      }
      if (probe.startsWith("rtCss")) return Boolean(find(document.body, (r) => r.querySelector("p.sample")));
      if (probe.startsWith("rtGcb")) return Boolean(find(document.body, (r) => r.querySelector('p[data-name="object"]')));
      const ready = (fact) => {
        const el = find(document.body, (r) => r.querySelector('pre[data-fact="' + fact + '"]'));
        return Boolean(el) && el.textContent.trim() !== "pending";
      };
      if (probe.startsWith("rtHs")) return ready("observed");
      if (probe.startsWith("rtSp")) return ready("module") && ready("result");
      return true;
    }, row.id, { timeout: 15000 });
    if (row.id.startsWith("rtCss")) {
      const host = await page.evaluate(() => {
        function find(root, pred) {
          const el = pred(root);
          if (el) return el;
          for (const node of root.querySelectorAll("*")) {
            if (node.shadowRoot) {
              const hit = find(node.shadowRoot, pred);
              if (hit) return hit;
            }
          }
          return null;
        }
        const sample = find(document.body, (r) => r.querySelector("p.sample"));
        const hostEl = document.querySelector("main > *");
        return {
          classSample: sample ? sample.className : "",
          hostClass: hostEl ? hostEl.className : ""
        };
      });
      values[row.id] = host;
    } else if (row.id.startsWith("rtGcb")) {
      values[row.id] = await page.evaluate(() => {
        function find(root, pred) {
          const el = pred(root);
          if (el) return el;
          for (const node of root.querySelectorAll("*")) {
            if (node.shadowRoot) {
              const hit = find(node.shadowRoot, pred);
              if (hit) return hit;
            }
          }
          return null;
        }
        const pick = (name) => {
          const el = find(document.body, (r) => r.querySelector('p[data-name="' + name + '"]'));
          return el ? el.className : "";
        };
        return { classString: pick("string"), classArray: pick("array"), classObject: pick("object") };
      });
    } else if (row.id.startsWith("rtHs")) {
      values[row.id] = await page.evaluate(() => {
        function find(root, pred) {
          const el = pred(root);
          if (el) return el;
          for (const node of root.querySelectorAll("*")) {
            if (node.shadowRoot) {
              const hit = find(node.shadowRoot, pred);
              if (hit) return hit;
            }
          }
          return null;
        }
        const el = find(document.body, (r) => r.querySelector('pre[data-fact="observed"]'));
        return { observed: el ? el.textContent.trim() : "" };
      });
    } else if (row.id.startsWith("rtSp")) {
      values[row.id] = await page.evaluate(() => {
        function find(root, pred) {
          const el = pred(root);
          if (el) return el;
          for (const node of root.querySelectorAll("*")) {
            if (node.shadowRoot) {
              const hit = find(node.shadowRoot, pred);
              if (hit) return hit;
            }
          }
          return null;
        }
        const pick = (fact) => {
          const el = find(document.body, (r) => r.querySelector('pre[data-fact="' + fact + '"]'));
          return el ? el.textContent.trim() : "";
        };
        return { result: pick("result"), module: pick("module") };
      });
    } else {
      errors[row.id] = "unknown probe kind";
    }
  } catch (e) {
    const extra = await diagnostics(page);
    errors[row.id] = String(e && e.message ? e.message : e).split("\n")[0] + " :: " + JSON.stringify(extra);
  } finally {
    await page.close();
  }
}
await browser.close();
process.stdout.write(JSON.stringify({ values, errors }));

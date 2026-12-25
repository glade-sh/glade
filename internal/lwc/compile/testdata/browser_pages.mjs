// Give every page a browser context of its own. Pages of one context are tabs
// of one window: Chromium draws only the tab in front, and a click or a wait
// for a frame in the others takes about a second.
// Each page load leaves 70 to 140 MB of shared memory files behind, which
// Chromium frees when the context closes, or only much later. L21 loads its page
// for hundreds of rows, reached 18 GB, and a full disk ends the browser: it
// closes the context after every row. The other drivers close it at the end.

// Page count for local browser drivers whose rows are independent. Each page
// is one LWC app boot, so hosts can bound it:
//   GLADE_LWC_BROWSER_PAGES        pages per API pass, set explicitly
//   GLADE_LWC_BROWSER_CONCURRENCY  set on memory-tight hosts; keeps the legacy count
// Without either, the driver uses its wide default.
export function pageCount(legacy, wide, rows, env = process.env) {
  const explicit = env.GLADE_LWC_BROWSER_PAGES;
  let count;
  if (explicit !== undefined && explicit !== "") {
    count = Number(explicit);
    if (!Number.isInteger(count) || count < 1) {
      throw new Error("GLADE_LWC_BROWSER_PAGES must be a positive integer: " + explicit);
    }
  } else if (env.GLADE_LWC_BROWSER_CONCURRENCY !== undefined && env.GLADE_LWC_BROWSER_CONCURRENCY !== "") {
    count = legacy;
  } else {
    count = wide;
  }
  return Math.min(count, rows);
}

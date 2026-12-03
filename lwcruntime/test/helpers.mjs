import fs from "node:fs";
import http from "node:http";
import os from "node:os";
import path from "node:path";
import { spawn, spawnSync } from "node:child_process";
import { after } from "node:test";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
export const repoRoot = path.resolve(__dirname, "../..");
const wireAdapterPath = path.join(repoRoot, "lwcruntime/src/shims/wire-adapter.mjs");
const ldsCachePath = path.join(repoRoot, "lwcruntime/src/shims/lds-cache.mjs");
const sldsLoaderPath = path.join(repoRoot, "lwcruntime/src/slds/slds-loader.mjs");
const sldsRootPath = path.join(repoRoot, "lwcruntime/src/slds");
const diagnosticsPath = path.join(repoRoot, "lwcruntime/src/shell/diagnostics.mjs");
const lwcToolchainNodeModules = path.join(process.env.GLADE_LWC_TOOLCHAIN_DIR || path.join(repoRoot, "third_party/lwc"), "node_modules");
export const defaultSLDSHref = "/lightning/runtime/slds/design-system-2/dist/css/bundled/slds2.cosmos.css";

export const salesforceImportMap = {
  "@glade/shell/diagnostics": "/lightning/runtime/shell/diagnostics.js",
  "@glade/slds": "/lightning/runtime/slds/slds-loader.js",
  "@salesforce/apex": "/lightning/shims/core/apex.js",
  "@salesforce/apex/": "/lightning/shims/apex/",
  "@salesforce/label/": "/lightning/shims/label/",
  "@salesforce/schema/": "/lightning/shims/schema/",
  "@salesforce/resourceUrl/": "/lightning/shims/resourceUrl/",
  "lightning/uiLayoutApi": "/lightning/shims/lightning/uiLayoutApi.js",
  "lightning/uiListApi": "/lightning/shims/lightning/uiListApi.js",
  "lightning/uiObjectInfoApi": "/lightning/shims/lightning/uiObjectInfoApi.js",
  "lightning/uiRelatedListApi": "/lightning/shims/lightning/uiRelatedListApi.js",
  "lightning/uiRecordApi": "/lightning/shims/lightning/uiRecordApi.js",
};

export function requireLWCToolchain(t) {
  if (fs.existsSync(lwcToolchainNodeModules)) {
    return true;
  }
  t.skip("run npm install in third_party/lwc");
  return false;
}

export function testTempDir(t, prefix) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), prefix));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

export function compileFixture(fixtureRel, outDir) {
  const fixture = path.join(repoRoot, fixtureRel);
  const lwcMetaFiles = walkFiles(fixture, ".js-meta.xml");
  const lwcApiVersions = {};
  for (const rel of lwcMetaFiles) {
    const source = fs.readFileSync(path.join(fixture, rel), "utf8");
    const match = source.match(/<apiVersion>\s*([0-9]+)(?:\.[0-9]+)?\s*<\/apiVersion>/);
    if (!match) {
      throw new Error(`missing component API version: ${rel}`);
    }
    lwcApiVersions[path.dirname(rel).split(path.sep).join("/")] = Number(match[1]);
  }
  const config = JSON.stringify({
    projectRoot: fixture,
    outDir,
    namespace: "c",
    lwcFiles: walkFiles(fixture, ".js"),
    lwcHtmlFiles: walkFiles(fixture, ".html"),
    lwcMetaFiles,
    lwcApiVersions,
  });
  const result = spawnSync("node", ["compile.mjs"], {
    cwd: path.join(repoRoot, "third_party/lwc"),
    input: config,
    encoding: "utf8",
  });
  if (result.status !== 0) {
    throw new Error(result.stderr || result.stdout || "compile failed");
  }
  return JSON.parse(result.stdout);
}

function walkFiles(root, suffix) {
  const out = [];
  const stack = [root];
  while (stack.length) {
    const dir = stack.pop();
    for (const name of fs.readdirSync(dir)) {
      const full = path.join(dir, name);
      const stat = fs.statSync(full);
      if (stat.isDirectory()) {
        stack.push(full);
        continue;
      }
      if (name.endsWith(suffix) && full.includes(`${path.sep}lwc${path.sep}`)) {
        out.push(path.relative(root, full));
      }
    }
  }
  return out;
}

function apexShimJS(className, methodName) {
  return `import { createApexWireAdapter } from "/lightning/shims/core/wire-adapter.js";
export default createApexWireAdapter(${JSON.stringify(className)}, ${JSON.stringify(methodName)});`;
}

function schemaShimJS(objectName, fieldName) {
  const token = `${objectName}.${fieldName}`;
  return `const token = {
  fieldApiName: ${JSON.stringify(fieldName)},
  objectApiName: ${JSON.stringify(objectName)},
  toString() { return ${JSON.stringify(token)}; },
};
export default token;`;
}

function uiRecordApiJS() {
  return `import { createFetchWireAdapter, createGetRecordWireAdapter } from "/lightning/shims/core/wire-adapter.js";
import {
  getRecordNotifyChange,
  notifyRecordUpdateAvailable,
  refreshApex,
} from "/lightning/shims/core/lds-cache.mjs";
export { getRecordNotifyChange, notifyRecordUpdateAvailable, refreshApex };
export const getRecord = createGetRecordWireAdapter();
export const getRecordCreateDefaults = createFetchWireAdapter("/lightning/wire/getRecordCreateDefaults", (config) => ({
  objectApiName: objectApiName(config && config.objectApiName),
  recordTypeId: config && config.recordTypeId,
  optionalFields: normalizeFields(config && config.optionalFields),
  formFactor: config && config.formFactor
}));
function objectApiName(value) {
  if (value && typeof value === "object" && value.objectApiName) {
    return value.objectApiName;
  }
  return value;
}
function normalizeFields(fields) {
  return (fields || []).map((field) => {
    if (field && typeof field === "object") {
      return field.objectApiName && field.fieldApiName ? field.objectApiName + "." + field.fieldApiName : field.fieldApiName;
    }
    return String(field);
  });
}
export function generateRecordInputForCreate(record, objectInfo) {
  const fields = recordFields(record, objectInfo, "createable");
  delete fields.Id;
  return {
    apiName: record && (record.apiName || record.objectApiName),
    fields
  };
}
export function generateRecordInputForUpdate(record, objectInfo) {
  const fields = recordFields(record, objectInfo, "updateable");
  const id = record && (record.id || record.recordId || fieldValue(record.fields && record.fields.Id));
  if (id !== undefined && id !== null) {
    fields.Id = id;
  }
  return { fields };
}
export function createRecordInputFilteredByEditedFields(recordInput, originalRecord) {
  const sourceFields = recordInput && recordInput.fields || {};
  const out = {};
  for (const [name, value] of Object.entries(sourceFields)) {
    if (name === "Id") {
      out[name] = value;
      continue;
    }
    const original = originalRecord && originalRecord.fields && originalRecord.fields[name];
    if (!sameValue(value, fieldValue(original))) {
      out[name] = value;
    }
  }
  return Object.assign({}, recordInput || {}, { fields: out });
}
function recordFields(record, objectInfo, accessProperty) {
  const fields = {};
  const source = record && record.fields || {};
  for (const [name, wrapped] of Object.entries(source)) {
    if (name === "Id" && accessProperty === "createable") {
      continue;
    }
    if (!fieldAllows(objectInfo, name, accessProperty)) {
      continue;
    }
    const value = fieldValue(wrapped);
    if (!recordInputValueSupported(value)) {
      continue;
    }
    fields[name] = value;
  }
  return fields;
}
function fieldAllows(objectInfo, name, accessProperty) {
  const fields = objectInfo && objectInfo.fields || {};
  const field = fields[name];
  if (!field) {
    return true;
  }
  return field[accessProperty] !== false;
}
function fieldValue(value) {
  if (value && typeof value === "object" && Object.prototype.hasOwnProperty.call(value, "value")) {
    return value.value;
  }
  return value;
}
function sameValue(left, right) {
  return JSON.stringify(left) === JSON.stringify(right);
}
function recordInputValueSupported(value) {
  return value === null || value === undefined || typeof value !== "object" || Array.isArray(value);
}
`;
}

function uiLayoutApiJS() {
  return `import { createFetchWireAdapter } from "/lightning/shims/core/wire-adapter.js";
export const getLayout = createFetchWireAdapter("/lightning/wire/getLayout", (config) => ({
  objectApiName: objectApiName(config && config.objectApiName),
  recordTypeId: config && config.recordTypeId,
  layoutType: config && config.layoutType,
  mode: config && config.mode,
  formFactor: config && config.formFactor
}));
function objectApiName(value) {
  if (value && typeof value === "object" && value.objectApiName) {
    return value.objectApiName;
  }
  return value;
}
`;
}

function uiListApiJS() {
  return `export const getListUi = class GetListUiUnsupportedAdapter {
  constructor(dataCallback) {
    this.dataCallback = dataCallback;
  }
  connect() {}
  disconnect() {}
  update() {
    this.dataCallback({
      data: undefined,
      error: {
        code: "GLADELWC050",
        message: "GLADELWC050 getListUi unsupported locally; use getRelatedListRecords or local SOQL-backed Apex"
      }
    });
  }
};
`;
}

function uiObjectInfoApiJS() {
  return `import { createFetchWireAdapter } from "/lightning/shims/core/wire-adapter.js";
export const getObjectInfo = createFetchWireAdapter("/lightning/wire/getObjectInfo", (config) => {
  const apiName = objectApiName(config && config.objectApiName);
  return apiName ? { objectApiName: apiName } : null;
});
export const getObjectInfos = createFetchWireAdapter("/lightning/wire/getObjectInfos", (config) => {
  const objectApiNames = (config && config.objectApiNames || []).map(objectApiName).filter(Boolean);
  return objectApiNames.length ? { objectApiNames } : null;
});
export const getPicklistValues = createFetchWireAdapter("/lightning/wire/getPicklistValues", (config) => {
  const apiName = objectApiName(config && config.objectApiName);
  const fieldName = fieldApiName(config && config.fieldApiName);
  if (!fieldName || !(config && config.recordTypeId) || (!apiName && !fieldName.includes("."))) {
    return null;
  }
  return compactBody({
    objectApiName: apiName,
    fieldApiName: fieldName,
    recordTypeId: config && config.recordTypeId
  });
});
export const getPicklistValuesByRecordType = createFetchWireAdapter("/lightning/wire/getPicklistValuesByRecordType", (config) => {
  const apiName = objectApiName(config && config.objectApiName);
  if (!apiName || !(config && config.recordTypeId)) {
    return null;
  }
  return {
    objectApiName: apiName,
    recordTypeId: config && config.recordTypeId
  };
});
function objectApiName(value) {
  if (value && typeof value === "object" && value.objectApiName) {
    return value.objectApiName;
  }
  return value;
}
function fieldApiName(value) {
  if (value && typeof value === "object") {
    if (value.fieldApiName && value.objectApiName) {
      return value.objectApiName + "." + value.fieldApiName;
    }
    return value.fieldApiName || "";
  }
  return value || "";
}
function compactBody(body) {
  const out = {};
  for (const [key, value] of Object.entries(body)) {
    if (value !== undefined) {
      out[key] = value;
    }
  }
  return out;
}
`;
}

function uiRelatedListApiJS() {
  return `import { createFetchWireAdapter } from "/lightning/shims/core/wire-adapter.js";
export const getRelatedListRecords = createFetchWireAdapter("/lightning/wire/getRelatedListRecords", (config) => {
  if (!(config && config.parentRecordId) || !config.relatedListId) {
    return null;
  }
  return compactBody({
    parentRecordId: config && config.parentRecordId,
    relatedListId: config && config.relatedListId,
    fields: normalizeFields(config && config.fields),
    optionalFields: normalizeFields(config && config.optionalFields),
    sortBy: normalizeFields(config && config.sortBy),
    pageSize: config && config.pageSize,
    pageToken: config && config.pageToken
  });
});
function normalizeFields(fields) {
  return (fields || []).map((field) => {
    if (field && typeof field === "object") {
      return field.objectApiName && field.fieldApiName ? field.objectApiName + "." + field.fieldApiName : field.fieldApiName;
    }
    return String(field);
  });
}
function compactBody(body) {
  const out = {};
  for (const [key, value] of Object.entries(body)) {
    if (value !== undefined) {
      out[key] = value;
    }
  }
  return out;
}
`;
}

function handleWireRequest(url, req, res, wireHandlers) {
  let body = "";
  req.on("data", (chunk) => {
    body += chunk;
  });
  req.on("end", () => {
    const payload = body ? JSON.parse(body) : {};
    const handler = wireHandlers[url.pathname];
    const result = handler ? handler(payload) : { error: { message: "unknown wire endpoint" } };
    res.writeHead(200, { "Content-Type": "application/json; charset=utf-8" });
    res.end(JSON.stringify(result));
  });
}

function handleShimRequest(url, res, shimConfig) {
  const pathname = url.pathname;
  if (pathname === "/lightning/shims/core/wire-adapter.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(fs.readFileSync(wireAdapterPath));
    return true;
  }
  if (pathname === "/lightning/shims/core/lds-cache.mjs" || pathname === "/lightning/shims/core/lds-cache.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(fs.readFileSync(ldsCachePath));
    return true;
  }
  if (pathname === "/lightning/shims/core/apex.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end('export { refreshApex } from "/lightning/shims/core/lds-cache.mjs";\n');
    return true;
  }
  if (pathname === "/lightning/runtime/slds/slds-loader.js" || pathname === "/lightning/runtime/slds/slds-loader.mjs") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(fs.readFileSync(sldsLoaderPath));
    return true;
  }
  if (pathname === "/lightning/runtime/shell/diagnostics.js" || pathname === "/lightning/runtime/shell/diagnostics.mjs") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(fs.readFileSync(diagnosticsPath));
    return true;
  }
  if (pathname.startsWith("/lightning/runtime/slds/")) {
    const rel = pathname.slice("/lightning/runtime/slds/".length);
    const filePath = path.normalize(path.join(sldsRootPath, rel));
    if (!filePath.startsWith(sldsRootPath + path.sep) || !fs.existsSync(filePath) || fs.statSync(filePath).isDirectory()) {
      return false;
    }
    res.writeHead(200, { "Content-Type": contentTypeForPath(filePath) });
    res.end(fs.readFileSync(filePath));
    return true;
  }
  if (pathname === "/lightning/shims/lightning/uiRecordApi.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(uiRecordApiJS());
    return true;
  }
  if (pathname === "/lightning/shims/lightning/uiLayoutApi.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(uiLayoutApiJS());
    return true;
  }
  if (pathname === "/lightning/shims/lightning/uiListApi.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(uiListApiJS());
    return true;
  }
  if (pathname === "/lightning/shims/lightning/uiObjectInfoApi.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(uiObjectInfoApiJS());
    return true;
  }
  if (pathname === "/lightning/shims/lightning/uiRelatedListApi.js") {
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(uiRelatedListApiJS());
    return true;
  }
  if (pathname.startsWith("/lightning/shims/apex/")) {
    const token = pathname.slice("/lightning/shims/apex/".length).replace(/\.js$/, "");
    const dot = token.lastIndexOf(".");
    const className = token.slice(0, dot);
    const methodName = token.slice(dot + 1);
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(apexShimJS(className, methodName));
    return true;
  }
  if (pathname.startsWith("/lightning/shims/schema/")) {
    const token = pathname.slice("/lightning/shims/schema/".length).replace(/\.js$/, "");
    const dot = token.lastIndexOf(".");
    const objectName = token.slice(0, dot);
    const fieldName = token.slice(dot + 1);
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(schemaShimJS(objectName, fieldName));
    return true;
  }
  if (pathname.startsWith("/lightning/shims/label/")) {
    const token = pathname.slice("/lightning/shims/label/".length).replace(/\.js$/, "");
    const value = shimConfig.labels?.[token] ?? token;
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(`export default ${JSON.stringify(value)};\n`);
    return true;
  }
  if (pathname.startsWith("/lightning/shims/resourceUrl/")) {
    const token = pathname.slice("/lightning/shims/resourceUrl/".length).replace(/\.js$/, "");
    const value = shimConfig.resources?.[token] ?? `/resource/${token}`;
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(`export default ${JSON.stringify(value)};\n`);
    return true;
  }
  return false;
}

function contentTypeForPath(filePath) {
  if (filePath.endsWith(".css")) {
    return "text/css; charset=utf-8";
  }
  if (filePath.endsWith(".svg")) {
    return "image/svg+xml; charset=utf-8";
  }
  if (filePath.endsWith(".png")) {
    return "image/png";
  }
  if (filePath.endsWith(".jpg") || filePath.endsWith(".jpeg")) {
    return "image/jpeg";
  }
  if (filePath.endsWith(".json")) {
    return "application/json; charset=utf-8";
  }
  return "application/octet-stream";
}

export function startLightningServer({
  compiledDir,
  gladeOutJS,
  pages = {},
  wireHandlers = {},
  shimConfig = {},
  port = 0,
}) {
  const vendorRoot = lwcToolchainNodeModules;
  const htmlPages = { ...pages };
  const server = http.createServer((req, res) => {
    const url = new URL(req.url, "http://localhost");
    if (url.pathname.startsWith("/lightning/wire/") && req.method === "POST") {
      handleWireRequest(url, req, res, wireHandlers);
      return;
    }
    if (handleShimRequest(url, res, shimConfig)) {
      return;
    }
    let filePath = "";
    if (url.pathname === "/lightning/glade.out.js") {
      filePath = gladeOutJS;
    } else if (url.pathname === "/lightning/vendor/lwc.js") {
      filePath = path.join(vendorRoot, "@lwc/engine-dom/dist/index.js");
    } else if (url.pathname === "/lightning/vendor/synthetic-shadow.js") {
      filePath = path.join(vendorRoot, "@lwc/synthetic-shadow/dist/index.js");
    } else if (url.pathname.startsWith("/lightning/modules/")) {
      const rel = url.pathname.slice("/lightning/modules/".length);
      filePath = path.join(compiledDir, rel);
    } else if (url.pathname === "/test.html" || htmlPages[url.pathname]) {
      const html = htmlPages[url.pathname] || "<!DOCTYPE html><html><head></head><body></body></html>";
      res.writeHead(200, { "Content-Type": "text/html; charset=utf-8" });
      res.end(html);
      return;
    } else {
      res.writeHead(404);
      res.end("not found");
      return;
    }
    if (!fs.existsSync(filePath)) {
      res.writeHead(404);
      res.end("missing " + filePath);
      return;
    }
    res.writeHead(200, { "Content-Type": "application/javascript; charset=utf-8" });
    res.end(fs.readFileSync(filePath));
  });
  return new Promise((resolve) => {
    server.listen(port, "127.0.0.1", () => {
      const { port } = server.address();
      const handle = {
        port,
        baseURL: `http://127.0.0.1:${port}`,
        pages: htmlPages,
        close: () => new Promise((r) => server.close(() => r())),
      };
      resolve(handle);
    });
  });
}

function lightningStubJS() {
  return `(function(){` +
    `function n(v){return String(v||"").trim().toLowerCase();}` +
    `function c(){var el=document.getElementById("glade-lightning-config");if(!el){return {outApps:[],manifest:{modules:{}}};}try{return JSON.parse(el.textContent||"{}");}catch(_e){return {outApps:[],manifest:{modules:{}}};}}` +
    `function m(cfg){return cfg&&cfg.manifest&&cfg.manifest.modules||{};}` +
    `function e(cb,msg){if(typeof cb==="function"){cb(null,"ERROR",msg);}}` +
    `function d(code,msg,q){return code+" "+msg+": "+q;}` +
    `window.__gladeLightningPending=window.__gladeLightningPending||[];` +
    `window.$Lightning=window.$Lightning||{` +
    `use:function(a,cb){var cfg=c();var apps=(cfg.outApps||[]).map(n);if(apps.indexOf(n(a))===-1){console.error("[glade] Lightning Out app not found",a);e(cb,d("GLADELWC080","Lightning Out app missing",a));return;}window.__gladeLightningPending.push(["use",a,cb]);},` +
    `createComponent:function(q,p,l,cb){var cfg=c();if(n(q).indexOf("lightning:")===0){e(cb,d("GLADELWC082","Lightning Out service unsupported in Visualforce host",q));return;}if(!m(cfg)[n(q)]){console.error("[glade] Lightning component not found",q);e(cb,d("GLADELWC081","Lightning Out dependency missing",q));return;}window.__gladeLightningPending.push(["create",q,p,l,cb]);}` +
    `};` +
    `})();`;
}

function localLWCImportMap(config, origin) {
  const imports = {};
  const modules = config?.manifest?.modules || {};
  for (const entry of Object.values(modules)) {
    const url = entry?.url || "";
    const prefix = "/lightning/modules/";
    if (!url.startsWith(prefix)) {
      continue;
    }
    const parts = url.slice(prefix.length).split("/");
    if (parts.length < 3) {
      continue;
    }
    const moduleNS = parts[0];
    const component = parts[parts.length - 2];
    const absolute = `${origin}${url}`;
    imports[`${moduleNS}/${component}`] = absolute;
    if (moduleNS !== "c") {
      imports[`c/${component}`] = absolute;
    }
  }
  return imports;
}

export function harnessHTML(baseURL, config, moduleScript) {
  const origin = baseURL || "http://localhost";
  const imports = {
    lwc: `${origin}/lightning/vendor/lwc.js`,
    "@lwc/synthetic-shadow": `${origin}/lightning/vendor/synthetic-shadow.js`,
  };
  for (const [key, value] of Object.entries(salesforceImportMap)) {
    imports[key] = `${origin}${value}`;
  }
  for (const [key, value] of Object.entries(localLWCImportMap(config, origin))) {
    imports[key] = value;
  }
  return `<!DOCTYPE html>
<html>
<head>
  <script>window.process = { env: { NODE_ENV: "production" } };</script>
  <script type="importmap">${JSON.stringify({ imports })}</script>
  <script type="application/json" id="glade-lightning-config">${JSON.stringify(config)}</script>
  <script>${lightningStubJS()}</script>
</head>
<body>
  <div id="host"></div>
  <script type="module">${moduleScript}</script>
</body>
</html>`;
}

// All helpers in this test process use the same source tree. Keep only the
// executable shared; each server still owns its temporary state and cleanup.
let devServerBuild;
after(() => {
  if (devServerBuild?.dir) {
    fs.rmSync(devServerBuild.dir, { recursive: true, force: true });
  }
});

function buildDevServerBinary(t) {
  if (devServerBuild) {
    return devServerBuild.binary;
  }
  const configuredBinary = process.env.GLADE_LWCRUNTIME_TEST_BINARY;
  if (configuredBinary) {
    const binary = path.resolve(repoRoot, configuredBinary);
    if (!fs.existsSync(binary)) {
      t.skip(`configured runtime test binary is missing: ${path.relative(repoRoot, binary)}`);
      return null;
    }
    devServerBuild = { dir: null, binary };
    return binary;
  }
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "glade-browser-binary-"));
  const binary = path.join(dir, process.platform === "win32" ? "glade.exe" : "glade");
  try {
    const build = spawnSync("go", ["build", "-o", binary, "./cmd/glade"], {
      cwd: repoRoot,
      encoding: "utf8",
    });
    if (build.status !== 0) {
      t.skip(`cannot build local glade binary: ${buildFailureSummary(build.stderr || build.stdout)}`);
      return null;
    }
    devServerBuild = { dir, binary };
    return binary;
  } finally {
    if (!devServerBuild) {
      fs.rmSync(dir, { recursive: true, force: true });
    }
  }
}

export async function startVisualforceDevServer(t, { projectRel, pagePath = "/apex/MultiWidgetHost" } = {}) {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "glade-vf-server-"));
  let child;
  let closing;
  const close = () => closing ??= (async () => {
    try {
      await stopProcess(child);
    } finally {
      fs.rmSync(tmpDir, { recursive: true, force: true });
    }
  })();
  t.after(close);
  const binary = buildDevServerBinary(t);
  if (!binary) {
    return null;
  }

  const readyFile = path.join(tmpDir, "ready.json");
  const projectRoot = path.join(tmpDir, "project");
  fs.cpSync(path.join(repoRoot, projectRel || "."), projectRoot, { recursive: true });
  // Use the same stored, process-configured principal as the Go VF fixtures.
  const principalID = "005000000000011";
  fs.mkdirSync(path.join(projectRoot, "data"), { recursive: true });
  fs.writeFileSync(path.join(projectRoot, "data", "browser-principal.json"), JSON.stringify({
    version: "glade.storage.v1",
    objects: [
      { name: "User", records: [{ id: principalID, fields: {
        Name: { kind: "string", string: "Visualforce Test User" },
        ProfileId: { kind: "id", id: "00e000000000011" },
      } }] },
      { name: "Profile", records: [{ id: "00e000000000011", fields: {
        Name: { kind: "string", string: "Visualforce Test User" },
      } }] },
    ],
  }));
  child = spawn(
    binary,
    ["dev", "vf", "--project", projectRoot, "--addr", "127.0.0.1:0", "--ready-file", readyFile],
    {
      cwd: repoRoot,
      env: { ...process.env, TMPDIR: tmpDir, TMP: tmpDir, TEMP: tmpDir, GLADE_HOME: repoRoot, GLADE_VISUALFORCE_HTML_USER_ID: principalID },
      stdio: ["ignore", "pipe", "pipe"],
    },
  );
  let stdout = "";
  let stderr = "";
  child.stdout.on("data", (chunk) => {
    stdout += String(chunk);
  });
  child.stderr.on("data", (chunk) => {
    stderr += String(chunk);
  });

  try {
    const ready = await waitForReadyFile(readyFile, child, () => stdout + stderr);
    const listener = connectLocalListener(ready);
    await waitForHTTP(`${ready.url}${pagePath}`, child, () => stdout + stderr, listener.fetch);
    return {
      ...listener,
      pages: ready.pages || [],
      close,
    };
  } catch (err) {
    await close();
    throw err;
  }
}

export async function startLWCDevServer(t, {
  projectRel,
  pagePath = "/lwc/preview/component/c/contextProbe",
} = {}) {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "glade-lwc-server-"));
  let child;
  let closing;
  const close = () => closing ??= (async () => {
    try {
      await stopProcess(child);
    } finally {
      fs.rmSync(tmpDir, { recursive: true, force: true });
    }
  })();
  t.after(close);
  const binary = buildDevServerBinary(t);
  if (!binary) {
    return null;
  }

  const readyFile = path.join(tmpDir, "ready.json");
  const projectRoot = path.join(repoRoot, projectRel || ".");
  child = spawn(
    binary,
    ["dev", "lwc", "--project", projectRoot, "--addr", "127.0.0.1:0", "--ready-file", readyFile],
    {
      cwd: repoRoot,
      env: { ...process.env, TMPDIR: tmpDir, TMP: tmpDir, TEMP: tmpDir, GLADE_HOME: repoRoot },
      stdio: ["ignore", "pipe", "pipe"],
    },
  );
  let stdout = "";
  let stderr = "";
  child.stdout.on("data", (chunk) => {
    stdout += String(chunk);
  });
  child.stderr.on("data", (chunk) => {
    stderr += String(chunk);
  });

  try {
    const ready = await waitForReadyFile(readyFile, child, () => stdout + stderr);
    const listener = connectLocalListener(ready);
    await waitForHTTP(`${ready.url}${pagePath}`, child, () => stdout + stderr, listener.fetch);
    return {
      ...listener,
      routes: ready.routes || [],
      close,
    };
  } catch (err) {
    await close();
    throw err;
  }
}

function buildFailureSummary(text) {
  const lines = String(text || "no output").trim().split(/\r?\n/).filter(Boolean);
  const useful = lines.filter((line) => !line.startsWith("# "));
  return (useful.length ? useful : lines).slice(0, 2).join("; ") || "no output";
}

function waitForReadyFile(filePath, child, readOutput) {
  const deadline = Date.now() + 30000;
  return new Promise((resolve, reject) => {
    const timer = setInterval(() => {
      if (child.exitCode !== null) {
        clearInterval(timer);
        reject(new Error(`Visualforce dev server exited before ready file\n${readOutput()}`));
        return;
      }
      if (fs.existsSync(filePath)) {
        try {
          const ready = JSON.parse(fs.readFileSync(filePath, "utf8"));
          clearInterval(timer);
          resolve(ready);
          return;
        } catch (_err) {
          // The writer may still have the file open. Try again on the next tick.
        }
      }
      if (Date.now() > deadline) {
        clearInterval(timer);
        reject(new Error(`timed out waiting for Visualforce dev server ready file\n${readOutput()}`));
      }
    }, 50);
  });
}

// Node fetch supplies no browser origin metadata. Keep the client marker for
// fixtures that do not publish an owner credential.
function localClientFetch(url, init = {}) {
  const headers = new Headers(init.headers);
  headers.set("X-Glade-Client", "1");
  return fetch(url, { ...init, headers });
}

// Mark test navigation as local for fixtures that use the confirmation page.
export function newLocalPage(browser, options = {}) {
  return browser.newPage({
    ...options,
    extraHTTPHeaders: { ...options.extraHTTPHeaders, "X-Glade-Client": "1" },
  });
}

function connectLocalListener(ready) {
  if (!ready.credentialsFile) {
    return { baseURL: ready.url, fetch: localClientFetch, newPage: newLocalPage };
  }
  const { origin, capability } = JSON.parse(fs.readFileSync(ready.credentialsFile, "utf8"));
  const listener = new URL(ready.url);
  if (listener.protocol !== "http:" || listener.hostname !== "127.0.0.1" ||
    listener.origin !== origin || typeof capability !== "string" || !capability) {
    throw new Error("Glade listener credentials do not match the ready URL");
  }
  return {
    baseURL: ready.url,
    fetch(url, init = {}) {
      if (new URL(url).origin !== origin) {
        throw new Error("Glade listener credentials require the enrolled origin");
      }
      const headers = new Headers(init.headers);
      headers.set("Authorization", "Basic " + Buffer.from(`glade:${capability}`).toString("base64"));
      return localClientFetch(url, { ...init, headers, redirect: "error" });
    },
    newPage(browser, options = {}) {
      return newLocalPage(browser, {
        ...options,
        httpCredentials: { origin, username: "glade", password: capability },
      });
    },
  };
}

async function waitForHTTP(url, child, readOutput, fetchResource) {
  const deadline = Date.now() + 30000;
  let lastError = "";
  while (Date.now() <= deadline) {
    if (child.exitCode !== null) {
      throw new Error(`Visualforce dev server exited before HTTP readiness\n${readOutput()}`);
    }
    try {
      const response = await fetchResource(url);
      if (response.ok) {
        await response.arrayBuffer();
        return;
      }
      lastError = `HTTP ${response.status}: ${(await response.text()).slice(0, 500)}`;
    } catch (err) {
      lastError = err.message;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  throw new Error(`timed out waiting for ${url}: ${lastError}\n${readOutput()}`);
}

function stopProcess(child) {
  if (!child || child.exitCode !== null || child.signalCode !== null) {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    const killTimer = setTimeout(() => {
      if (child.exitCode === null) {
        child.kill("SIGKILL");
      }
    }, 2000);
    child.once("exit", () => {
      clearTimeout(killTimer);
      resolve();
    });
    child.kill("SIGTERM");
  });
}

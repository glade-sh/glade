import { reportDiagnostic } from "./diagnostics.mjs";

const DEFAULT_PAGE_REFERENCE = {
  type: "standard__namedPage",
  attributes: { pageName: "home" },
  state: {},
};

const SUPPORTED_PAGE_REFERENCE_TYPES = new Set([
  "standard__recordPage",
  "standard__objectPage",
  "standard__recordRelationshipPage",
  "standard__flow",
  "standard__externalRecordPage",
  "standard__externalRecordRelationshipPage",
  "standard__knowledgeArticlePage",
  "standard__navItemPage",
  "standard__app",
  "standard__namedPage",
  "standard__component",
  "standard__quickAction",
  "standard__webPage",
  "comm__namedPage",
  "comm__loginPage",
  "comm__managedContentPage",
  "comm__recordPage",
  "comm__recordRelationshipPage",
]);

const pageReferenceListeners = new Set();
let activePageReference;

export { SUPPORTED_PAGE_REFERENCE_TYPES };

export class CurrentPageReferenceAdapter {
  constructor(dataCallback) {
    this.dataCallback = dataCallback;
    this.unsubscribe = null;
  }

  connect() {
    if (typeof this.dataCallback === "function") {
      this.dataCallback(currentPageReference());
    }
    this.unsubscribe = subscribePageReference((pageReference) => {
      if (typeof this.dataCallback === "function") {
        this.dataCallback(pageReference);
      }
    });
  }

  update() {
    if (typeof this.dataCallback === "function") {
      this.dataCallback(currentPageReference());
    }
  }

  disconnect() {
    if (this.unsubscribe) {
      this.unsubscribe();
      this.unsubscribe = null;
    }
  }
}

export function readConfig() {
  const node = document.getElementById("glade-lightning-config");
  if (!node) {
    return {};
  }
  try {
    return JSON.parse(node.textContent || "{}");
  } catch (_err) {
    return {};
  }
}

export function currentPageReference() {
  if (!activePageReference) {
    activePageReference = immutablePageReference(readConfig().pageReference || DEFAULT_PAGE_REFERENCE);
  }
  return activePageReference;
}

export function readShellContext() {
  const node = document.getElementById("glade-lwc-context");
  if (!node) {
    return {};
  }
  try {
    return JSON.parse(node.textContent || "{}");
  } catch (_err) {
    return {};
  }
}

export function subscribePageReference(listener) {
  pageReferenceListeners.add(listener);
  return () => pageReferenceListeners.delete(listener);
}

export function emitPageReference(pageReference = currentPageReference()) {
  pageReference = immutablePageReference(pageReference);
  activePageReference = pageReference;
  for (const listener of [...pageReferenceListeners]) {
    listener(pageReference);
  }
  emitRuntimeEvent({
    kind: "events",
    label: "PageReference",
    detail: { pageReference },
  });
  document.dispatchEvent(new CustomEvent("glade:page-reference", { detail: pageReference }));
}

export async function generateUrl(pageReference) {
  return buildLocalUrl(pageReference);
}

// Evaluate the page reference before creating the Promise: accessor failures
// belong to the call, while invalid references resolve to a raw null value.
export function generatePageReferenceUrl(pageReference) {
  return Promise.resolve(pageReferenceUrl(pageReference));
}

export async function navigate(pageReference, options = {}) {
  const current = currentPageReference();
  if (pageReference?.type === "standard__navItemPage" &&
      current.type === pageReference.type &&
      pageReference.attributes?.apiName === current.attributes.apiName) {
    const url = preserveLWR(withPageReferenceState(`/lwc/preview/tab/${enc(pageReference.attributes.apiName)}`, pageReference.state), pageReference);
    const state = {};
    for (const [key, value] of new URL(url, window.location.href).searchParams) {
      if (key.includes("__")) state[key] = value;
    }
    // A state transition on the current tab replaces its query and wire value
    // without loading another document or creating another history entry.
    window.history.replaceState(window.history.state, "", url);
    emitPageReference({ type: pageReference.type, attributes: { ...pageReference.attributes }, state });
    return url;
  }
  const url = await generateUrl(pageReference);
  navigateToUrl(url, options);
  return url;
}

function immutablePageReference(pageReference) {
  const attributes = readOnlyObject({ ...pageReference.attributes });
  const state = readOnlyObject({ ...pageReference.state });
  return readOnlyObject({ ...pageReference, attributes, state });
}

function readOnlyObject(value) {
  return new Proxy(Object.freeze(value), {
    set: () => false,
    deleteProperty: () => false,
    defineProperty: () => false,
    setPrototypeOf: () => false,
  });
}

function pageReferenceUrl(ref) {
  if (ref === null || ref === undefined) {
    return readConfig().pageReference?.type === "standard__webPage"
      ? "javascript:void(0);" : "/lightning";
  }
  const type = ref.type;
  const attrs = ref.attributes || {};
  const state = ref.state;
  let url;
  switch (type) {
    case "standard__objectPage":
      // Native VF Lightning Out controls at APIs 59/67 resolve a no-op URL.
      // Read actionName before returning so accessor errors stay synchronous.
      if (readConfig().pageReference?.type === "standard__webPage") {
        void attrs.actionName;
        return "javascript:void(0);";
      }
      if (!attrs.objectApiName || !attrs.actionName) return null;
      url = `/lightning/o/${enc(attrs.objectApiName)}/${enc(attrs.actionName)}`;
      break;
    case "standard__recordPage":
      if (!attrs.recordId || !attrs.actionName) return null;
      url = `/lightning/r/${enc(attrs.objectApiName || "Record")}/${enc(attrs.recordId)}/${enc(attrs.actionName)}`;
      break;
    case "standard__recordRelationshipPage":
      if (!attrs.recordId || !attrs.relationshipApiName || !attrs.actionName) return null;
      url = `/lightning/r/${enc(attrs.objectApiName || "Record")}/${enc(attrs.recordId)}/related/${enc(attrs.relationshipApiName)}/${enc(attrs.actionName)}`;
      break;
    case "standard__namedPage":
      if (!attrs.pageName) return null;
      url = `/lightning/page/${enc(attrs.pageName)}`;
      break;
    case "standard__navItemPage":
      if (!attrs.apiName) return null;
      url = `/lightning/n/${enc(attrs.apiName)}`;
      break;
    case "standard__component":
      if (!attrs.componentName) return null;
      url = `/lightning/cmp/${enc(attrs.componentName)}`;
      break;
    case "standard__webPage":
      if (!attrs.url) return null;
      url = `/lightning/webpage/${enc(attrs.url)}`;
      break;
    case "standard__app": {
      url = attrs.appTarget ? `/lightning/app/${enc(attrs.appTarget)}` : "/lightning";
      if (attrs.appTarget && attrs.pageRef) {
        const nested = pageReferenceUrl(attrs.pageRef);
        if (nested === null) return null;
        url += nested.startsWith("/lightning/") ? nested.slice("/lightning".length) : nested;
      }
      break;
    }
    case "standard__quickAction":
      return attrs.apiName ? buildLocalUrl(ref) : null;
    default:
      // Other supported container types retain their local host behavior.
      if (SUPPORTED_PAGE_REFERENCE_TYPES.has(type) || String(type || "").startsWith("comm__")) {
        return buildLocalUrl(ref);
      }
      return null;
  }
  return withPageReferenceState(url, state);
}

function withPageReferenceState(path, state) {
  const query = [];
  for (const [key, value] of Object.entries(state || {})) {
    if (value === undefined) continue;
    const encodedKey = encodeURIComponent(key);
    query.push(value === null ? encodedKey : `${encodedKey}=${encodeURIComponent(String(value))}`);
  }
  if (!query.length) return path;
  return `${path}${path.includes("?") ? "&" : "?"}${query.join("&")}`;
}

export function navigateToUrl(url, options = {}) {
  if (!url || url === currentPath()) {
    return;
  }
  const assign = options.assign || (options.replace
    ? (nextUrl) => window.location.replace(nextUrl)
    : (nextUrl) => window.location.assign(nextUrl));
  assign(url);
}

export function buildLocalUrl(pageReference) {
  return preserveLWR(buildLocalUrlUnscoped(pageReference), pageReference);
}

function preserveLWR(destination, reference) {
  if (typeof document === "undefined") return destination;
  // The standard__component target now mirrors the native /lightning/cmp
  // route; LWR host-mode preservation (the b11 rows) follows the target.
  if (!destination.startsWith("/lwc/preview/") && !destination.startsWith("/lightning/cmp/")) return destination;
  const community = readShellContext().community || {};
  if (!community.lwr && !community.isLwr) return destination;
  const url = new URL(destination, "http://glade.invalid");
  const sitePath = url.pathname.match(/^\/lwc\/preview\/community\/([^/]+)/);
  const targetSites = [reference?.attributes?.site, reference?.attributes?.siteName, url.searchParams.get("site"), sitePath && decodeURIComponent(sitePath[1])].filter(Boolean);
  const sameSite = site => String(site).toLowerCase() === String(community.site || "").toLowerCase();
  if (targetSites.some(site => !sameSite(site)) ||
      ["siteId", "networkId"].some(key => url.searchParams.has(key) && url.searchParams.get(key) !== community[key])) return destination;
  url.searchParams.set("lwr", "true");
  for (const key of ["site", "basePath", "siteId", "networkId", "language"]) {
    if (community[key] && !url.searchParams.has(key)) url.searchParams.set(key, String(community[key]));
  }
  if (!url.searchParams.has("guest")) url.searchParams.set("guest", String(!!community.guest));
  return url.pathname + url.search + url.hash;
}

function buildLocalUrlUnscoped(pageReference) {
  const ref = pageReference || {};
  const attrs = ref.attributes || {};
  const state = ref.state || {};
  if (!SUPPORTED_PAGE_REFERENCE_TYPES.has(ref.type)) {
    const code = String(ref.type || "").startsWith("comm__") ? "GLADELWC103" : "GLADELWC040";
    throw navigationError(code, `${code} navigation target unsupported`, ref);
  }
  switch (ref.type) {
    case "standard__recordPage":
      return recordPageUrl(attrs, state);
    case "standard__objectPage":
      return objectPageUrl(attrs, state, ref);
    case "standard__recordRelationshipPage":
      return recordRelationshipUrl(attrs, state);
    case "standard__flow":
      return flowUrl(attrs, state, ref);
    case "standard__externalRecordPage":
      return externalRecordUrl(attrs, state);
    case "standard__externalRecordRelationshipPage":
      return externalRecordRelationshipUrl(attrs, state);
    case "standard__knowledgeArticlePage":
      return knowledgeArticleUrl(attrs, state);
    case "standard__navItemPage":
      return requiredUrl(attrs.apiName, "GLADELWC040", ref, () => `/lwc/preview/tab/${enc(attrs.apiName)}`);
    case "standard__app":
      return appUrl(attrs, state, ref);
    case "standard__namedPage":
      return namedPageUrl(attrs, state, ref);
    case "standard__component":
      // NATIVE generate_urls org.tsv:navProbe60: a standard__component
      // GenerateUrl emits the native route /lightning/cmp/<componentName>
      // (the c__ input shape is canonical; the colon shape percent-encodes).
      return requiredUrl(attrs.componentName, "GLADELWC040", ref, () => withState(`/lightning/cmp/${enc(attrs.componentName)}`, state));
    case "standard__quickAction":
      return quickActionUrl(attrs, state, ref);
    case "standard__webPage":
      return requiredUrl(attrs.url, "GLADELWC040", ref, () => String(attrs.url));
    case "comm__namedPage":
      return communityNamedPageUrl(attrs, state, ref);
    case "comm__loginPage":
      return communityLoginPageUrl(attrs, state, ref);
    case "comm__managedContentPage":
      return communityManagedContentPageUrl(attrs, state, ref);
    case "comm__recordPage":
      return communityRecordPageUrl(attrs, state, ref);
    case "comm__recordRelationshipPage":
      return communityRecordRelationshipPageUrl(attrs, state, ref);
    default:
      throw navigationError("GLADELWC040", "GLADELWC040 navigation target unsupported", ref);
  }
}

function recordPageUrl(attrs, state) {
  if (!attrs.recordId) {
    throw navigationError("GLADELWC040", "GLADELWC040 navigation target unsupported: recordId is required", { attributes: attrs });
  }
  const objectApiName = attrs.objectApiName || "Record";
  return withState(`/lwc/preview/record/${enc(objectApiName)}/${enc(attrs.recordId)}`, state);
}

function recordRelationshipUrl(attrs, state) {
  if (!attrs.recordId || !attrs.relationshipApiName) {
    throw navigationError("GLADELWC040", "GLADELWC040 navigation target unsupported: recordId and relationshipApiName are required", { attributes: attrs });
  }
  const objectApiName = attrs.objectApiName || "Record";
  return withState(`/lwc/preview/record/${enc(objectApiName)}/${enc(attrs.recordId)}`, {
    ...state,
    relationship: attrs.relationshipApiName,
  });
}

function flowUrl(attrs, state) {
  const flowApiName = attrs.flowApiName || attrs.apiName || attrs.flowName;
  if (!flowApiName) {
    return unavailablePageReferenceUrl("standard__flow", attrs, state, {
      reason: "flowApiNameRequired",
    });
  }
  return withState(`/lwc/preview/flow/${enc(flowApiName)}`, state);
}

function externalRecordUrl(attrs, state) {
  return unavailablePageReferenceUrl("standard__externalRecordPage", attrs, state, {
    recordId: attrs.recordId,
    objectType: externalObjectType(attrs),
    actionName: attrs.actionName,
  });
}

function externalRecordRelationshipUrl(attrs, state) {
  return unavailablePageReferenceUrl("standard__externalRecordRelationshipPage", attrs, state, {
    recordId: attrs.recordId,
    objectType: externalObjectType(attrs),
    relationshipApiName: attrs.relationshipApiName,
    actionName: attrs.actionName,
  });
}

function knowledgeArticleUrl(attrs, state) {
  return unavailablePageReferenceUrl("standard__knowledgeArticlePage", attrs, state, {
    articleType: attrs.articleType,
    urlName: attrs.urlName,
    language: attrs.language,
  });
}

function objectPageUrl(attrs, state, ref) {
  const actionName = attrs.actionName || "home";
  if (actionName !== "home" && actionName !== "list") {
    throw navigationError("GLADELWC042", "GLADELWC042 object page unsupported locally", ref);
  }
  if (!attrs.objectApiName) {
    throw navigationError("GLADELWC042", "GLADELWC042 object page unsupported locally: objectApiName is required", ref);
  }
  return withState(`/lwc/preview/app/${enc(attrs.objectApiName)}`, {
    ...state,
    object: attrs.objectApiName,
    actionName,
  });
}

function appUrl(attrs, state, ref) {
  const appTarget = attrs.appTarget || attrs.appDeveloperName || attrs.appName;
  if (!appTarget) {
    throw navigationError("GLADELWC040", "GLADELWC040 navigation target unsupported: appTarget is required", ref);
  }
  if (attrs.pageRef) {
    return withState(buildLocalUrl(attrs.pageRef), { ...state, app: appTarget });
  }
  return withState(`/lwc/preview/app/${enc(appTarget)}`, state);
}

function namedPageUrl(attrs, state, ref) {
  if (!attrs.pageName) {
    throw navigationError("GLADELWC040", "GLADELWC040 navigation target unsupported: pageName is required", ref);
  }
  if (attrs.pageName === "home") {
    return withState("/lwc/preview/home", state);
  }
  return withState(`/lwc/preview/app/${enc(attrs.pageName)}`, state);
}

function quickActionUrl(attrs, state, ref) {
  if (!attrs.apiName) {
    throw navigationError("GLADELWC041", "GLADELWC041 quick action context missing: apiName is required", ref);
  }
  const objectApiName = attrs.objectApiName || objectFromQuickAction(attrs.apiName);
  const actionName = actionFromQuickAction(attrs.apiName);
  if (!objectApiName && !attrs.recordId) {
    return withState(`/lwc/preview/action/global/${enc(actionName || attrs.apiName)}`, state);
  }
  if (!objectApiName || !attrs.recordId || !actionName) {
    throw navigationError("GLADELWC041", "GLADELWC041 quick action context missing", ref);
  }
  return withState(`/lwc/preview/action/${enc(objectApiName)}/${enc(attrs.recordId)}/${enc(actionName)}`, state);
}

function communityNamedPageUrl(attrs, state, ref) {
  const pageName = attrs.name || attrs.pageName;
  return requiredCommunityUrl(pageName, ref, (site) => withState(`/lwc/preview/community/${enc(site)}/${enc(pageName)}`, state));
}

function communityLoginPageUrl(attrs, state, ref) {
  const actionName = attrs.actionName || "login";
  return requiredCommunityUrl(actionName, ref, (site) => withState(`/lwc/preview/community/${enc(site)}/${enc(actionName)}`, state));
}

function communityManagedContentPageUrl(attrs, state, ref) {
  const contentKey = attrs.contentKey || attrs.contentId || attrs.managedContentId;
  const pageName = communityPageName(attrs, "managed-content");
  return requiredCommunityUrl(contentKey, ref, (site) => withState(`/lwc/preview/community/${enc(site)}/${enc(pageName)}`, {
    ...state,
    contentKey,
    contentType: "managedContent",
  }));
}

function communityRecordPageUrl(attrs, state, ref) {
  if (!attrs.recordId) {
    throw navigationError("GLADELWC103", "GLADELWC103 community navigation target unsupported: recordId is required", ref);
  }
  const objectApiName = attrs.objectApiName || "Record";
  const pageName = communityPageName(attrs, objectApiName);
  return requiredCommunityUrl(attrs.recordId, ref, (site) => withState(`/lwc/preview/community/${enc(site)}/${enc(pageName)}`, {
    ...state,
    recordId: attrs.recordId,
    objectApiName,
    actionName: attrs.actionName || "view",
  }));
}

function communityRecordRelationshipPageUrl(attrs, state, ref) {
  if (!attrs.recordId || !attrs.relationshipApiName) {
    throw navigationError("GLADELWC103", "GLADELWC103 community navigation target unsupported: recordId and relationshipApiName are required", ref);
  }
  const objectApiName = attrs.objectApiName || "Record";
  const pageName = communityPageName(attrs, objectApiName);
  return requiredCommunityUrl(attrs.recordId, ref, (site) => withState(`/lwc/preview/community/${enc(site)}/${enc(pageName)}`, {
    ...state,
    recordId: attrs.recordId,
    objectApiName,
    relationship: attrs.relationshipApiName,
  }));
}

function requiredCommunityUrl(requiredValue, ref, builder) {
  if (!requiredValue) {
    throw navigationError("GLADELWC103", "GLADELWC103 community navigation target unsupported", ref);
  }
  const site = communitySite(ref);
  if (!site) {
    throw navigationError("GLADELWC103", "GLADELWC103 community navigation target unsupported: site is required", ref);
  }
  return builder(site);
}

function communitySite(ref) {
  const attrs = ref?.attributes || {};
  return attrs.site || attrs.siteName || readShellContext().community?.site || "";
}

function communityPageName(attrs, fallback) {
  return attrs.pageName || attrs.name || readShellContext().pageName || fallback;
}

function requiredUrl(value, code, ref, builder) {
  if (!value) {
    throw navigationError(code, `${code} navigation target unsupported`, ref);
  }
  return builder();
}

function unavailablePageReferenceUrl(type, attrs, state, details = {}) {
  const unavailableState = {
    glade__unavailablePageReference: type,
  };
  for (const [key, value] of Object.entries(details)) {
    addStateDetail(unavailableState, `glade__${key}`, value);
  }
  return withState("/lwc/preview/home", {
    ...unavailableState,
    ...state,
  });
}

function addStateDetail(target, key, value) {
  if (value === undefined || value === null || value === "") {
    return;
  }
  target[key] = String(value);
}

function externalObjectType(attrs) {
  return attrs.objectType || attrs.objectApiName || attrs.externalObjectApiName || attrs.entityName;
}

function navigationError(code, message, pageReference) {
  const err = new Error(message);
  err.code = code;
  err.body = { code, message, pageReference };
  reportDiagnostic({ code, severity: "warning", message, pageReference });
  return err;
}

function currentPath() {
  return window.location.pathname + window.location.search;
}

function objectFromQuickAction(apiName) {
  const parts = String(apiName || "").split(".");
  return parts.length > 1 ? parts[0] : "";
}

function actionFromQuickAction(apiName) {
  const parts = String(apiName || "").split(".");
  return parts.length > 1 ? parts.slice(1).join(".") : parts[0];
}

function withState(path, state = {}) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(state || {})) {
    if (value === undefined || value === null || value === "") {
      continue;
    }
    params.set(key, String(value));
  }
  const query = params.toString();
  if (!query) {
    return path;
  }
  const separator = String(path).includes("?") ? "&" : "?";
  return `${path}${separator}${query}`;
}

function enc(value) {
  return encodeURIComponent(String(value || ""));
}

function emitRuntimeEvent(detail) {
  if (typeof document === "undefined" || typeof CustomEvent === "undefined") {
    return;
  }
  defer(() => {
    try {
      document.dispatchEvent(new CustomEvent("glade:runtime-event", { detail }));
    } catch (_err) {
      // Runtime event collection must not affect navigation behavior.
    }
  });
}

function defer(callback) {
  if (typeof queueMicrotask === "function") {
    queueMicrotask(callback);
    return;
  }
  Promise.resolve().then(callback);
}

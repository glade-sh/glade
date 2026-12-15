const subscriptions = new Map();
const errorHandlers = new Set();
let debug = false;
let nextId = 1;
const pollInterval = 250;

function localTransportEnabled() {
  const node = globalThis.document?.getElementById("glade-lightning-config");
  try {
    return JSON.parse(node?.textContent || "{}").localPlatformEvents === true;
  } catch {
    return false;
  }
}

async function readEvents(channel, after) {
  const query = new URLSearchParams({ channel, after });
  const response = await fetch(`/lightning/local/emp.json?${query}`, {
    headers: { Accept: "application/json" },
  });
  if (!response.ok) {
    throw new Error((await response.text()).trim());
  }
  return response.json();
}

function reportError(error) {
  for (const handler of errorHandlers) {
    handler(error);
  }
}

function schedulePoll(sub) {
  sub.pollTimer = setTimeout(async () => {
    try {
      const batch = await readEvents(sub.channel, sub.after);
      if (subscriptions.get(sub.id) !== sub) {
        return;
      }
      sub.after = Math.max(sub.after, batch.latestReplayId);
      for (const message of batch.events) {
        if (subscriptions.get(sub.id) !== sub) {
          return;
        }
        try {
          sub.callback(message);
        } catch (error) {
          reportError(error);
        }
      }
    } catch (error) {
      if (subscriptions.get(sub.id) === sub) {
        reportError(error);
      }
    } finally {
      if (subscriptions.get(sub.id) === sub) {
        schedulePoll(sub);
      }
    }
  }, pollInterval);
}

export async function subscribe(channel, replayId, callback) {
  const id = `emp-${nextId++}`;
  const sub = { id, channel, replayId, callback };
  const remote = localTransportEnabled();
  if (remote) {
    try {
      if (!Number.isSafeInteger(replayId) || replayId < -2) {
        throw new Error("invalid platform event replay ID");
      }
      const batch = await readEvents(channel, -1);
      sub.after = replayId === -1 ? batch.latestReplayId : replayId;
    } catch (error) {
      reportError(error);
      throw error;
    }
  }
  subscriptions.set(id, sub);
  if (remote) {
    schedulePoll(sub);
  }
  return { id, channel, replayId };
}

export async function unsubscribe(subscription, callback) {
  const sub = subscriptions.get(subscription?.id);
  clearTimeout(sub?.pollTimer);
  subscriptions.delete(subscription?.id);
  const result = { successful: true, subscription };
  if (typeof callback === "function") {
    callback(result);
  }
  return result;
}

export function onError(callback) {
  if (typeof callback === "function") {
    errorHandlers.add(callback);
  }
}

export function setDebugFlag(flag) {
  debug = Boolean(flag);
}

export async function isEmpEnabled() {
  return true;
}

export function __gladePublish(channel, payload) {
  for (const sub of subscriptions.values()) {
    if (sub.channel === channel && typeof sub.callback === "function") {
      sub.callback(payload);
    }
  }
}

export function clearEmpSubscriptions() {
  for (const sub of subscriptions.values()) {
    clearTimeout(sub.pollTimer);
  }
  subscriptions.clear();
  errorHandlers.clear();
  debug = false;
  nextId = 1;
}

export const __gladeEmpState = {
  subscriptions,
  errorHandlers,
  get debug() {
    return debug;
  },
};

const assert = require("node:assert/strict");
const Module = require("node:module");

// Register the requested commands without starting unrelated editor services.
function registeredCommands(ids, vscode, services, realModules) {
  const handlers = {};
  const registered = new Error("commands registered");
  vscode.commands = { registerCommand(id, handler) {
    if (ids.includes(id)) handlers[id] = handler;
    if (Object.keys(handlers).length === ids.length) throw registered;
  } };
  const extension = require.resolve("../out/extension");
  const load = Module._load;
  Module._load = function(request, parent, isMain) {
    if (request === "vscode") return vscode;
    if (Object.hasOwn(services, request)) return services[request];
    if (parent?.filename === extension && request.startsWith(".") && !realModules.includes(request)) {
      return new Proxy({}, { get: () => class {} });
    }
    return load.call(this, request, parent, isMain);
  };
  try {
    assert.throws(() => require(extension).activate({ subscriptions: [] }), error => error === registered);
    return handlers;
  } finally {
    Module._load = load;
  }
}
module.exports = { registeredCommands };

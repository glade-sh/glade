"use strict";

const element = (id) => document.getElementById(id);
const apiURL = document.querySelector('meta[name="slack-preview-api"]').content;
const appPicker = element("app");
const commandPicker = element("command");
const modal = element("modal");
const modalForm = element("modal-form");

let apps = [];
let app;
let busy = false;

function make(tag, text = "", className = "") {
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = className;
  return node;
}

function button(text, callback, className = "secondary") {
  const node = make("button", text, className);
  node.type = "button";
  node.addEventListener("click", callback);
  return node;
}

async function readJSON(url, interaction) {
  const response = await fetch(url, interaction ? {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(interaction),
  } : undefined);
  if (!response.ok) {
    if (response.headers.get("Content-Type")?.includes("application/json")) {
      const errors = await response.json();
      if (Array.isArray(errors) && errors[0]?.message) {
        throw new Error(errors[0].message);
      }
    }
    throw new Error("Slack preview returned HTTP " + response.status + ".");
  }
  return response.json();
}

function report(text, error = false) {
  const target = modal.open ? element("modal-status") : element("status");
  target.textContent = text;
  target.dataset.error = error ? "true" : "false";
}

function currentFormValues() {
  return Object.fromEntries(new FormData(modalForm));
}

function appURL() {
  return apiURL + "/" + encodeURIComponent(app.name);
}

async function act(interaction) {
  if (busy || !app) return false;
  busy = true;
  appPicker.disabled = true;
  const retainDraft = interaction.kind === "lookup";
  const draft = retainDraft ? currentFormValues() : {};
  report("");
  try {
    const session = await readJSON(appURL(), interaction);
    renderSession(session, draft);
    if (retainDraft) {
      const select = Array.from(modalForm.elements).find((input) => input.name === interaction.name);
      if (select && !select.hidden) select.focus();
    }
    return true;
  } catch (error) {
    report(error.message, true);
    return false;
  } finally {
    appPicker.disabled = false;
    busy = false;
  }
}

function options(select, items, emptyLabel) {
  if (emptyLabel) select.append(new Option(emptyLabel, ""));
  const groups = new Map();
  for (const item of items ?? []) {
    let parent = select;
    if (item.group) {
      if (!groups.has(item.group)) {
        const group = document.createElement("optgroup");
        group.label = item.group;
        select.append(group);
        groups.set(item.group, group);
      }
      parent = groups.get(item.group);
    }
    parent.append(new Option(item.label, item.value));
  }
}

function renderInput(host, component, path, draft, fallbackLabel = "") {
  const kind = component.kind.toLowerCase();
  const labelText = component.label || fallbackLabel || component.name || "Value";
  const selectKind = kind === "select" || kind === "selectinput" || kind === "externalselect";
  const label = make("label", labelText);
  const input = make(selectKind ? "select" : "input");
  input.name = component.name;
  input.required = Boolean(component.required);
  if (selectKind) {
    options(input, component.options, component.placeholder || "Choose an option");
  } else {
    input.type = kind === "datepicker" ? "date" : "text";
    input.placeholder = component.placeholder || "";
  }
  input.value = draft[component.name] ?? component.value ?? "";

  if (kind === "externalselect") {
    const searchLabel = make("label", labelText + " search");
    const search = make("input");
    search.type = "search";
    search.placeholder = component.placeholder || "Search options";
    searchLabel.append(search);
    const searchOptions = () => act({
      kind: "lookup", name: component.name, component: path, text: search.value.trim(), values: currentFormValues(),
    });
    search.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        event.preventDefault();
        searchOptions();
      }
    });
    const lookup = make("div", "", "lookup");
    lookup.append(searchLabel, button("Search", searchOptions));
    host.append(lookup);
  }
  label.append(input);
  host.append(label);
}

function renderComponents(host, components, draft = {}, prefix = [], fallbackLabel = "", messageId) {
  (components ?? []).forEach((component, index) => {
    const path = [...prefix, index];
    switch (component.kind.toLowerCase()) {
      case "header":
        host.append(make("h3", component.text));
        break;
      case "section":
        host.append(make("p", component.text, "section-block"));
        break;
      case "context": {
        const children = make("div", "", "context-block");
        renderComponents(children, component.components, draft, path, "", messageId);
        host.append(children);
        break;
      }
      case "text":
        host.append(make("span", component.text, "component-text"));
        break;
      case "divider":
        host.append(make("hr"));
        break;
      case "actions": {
        const children = make("div", "", "actions");
        renderComponents(children, component.components, draft, path, "", messageId);
        host.append(children);
        break;
      }
      case "button":
        host.append(button(component.label || component.name, () => act({
          kind: "button", name: component.name, component: path, messageId,
          values: modal.open && !messageId ? currentFormValues() : undefined,
        })));
        break;
      case "input":
        renderComponents(host, component.components?.map((child) => ({
          ...child, required: child.required || component.required,
        })), draft, path, component.label, messageId);
        break;
      case "textinput":
      case "selectinput":
      case "select":
      case "datepicker":
      case "externalselect":
        renderInput(host, component, path, draft, fallbackLabel);
        break;
      default:
        renderComponents(host, component.components, draft, path, "", messageId);
    }
  });
}

function renderMessages(messages) {
  const host = element("messages");
  host.replaceChildren();
  if (!messages.length) {
    host.append(make("p", "No messages in this session.", "empty"));
    return;
  }
  for (const message of messages) {
    const article = make("article", "", "message");
    if (message.text) article.append(make("p", message.text, "message-text"));
    renderComponents(article, message.components, {}, [], "", message.id);
    const reactions = make("div", "", "reactions");
    for (const [reaction, count] of Object.entries(message.reactions ?? {})) {
      reactions.append(make("span", ":" + reaction + ": " + count, "reaction"));
    }
    if (reactions.childElementCount) article.append(reactions);
    if (message.id) {
      const actions = make("div", "", "actions");
      const reacted = Boolean(message.reactions?.white_check_mark);
      const reactionButton = button(reacted ? "Remove check-mark reaction" : "Add check-mark reaction", () => act({
        kind: "react", messageId: message.id, reaction: "white_check_mark",
      }));
      actions.append(reactionButton);
      for (const shortcut of app.messageShortcuts) {
        const trigger = button(shortcut.title || shortcut.name, () => act({
          kind: "messageShortcut", name: shortcut.name, messageId: message.id,
        }));
        trigger.title = shortcut.description || shortcut.name;
        actions.append(trigger);
      }
      article.append(actions);
    }
    host.append(article);
  }
}

function renderSession(session, draft = {}) {
  renderMessages(session.messages ?? []);
  const home = element("home");
  home.replaceChildren();
  if (session.home) {
    if (session.home.title) home.append(make("h3", session.home.title));
    renderComponents(home, session.home.components);
  } else {
    home.append(make("p", "Open App Home to run its event handler.", "empty"));
  }

  if (!session.modal) {
    if (modal.open) modal.close();
    return;
  }
  element("modal-title").textContent = session.modal.title || "App dialog";
  element("modal-close").textContent = session.modal.closeLabel || "Close";
  const content = element("modal-body");
  content.replaceChildren();
  renderComponents(content, session.modal.components, draft);
  const submit = element("modal-submit");
  submit.textContent = session.modal.submitLabel || "";
  submit.hidden = !session.modal.submitLabel;
  element("modal-status").textContent = "";
  if (!modal.open) {
    modal.showModal();
  } else {
    element("modal-title").focus();
  }
}

function describeCommand() {
  const command = app?.commands.find((item) => item.name === commandPicker.value);
  element("command-description").textContent = command?.description || "";
}

async function selectApp() {
  if (busy) return;
  app = apps.find((item) => item.name === appPicker.value);
  if (!app) return;
  busy = true;
  appPicker.disabled = true;
  const workspace = element("workspace");
  workspace.hidden = true;
  try {
    commandPicker.replaceChildren();
    for (const command of app.commands) {
      commandPicker.append(new Option(command.name, command.name));
    }
    describeCommand();
    element("command-panel").hidden = app.commands.length === 0;
    element("arguments").value = "";
    const shortcuts = element("global-shortcuts");
    shortcuts.replaceChildren();
    for (const shortcut of app.globalShortcuts) {
      const trigger = button(shortcut.title || shortcut.name, () => act({kind: "globalShortcut", name: shortcut.name}));
      trigger.title = shortcut.description || shortcut.name;
      shortcuts.append(trigger);
    }
    element("shortcut-panel").hidden = app.globalShortcuts.length === 0;
    element("home-panel").hidden = !app.hasHome;
    renderSession(await readJSON(appURL()));
    report(app.description || "");
    workspace.hidden = false;
  } catch (error) {
    report(error.message, true);
  } finally {
    appPicker.disabled = false;
    busy = false;
  }
}

appPicker.addEventListener("change", selectApp);
commandPicker.addEventListener("change", describeCommand);
element("command-form").addEventListener("submit", (event) => {
  event.preventDefault();
  act({kind: "command", name: commandPicker.value, text: element("arguments").value});
});
element("open-home").addEventListener("click", () => act({kind: "home"}));
element("message-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const input = element("message");
  const text = input.value.trim();
  if (text && await act({kind: "post", text})) input.value = "";
});
modalForm.addEventListener("submit", (event) => {
  event.preventDefault();
  if (!element("modal-submit").hidden) act({kind: "submit", values: currentFormValues()});
});
element("modal-close").addEventListener("click", () => act({kind: "close"}));
modal.addEventListener("cancel", (event) => {
  event.preventDefault();
  act({kind: "close"});
});

async function start() {
  try {
    apps = await readJSON(apiURL);
    if (!apps.length) {
      report("No Slack apps found. Start Glade with a project containing SlackApp metadata.");
      return;
    }
    for (const available of apps) appPicker.append(new Option(available.name, available.name));
    appPicker.closest("label").hidden = false;
    await selectApp();
  } catch (error) {
    report(error.message, true);
  }
}

start();

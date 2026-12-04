"use strict";

const $ = (sel, root) => (root || document).querySelector(sel);
const $$ = (sel, root) => Array.from((root || document).querySelectorAll(sel));
const app = () => window.go.main.App;

let state = { status: null, providers: [], credentials: [], models: [], deployments: [], logs: [] };

function toast(msg, kind) {
  const t = $("#toast");
  t.textContent = msg;
  t.className = kind === "err" ? "toast-err" : kind === "ok" ? "toast-ok" : "";
  clearTimeout(toast.timer);
  toast.timer = setTimeout(() => { t.textContent = ""; t.className = ""; }, 6000);
}

function esc(s) {
  return String(s === null || s === undefined ? "" : s).replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
  }[c]));
}

function fail(e) {
  const msg = (e && e.message) ? e.message : String(e);
  toast(msg, "err");
  console.error(e);
}

async function refresh() {
  const A = app();
  const [status, providers, credentials, models, deployments] = await Promise.all([
    A.Status(), A.ListProviders(), A.ListCredentials(), A.ListModels(), A.ListDeployments()
  ]);
  state.status = status || {};
  state.providers = providers || [];
  state.credentials = credentials || [];
  state.models = models || [];
  state.deployments = deployments || [];
  renderStatus();
  renderProviders();
  renderModels();
  renderSlots();
  renderDoctor();
}

async function refreshLogs() {
  const logs = await app().Logs();
  state.logs = logs || [];
  const picker = $("#logPicker");
  if (picker.options.length !== state.logs.length) {
    picker.innerHTML = "";
    state.logs.forEach((l) => {
      const o = document.createElement("option");
      o.value = l.name;
      o.textContent = l.name;
      picker.appendChild(o);
    });
    picker.addEventListener("change", renderLog);
  }
  renderLog();
}

function renderLog() {
  const picker = $("#logPicker");
  const entry = state.logs.find((l) => l.name === picker.value) || state.logs[0];
  const view = $("#logView");
  view.textContent = entry && entry.content ? entry.content : "(no output yet)";
  view.scrollTop = view.scrollHeight;
}

function renderStatus() {
  const s = state.status || {};
  const running = !!s.running;
  const stateText = running ? "running" : (s.initialized ? "stopped" : "not initialised");
  $("#statusPill").className = "pill " + (running ? "pill-on" : "pill-off");
  $("#statusText").textContent = stateText;
  $("#btnStart").disabled = running;
  $("#btnStop").disabled = !running;

  const svc = s.services || {};
  const ports = s.ports || {};
  const rows = [
    ["State", stateText],
    ["Active slot", s.activeSlot ? s.activeSlot + " -> " + s.activeModel : "-"],
    ["Public alias", s.alias || "-"],
    ["Generation", s.generation ? String(s.generation) : "-"],
    ["Started", s.startedAt || "-"],
    ["Gateway", (svc.gateway || "closed") + "  127.0.0.1:" + (ports.gateway || "")],
    ["LiteLLM", (svc.litellm || "closed") + "  127.0.0.1:" + (ports.litellm || "")],
    ["Control", (svc.control || "closed") + "  127.0.0.1:" + (ports.control || "")],
    ["Data dir", s.dataDir || "-"],
    ["CLI", s.cliPath || "-"]
  ];
  $("#statusPanel").innerHTML = rows.map((r) => "<dt>" + esc(r[0]) + "</dt><dd>" + esc(r[1]) + "</dd>").join("");
}

function renderProviders() {
  const list = $("#providerList");
  if (!state.providers.length) {
    list.innerHTML = '<div class="empty">No providers yet. Add OpenAI, Anthropic or Gemini to begin.</div>';
    return;
  }
  list.innerHTML = state.providers.map((p) => {
    const models = state.models.filter((m) => m.providerId === p.id);
    const keyChip = p.keys
      ? '<span class="chip chip-cyan">' + p.keys + " key" + (p.keys > 1 ? "s" : "") + "</span>"
      : '<span class="chip chip-off">no key</span>';
    const chips = models.length
      ? '<div class="chips">' + models.map((m) =>
          '<span class="chip ' + (m.enabled ? "chip-ok" : "chip-off") + '">' + esc(m.modelId) + "</span>").join("") + "</div>"
      : "";
    return '<article class="card' + (p.enabled ? "" : " off") + '">' +
      '<header class="card-head"><div>' +
        '<div class="card-title">' + esc(p.name) +
        ' <span class="chip chip-id">#' + p.id + "</span>" +
        ' <span class="chip ' + (p.enabled ? "chip-ok" : "chip-off") + '">' + (p.enabled ? "enabled" : "disabled") + "</span>" +
        " " + keyChip + "</div>" +
        '<div class="card-sub">' + esc(p.apiBase) + " &middot; " + esc(p.kind) + "</div>" +
      "</div>" +
      '<label class="switch"><input type="checkbox" data-act="toggle-provider" data-id="' + p.id + '"' +
        (p.enabled ? " checked" : "") + "><span></span></label>" +
      "</header>" +
      '<div class="card-body">' +
        '<div class="row">' +
          '<input type="password" data-act="key" data-id="' + p.id + '" placeholder="API key - stored in Windows Credential Manager" autocomplete="off"/>' +
          '<button class="btn btn-small" data-act="save-key" data-id="' + p.id + '">Save key</button>' +
        "</div>" +
        '<div class="row">' +
          '<input type="text" data-act="model" data-id="' + p.id + '" placeholder="model id - gpt-4o-mini" autocomplete="off"/>' +
          '<button class="btn btn-small" data-act="add-model" data-id="' + p.id + '">Add model</button>' +
          '<button class="btn btn-small btn-danger" data-act="del-provider" data-id="' + p.id + '">Remove</button>' +
        "</div>" + chips +
      "</div></article>";
  }).join("");
}

function renderModels() {
  const list = $("#modelList");
  if (!state.models.length) {
    list.innerHTML = '<div class="empty">No models registered yet.</div>';
    return;
  }
  const byProvider = {};
  state.models.forEach((m) => {
    (byProvider[m.providerId] = byProvider[m.providerId] || []).push(m);
  });
  const blocks = state.providers.map((p) => {
    const models = byProvider[p.id] || [];
    if (!models.length) return "";
    return '<article class="card"><header class="card-head"><div>' +
      '<div class="card-title">' + esc(p.name) + "</div>" +
      '<div class="card-sub">' + models.length + " model" + (models.length > 1 ? "s" : "") + "</div>" +
      "</div></header><div class=\"card-body\"><div class=\"chips\">" +
      models.map((m) => '<span class="chip ' + (m.enabled ? "chip-ok" : "chip-off") + '">' + esc(m.modelId) + "</span>").join("") +
      "</div></div></article>";
  }).filter(Boolean).join("");
  list.innerHTML = blocks || '<div class="empty">No models registered yet.</div>';
}

function renderSlots() {
  const deps = {};
  state.deployments.forEach((d) => { deps[d.slot] = d; });
  const usable = state.models.filter((m) => m.enabled);
  $("#slotList").innerHTML = ["A", "B", "C"].map((slot) => {
    const d = deps[slot];
    const opts = ['<option value="">- unassigned -</option>'].concat(usable.map((m) =>
      '<option value="' + m.id + '"' + (d && d.modelId === m.id ? " selected" : "") + ">" + esc(m.modelId) + "</option>"
    )).join("");
    return '<div class="slot slot-' + slot.toLowerCase() + '">' +
      '<div class="slot-badge">' + slot + "</div>" +
      '<select data-act="slot-model" data-slot="' + slot + '">' + opts + "</select>" +
      '<label class="switch"><input type="checkbox" data-act="slot-enabled" data-slot="' + slot + '"' +
        (d && d.enabled ? " checked" : "") + "><span></span></label>" +
      "</div>";
  }).join("");
}

async function renderDoctor() {
  try {
    const checks = await app().Doctor();
    $("#doctorList").innerHTML = checks.map((c) =>
      '<div class="check"><span class="check-dot ' + (c.ok ? "check-ok" : "check-fail") + '"></span>' +
      '<span class="' + (c.ok ? "check-ok" : "check-fail") + '">' + esc(c.name) + "</span>" +
      (c.note ? '<span class="check-note" title="' + esc(c.note) + '">' + esc(c.note) + "</span>" : "") +
      "</div>").join("");
  } catch (e) {
    console.error(e);
  }
}

async function run(label, fn) {
  toast(label);
  try {
    await fn();
    await refresh();
    await refreshLogs();
    toast(label + " done", "ok");
  } catch (e) {
    fail(e);
  }
}

document.addEventListener("click", async (ev) => {
  const t = ev.target.closest("[data-act]");
  if (!t) return;
  const act = t.dataset.act;
  const id = parseInt(t.dataset.id, 10);
  const slot = t.dataset.slot;
  try {
    if (act === "toggle-provider") {
      await app().SetProviderEnabled(id, t.checked);
      await refresh();
    } else if (act === "save-key") {
      const input = document.querySelector('[data-act="key"][data-id="' + id + '"]');
      const value = input ? input.value.trim() : "";
      if (!value) { toast("Paste an API key first", "err"); return; }
      await app().SaveCredential(id, "primary", value);
      if (input) input.value = "";
      await refresh();
      toast("API key stored in Windows Credential Manager", "ok");
    } else if (act === "add-model") {
      const input = document.querySelector('[data-act="model"][data-id="' + id + '"]');
      const value = input ? input.value.trim() : "";
      if (!value) { toast("Enter a model id first", "err"); return; }
      await app().AddModel(id, value, "");
      if (input) input.value = "";
      await refresh();
      toast("Model registered", "ok");
    } else if (act === "del-provider") {
      await app().DeleteProvider(id);
      await refresh();
      toast("Provider removed", "ok");
    } else if (act === "slot-enabled") {
      await app().SetDeploymentEnabled(slot, t.checked);
      await refresh();
    }
  } catch (e) {
    fail(e);
  }
});

document.addEventListener("change", async (ev) => {
  const t = ev.target.closest('[data-act="slot-model"]');
  if (!t) return;
  const slot = t.dataset.slot;
  const modelId = parseInt(t.value, 10);
  try {
    if (!modelId) {
      toast("Pick a model for slot " + slot, "err");
      await refresh();
      return;
    }
    await app().SetDeployment(slot, modelId, true);
    await refresh();
    toast("Slot " + slot + " assigned", "ok");
  } catch (e) {
    fail(e);
    await refresh();
  }
});

$("#btnAddProvider").addEventListener("click", () => {
  const form = $("#providerForm");
  form.classList.toggle("hidden");
  if (!form.classList.contains("hidden")) $("#pName").focus();
});

$("#pCancel").addEventListener("click", () => $("#providerForm").classList.add("hidden"));

$("#providerForm").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  try {
    await app().AddProvider($("#pName").value.trim(), $("#pBase").value.trim(), $("#pKind").value);
    $("#providerForm").classList.add("hidden");
    $("#pName").value = "";
    $("#pBase").value = "";
    await refresh();
    toast("Provider added", "ok");
  } catch (e) {
    fail(e);
  }
});

$("#btnStart").addEventListener("click", () => run("Starting gateway", () => app().Start()));
$("#btnStop").addEventListener("click", () => run("Stopping gateway", () => app().Stop()));
$("#btnRestart").addEventListener("click", () => run("Restarting gateway", () => app().Restart()));
$("#btnApply").addEventListener("click", () => run("Applying configuration", () => app().Apply()));

async function boot() {
  for (let i = 0; i < 60 && !window.go; i++) {
    await new Promise((r) => setTimeout(r, 250));
  }
  if (!window.go) {
    toast("Wails runtime unavailable", "err");
    return;
  }
  try {
    await refresh();
    await refreshLogs();
  } catch (e) {
    fail(e);
  }
  setInterval(() => { refresh().catch(() => {}); refreshLogs().catch(() => {}); }, 4000);
}

window.addEventListener("DOMContentLoaded", boot);

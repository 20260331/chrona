const state = {
  endpoint: localStorage.getItem("chrona.endpoint") || window.location.origin,
  apiKey: localStorage.getItem("chrona.apiKey") || "",
  route: "dashboard",
  tasks: [],
  runs: [],
  workers: [],
  selectedRun: null,
};

const $ = (selector) => document.querySelector(selector);
const $$ = (selector) => [...document.querySelectorAll(selector)];

const labels = {
  dashboard: ["OPERATIONS", "概览"], tasks: ["TASK DEFINITIONS", "任务"],
  runs: ["EXECUTION HISTORY", "运行记录"], workers: ["WORKER POOL", "Worker"], audit: ["AUDIT TRAIL", "审计"],
};

function apiURL(path) { return `${state.endpoint.replace(/\/$/, "")}${path}`; }
function escapeHTML(value) { const node = document.createElement("span"); node.textContent = value ?? ""; return node.innerHTML; }
function formatTime(value) { if (!value) return "-"; const date = new Date(value); return Number.isNaN(date) ? value : new Intl.DateTimeFormat("zh-CN", { month:"short", day:"numeric", hour:"2-digit", minute:"2-digit", second:"2-digit" }).format(date); }
function shortID(value) { return value ? `${value.slice(0, 8)}…` : "-"; }
function scheduleText(task) { const s = task.schedule || {}; return s.kind === "once" ? `一次 · ${formatTime(s.at)}` : `${s.expression || "-"} · ${s.timezone || "UTC"}`; }
function statusLabel(status) { return ({pending:"待执行", leased:"已领取", running:"运行中", retry_wait:"重试等待", cancelling:"取消中", succeeded:"成功", failed:"失败", cancelled:"已取消", dead_lettered:"死信", active:"活跃", draining:"排空中", offline:"离线"})[status] || status || "未知"; }
function statusBadge(status) { return `<span class="status ${escapeHTML(status)}">${escapeHTML(statusLabel(status))}</span>`; }
function toast(message, error = false) { const node = document.createElement("div"); node.className = `toast${error ? " error" : ""}`; node.textContent = message; $("#toast-region").append(node); window.setTimeout(() => node.remove(), 3600); }

async function request(path, options = {}) {
  if (!state.apiKey) throw new Error("请先配置 API Key");
  const headers = { Authorization: `Bearer ${state.apiKey}`, ...(options.headers || {}) };
  if (options.body && !headers["Content-Type"]) headers["Content-Type"] = "application/json";
  const response = await fetch(apiURL(path), { ...options, headers });
  const text = await response.text();
  let body = null;
  try { body = text ? JSON.parse(text) : null; } catch { body = text; }
  if (!response.ok) throw new Error(body?.error?.message || `请求失败：${response.status}`);
  return body;
}

async function fetchOperationalData() {
  const [tasks, runs, workers] = await Promise.all([
    request("/api/v1/tasks?limit=200"), request("/api/v1/runs?limit=100"), request("/api/v1/workers"),
  ]);
  state.tasks = tasks.items || [];
  state.runs = runs.items || [];
  state.workers = workers.items || [];
}

function setConnection(online, message) {
  $("#connection-dot").className = `connection-dot ${online ? "online" : "error"}`;
  $("#connection-text").textContent = message;
}

function renderDashboard() {
  const active = state.runs.filter((run) => ["pending", "leased", "running", "retry_wait", "cancelling"].includes(run.status));
  const failed = state.runs.filter((run) => ["failed", "dead_lettered"].includes(run.status));
  const metrics = [
    ["已启用任务", state.tasks.filter((task) => task.enabled).length, `${state.tasks.length} 个任务定义`],
    ["待处理运行", active.length, "等待或正在执行"],
    ["失败 / 死信", failed.length, "需要人工关注"],
    ["活跃 Worker", state.workers.filter((worker) => worker.status === "active").length, `${state.workers.length} 个已注册`],
  ];
  $("#metric-grid").innerHTML = metrics.map(([label, value, note]) => `<article class="metric"><span class="metric-label">${label}</span><strong class="metric-value">${value}</strong><span class="metric-note">${note}</span></article>`).join("");
  $("#recent-runs").innerHTML = state.runs.slice(0, 7).map((run) => `<tr><td><span class="mono">${shortID(run.task_id)}</span><span class="subtext">${taskName(run.task_id)}</span></td><td>${statusBadge(run.status)}</td><td>${run.attempt_count}/${run.max_attempts}</td><td>${formatTime(run.started_at || run.created_at)}</td><td class="row-actions"><button class="small-button" data-run-detail="${run.id}">详情</button></td></tr>`).join("") || emptyRow(5, "暂无运行记录");
  $("#worker-summary").innerHTML = state.workers.map((worker) => `<div class="worker-item"><div><div class="worker-name">${escapeHTML(worker.id)}</div><span class="subtext">${worker.max_concurrency} 并发 · ${formatTime(worker.last_heartbeat_at)}</span></div>${statusBadge(worker.status)}</div>`).join("") || "<p class=\"subtext\">尚未注册 Worker。</p>";
}

function renderTasks() {
  const term = $("#task-filter").value.trim().toLowerCase();
  const tasks = state.tasks.filter((task) => task.name.toLowerCase().includes(term));
  $("#task-list").innerHTML = tasks.map((task) => `<tr><td><strong>${escapeHTML(task.name)}</strong><span class="subtext">v${task.version} · ${escapeHTML(task.description || "未填写说明")}</span></td><td>${escapeHTML(task.kind)}</td><td>${escapeHTML(scheduleText(task))}</td><td>${statusBadge(task.enabled ? "active" : "offline")}</td><td>${escapeHTML(task.concurrency_policy)}</td><td>${formatTime(task.schedule?.next_run_at)}</td><td class="row-actions"><button class="small-button" data-task-trigger="${task.id}">触发</button><button class="small-button" data-task-toggle="${task.id}" data-enabled="${task.enabled}">${task.enabled ? "停用" : "启用"}</button></td></tr>`).join("") || emptyRow(7, "没有匹配的任务");
}

function renderRuns() {
  const status = $("#run-status-filter").value;
  const runs = status ? state.runs.filter((run) => run.status === status) : state.runs;
  $("#run-list").innerHTML = runs.map((run) => `<tr><td><span class="mono">${shortID(run.id)}</span><span class="subtext">${escapeHTML(run.trigger_type || "manual")}</span></td><td>${escapeHTML(taskName(run.task_id))}</td><td>${statusBadge(run.status)}</td><td>${run.attempt_count}/${run.max_attempts}</td><td>${formatTime(run.created_at)}</td><td class="row-actions"><button class="small-button" data-run-detail="${run.id}">详情</button></td></tr>`).join("") || emptyRow(6, "没有匹配的运行记录");
}

function renderWorkers() {
  $("#worker-list").innerHTML = state.workers.map((worker) => `<tr><td><strong>${escapeHTML(worker.id)}</strong></td><td>${statusBadge(worker.status)}</td><td><div class="capability-list">${(worker.capabilities || []).map((capability) => `<span class="capability">${escapeHTML(capability)}</span>`).join("") || "-"}</div></td><td>${worker.max_concurrency}</td><td>${formatTime(worker.last_heartbeat_at)}</td><td class="row-actions"><button class="small-button ${worker.status === "draining" ? "" : "danger"}" data-worker-toggle="${worker.id}" data-worker-status="${worker.status}">${worker.status === "draining" ? "恢复" : "排空"}</button></td></tr>`).join("") || emptyRow(6, "尚未注册 Worker");
}

function emptyRow(columns, message) { return `<tr><td colspan="${columns}" class="subtext">${message}</td></tr>`; }
function taskName(taskID) { return state.tasks.find((task) => task.id === taskID)?.name || shortID(taskID); }
function renderAll() { renderDashboard(); renderTasks(); renderRuns(); renderWorkers(); }

async function refresh() {
  try { await fetchOperationalData(); renderAll(); setConnection(true, "已连接"); }
  catch (error) { setConnection(false, "连接失败"); toast(error.message, true); }
}

function setRoute(route) {
  state.route = labels[route] ? route : "dashboard";
  $$(".view").forEach((view) => view.classList.toggle("active", view.id === `${state.route}-view`));
  $$(".nav-link").forEach((link) => link.classList.toggle("active", link.dataset.route === state.route));
  const [eyebrow, title] = labels[state.route]; $("#page-eyebrow").textContent = eyebrow; $("#page-title").textContent = title;
  $("#new-task-button").hidden = !["dashboard", "tasks"].includes(state.route);
}

async function openRun(runID) {
  try {
    const [run, events, logs] = await Promise.all([request(`/api/v1/runs/${runID}`), request(`/api/v1/runs/${runID}/events`), request(`/api/v1/runs/${runID}/logs`)]);
    state.selectedRun = run;
    $("#drawer-run-title").textContent = shortID(run.id);
    $("#drawer-run-meta").innerHTML = meta("状态", statusBadge(run.status)) + meta("任务", escapeHTML(taskName(run.task_id))) + meta("尝试", `${run.attempt_count}/${run.max_attempts}`) + meta("创建时间", formatTime(run.created_at)) + meta("结果", `<span class="mono">${escapeHTML(JSON.stringify(run.result || {}))}</span>`);
    $("#drawer-events").innerHTML = (events.items || []).map((event) => `<div class="event-item"><div class="event-type">${escapeHTML(event.type)}</div><div class="event-time">${formatTime(event.created_at)} · ${escapeHTML(JSON.stringify(event.data || {}))}</div></div>`).join("") || "<p class=\"subtext\">没有事件。</p>";
    $("#drawer-logs").textContent = (logs.items || []).map((line) => `[${line.stream}] ${line.message}`).join("\n") || "尚未记录日志。";
    $("#drawer-cancel").hidden = !["pending", "leased", "running", "retry_wait", "cancelling"].includes(run.status);
    $("#drawer-retry").hidden = !["failed", "dead_lettered", "cancelled"].includes(run.status);
    $("#run-drawer").hidden = false;
  } catch (error) { toast(error.message, true); }
}
function meta(label, value) { return `<div class="meta-item"><span class="meta-label">${label}</span><span class="meta-value">${value}</span></div>`; }

async function triggerTask(taskID) { try { await request(`/api/v1/tasks/${taskID}:trigger`, { method:"POST" }); toast("已创建手动运行"); await refresh(); } catch (error) { toast(error.message, true); } }
async function toggleTask(taskID, enabled) { const action = enabled === "true" ? "disable" : "enable"; try { await request(`/api/v1/tasks/${taskID}:${action}`, { method:"POST" }); toast(`任务已${action === "enable" ? "启用" : "停用"}`); await refresh(); } catch (error) { toast(error.message, true); } }
async function toggleWorker(workerID, status) { const action = status === "draining" ? "resume" : "drain"; try { await request(`/api/v1/workers/${workerID}:${action}`, { method:"POST" }); toast(`Worker 已${action === "drain" ? "进入排空" : "恢复"}`); await refresh(); } catch (error) { toast(error.message, true); } }
async function runAction(action) { if (!state.selectedRun) return; try { await request(`/api/v1/runs/${state.selectedRun.id}:${action}`, { method:"POST" }); toast(action === "cancel" ? "已请求取消" : "已重新入队"); $("#run-drawer").hidden = true; await refresh(); } catch (error) { toast(error.message, true); } }

function buildTask(form) {
  const values = Object.fromEntries(new FormData(form).entries());
  const isOnce = values.schedule_kind === "once";
  const at = isOnce ? new Date(values.schedule_value).toISOString() : null;
  if (isOnce && Number.isNaN(Date.parse(values.schedule_value))) throw new Error("一次性计划需要有效的日期时间");
  return { name:values.name, description:values.description, enabled:true, kind:values.kind, payload: values.kind === "http" ? { url:values.url, method:"GET" } : { command:["echo", "configure command payload through API"] }, required_capabilities: values.kind === "http" ? ["network:http"] : ["process:command"], schedule: { kind:values.schedule_kind, expression:isOnce ? undefined : values.schedule_value, at, timezone:values.timezone, misfire_policy:"run_once", max_catch_up_runs:10 }, retry: { max_attempts:Number(values.max_attempts), initial_backoff_seconds:Number(values.initial_backoff_seconds), max_backoff_seconds:3600, multiplier:2, jitter_ratio:.2 }, concurrency_policy:values.concurrency_policy, timeout_seconds:Number(values.timeout_seconds), labels:{} };
}

function configureEvents() {
  window.addEventListener("hashchange", () => setRoute(location.hash.slice(1)));
  $$(".nav-link").forEach((link) => link.addEventListener("click", () => setRoute(link.dataset.route)));
  $("#refresh-button").addEventListener("click", refresh);
  $("#settings-button").addEventListener("click", openSettings);
  $("#new-task-button").addEventListener("click", () => { $("#task-modal").hidden = false; });
  $$(".close-modal").forEach((button) => button.addEventListener("click", () => { $("#settings-modal").hidden = true; }));
  $$(".close-task-modal").forEach((button) => button.addEventListener("click", () => { $("#task-modal").hidden = true; }));
  $$(".close-drawer").forEach((button) => button.addEventListener("click", () => { $("#run-drawer").hidden = true; }));
  $("#settings-form").addEventListener("submit", async (event) => { event.preventDefault(); state.endpoint = $("#endpoint-input").value.replace(/\/$/, ""); state.apiKey = $("#api-key-input").value.trim(); localStorage.setItem("chrona.endpoint", state.endpoint); localStorage.setItem("chrona.apiKey", state.apiKey); $("#settings-modal").hidden = true; await refresh(); });
  $("#task-form").addEventListener("submit", async (event) => { event.preventDefault(); try { await request("/api/v1/tasks", { method:"POST", body:JSON.stringify(buildTask(event.currentTarget)) }); $("#task-modal").hidden = true; event.currentTarget.reset(); toast("任务已创建"); await refresh(); } catch (error) { toast(error.message, true); } });
  $("#task-filter").addEventListener("input", renderTasks); $("#run-status-filter").addEventListener("change", renderRuns); $("#audit-refresh").addEventListener("click", loadAudit);
  document.addEventListener("click", (event) => { const button = event.target.closest("button"); if (!button) return; if (button.dataset.runDetail) openRun(button.dataset.runDetail); if (button.dataset.taskTrigger) triggerTask(button.dataset.taskTrigger); if (button.dataset.taskToggle) toggleTask(button.dataset.taskToggle, button.dataset.enabled); if (button.dataset.workerToggle) toggleWorker(button.dataset.workerToggle, button.dataset.workerStatus); if (button.id === "drawer-cancel") runAction("cancel"); if (button.id === "drawer-retry") runAction("retry"); if (button.dataset.drawerTab) { $$(".tab-button").forEach((tab) => tab.classList.toggle("active", tab === button)); $("#drawer-events").classList.toggle("active", button.dataset.drawerTab === "events"); $("#drawer-logs").classList.toggle("active", button.dataset.drawerTab === "logs"); } });
  $("[name=schedule_kind]").addEventListener("change", (event) => { const input = $("[name=schedule_value]"); const once = event.target.value === "once"; input.value = once ? new Date(Date.now()+3600000).toISOString().slice(0,16) : "0 2 * * *"; input.placeholder = once ? "2026-08-24T02:00" : "0 2 * * *"; });
}

async function loadAudit() { try { const result = await request("/api/v1/audit-events?limit=100"); $("#audit-list").innerHTML = (result.items || []).map((event) => `<div class="audit-event"><strong>${escapeHTML(event.action || "事件")}</strong><time>${formatTime(event.created_at)}</time><div class="subtext">${escapeHTML(event.target_type || "-")} · ${escapeHTML(event.target_id || "-")}</div></div>`).join("") || "<p class=\"subtext\">当前没有可展示的审计记录。</p>"; } catch (error) { toast(error.message, true); } }
function openSettings() { $("#endpoint-input").value = state.endpoint; $("#api-key-input").value = state.apiKey; $("#settings-modal").hidden = false; }

configureEvents(); setRoute(location.hash.slice(1) || "dashboard");
if (state.apiKey) refresh(); else { setConnection(false, "需要 API Key"); openSettings(); }
window.setInterval(() => { if (state.apiKey) refresh(); }, 15000);

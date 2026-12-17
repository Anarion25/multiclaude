const FILTERS = [
  ["active", "En cours"],
  ["needs_you", "T'attendent"],
  ["review", "À relire"],
  ["done", "Terminés"],
  ["all", "Tous"],
];
const COUNT_KEY = { all: "all", active: "active", needs_you: "needsYou", review: "review", done: "done" };
const STATES = {
  working: ["En cours", "working"],
  blocked: ["Attend ta réponse", "blocked"],
  review_ready: ["À relire", "review"],
  done: ["Terminé", "done"],
  failed: ["Échec", "failed"],
  stopped: ["Arrêté", "stopped"],
};

const state = {
  filter: localStorage.getItem("filter") || "active",
  view: localStorage.getItem("view") || "grid",
  query: "",
};

const $ = (s) => document.querySelector(s);
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

function call(method, ...args) {
  return wails.Call.ByName(`main.DashboardService.${method}`, ...args);
}

function ago(iso) {
  const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
  if (s < 60) return "à l'instant";
  if (s < 3600) return `il y a ${Math.floor(s / 60)} min`;
  if (s < 86400) return `il y a ${Math.floor(s / 3600)} h`;
  return `il y a ${Math.floor(s / 86400)} j`;
}

function badge(st) {
  const [label, cls] = STATES[st] || [st, "stopped"];
  return `<span class="badge ${cls}">${esc(label)}</span>`;
}

function progress(t) {
  if (!t.total) return `<div class="progress empty"><span>Pas de checklist</span></div>`;
  return `<div class="progress"><div class="track"><div class="fill" style="width:${t.percent}%"></div></div>
    <span>${t.percent} %</span><small>${t.done}/${t.total} étapes</small></div>`;
}

function card(t) {
  return `<article class="card ${t.needsYou || t.state === "blocked" ? "attn" : ""}" data-id="${esc(t.id)}" tabindex="0">
    <div class="top"><span class="project">${esc(t.projectName || t.projectId)}</span>${badge(t.state)}</div>
    <h2>${esc(t.title || t.id)}</h2>
    ${progress(t)}
    ${t.currentStep ? `<p class="step"><b>Étape :</b> ${esc(t.currentStep)}</p>` : ""}
    ${t.summary ? `<p class="summary">${esc(t.summary)}</p>` : ""}
    ${t.needsYou ? `<p class="needs">${esc(t.needsYou)}</p>` : ""}
    <footer><span>${ago(t.reportedAt)}</span><span class="reply">Répondre</span></footer>
  </article>`;
}

function row(t) {
  return `<tr class="${t.needsYou || t.state === "blocked" ? "attn" : ""}" data-id="${esc(t.id)}" tabindex="0">
    <td class="project">${esc(t.projectName || t.projectId)}</td>
    <td><b>${esc(t.title || t.id)}</b>${t.needsYou ? `<div class="needs">${esc(t.needsYou)}</div>` : ""}</td>
    <td>${badge(t.state)}</td>
    <td class="pct">${progress(t)}</td>
    <td>${esc(t.currentStep)}</td>
    <td class="muted">${ago(t.reportedAt)}</td>
  </tr>`;
}

function renderFilters(counts) {
  $("#filters").innerHTML = FILTERS.map(([key, label]) =>
    `<button data-filter="${key}" class="${state.filter === key ? "on" : ""}">${label}<em>${counts?.[COUNT_KEY[key]] ?? 0}</em></button>`
  ).join("");
}

function renderEmpty(dir) {
  $("#content").innerHTML = `<div class="empty-state">
    <h2>Rien à afficher pour ce filtre</h2>
    <p>Les threads publient leur état dans <code>${esc(dir)}</code>. Dès qu'un fichier y arrive, il apparaît ici.</p>
  </div>`;
}

async function refresh() {
  try {
    const d = await call("Load", state.filter, state.query);
    renderFilters(d.counts);
    if (!d.threads.length) return renderEmpty(d.statusDir);
    $("#content").innerHTML = state.view === "grid"
      ? `<section class="grid">${d.threads.map(card).join("")}</section>`
      : `<table class="list"><thead><tr><th>Projet</th><th>Thread</th><th>Statut</th><th>Avancement</th><th>Étape en cours</th><th>Mis à jour</th></tr></thead>
         <tbody>${d.threads.map(row).join("")}</tbody></table>`;
    $("#status").textContent = `${d.threads.length} thread(s) · actualisé ${new Date().toLocaleTimeString("fr-FR")}`;
  } catch (e) {
    $("#status").textContent = `Erreur : ${e?.message || e}`;
  }
}

async function open(id) {
  try { await call("OpenThread", id); }
  catch (e) { $("#status").textContent = `Impossible d'ouvrir le thread : ${e?.message || e}`; }
}

document.addEventListener("click", (e) => {
  const f = e.target.closest("[data-filter]");
  if (f) { state.filter = f.dataset.filter; localStorage.setItem("filter", state.filter); return refresh(); }
  const v = e.target.closest("[data-view]");
  if (v) {
    state.view = v.dataset.view; localStorage.setItem("view", state.view);
    document.querySelectorAll("[data-view]").forEach((b) => b.classList.toggle("on", b === v));
    return refresh();
  }
  const item = e.target.closest("[data-id]");
  if (item) open(item.dataset.id);
});
document.addEventListener("keydown", (e) => {
  if (e.key === "Enter" && e.target.dataset?.id) open(e.target.dataset.id);
});

let timer;
$("#search").addEventListener("input", (e) => {
  clearTimeout(timer);
  timer = setTimeout(() => { state.query = e.target.value; refresh(); }, 200);
});

document.querySelectorAll("[data-view]").forEach((b) => b.classList.toggle("on", b.dataset.view === state.view));
wails.Events.On("threads:changed", refresh);
setInterval(refresh, 60_000); // rafraîchit les « il y a … »
refresh();

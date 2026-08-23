/* bem-rotor web console: load the example case, POST it to /api/bem,
   render the returned numbers, and build the Cp-lambda curve by calling
   /api/bem once per tip speed ratio. All numbers come from the Go
   solver. */

"use strict";

const input = document.getElementById("input");
const statusEl = document.getElementById("status");
const btnExample = document.getElementById("btnExample");
const btnSolve = document.getElementById("btnSolve");
const chkCurve = document.getElementById("chkCurve");

function setStatus(msg, cls) {
  statusEl.textContent = msg;
  statusEl.className = "status " + (cls || "");
}

function esc(s) {
  return String(s).replace(/[&<>"]/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;",
  }[c]));
}

function fmt(v, digits) {
  if (v === undefined || v === null || Number.isNaN(v)) return "-";
  return Number(v).toFixed(digits === undefined ? 4 : digits);
}

async function loadExample() {
  try {
    const r = await fetch("/api/example");
    const data = await r.json();
    input.value = JSON.stringify(data, null, 2);
    setStatus("示例已加载，点「计算」", "ok");
  } catch (e) {
    setStatus("加载示例失败: " + e.message, "err");
  }
}

async function postCase(body) {
  const r = await fetch("/api/bem", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  return { status: r.status, data: await r.json() };
}

function renderStationTable(stations) {
  const tb = document.querySelector("#stationTable tbody");
  tb.innerHTML = "";
  for (const s of stations) {
    tb.insertAdjacentHTML("beforeend",
      "<tr><td>" + fmt(s.radius_ratio, 3) + "</td><td>" + fmt(s.r, 2) + "</td>" +
      "<td>" + fmt(s.lambda_r, 2) + "</td><td>" + fmt(s.a, 4) + "</td>" +
      "<td>" + fmt(s.ap, 4) + "</td><td>" + fmt(s.alpha_deg, 2) + "</td>" +
      "<td>" + fmt(s.tip_loss, 3) + "</td><td>" + fmt(s.dt, 1) + "</td>" +
      "<td>" + fmt(s.dq, 1) + "</td></tr>");
  }
}

function renderResult(data) {
  if (data.error && data.stations.length === 0) {
    setStatus("错误: " + data.error, "err");
    document.querySelector("#stationTable tbody").innerHTML = "";
    document.getElementById("metrics").innerHTML = "";
    return;
  }
  if (data.converged) {
    setStatus("收敛 · " + data.iterations + " 次迭代 · 残差 " + fmt(data.residual, 1) + "e", "ok");
  } else {
    setStatus("未收敛: " + (data.error || "达到迭代上限"), "err");
  }
  document.getElementById("metrics").innerHTML =
    "Cp = <b>" + fmt(data.cp, 4) + "</b>" +
    " · Betz 上限 16/27 = <b>" + fmt(data.betz_limit, 4) + "</b>" +
    " · 占比 <b>" + fmt(data.cp_ratio * 100, 1) + "%</b>" +
    " · Ct = " + fmt(data.ct, 4) +
    " · 功率 = " + fmt(data.power_w / 1000, 1) + " kW";
  renderStationTable(data.stations);
}

async function solve() {
  let body;
  try {
    body = JSON.parse(input.value);
  } catch (e) {
    setStatus("JSON 解析失败: " + e.message, "err");
    return;
  }
  setStatus("计算中…", "");
  try {
    const { status, data } = await postCase(body);
    if (status === 400) {
      setStatus("错误: " + data.error, "err");
      return;
    }
    renderResult(data);
    if (chkCurve.checked && status === 200) {
      await drawCpCurve(body);
    } else {
      document.getElementById("curveNote").textContent = "";
    }
  } catch (e) {
    setStatus("请求失败: " + e.message, "err");
  }
}

/* The Cp-lambda curve is sampled by posting the same case back to
   /api/bem with the tip speed ratio changed, one request per lambda. */
async function drawCpCurve(baseBody) {
  const note = document.getElementById("curveNote");
  note.textContent = "采样中…";
  const lambdas = [3, 4, 5, 6, 7, 8, 9, 10];
  const points = [];
  for (const lambda of lambdas) {
    const body = JSON.parse(JSON.stringify(baseBody));
    body.tip_speed_ratio = lambda;
    try {
      const { status, data } = await postCase(body);
      if (status === 200 && data.converged) {
        points.push({ lambda: lambda, cp: data.cp });
      }
    } catch (e) {
      /* keep going; the curve just skips the failed sample */
    }
  }
  renderCpCurve(points);
  note.textContent = "每个采样点都来自一次 /api/bem（修改叶尖速比后重算），非前端写死。";
}

function renderCpCurve(points) {
  const svg = document.getElementById("curve");
  svg.innerHTML = "";
  if (points.length < 2) {
    const t = document.createElementNS("http://www.w3.org/2000/svg", "text");
    t.setAttribute("x", 340);
    t.setAttribute("y", 160);
    t.setAttribute("text-anchor", "middle");
    t.setAttribute("fill", "#64748b");
    t.textContent = "采样点不足，无法绘制";
    svg.appendChild(t);
    return;
  }
  const W = 680, H = 320;
  const padL = 50, padR = 20, padT = 20, padB = 40;
  const maxLambda = Math.max.apply(null, points.map((p) => p.lambda));
  const minLambda = Math.min.apply(null, points.map((p) => p.lambda));
  const maxCp = Math.max(0.65, Math.max.apply(null, points.map((p) => p.cp)) * 1.1);
  const x = (l) => padL + (l - minLambda) / (maxLambda - minLambda) * (W - padL - padR);
  const y = (c) => padT + (1 - c / maxCp) * (H - padT - padB);

  const betzY = y(16 / 27);
  const line = document.createElementNS("http://www.w3.org/2000/svg", "line");
  line.setAttribute("x1", padL); line.setAttribute("y1", betzY);
  line.setAttribute("x2", W - padR); line.setAttribute("y2", betzY);
  line.setAttribute("stroke", "#e11d48");
  line.setAttribute("stroke-dasharray", "6 4");
  svg.appendChild(line);
  const lbl = document.createElementNS("http://www.w3.org/2000/svg", "text");
  lbl.setAttribute("x", W - padR - 4);
  lbl.setAttribute("y", betzY - 6);
  lbl.setAttribute("text-anchor", "end");
  lbl.setAttribute("font-size", "11");
  lbl.setAttribute("fill", "#e11d48");
  lbl.textContent = "Betz 16/27";
  svg.appendChild(lbl);

  const poly = [];
  const dots = [];
  for (const p of points) {
    const px = x(p.lambda), py = y(p.cp);
    poly.push(px.toFixed(1) + "," + py.toFixed(1));
    const c = document.createElementNS("http://www.w3.org/2000/svg", "circle");
    c.setAttribute("cx", px); c.setAttribute("cy", py);
    c.setAttribute("r", 3.5);
    c.setAttribute("fill", "#2563eb");
    svg.appendChild(c);
    const t = document.createElementNS("http://www.w3.org/2000/svg", "text");
    t.setAttribute("x", px + 6); t.setAttribute("y", py - 6);
    t.setAttribute("font-size", "10");
    t.setAttribute("fill", "#475569");
    t.textContent = p.cp.toFixed(3);
    svg.appendChild(t);
  }
  const pl = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
  pl.setAttribute("points", poly.join(" "));
  pl.setAttribute("fill", "none");
  pl.setAttribute("stroke", "#2563eb");
  pl.setAttribute("stroke-width", 2);
  svg.appendChild(pl);

  const ax = document.createElementNS("http://www.w3.org/2000/svg", "line");
  ax.setAttribute("x1", padL); ax.setAttribute("y1", H - padB);
  ax.setAttribute("x2", W - padR); ax.setAttribute("y2", H - padB);
  ax.setAttribute("stroke", "#94a3b8");
  svg.appendChild(ax);
  const axl = document.createElementNS("http://www.w3.org/2000/svg", "text");
  axl.setAttribute("x", (padL + W - padR) / 2);
  axl.setAttribute("y", H - 10);
  axl.setAttribute("text-anchor", "middle");
  axl.setAttribute("font-size", "11");
  axl.setAttribute("fill", "#475569");
  axl.textContent = "叶尖速比 λ";
  svg.appendChild(axl);
}

btnExample.addEventListener("click", loadExample);
btnSolve.addEventListener("click", solve);
window.addEventListener("DOMContentLoaded", loadExample);

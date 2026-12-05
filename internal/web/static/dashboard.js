"use strict";

const byID = (id) => document.getElementById(id);
const fields = ["mean", "rms", "std", "min", "max", "peak_to_peak"];
const format = new Intl.NumberFormat("en", { maximumSignificantDigits: 4 });
const palette = getComputedStyle(document.documentElement);
const gridColor = palette.getPropertyValue("--line").trim();
const traceColor = palette.getPropertyValue("--trace").trim();
const traces = byID("traces");
const table = byID("statistics");
let rows = [];
let streamKey;
let latest;
let pendingPaint = false;

function updateText(element, value) {
  if (element.textContent !== value) element.textContent = value;
}

function setStatus(text, state) {
  const status = byID("status");
  updateText(status, text);
  status.dataset.state = state;
}

function add(parent, tag, text = "") {
  const element = document.createElement(tag);
  element.textContent = text;
  parent.append(element);
  return element;
}

function buildRows(stream) {
  traces.replaceChildren();
  table.replaceChildren();
  rows = stream.channels.map(({ label, unit }) => {
    const track = add(traces, "div");
    track.className = "trace";
    const identification = add(track, "div", label);
    identification.className = "trace-label";
    const scaleLabel = add(identification, "small");
    const canvas = add(track, "canvas");
    canvas.setAttribute("role", "img");
    canvas.setAttribute("aria-label", label + " waveform");
    const row = add(table, "tr");
    add(row, "th", label).scope = "row";
    add(row, "td", unit || "—");
    const cells = fields.map(() => add(row, "td"));
    return { canvas, scaleLabel, cells, unit, scale: 0 };
  });
  byID("waiting").hidden = true;
  updateText(byID("source"), stream.name + (stream.synthetic ? " · Synthetic, for development" : " · " + (stream.type || "LSL")));
}

function draw(row, samples, index, end, span, stats) {
  const { canvas } = row;
  const ratio = window.devicePixelRatio || 1;
  const width = Math.round(canvas.clientWidth * ratio);
  const height = Math.round(canvas.clientHeight * ratio);
  if (!width || !height) return;
  if (canvas.width !== width) canvas.width = width;
  if (canvas.height !== height) canvas.height = height;
  const context = canvas.getContext("2d");
  if (!context) return;
  const bound = Math.max(Math.abs(stats.min), Math.abs(stats.max), 1e-12);
  if (bound > row.scale) row.scale = Math.min(2 ** Math.ceil(Math.log2(bound)), Number.MAX_VALUE);
  updateText(row.scaleLabel, "±" + format.format(row.scale) + (row.unit ? " " + row.unit : ""));
  context.clearRect(0, 0, width, height);
  context.strokeStyle = gridColor;
  context.lineWidth = ratio;
  context.beginPath();
  context.moveTo(0, height / 2);
  context.lineTo(width, height / 2);
  for (let i = 1; i < 8; i++) {
    context.moveTo(i * width / 8, 0);
    context.lineTo(i * width / 8, height);
  }
  context.stroke();
  context.strokeStyle = traceColor;
  context.lineWidth = 1.25 * ratio;
  context.beginPath();
  samples.forEach((sample, position) => {
    const x = width * (1 - (end - sample.timestamp) / span);
    const y = height * (0.5 - 0.43 * (sample.values[index] / row.scale));
    if (position === 0) context.moveTo(x, y);
    else context.lineTo(x, y);
  });
  context.stroke();
}

function paint() {
  pendingPaint = false;
  if (!latest) return;
  const { stream, metrics, samples, window_seconds: span } = latest;
  const key = JSON.stringify([stream.uid, stream.name, stream.type, stream.synthetic, stream.channels]);
  if (key !== streamKey) {
    buildRows(stream);
    streamKey = key;
  }
  updateText(byID("rate"), format.format(metrics.rate_hz) + " Hz");
  updateText(byID("count"), format.format(metrics.count));
  updateText(byID("window"), format.format(span) + " s");
  updateText(byID("time-axis"), "−" + format.format(span) + " s to now");
  rows.forEach((row, index) => {
    const stats = metrics.channels[index];
    row.cells.forEach((cell, i) => updateText(cell, format.format(stats[fields[i]])));
    draw(row, samples, index, metrics.last_timestamp, span, stats);
  });
}

function schedulePaint() {
  if (pendingPaint) return;
  pendingPaint = true;
  requestAnimationFrame(paint);
}

new ResizeObserver(schedulePaint).observe(traces);

function connect() {
  const protocol = location.protocol === "https:" ? "wss:" : "ws:";
  const socket = new WebSocket(protocol + "//" + location.host + "/ws");
  let stale;
  socket.addEventListener("open", () => setStatus("Waiting for samples", "waiting"));
  socket.addEventListener("message", (event) => {
    latest = JSON.parse(event.data);
    setStatus("Live", "live");
    clearTimeout(stale);
    stale = setTimeout(() => setStatus("No recent samples", "waiting"), 3000);
    schedulePaint();
  });
  socket.addEventListener("close", () => {
    clearTimeout(stale);
    setStatus("Reconnecting", "waiting");
    setTimeout(connect, 1000);
  });
}
connect();

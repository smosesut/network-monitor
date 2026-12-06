const REFRESH_MS = 5000; // refresh every 5 seconds
const WINDOW_S = 300; // 5 minute window
const STEP = '15'; // 15 second resolution
const PALETTE = [
  '#60A5FF', // blue
  '#2DD4BF', // teal
  '#A78BFA', // violet
  '#22D3EE', // cyan
  '#38BDF8', // sky
  '#34D399', // emerald
  '#818CF8', // indigo
  '#C084FC', // purple
];


const charts = {}; // list of displayed charts
const FLEET_SEVERITIES = [
  { key: 'clear', label: 'No active alerts' },
  { key: 'info', label: 'Info' },
  { key: 'warning', label: 'Warning' },
  { key: 'critical', label: 'Critical' },
];

function summarizeFleetHealth(deviceIDs, alerts) {
  const severityByDevice = new Map(deviceIDs.map((id) => [id, 0]));
  let alertCount = 0;
  for (const alert of alerts) {
    if (!severityByDevice.has(alert.device_id)) continue;
    const severity = FLEET_SEVERITIES.findIndex(({ key }) => key === alert.severity);
    severityByDevice.set(alert.device_id, Math.max(severityByDevice.get(alert.device_id), severity));
    alertCount++;
  }

  const counts = FLEET_SEVERITIES.map(() => 0);
  for (const severity of severityByDevice.values()) counts[severity]++;
  return { counts, total: severityByDevice.size, alertCount };
}

function renderFleetHealth(summary) {
  const { counts, total, alertCount } = summary;
  const status = document.getElementById('fleet-health-summary');
  const breakdown = document.getElementById('fleet-health-breakdown');
  breakdown.hidden = total === 0;
  if (total === 0) {
    status.textContent = 'No monitored devices';
    return;
  }

  const worst = FLEET_SEVERITIES.filter((_, index) => counts[index] > 0).pop();
  const alertLabel = alertCount === 1 ? 'alert' : 'alerts';
  const message = `${worst.label} · ${total - counts[0]} of ${total} devices affected · ${alertCount} active ${alertLabel}`;
  if (status.textContent !== message) status.textContent = message;

  const segments = [];
  const labels = [];
  FLEET_SEVERITIES.forEach(({ key, label }, index) => {
    const count = counts[index];
    if (count > 0) {
      const segment = document.createElement('span');
      segment.className = `fleet-${key}`;
      segment.style.width = `${count / total * 100}%`;
      segments.push(segment);
    }
    const item = document.createElement('li');
    item.className = `fleet-${key}`;
    item.textContent = `${label} (${count})`;
    labels.push(item);
  });
  document.getElementById('fleet-health-bar').replaceChildren(...segments);
  document.getElementById('fleet-health-legend').replaceChildren(...labels);
}

let fleetHealthLoading = false;
let lastFleetHealthMessage = '';

async function refreshFleetHealth() {
  if (fleetHealthLoading) return;
  fleetHealthLoading = true;
  const status = document.getElementById('fleet-health-summary');
  try {
    const [devices, alerts] = await Promise.all([
      fetchDashboardList('/api/devices?configured=true', 'devices'),
      fetchDashboardList('/api/alerts?active=true', 'alerts'),
    ]);
    const deviceIDs = devices.map((d) => d.id);
    renderFleetHealth(summarizeFleetHealth(deviceIDs, alerts));
    lastFleetHealthMessage = status.textContent;
  } catch (err) {
    const message = lastFleetHealthMessage
      ? `Stale · ${lastFleetHealthMessage}`
      : 'Fleet health unavailable';
    if (status.textContent !== message) status.textContent = message;
    console.error('Failed to refresh fleet health:', err);
  } finally {
    fleetHealthLoading = false;
  }
}

const deviceColors = new Map();
let nextColor = 0;

function colorForDevice(name) {
  if (!deviceColors.has(name)) {
    deviceColors.set(name, PALETTE[nextColor % PALETTE.length]);
    nextColor++;
  }
  return deviceColors.get(name);
}

function initChart(id) {
  const chart = echarts.init(document.getElementById(id));
  window.addEventListener('resize', () => chart.resize());
  charts[id] = chart;
}

function renderChart(chart, result, unit) {
  const tsSet = new Set();
  for (const s of result) for (const [ts] of s.values) tsSet.add(ts * 1000)
  const grid = [...tsSet].sort((a, b) => a - b);
  const series = result.map((s, i) => {
    const name = s.metric.device || s.metric.instance || `series ${i}`;
    const color = colorForDevice(name);
    const byTS = new Map(s.values.map(([ts, v]) => [ts * 1000, parseFloat(v)]));
    const data = grid.map((ts) => [ts, byTS.has(ts) ? byTS.get(ts) : null])
    return {
      name,
      type: 'line',
      showSymbol: false,
      smooth: true,
      data,
      lineStyle: { color },
      itemStyle: { color },
    };
  });
  chart.setOption({
    backgroundColor: 'transparent',
    tooltip: { trigger: 'axis' },
    legend: {
      data: series.map((s) => s.name),
      textStyle: { color: '#d8d9da' },
      top: 0,
    },
    xAxis: {
      type: 'time',
      axisLabel: { color: '#8e8e8e' },
      axisLine: { lineStyle: { color: '#2a2e37' } },
      splitLine: { show: false },
    },
    yAxis: {
      type: 'value',
      name: unit,
      axisLabel: { color: '#8e8e8e' },
      splitLine: { lineStyle: { color: '#22252b' } },
    },
    graphic: series.length === 0 ? [{
      type: 'text',
      left: 'center',
      top: 'middle',
      style: {
        text: 'No Data',
        fill: '#8e8e8e',
        fontSize: 12
      }
    }] : [],
    series
  }, { notMerge: true });
}

async function refresh() {
  const end = Math.floor(Date.now() / 1000);
  const start = end - WINDOW_S;
  const status = document.getElementById('status');
  try {
    const [cpuTemp, cpuLoad, memUsage, uptime] = await Promise.all([
      fetchPromQueryRange('device_cpu_temp_c', start, end, STEP),
      fetchPromQueryRange('device_cpu_load_1m', start, end, STEP),
      fetchPromQueryRange('device_mem_usage_pct', start, end, STEP),
      fetchPromQueryRange('device_sys_uptime_ticks', start, end, STEP),
    ]);
    renderChart(charts.cpuTempChart, cpuTemp, 'C');
    renderChart(charts.cpuLoadChart, cpuLoad, '%');
    renderChart(charts.memUsageChart, memUsage, '%');
    renderChart(charts.uptimeChart, uptime, 'ticks');
    const total = cpuTemp.length + cpuLoad.length + memUsage.length + uptime.length;
    status.textContent = total === 0 ? 'No device data yet' : `Updated ${new Date().toLocaleTimeString()}`;
  } catch (err) {
    status.textContent = `Error: ${err.message}`;
    console.error('failed dashboard refesh:', err);
  }
}

document.addEventListener('DOMContentLoaded', () => {
  refreshFleetHealth();
  setInterval(refreshFleetHealth, REFRESH_MS);
  ['cpuTempChart', 'cpuLoadChart', 'memUsageChart', 'uptimeChart'].forEach(initChart);
  refresh();
  setInterval(refresh, REFRESH_MS);
})

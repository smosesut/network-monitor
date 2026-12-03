const REFRESH_MS = 5000; // refresh every 5 seconds
const WINDOW_S = 300; // 5 minute window
const STEP = '15'; // 15 second resolution
const PALETTE = ['#56A4FF', '#50E3C2', '#FFAE00', '#E02020', '#A78BFA', '#F472B6'];

const charts = {}; // list of displayed charts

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
  const series = result.map((s, i) => {
    const name = s.metric.device || s.metric.instance || `series ${i}`;
    const color = colorForDevice(name);
    return {
      name,
      type: 'line',
      showSymbol: false,
      smooth: true,
      data: s.values.map(([ts, v]) => [ts * 1000, parseFloat(v)]),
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
    const total = cpuTemp.length + cpuLoad.length + memUsage.lenght + uptime.length;
    status.textContent = total === 0 ? 'No device data yet' : `Updated ${new Date().toLocaleTimeString()}`;
  } catch (err) {
    status.textContent = `Error: ${err.message}`;
    console.error('failed dashboard refesh:', err);
  }
}

document.addEventListener('DOMContentLoaded', () => {
  ['cpuTempChart', 'cpuLoadChart', 'memUsageChart', 'uptimeChart'].forEach(initChart);
  refresh();
  setInterval(refresh, REFRESH_MS);
})

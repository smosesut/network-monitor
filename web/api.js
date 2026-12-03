async function fetchDashboardList(url, key) {
  const res = await fetch(url, { credentials: 'same-origin' });
  if (res.status === 401) redirectToLogin();
  if (!res.ok) throw new Error(`Request failed: ${res.status}`);
  const data = await res.json();
  if (!Array.isArray(data[key])) throw new Error(`Expected a ${key} list`);
  return data[key];
}

async function fetchPromQuery(query) {
  const url = `/api/metrics/v1/query?query=${encodeURIComponent(query)}`;
  const res = await fetch(url, { credentials: 'same-origin' });
  if (res.status === 401) {
    redirectToLogin();
    throw new Error('Unauthorized');
  }
  if (!res.ok) throw new Error(`query failed: ${res.status}`);
  const json = await res.json();
  if (json.status !== 'success') throw new Error(json.error || 'query error');
  return json.data.result;
}

async function fetchPromQueryRange(query, start, end, step) {
  const params = new URLSearchParams({ query, start, end, step });
  const res = await fetch(`/api/metrics/v1/query_range?${params}`, { credentials: 'same-origin' });
  if (res.status === 401) {
    redirectToLogin();
    throw new Error(`Unauthorized`);
  }
  if (!res.ok) throw new Error(`query_range failed: ${res.status}`);
  const json = await res.json();
  if (json.status !== 'success') throw new Error(json.error || `query_range error`);
  return json.data.result;
}

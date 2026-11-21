import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 5,
  duration: '30m'
};

const BASE = 'http://network-monitor:8080';
let loggedIn = false;

function login() {
  const res = http.post(`${BASE}/api/login`, JSON.stringify({ username: 'admin', password: 'changeme' }), {
    headers: { 'Content-Type': 'application/json' },
  });
  check(res, { 'login 200': (r) => r.status === 200 });
  return res.status === 200;
}

export default function () {
  if (!loggedIn) {
    loggedIn = login();
  }

  const res = http.get(`${BASE}/api/metrics/v1/query?query=up`);
  if (res.status === 401) {
    loggedIn = false;
  }
  check(res, { 'metrics 200': (r) => r.status === 200 });

  http.get(`${BASE}/`)
  http.get(`${BASE}/login.html`)
  sleep(1)
}

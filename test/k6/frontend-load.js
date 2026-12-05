import http from 'k6/http';
import { check, fail, sleep } from 'k6';

export const options = {
    vus: 20,
    duration: '2m',

    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<600'],
        http_req_waiting: ['p(95)<400']
    },
};

const BASE = 'http://network-monitor:8080';

// Login once with the default bootstrap admin creds, then reuses the token for all virtual users.
export function setup() {
    const res = http.post(
        `${BASE}/api/login`,
        JSON.stringify({
            username: 'admin',
            password: 'changeme'
        }),
        {
            headers: { 'Content-Type': 'application/json' },
            tags: { endpoint: 'login' },
            timeout: '15s'
        }
    );

  if (res.status !== 200) {
    fail(`login failed: status ${res.status}; ${res.body}`)
  }

  const cookies = res.cookies['token'];
  if (!cookies || cookies.length === 0) {
    fail(`login failed to return a cookie`);
  }
  return { token: cookies[0].value };
}

export default function (data) {
  const params = {
    headers: { Cookie: `token=${data.token}` },
    tags: { endpoint: 'metrics' },
    timeout: '15s',
  };

    const metricsRes = http.get(
        `${BASE}/api/metrics/v1/query?query=up`,
        params
    );

    check(metricsRes, {
        'Metrics status is 200': (r) => r.status === 200,
        'Metrics response under 1 second': (r) => r.timings.duration < 1000,
        'Metrics response contains success': (r) => r.body.includes('"status":"success"'),
        'Metrics response not empty': (r) => r.body.length > 0
    });

    const homeRes = http.get(`${BASE}/`, {
        tags: { endpoint: 'home' },
        timeout: '15s'
    });

    check(homeRes, {
        'Home status is 200': (r) => r.status === 200,
        'Home response under 1 second': (r) => r.timings.duration < 1000,
        'Home contains Network Monitor': (r) => r.body.includes('Network Monitor'),
        'Home response not empty': (r) => r.body.length > 0
    });

    // TODO: IDK if we actually want to include this in the test...
    const pageRes = http.get(`${BASE}/login.html`, {
        tags: { endpoint: 'login_page' },
        timeout: '15s'
    });

    check(pageRes, {
        'Login page status is 200': (r) => r.status === 200,
        'Login page not empty': (r) => r.body.length > 0
    });

    sleep(1);
}

import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    stages: [
        { duration: '15s', target: 50 },
        { duration: '30s', target: 250 },
        { duration: '1m', target: 25 },
        { duration: '25s', target: 500 },
        { duration: '15s', target: 0 }
    ],

    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<600'],
        http_req_waiting: ['p(95)<400']
    },
};

const BASE = 'http://network-monitor:8080';

let loggedIn = false;

function login() {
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

    check(res, {
        'Login status is 200': (r) => r.status === 200
    });

    return res.status === 200;
}

export default function () {

    
    if (!loggedIn) {
        loggedIn = login();
    }

    const metricsRes = http.get(
        `${BASE}/api/metrics/v1/query?query=up`,
        {
            tags: { endpoint: 'metrics' },
            timeout: '15s'
        }
    );

    if (metricsRes.status === 401) {
        loggedIn = false;
    }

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
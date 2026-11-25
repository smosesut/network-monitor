import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    vus: 10,
    duration: '30m',

    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<600'],
    },
};

const BASE = 'http://network-monitor:8080';

export default function () {

    const res = http.get(`${BASE}/`, {
        tags: { endpoint: 'homepage' },
        timeout: '15s'
    });

    check(res, {
        'Homepage status is 200': (r) => r.status === 200,
        'Homepage response under 1 second': (r) => r.timings.duration < 1000,
        'Homepage contains data': (r) => r.body.length > 0,
    });

    sleep(1);
}
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
    stages: [
      { duration: '15s', target: 500 },
      { duration: '30s', target: 2500 },
      { duration: '1m', target: 250 },
      { duration: '15s', target: 10 }
    ],

    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<600'],
    },
};

const BASE = 'http://web-service:80';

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

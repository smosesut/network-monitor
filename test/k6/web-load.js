import http from 'k6/http';
import { sleep } from 'k6';

export const options = {
  vus: 10,
  duration: '30m'
};

export default function () {
  http.get('http://web-service/')
  sleep(1)
}

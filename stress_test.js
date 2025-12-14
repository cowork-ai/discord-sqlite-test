import http from 'k6/http';
import { check } from 'k6';
import { randomString } from 'https://jslib.k6.io/k6-utils/1.2.0/index.js';
import { uuidv4 } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// Configuration: Stress Test Profile
export const options = {
  stages: [
    { duration: '30s', target: 50 },  // Ramp up to 50 users over 30s
    { duration: '1m', target: 50 },   // Stay at 50 users for 1 minute
    { duration: '30s', target: 700 }, // Ramp up to 100 users (heavy load)
    { duration: '1m', target: 700 },  // Stay at 100 users for 1 minute
    { duration: '30s', target: 0 },   // Ramp down to 0
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'],   // Error rate should be less than 1%
    http_req_duration: ['p(95)<200'], // 95% of requests should be under 200ms
  },
};

const myUuid = uuidv4();

export default function () {
  const url = 'http://localhost:8080/foos';

  // Generate dynamic payload
  const payload = {
    uuid: myUuid,
    version: `v-${randomString(5)}`,
  };

  // k6 automatically handles the Content-Type as 
  // 'application/x-www-form-urlencoded' when passing a simple object
  const res = http.post(url, payload);

  // Validate the response
  check(res, {
    'is status 200': (r) => r.status === 200,
  });
}

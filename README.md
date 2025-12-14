```
```
wjkoh@Woojongs-MacBook-Pro-2 ~/discord-sqlite-test [124]> k6 run stress_test.js

         /\      Grafana   /‾‾/
    /\  /  \     |\  __   /  /
   /  \/    \    | |/ /  /   ‾‾\
  /          \   |   (  |  (‾)  |
 / __________ \  |_|\_\  \_____/

     execution: local
        script: stress_test.js
        output: -

     scenarios: (100.00%) 1 scenario, 700 max VUs, 4m0s max duration (incl. graceful stop):
              * default: Up to 700 looping VUs for 3m30s over 5 stages (gracefulRampDown: 30s, gracefulStop: 30s)



  █ THRESHOLDS

    http_req_duration
    ✓ 'p(95)<200' p(95)=109.1ms

    http_req_failed
    ✓ 'rate<0.01' rate=0.00%


  █ TOTAL RESULTS

    checks_total.......: 2871681 13674.589642/s
    checks_succeeded...: 100.00% 2871681 out of 2871681
    checks_failed......: 0.00%   0 out of 2871681

    ✓ is status 200

    HTTP
    http_req_duration..............: avg=23.46ms min=44µs    med=3.75ms max=1.09s p(90)=72.13ms p(95)=109.1ms
      { expected_response:true }...: avg=23.46ms min=44µs    med=3.75ms max=1.09s p(90)=72.13ms p(95)=109.1ms
    http_req_failed................: 0.00%   0 out of 2871681
    http_reqs......................: 2871681 13674.589642/s

    EXECUTION
    iteration_duration.............: avg=23.51ms min=75.87µs med=3.8ms  max=1.09s p(90)=72.18ms p(95)=109.15ms
    iterations.....................: 2871681 13674.589642/s
    vus............................: 2       min=2            max=700
    vus_max........................: 700     min=700          max=700

    NETWORK
    data_received..................: 215 MB  1.0 MB/s
    data_sent......................: 577 MB  2.7 MB/s




running (3m30.0s), 000/700 VUs, 2871681 complete and 0 interrupted iterations
default ✓ [======================================] 000/700 VUs  3m30s
```
```

# Simulated Load with different user amount (Without payments):
> Note that in order to prevent hitting Stripe sandbox limits ~25 req/sec, virtual users (vus) dont buy anything.

**With 500 users**
```bash
./additional_tests/run_simulation.sh --vus 500 --sleep 1.0 --duration 2m --buy-prob 0.0 --review-prob 0.0
    HTTP
    http_req_duration..............: avg=378.12ms min=-1335057655ns med=56.49ms max=2.37s p(90)=1.23s p(95)=1.37s
      { expected_response:true }...: avg=378.12ms min=-1335057655ns med=56.49ms max=2.37s p(90)=1.23s p(95)=1.37s
    http_req_failed................: 0.00%  0 out of 43212
    http_reqs......................: 43212  369.266628/s
```


**With 1000 users**
```bash
./additional_tests/run_simulation.sh --vus 1000 --sleep 1.0 --duration 2m --buy-prob 0.0 --review-prob 0.0
    HTTP
    http_req_duration..............: avg=871.47ms min=-1631575021ns med=61.24ms max=4.27s p(90)=2.89s p(95)=3.14s
      { expected_response:true }...: avg=871.47ms min=-1631575021ns med=61.24ms max=4.27s p(90)=2.89s p(95)=3.14s
    http_req_failed................: 0.00%  0 out of 64029
    http_reqs......................: 64029  541.756288/s
```

By increasing vus over 1000 causes server to be saturated and running at its maximum physical perfomance capacity.

Queueing Delay bottleneck appears: going over 1000 vus causes CPU/database connections to queue (constantly full).
That is visible when you look at median values has increased significally.

**With 1500 users**
```bash
    HTTP
    http_req_duration..............: avg=1.37s min=-1724839797ns med=1.51s max=6.44s  p(90)=2.65s p(95)=3.16s
      { expected_response:true }...: avg=1.37s min=-1724839797ns med=1.51s max=6.44s  p(90)=2.65s p(95)=3.16s
    http_req_failed................: 0.00%  0 out of 76161
    http_reqs......................: 76161  628.480418/s
```


---

# Simulated Load with different user amount (With payments):

> Trying to hit Stripe sandbox limit. Critical amount is somewhere ~310 virtual users where time respond time goes above 5 sec.

**With 100 users**

```bash
 ./additional_tests/run_simulation.sh --vus 100 --sleep 1.0 --buy-prob 1.0 --duration 2m


    checks_total.......: 14401  119.00187/s
    checks_succeeded...: 97.88% 14096 out of 14401
    checks_failed......: 2.11%  305 out of 14401

    ✓ products list returned 200
    ✓ shipping methods returned 200
    ✓ registration successful
    ✓ added product to cart
    ✗ order created
      ↳  94% — ✓ 1781 / ✗ 109
    ✗ stripe payment intent confirmed
      ↳  88% — ✓ 1585 / ✗ 196
    ✓ order status transitioned to PAID
    ✓ review submitted successfully

    HTTP
    http_req_duration..............: avg=216.18ms min=58.46µs med=48.88ms max=1.95s p(90)=1s    p(95)=1.08s
      { expected_response:true }...: avg=213.43ms min=58.46µs med=13.43ms max=1.95s p(90)=1.01s p(95)=1.08s
    http_req_failed................: 2.11%  305 out of 14401
    http_reqs......................: 14401  119.00187/s
```


**With 250**
```bash
 ./additional_tests/run_simulation.sh --vus 250 --sleep 1.0 --buy-prob 1.0 --duration 2m

    checks_total.......: 34213  279.985477/s
    checks_succeeded...: 90.57% 30988 out of 34213
    checks_failed......: 9.42%  3225 out of 34213

    ✓ products list returned 200
    ✓ shipping methods returned 200
    ✓ registration successful
    ✓ added product to cart
    ✗ order created
      ↳  51% — ✓ 2779 / ✗ 2633
    ✗ stripe payment intent confirmed
      ↳  78% — ✓ 2187 / ✗ 592
    ✓ order status transitioned to PAID
    ✓ review submitted successfully

    HTTP
    http_req_duration..............: avg=195.87ms min=22.81µs med=54.51ms max=1.91s p(90)=521.85ms p(95)=1.03s
      { expected_response:true }...: avg=183.12ms min=22.81µs med=20.06ms max=1.91s p(90)=501.44ms p(95)=1.04s
    http_req_failed................: 9.42%  3225 out of 34213
    http_reqs......................: 34213  279.985477/s
```

**With 400**
```bash
 ./additional_tests/run_simulation.sh --vus 400 --sleep 1.0 --buy-prob 1.0 --duration 2m

    checks_total.......: 41969  281.495042/s
    checks_succeeded...: 86.98% 36506 out of 41969
    checks_failed......: 13.01% 5463 out of 41969

    ✓ products list returned 200
    ✓ shipping methods returned 200
    ✓ registration successful
    ✓ added product to cart
    ✗ order created
      ↳  39% — ✓ 2827 / ✗ 4312
    ✗ stripe payment intent confirmed
      ↳  61% — ✓ 1740 / ✗ 1087
    ✗ order status transitioned to PAID
      ↳  98% — ✓ 1707 / ✗ 33
    ✗ review submitted successfully
      ↳  98% — ✓ 1676 / ✗ 31

    HTTP
    http_req_duration..............: avg=358.54ms min=0s      med=181.15ms max=15s    p(90)=755.78ms p(95)=1.05s 
      { expected_response:true }...: avg=267.25ms min=41.24µs med=83.28ms  max=10.03s p(90)=708.56ms p(95)=1.02s 
    http_req_failed................: 13.01% 5463 out of 41969
    http_reqs......................: 41969  281.495042/s
```
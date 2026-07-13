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
    checks_total.......: 14573  116.829566/s
    checks_succeeded...: 98.05% 14289 out of 14573
    checks_failed......: 1.94%  284 out of 14573

    ✓ products list returned 200
    ✓ shipping methods returned 200
    ✓ registration successful
    ✓ added product to cart
    ✗ order created
      ↳  95% — ✓ 1813 / ✗ 91
    ✗ stripe payment intent confirmed
      ↳  89% — ✓ 1620 / ✗ 193
    ✓ order status transitioned to PAID
    ✓ review submitted successfully

    HTTP
    http_req_duration..............: avg=210.3ms  min=86.78µs med=48.61ms max=1.78s p(90)=967.96ms p(95)=1.04s
      { expected_response:true }...: avg=208.51ms min=86.78µs med=24.21ms max=1.78s p(90)=973.39ms p(95)=1.04s
    http_req_failed................: 1.94%  284 out of 14573
    http_reqs......................: 14573  116.829566/s
```


**With 250**
```bash
    checks_total.......: 34057  278.485595/s
    checks_succeeded...: 90.53% 30833 out of 34057
    checks_failed......: 9.46%  3224 out of 34057

    ✓ products list returned 200
    ✓ shipping methods returned 200
    ✓ registration successful
    ✓ added product to cart
    ✗ order created
      ↳  53% — ✓ 2871 / ✗ 2505
    ✗ stripe payment intent confirmed
      ↳  75% — ✓ 2154 / ✗ 717
    ✗ order status transitioned to PAID
      ↳  99% — ✓ 2152 / ✗ 2
    ✓ review submitted successfully

    HTTP
    http_req_duration..............: avg=199.13ms min=46.58µs med=56.28ms max=2.3s  p(90)=476.1ms  p(95)=1.03s
      { expected_response:true }...: avg=188.63ms min=46.58µs med=49.49ms max=2.3s  p(90)=469.84ms p(95)=1.05s
    http_req_failed................: 9.46%  3224 out of 34057
    http_reqs......................: 34057  278.485595/s
```

**With 320**
```bash
    checks_total.......: 40019  318.188875/s
    checks_succeeded...: 88.26% 35322 out of 40019
    checks_failed......: 11.73% 4697 out of 40019

    ✓ products list returned 200
    ✓ shipping methods returned 200
    ✓ registration successful
    ✓ added product to cart
    ✗ order created
      ↳  43% — ✓ 2898 / ✗ 3745
    ✗ stripe payment intent confirmed
      ↳  67% — ✓ 1960 / ✗ 938
    ✗ order status transitioned to PAID
      ↳  99% — ✓ 1946 / ✗ 14
    ✓ review submitted successfully

    HTTP
    http_req_duration..............: avg=251.71ms min=0s      med=151.22ms max=5.51s  p(90)=560.39ms p(95)=976.68ms
      { expected_response:true }...: avg=217.36ms min=101.8µs med=55.93ms  max=5.51s  p(90)=540.57ms p(95)=969.94ms
    http_req_failed................: 11.73% 4697 out of 40019
    http_reqs......................: 40019  318.188875/s
```
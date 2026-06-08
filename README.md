# Go SLO Lab

A small Go service for learning how service-level objectives work with Prometheus.

The app exposes four endpoints:

- `/health`: health check, excluded from the SLO examples
- `/fast`: a fast successful response
- `/slow`: a successful response that sleeps for 500 ms
- `/error`: randomly returns HTTP 500 around 30% of the time
- `/metrics`: Prometheus metrics

## What This Teaches

The service records two metrics:

- `app_http_requests_total{path,status}` counts requests by route and HTTP status.
- `app_http_requests_duration_seconds_bucket{path,le}` records request latency buckets.

Those metrics become two simple SLIs:

- Availability SLI: non-5xx requests divided by all user requests.
- Latency SLI: requests completed in 300 ms or less divided by all user requests.

The example SLOs in `slo-rules.yml` are intentionally modest:

- 95% availability over the learning window.
- 90% of requests faster than 300 ms.

Because `/slow` always takes 500 ms and `/error` fails randomly, you can generate bad traffic and watch the SLO ratios drop.

## Run Locally

```sh
go run .
```

Open another terminal and send traffic:

```sh
curl http://localhost:8080/fast
curl http://localhost:8080/slow
curl http://localhost:8080/error
curl http://localhost:8080/metrics
```

## Run With Prometheus

```sh
docker compose up --build
```

Prometheus will be available at:

```text
http://localhost:9090
```

Try these queries:

```promql
job:slo_availability:ratio5m
job:slo_latency:ratio5m
1 - job:slo_availability:ratio5m
1 - job:slo_latency:ratio5m
```

## Generate Traffic

Use a loop to make the SLOs move:

```sh
while true; do
  curl -s http://localhost:8080/fast > /dev/null
  curl -s http://localhost:8080/slow > /dev/null
  curl -s http://localhost:8080/error > /dev/null
  sleep 1
done
```

## SLO Building Blocks

An SLO usually starts from this shape:

```text
good events / total events
```

For availability, a good event is a request that did not return a server error.

```promql
sum(rate(app_http_requests_total{path!="/health",status!~"5.."}[5m]))
/
sum(rate(app_http_requests_total{path!="/health"}[5m]))
```

For latency, a good event is a request that landed in the 300 ms histogram bucket.

```promql
sum(rate(app_http_requests_duration_seconds_bucket{path!="/health",le="0.3"}[5m]))
/
sum(rate(app_http_requests_total{path!="/health"}[5m]))
```

The alert examples use fast burn-rate alerts. They are simplified for learning, but the idea is real: alert when the service is consuming the error budget much faster than the SLO allows.

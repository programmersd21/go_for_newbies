# Mini Project: Service Health Dashboard

## Goal
A backend service that aggregates health checks from multiple subsystems.

## Endpoints
```
GET /health          → overall status
GET /health/details  → per-component status
```

## Architecture
```
healthd/
├── main.go
├── checker/
│   ├── db.go       ← pings a DB
│   ├── cache.go    ← pings Redis/in-memory
│   └── disk.go     ← checks disk space
└── health/
    └── aggregator.go
```

## Response
```json
{
  "status": "degraded",
  "components": {
    "database": {"status": "ok", "latency_ms": 2},
    "cache":    {"status": "ok", "latency_ms": 0},
    "disk":     {"status": "warn", "message": "85% full"}
  }
}
```

## Steps
1. Define `Checker` interface: `Check(ctx) ComponentStatus`
2. Implement 3 checkers
3. Aggregate: ok + warn = degraded; any error = unhealthy
4. Cache results for 10 seconds
5. Expose HTTP endpoint

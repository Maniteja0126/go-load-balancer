# Go Load Balancer (Layer 7)

A simple **Layer-7 (HTTP) load balancer** implemented in **Go**, designed to demonstrate core load balancing concepts such as **round-robin routing, reverse proxying, health checks, and fault tolerance**.


---

## Features

- HTTP (Layer-7) load balancing
- Round-robin request distribution
- Reverse proxying using Go’s `httputil`
- Background health checks (`/health`)
- Routes traffic only to healthy backends
- Concurrency-safe routing logic
- Configurable health check interval
- Fail-fast behavior when no backends are available

---

## Architecture Overview

Client
↓
Go Load Balancer (L7)
↓
Backend Servers
├── backend-1
├── backend-2
└── backend-N

### Key Components
- **Load Balancer** – selects a backend and proxies requests
- **Backend Servers** – handle actual requests
- **Health Checker** – periodically checks backend health
- **Reverse Proxy** – forwards requests and responses transparently

---

## Load Balancing Strategy

The load balancer uses a **round-robin algorithm** with:
- An atomic counter for concurrency safety
- Health-aware routing (unhealthy servers are skipped)
- Fail-fast behavior when all backends are down

---

## Health Checks

- Each backend exposes a `/health` endpoint
- Health checks run **asynchronously** (off the request path)
- A backend is considered healthy only if `/health` returns `200 OK`
- If all backends are unhealthy, the load balancer returns `503 Service Unavailable`

---

## Running the Project

### 1. Start Backend Servers

Each backend should:
- Listen on a different port (e.g., `8080`, `8081`)
- Expose:
  - `/` – main response
  - `/health` – returns `200 OK`

Example:
```bash
go run backend.go


⸻

2. Start the Load Balancer

go run main.go

The load balancer listens on:

http://localhost:8000


⸻

3. Test Load Balancing

curl http://localhost:8000
curl http://localhost:8000
curl http://localhost:8000

Requests should be routed across different backends.

```

## Failure Testing
	1.	Stop one backend server
	2.	Wait for the health check interval
	3.	Observe traffic routed only to healthy servers
	4.	Stop all backends → Load balancer returns 503
	5.	Restart backends → Traffic resumes automatically

⸻

## Design Decisions

    •	Layer-7 Load Balancer
            Chosen to allow HTTP-aware routing and health checks.
	•	Health Checks off Request Path
            Prevents slow or failing backends from blocking client requests.
	•	Timeouts on Reverse Proxy
            Prevents hanging connections and cascading failures.
	•	Concurrency Safety
            Atomic counters and mutexes are used to avoid race conditions.



## Limitations

This implementation intentionally excludes:

	•	TLS termination
	•	Sticky sessions
	•	Rate limiting
	•	Authentication
	•	Metrics and observability
	•	Dynamic service discovery

These features are typically handled by mature infrastructure components.


## Possible Improvements
	•	Weighted round-robin
	•	Retry with exponential backoff
	•	Prometheus metrics
	•	Docker & Docker Compose integration
	•	Dynamic backend discovery
	•	Graceful shutdown support




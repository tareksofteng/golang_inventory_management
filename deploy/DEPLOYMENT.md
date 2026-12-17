# Deployment & Scaling

How to run this system in production, scale it horizontally behind a load
balancer, and the performance you can expect at scale.

## Horizontal scaling

The API is **stateless**: authentication uses JWTs, and all shared state lives in
MySQL. That means you can run as many API instances as you like and put them
behind a load balancer — any instance can serve any request.

1. Build once:

   ```bash
   go build -o inventory-api ./cmd/api
   (cd frontend && npm ci && npm run build)   # outputs frontend/dist
   ```

2. Run several API instances on different ports (systemd, Docker or a process
   manager), all pointing at the same database:

   ```bash
   APP_PORT=9001 APP_ENV=production ./inventory-api
   APP_PORT=9002 APP_ENV=production ./inventory-api
   APP_PORT=9003 APP_ENV=production ./inventory-api
   ```

3. Put NGINX in front as the load balancer — see
   [`nginx-load-balancer.conf`](./nginx-load-balancer.conf). It uses
   `least_conn` so each request goes to the least-busy instance, serves the Vue
   SPA, and marks a dead instance out of rotation automatically.

### One thing to know about scaling out

The brute-force login limiter keeps its counters **in memory, per instance**. With
several instances behind a load balancer each sees only its own share of login
attempts. For strict multi-instance brute-force protection, either:

- enable **sticky sessions** for `/api/v1/auth/login` at the load balancer, or
- move the limiter to a shared store (e.g. Redis) — it is isolated behind a small
  interface in `pkg/auth` for exactly this swap.

Everything else (sessions, data, reports) is fully stateless and scales without
changes.

## Load balancing ≠ speed

A load balancer spreads *traffic* across instances; it does **not** make an
individual query faster. Per-request speed at scale comes from the database and
query design in this project:

- **Pagination everywhere** — list endpoints never load a whole table.
- **Indexes** on the hot columns (product `name`, `sku`, `category_id`,
  `supplier_id`, and the usual foreign keys).
- **No N+1 queries** — associations are eager-loaded deliberately per call.

## Measured performance at 50,000 products

Seed a realistic catalogue and measure for yourself:

```bash
go run ./cmd/seeddemo        # loads up to 50,000 demo products
```

Response times observed locally with **50,000 products** (single API instance,
local MySQL):

| Operation                         | Response time |
| --------------------------------- | ------------: |
| Products list (paginated)         |         ~8 ms |
| Deep page (page 2,500)            |        ~16 ms |
| Product search                    |        ~21 ms |
| Low-stock filter                  |        ~10 ms |
| Reorder suggestions               |        ~26 ms |
| Dashboard summary                 |       ~146 ms |
| Stock report (all 50k in one call)|       ~381 ms |

Paginated screens (sales, purchases, stock, products, reports) stay in the
single/double-digit millisecond range, so the UI feels instant even with a large
catalogue. The only endpoints that grow with the catalogue are the full exports
and the whole-catalogue stock report (they return every row by design); for
catalogues far beyond this, paginate or stream those too.

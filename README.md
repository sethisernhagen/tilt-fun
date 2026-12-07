# devloop: a native Go and Vite dev loop under Tilt

Four small Go HTTP services and a Vite React UI, run as plain host processes
(no containers) and managed by [Tilt](https://tilt.dev). It is built to
measure edit-to-restart time and to show that Tilt only rebuilds the services
whose Go import graph includes the edited file.

## Prerequisites

- Go 1.22 or newer
- Node 20.19 or newer (for Vite 8)
- Tilt (tested with v0.38.0)
- `curl` (used by the readiness probes)

No Docker, Kubernetes or cloud services. All data is fake and in memory.

## Quick start

```sh
make up                                # start everything with file watching
open http://127.0.0.1:5173             # the UI
curl localhost:8080/orders/1001        # gateway -> orders -> payments
curl localhost:8080/inventory/widget   # gateway -> inventory
```

Stop with Ctrl+C in the `tilt up` terminal. Tilt stops every process it started.

## Layout

```
go.mod                 module example.com/devloop, standard library only
ports.json             single source of truth for ports (read by the Tiltfile)
Tiltfile               discovers Go services with one `go list`; adds the web UI
Makefile               see Make targets below
scripts/touch.sh       simulate an edit by rewriting a marker comment (file never grows)
scripts/measure.sh     time the leaf, shared and broad edits and check what restarted
cmd/gateway            :8080  GET /orders/{id} -> orders, GET /inventory/{sku} -> inventory
cmd/orders             :8081  GET /orders/{id}, prices the order via payments
cmd/payments           :8082  GET /quote?amount=N (cents), uses internal/pricing
cmd/inventory          :8083  GET /inventory/{sku}, does NOT import internal/pricing
internal/config        PORT and peer URLs from env (defaults mirror ports.json)
internal/httpx         JSON helpers, request logging, /healthz, JSON client, Serve
internal/pricing       pure pricing functions (orders and payments only)
internal/version       BuildTime, stamped with -ldflags at build time
web/                   Vite React UI on :5173; proxies /api/* to the gateway
web/go.mod             empty module so Go tooling at the root skips web/ and node_modules
```

Fake data: orders `1001`, `1002`; SKUs `widget`, `gadget`, `sprocket`.

Import graph (in-module packages only):

| service   | config | httpx | version | pricing |
|-----------|:------:|:-----:|:-------:|:-------:|
| gateway   | x      | x     | x       |         |
| orders    | x      | x     | x       | x       |
| payments  | x      | x     | x       | x       |
| inventory | x      | x     | x       |         |

Every Go service logs a startup line such as
`starting service=orders port=8081 build=2026-12-06T03:04:02Z`. The build value
changes on every rebuild, so the Tilt log shows when a restart picked up new
code.

## How the Tiltfile works

**Go services**

- A single `go list -f ... ./cmd/...` prints each main package followed by its
  transitive deps. The Tiltfile keeps the `example.com/devloop/...` entries,
  maps them to directories, and adds `go.mod` (and `go.sum` if it exists). That
  list becomes the resource's `deps`. Nothing is hardcoded per service.
- `.Deps` only covers non-test files, and `ignore=['**/*_test.go']` stops edits
  to test files from triggering rebuilds.
- `cmd` builds `bin/<svc>` with the BuildTime stamp, and `serve_cmd` runs it.
  PORT and the peer URLs go in `serve_env` (`env` would only reach `cmd`).
- `allow_parallel=True` lets builds overlap, up to `max_parallel_updates`
  (4 by default; `tilt up -- --parallel 2` lowers it).
- gateway waits for orders and inventory, and orders waits for payments.
  resource_deps only gate first startup: restarting payments does not restart
  orders.

**Web UI**

- `web-deps` runs `npm install` at startup and whenever `web/package.json`
  changes. It does not watch `package-lock.json`, because `npm install`
  rewrites that file on every run (even when nothing changed), which would make
  the resource re-trigger forever. After a lockfile-only change, trigger
  `web-deps` by hand in the Tilt UI.
- `web` runs `npm run dev`. It has no file deps on purpose: Vite watches `src/`
  and hot-reloads, so Tilt never restarts it. It waits for `web-deps` and
  `gateway`.
- The browser calls `/api/orders/1001`, and Vite forwards that to the gateway's
  `/orders/1001`, so no CORS setup is needed.

**Everything**

- Each resource's readiness probe curls `/healthz` and checks that the response
  names that resource (see Port conflicts below for why).
- `--services` runs a subset, and adds the subset's resource_deps
  automatically:

  ```sh
  tilt up -- --services inventory      # inventory only
  tilt up -- --services orders         # orders + payments
  tilt up -- --services web            # the UI and everything behind it
  ```

## Make targets

| target              | what it does |
|---------------------|--------------|
| `make up`           | `tilt up`, with file watching |
| `make ci`           | `tilt ci`: start everything, exit 0 once all resources are ready, then shut down |
| `make cold`         | `make ci` with an empty, throwaway Go build cache, timed |
| `make measure`      | time the leaf, shared and broad edits (see below) |
| `make test`         | `go test ./...` |
| `make touch-leaf`   | edit `cmd/inventory/main.go` (only inventory imports it) |
| `make touch-shared` | edit `internal/pricing/pricing.go` (orders and payments) |
| `make touch-broad`  | edit `internal/config/config.go` (all four Go services) |

`tilt down` is not used: it deletes Kubernetes and Docker Compose resources,
and this repo has neither.

## The experiment

The question: when you edit a file, does Tilt rebuild and restart only the
services that depend on it, and how long does it take for the new code to run?

Tilt does not know about Go. It watches a list of paths per resource and
rebuilds that resource when any of them changes. The Tiltfile builds those
lists from Go's import graph, so each edit below lands at a different spot in
that graph and should restart a different set of services.

| step | how | expected |
|------|-----|----------|
| 1. Cold start | `make ci` (warm Go cache) or `make cold` (empty cache) | all resources ready; gateway, then web, come up last |
| 2. Leaf edit | `make touch-leaf` | only inventory restarts |
| 3. Shared edit | `make touch-shared` | only orders and payments restart |
| 4. Broad edit | `make touch-broad` | all four Go services restart, at most `max_parallel_updates` building at once |
| 5. UI edit | edit `web/src/App.jsx` | no Tilt restarts; Vite hot-reloads the page |
| 6. Selective start | `tilt up -- --services inventory` | only inventory runs |

**Measuring.** `make measure` starts its own Tilt session, runs steps 2 to 4
three times each, and prints a table. A time runs from the edit to the last
expected `starting service=...` log line (build plus restart; the readiness
probe is not included). The script then waits 3s to catch unexpected restarts,
and it exits 1 if any edit restarted a different set of services than expected.
Use `RUNS=5` for more runs. Stop any running `tilt up` first.

**Throttling.** With four Go services and the default limit of 4, the broad
edit never hits the limit. Compare `PARALLEL=1 make measure` and
`PARALLEL=2 make measure` with the default to see the effect.

**What these numbers are.** The touch scripts only change a comment, so these
are best-case times: little code recompiles. A real edit that changes an
exported function makes Go recompile more of the packages that import it, and
takes longer.

### Reference results

Measured with `make measure` on Apple Silicon, Tilt v0.38.0, warm Go build
cache, all resources including the web UI running.

| edit | restarted | run 1 | run 2 | run 3 |
|------|-----------|-------|-------|-------|
| leaf | inventory | 0.87s | 0.94s | 0.88s |
| shared | orders, payments | 1.47s | 1.10s | 1.09s |
| broad | all four Go services | 1.41s | 1.37s | 1.42s |

Broad edit by `max_parallel_updates`: about 1.4s at 4, 1.6s at 2, 2.4s at 1.

Cold start: about 6.5 to 8s with a warm Go cache, and about 10s with
`make cold` (empty Go cache).

Not measured, only expected from the setup: hot reload in a real browser
(step 5; verified only that Vite serves the edited module with no Tilt
restart), and cold start for a partial `--services` selection.

Run `make measure` to get your own numbers in the same format as the reference
results, and `make cold` for an empty-cache cold start.

## Port conflicts

Services bind `127.0.0.1:PORT`, not `:PORT`. On macOS a wildcard bind can
succeed even when another process already holds `127.0.0.1:PORT`. The two
processes then share the port and requests reach either one. Binding loopback
makes a clash fail at startup with `bind: address already in use`.

The readiness probes check that `/healthz` names the expected resource. A
plain `http_get` probe only checks for a 200, so another app answering on the
same port would pass it, and `tilt ci` would report success before the real
service had started. That happened while building this repo, with an unrelated
app holding 127.0.0.1:8080.

If something else uses these ports on your machine, change `ports.json`. The
Tiltfile passes those values to every resource through env.

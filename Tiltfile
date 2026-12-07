# Native dev loop: Go services and a Vite UI run as plain host processes (no containers).
MODULE = 'example.com/devloop'
PORTS = read_json('ports.json')  # single source of truth for ports
RESOURCE_DEPS = {'gateway': ['orders', 'inventory'], 'orders': ['payments'],
                 'web': ['web-deps', 'gateway']}

# `tilt up -- --services orders --services payments` runs a subset.
config.define_string_list('services', usage='services to run (default: all)')
# `tilt up -- --parallel 2` lowers the build limit, to watch throttling happen.
config.define_string('parallel', usage='max_parallel_updates (default: 4)')
cfg = config.parse()
update_settings(max_parallel_updates=int(cfg.get('parallel', '4')))

# ONE go list call. For each main package under ./cmd it prints the package
# path followed by its transitive deps. .Deps comes from non-test files only,
# so imports made by _test.go files never create watch edges.
GO_LIST = "go list -f '{{if eq .Name \"main\"}}{{.ImportPath}} {{join .Deps \" \"}}{{end}}' ./cmd/..."

def module_dirs(pkgs):
    # Keep in-module packages and map import path -> repo-relative directory.
    prefix = MODULE + '/'
    return [p[len(prefix):] for p in pkgs if p.startswith(prefix)]

module_files = ['go.mod'] + (['go.sum'] if os.path.exists('go.sum') else [])

services = {}
for line in str(local(GO_LIST, quiet=True)).strip().splitlines():
    pkgs = line.split()
    if pkgs:
        services[pkgs[0].split('/')[-1]] = module_dirs(pkgs) + module_files
known = list(services.keys()) + ['web', 'web-deps']

# Selection: default to everything, then pull in resource_deps transitively.
# Starlark has no while loop or recursion, so iterate len(known) times;
# a dependency chain can never be longer than that.
enabled = list(cfg.get('services', known))
for s in enabled:
    if s not in known:
        fail('unknown service %r; known: %s' % (s, sorted(known)))
for _ in known:
    for s in list(enabled):
        enabled += [d for d in RESOURCE_DEPS.get(s, []) if d not in enabled]
config.set_enabled_resources(enabled)

# Every service learns every peer URL; each only reads the ones it needs.
PEER_ENV = {n.upper() + '_URL': 'http://127.0.0.1:%d' % p for n, p in PORTS.items()}
HEALTH_CHECK = "curl -fsS http://127.0.0.1:%d/healthz | grep -q '\"service\":\"%s\"'"
LDFLAGS = '-X %s/internal/version.BuildTime=$(date -u +%%Y-%%m-%%dT%%H:%%M:%%SZ)' % MODULE

for name, deps in services.items():
    port = PORTS[name]
    local_resource(
        name,
        # cmd runs through sh -c, so $(date) in LDFLAGS is expanded per build.
        cmd='go build -ldflags "%s" -o bin/%s ./cmd/%s' % (LDFLAGS, name, name),
        serve_cmd='bin/' + name,
        # serve_env reaches the long-running process; env would only reach cmd.
        serve_env=dict(PEER_ENV, PORT=str(port)),
        deps=deps,
        ignore=['**/*_test.go'],
        # local_resource builds run serially unless allow_parallel is set, which
        # would make max_parallel_updates meaningless.
        allow_parallel=True,
        resource_deps=RESOURCE_DEPS.get(name, []),
        # exec probe, not http_get: it checks /healthz names THIS service, so
        # another process squatting on the port cannot pass the probe.
        readiness_probe=probe(period_secs=1, exec=exec_action(
            ['sh', '-c', HEALTH_CHECK % (port, name)])),
        links=['http://127.0.0.1:%d/healthz' % port],
        labels=['go'],
    )

# Web UI. npm install runs at startup and when package.json changes. Not watching
# package-lock.json is deliberate: npm install rewrites it on every run (even
# with identical content), which would make this resource re-trigger forever.
local_resource('web-deps', cmd='npm install --no-audit --no-fund', dir='web',
    deps=['web/package.json'], labels=['web'])

# No deps on purpose: Vite watches src/ itself and hot-reloads, so Tilt must not
# restart it on every edit. It proxies /api to the gateway (see vite.config.js).
local_resource('web', serve_cmd='npm run dev', serve_dir='web',
    serve_env=dict(PEER_ENV, PORT=str(PORTS['web'])),
    resource_deps=RESOURCE_DEPS['web'],
    readiness_probe=probe(period_secs=1, exec=exec_action(
        ['sh', '-c', HEALTH_CHECK % (PORTS['web'], 'web')])),
    links=['http://127.0.0.1:%d' % PORTS['web']], labels=['web'])

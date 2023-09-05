# RaC — Recipe as Code

RaC turns an application's operational contract, the Recipe (`.rcp`), into a
running, verified environment by driving tools teams already use: OpenTofu or
Terraform, and Ansible. It is the engine underneath Radiant Stack.

Design: *Recipe as Code (RaC): Concept & Architecture* v0.2 (Claude Docs).

## Status

MVP towards v0.3. Implemented:

- `rcp validate [recipe.rcp]` parses a Recipe (HCL) and validates it against
  the schema. It makes no network calls.
- `rcp lock [recipe.rcp]` maps each block to a capability, picks an adapter
  and a backend, and pins them in the lock next to the Recipe
  (`recipe.rcp` → `recipe.lock`). An existing lock is honoured; a missing
  locked backend is an error, never a silent fallback.
- `rcp lock update` re-selects adapters and re-pins versions, keeping the
  backend choice.
- `rcp doctor [recipe.rcp]` shows detected backends and applies the rules of
  `rcp lock` to each phase, so the two agree about backends. It writes nothing,
  and it checks backends only.
- `rcp plan [recipe.rcp] [-out plan.json]` resolves and locks the Recipe,
  diffs it against the last applied state in `.rac/state.db`, classifies every
  change (no-op, in-place, restart, replace, migrate, forbidden) and orders the
  work into phases. It changes no infrastructure and never writes state.
- `rcp deploy plan.json [--recipe recipe.rcp] [--approve-replace]` runs a
  saved plan through Infrastructure, Wait for host, Host stack, TLS, Application
  and Evaluate. Only a passing evaluation records the deployment as applied and
  marks it READY; a failure marks it FAILED. Every run that started leaves a
  receipt in `.rac/receipts/` and in the state store. It refuses a stale or edited plan and ungated
  changes, checks credentials and secrets before creating anything, holds a
  per-deployment lease, stops if OpenTofu would delete anything the RaC plan
  did not approve, and pins the host key on first contact.
- `rcp status [name] [--recipe recipe.rcp]` shows the lifecycle state, the last
  order, evaluation and drift report from the state store. No network.
- `rcp evaluate [name] [--recipe recipe.rcp]` runs the derived and explicit
  checks once. It only reads, and needs no provider credentials or secrets.
- `rcp reconcile [name] [--recipe recipe.rcp]` reports drift using a backend
  plan, check-mode playbooks and the checks. It repairs nothing: v0.3 has report
  mode only. A Recipe following a branch reports drift when that branch moves.

Credentials come from `HCLOUD_TOKEN` and `CLOUDFLARE_API_TOKEN`; secrets come
from `RAC_SECRET_*` variables named after their path, so
`secret("production/app/postgres")` reads `RAC_SECRET_PRODUCTION_APP_POSTGRES`.
None of them is stored by RaC, but the DNS token stays on the host in
`/etc/rac/cloudflare.ini` because certificate renewal needs it.

## Server providers

Set `provider` in the `server` block. `location` is required everywhere except
Hetzner. The abstract sizes `2cpu-4gb` and `4cpu-8gb` map to a checked type where
the table says so; otherwise set `type`.

| `provider` | `location` example | Sizes | Credentials |
|---|---|---|---|
| `hetzner` | `nbg1` | yes | `HCLOUD_TOKEN` |
| `digitalocean` | `sgp1` | yes | `DIGITALOCEAN_TOKEN` |
| `linode` (Akamai) | `ap-south` | yes | `LINODE_TOKEN` |
| `vultr` | `sgp` | yes | `VULTR_API_KEY` |
| `gcp` | `asia-southeast1-b` (zone) | yes | `GOOGLE_PROJECT`, plus the provider's usual credentials |
| `aws` | `ap-southeast-1` | yes | The provider's usual credentials |
| `contabo` | `SIN` | `type` required, plus `image` | `CNTB_OAUTH2_CLIENT_ID`, `_CLIENT_SECRET`, `_USER`, `_PASS` |
| `upcloud` | `sg-sin1` | yes | `UPCLOUD_TOKEN`, or `UPCLOUD_USERNAME` and `UPCLOUD_PASSWORD` |
| `exoscale` | `ch-gva-2` | yes | `EXOSCALE_API_KEY`, `EXOSCALE_API_SECRET` |

**None of these has created a real server yet.** The adapters follow each
provider's documentation; `RAC_TOFU_VALIDATE=1 go test ./backend/tofu -run
Validate` checks them against the real provider schemas (it downloads every
provider).

Differences worth knowing:

- RaC works as root over SSH everywhere. On AWS, Google Cloud, Exoscale and
  UpCloud a cloud-init config allows root login with the deploy key only.
- AWS, Google Cloud and Exoscale deny traffic by default, so RaC opens
  ports 22, 80 and 443 to the world, and nothing else. A process without a proxy
  is not reachable from outside there.
- AWS and Google Cloud use the default network and reserve a static address.
- **Contabo** sells monthly contracts: `period` is one month, and removing the
  server cancels the contract rather than stopping a meter. Find `image` with
  `cntb get images`.

## Usage

```bash
make build
./bin/rcp validate examples/webapp-production.rcp
```

Exit codes: `0` valid, `1` the Recipe or the lock has errors, `doctor` found a
phase with no usable backend, an evaluation failed, or drift was found, `2` wrong
invocation or a run that could not finish.

## What a Recipe may hold

A Recipe can come from someone else, and running it must not run their code on
your machine. `rcp validate` therefore refuses, before anything is created:

- **Computation.** A value is a literal, a reference such as
  `datastore.redis.url`, `secret("<path>")`, or a string that interpolates
  those. Parentheses, operators, conditionals, `for` and splats are errors.
- **Literal secrets.** An environment name that looks sensitive (`DB_PASSWORD`,
  `SESSION_KEY`, `JWT`, `SENTRY_DSN`, and so on) cannot hold a literal string or
  number, and no URL can hold a password, or a token in an HTTP URL.
- **Unsafe names and sources.** `repository` is `https://`, `ssh://` or
  `user@host:path`, with no credentials; plain `http://` and local paths are
  refused. `ref`, `image`, the server's `type` and `image`, and every label have
  a fixed shape. An application label is at most 28 characters and cannot be a
  name PostgreSQL reserves. A Recipe name is at most 59.
- **What would fail after the server exists.** An impossible cron expression, a
  line break in an environment value, more than 256 replicas, an empty command,
  or an http check with no proxy and no web port.
- **Oversized input.** A file is at most 1 MiB, with lines of at most 16 KiB and
  at most 32 levels of nesting. The same limits apply to `recipe.lock`.

A `recipe.lock` can come from someone else too. It holds plain strings only, with
no expressions or control characters, and one known backend for each phase. Its
`constraint` is a record, not an input, so a lock cannot widen the versions this
`rcp` accepts.

`command`, `commands` and `environment` values stay free text. They run on the
server, as the application, which is what a Recipe is for.

Each place a value is used is protected as well, because a plan or the state can
be edited after validation. Values reach Ansible tagged `!unsafe`, so Jinja in
them stays text. OpenTofu rendering refuses `${` and `%{`. Shell commands on the
host quote every name.

## Layout

| Path | Purpose |
|---|---|
| `cmd/rcp` | CLI entry point |
| `internal/cli` | Command tree (cobra) |
| `internal/source` | Size, line and nesting limits applied before a Recipe or a lock is parsed |
| `recipe` | Schema, parser and validation; importable by Radiant Stack |
| `recipe/support.go` | Everything specific to the v0.3 scope |
| `adapter` | Adapter manifests and the compiled-in v0.3 registry |
| `backend` | Backend specs and detection (tofu, terraform, ansible-playbook) |
| `lock` | Reading and canonically writing the lock file; refuses anything `rcp` would not write |
| `resolve` | Capability → adapter → backend resolution |
| `model` | Desired model: the Recipe and its resolution as resources |
| `plan` | Diff, change classes and gates, phases, plan file |
| `plan/classify.go` | Change classification rules, readable as a table |
| `state` | Orchestration state store (SQLite, pure Go): applied model, phase records, outputs, lease, orders, lifecycle, evaluation and drift history |
| `backend/tofu` | OpenTofu adapters (servers in `servers.go`, Hetzner and Cloudflare in `adapters.go`), workspace rendering, runner, delete guardrail |
| `backend/ansible` | Host workspace rendering, secrets for a phase, ansible-playbook runner |
| `backend/sshhost` | Waiting for SSH and cloud-init, host key pinning, connections for checks |
| `adapter/roles` | Ansible roles embedded in the binary; part of each adapter's checksum |
| `secrets` | secret() resolution; environment variables for now |
| `evaluate` | Derived and explicit checks; they only read |
| `receipt` | The record of one Order, as JSON and for a terminal |
| `deploy` | Approval gates (`ApprovedPlan`), stale-plan check, preflight, phase executor, drift report |
| `internal/deploykey` | The dedicated ed25519 deploy key in `.rac/deploy_key` |
| `recipe/testdata/invalid` | Invalid Recipes with golden diagnostics |
| `examples` | Valid example Recipes, checked by tests and CI |

## Development

```bash
make tools   # install pinned golangci-lint and nilaway
make check   # lint, nil analysis, tests with the race detector
make golden  # rewrite golden files after an intended diagnostics change
```

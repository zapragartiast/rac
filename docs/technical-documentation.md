# RaC Technical Documentation

RaC (Recipe as Code) turns an application's operational contract, the Recipe (`.rcp`), into a running, verified environment. It drives tools teams already use: OpenTofu or Terraform for infrastructure, and Ansible for host configuration. RaC is the engine underneath Radiant Stack.

As of 2026-11-07.

## Overview

| Term | Meaning |
| --- | --- |
| Recipe | The `.rcp` file (HCL) that describes an application's environment. |
| Lock | `recipe.lock`, next to the Recipe. It pins the capability, adapter, backend and versions chosen for it. |
| Plan | A saved, classified diff between the Recipe and the last applied state. Written with `rcp plan`. |
| Order | One approved run of a plan through the deploy phases. |
| Receipt | The record of one Order, kept in `.rac/receipts/` and in the state store. |
| State store | `.rac/state.db`, a SQLite database written in pure Go. |
| Adapter | A compiled-in manifest that maps a capability to a backend and Ansible roles. |
| Backend | An external tool RaC runs: `tofu`, `terraform` or `ansible-playbook`. |

## Architecture

RaC is one Go module (`radiant/rac`) with one CLI, `rcp`. Each package has one job. Recipe parsing feeds resolution, planning, deployment and observation, and all state lives in one SQLite file per Recipe.

| Package | Responsibility |
| --- | --- |
| `cmd/rcp` | CLI entry point |
| `internal/cli` | Command tree (cobra) and exit codes |
| `recipe` | Schema, HCL parser, validation and v0.3 scope checks (`recipe/support.go`) |
| `adapter` | Adapter manifests and the compiled-in v0.3 registry |
| `resolve` | Capability → adapter → backend resolution |
| `lock` | Reads and writes the lock file canonically |
| `model` | Desired model: the Recipe as resources |
| `plan` | Diff, change classes and gates, phases, plan file |
| `deploy` | Approval gates, stale-plan check, preflight, phase executor, drift report |
| `backend/tofu` | OpenTofu adapters, workspace rendering, runner, delete guardrail |
| `backend/ansible` | Host workspace rendering, phase secrets, `ansible-playbook` runner |
| `backend/sshhost` | Waiting for SSH and cloud-init, host key pinning, connections for checks |
| `adapter/roles` | Ansible roles embedded in the binary |
| `secrets` | `secret()` resolution from environment variables |
| `internal/deploykey` | The dedicated ed25519 deploy key in `.rac/deploy_key` |
| `state` | SQLite state store: applied model, phase records, outputs, lease, orders, lifecycle, evaluation and drift history |
| `evaluate` | Derived and explicit checks; they only read |
| `receipt` | The record of one Order, as JSON and for a terminal |

An approved run of a plan stays inside `deploy`. It uses `backend/tofu` and `backend/ansible` for changes, `backend/sshhost` to reach the host, `evaluate` to judge the result, and `state` and `receipt` to record it.

## Language and model

A Recipe is one HCL file with a single `recipe` block. Its blocks describe what the application needs, not how to build it. `rcp` turns each block into capabilities, such as `compute.server/hetzner` or `runtime.node`, and an adapter provides each capability.

| Block | Holds |
| --- | --- |
| `recipe "<name>"` | Name and `version` |
| `domain` | `hostname`, `provider` (cloudflare), `tls` |
| `server` | `provider` (hetzner), `size`, `location`, `os` |
| `proxy "nginx"` | `source`, such as `distro` |
| `runtime "node"` or `"container"` | `version` (node) or `engine` (container) |
| `datastore "postgresql"` or `"redis"` | `version`, `role`, `extensions`, `credentials` |
| `application "<name>"` | `repository`, `ref`, `build`, `release`, `process`, `schedule`, `environment` |
| `evaluate` | `http` checks with `path` and `expect` status |
| `reconcile` | `mode` (`report`), `max_attempts`, `window` |

Values can refer to other resources, such as `datastore.postgresql.url`. `secret("production/app/postgres")` reads a credential at run time. The Recipe never stores the value.

RaC v0.3 accepts only part of the language. Each of these is reported as unsupported, not as an unknown block:

- `cluster`, `service`, `uses`, `output` and `observe` blocks
- A Recipe without an `application` block (a Platform Recipe)
- Runtimes other than `node` and `container`
- Reconcile modes other than `report`

See `examples/webapp-production.rcp` for a complete Recipe.

## Deployment flow

A deployment moves through five commands. Only the last one changes infrastructure.

1. `rcp validate` parses the Recipe and checks it against the schema. It makes no network calls.
2. `rcp lock` resolves each capability to an adapter and a backend, then pins them in `recipe.lock`.
3. `rcp plan -o plan.json` diffs the Recipe against the last applied state, classifies each change and orders the work into phases. It changes no infrastructure.
4. `rcp deploy plan.json` runs the phases in order. It refuses a stale plan and any change that is not allowed to run.
5. `rcp evaluate` and `rcp reconcile` check the running environment later, without changing it.

The phases run in this order. A phase is skipped when the Recipe has nothing for it.

| Phase | Backend | Does |
| --- | --- | --- |
| Infrastructure | OpenTofu or Terraform | Creates the server and DNS records |
| Wait for host | Built-in SSH | Waits for SSH and cloud-init, then pins the host key |
| Host stack | Ansible | Installs the proxy, the runtime, the datastores and Docker when used |
| TLS | Ansible (certbot) | Issues the certificate |
| Application | Ansible | Clones, builds, runs release commands, installs processes and schedules |
| Evaluate | Built-in | Runs the derived and explicit checks |

Each change has a class. The class decides whether it may run without approval.

| Class | Gate | Examples from `plan/classify.go` |
| --- | --- | --- |
| no-op | Allowed | Nothing differs |
| in-place | Allowed | New TLS certificate, changed schedule, added Postgres extension |
| restart | Allowed | Server size change, runtime or proxy change, new application release |
| replace | Needs `--approve-replace` | Hostname change, a resource recreated without data at risk |
| migrate | Blocked | Postgres version or role change, dropped extension |
| forbidden | Refused | Removing a data-bearing resource |

A deployment has one lifecycle state, stored in the state store:

- `PENDING`: never deployed
- `DEPLOYING`: a deploy is running
- `READY`: the last deploy passed its evaluation
- `HEALTHY`: the last evaluation or reconcile passed
- `DEGRADED`: the last evaluation or reconcile failed
- `FAILED`: the last deploy did not finish or did not pass

Only a passing evaluation marks a deployment as applied. Every run that started leaves a receipt in `.rac/receipts/` and in the state store.

## Backends and adapters

An adapter is a compiled-in manifest. It says which capability it provides, which backend runs it, which Ansible role it uses and which outputs it returns. When two adapters provide the same capability, the first one in the registry wins, so resolution is deterministic.

| Adapter | Provides | Backend | Notes |
| --- | --- | --- | --- |
| `hetzner-server` | `compute.server/hetzner` | OpenTofu or Terraform (`hcloud` provider) | Outputs `id`, `ipv4`, `ipv6` |
| `cloudflare-dns` | `dns.record/cloudflare` | OpenTofu or Terraform (`cloudflare` provider) | Outputs `fqdn` |
| `certbot-cloudflare` | `tls.certificate/cloudflare` | Ansible, role `certbot` | Outputs certificate and key paths |
| `nginx-ubuntu` | `proxy.nginx` | Ansible, role `nginx` | Option `source = "distro"` |
| `node-ubuntu` | `runtime.node` | Ansible, role `node` | Node versions 20, 22 and 24 |
| `docker-ubuntu` | `runtime.container` | Ansible, role `docker` | Option `engine = "docker"` |
| `app-systemd` | `app.processes` | Ansible, role `app` | Runs processes as systemd services and schedules as timers. Outputs `release_id` |
| `app-container` | `app.processes` | Ansible, role `app` | Used with the `container` runtime |
| `postgresql-pgdg` | Postgres datastore | Ansible, role `postgresql` | Supports extensions such as `pgvector` |
| `redis-ubuntu` | Redis datastore | Ansible, role `redis` | Cache role |

All v0.3 adapters target Ubuntu 24.04. Backend minimum versions are OpenTofu 1.8, Terraform 1.5 and Ansible 2.16. `rcp doctor` shows which backends are installed and whether they match the lock.

RaC reads credentials from the environment and stores none of them:

- `HCLOUD_TOKEN` for Hetzner Cloud
- `CLOUDFLARE_API_TOKEN` for Cloudflare DNS
- `RAC_SECRET_<PATH>` for each `secret("<path>")`. For example, `secret("production/app/postgres")` reads `RAC_SECRET_PRODUCTION_APP_POSTGRES`. Vault, Infisical and SOPS are planned.

The Cloudflare token is written to `/etc/rac/cloudflare.ini` on the host, because certificate renewal needs it.

RaC deploys with its own ed25519 key in `.rac/deploy_key`. Only the public key is sent to the provider. The host key is pinned on first contact.

## CLI reference

The binary is `rcp`. Build it with `make build`, which writes `bin/rcp`. Commands that take a Recipe default to `recipe.rcp` in the current directory.

| Command | What it does | Network | Main flags |
| --- | --- | --- | --- |
| `rcp validate [recipe.rcp]` | Parses and validates the Recipe | No | `--no-color` |
| `rcp doctor [recipe.rcp]` | Lists detected backends and versions, checked against the lock | Local | |
| `rcp lock [recipe.rcp]` | Resolves adapters and backends, pins them in `recipe.lock` | Local | `--allow-backend-drift` |
| `rcp lock update [recipe.rcp]` | Re-selects adapters and re-pins versions, keeping the backend choice | Local | `--allow-backend-drift` |
| `rcp plan [recipe.rcp]` | Locks the Recipe and shows classified changes | Changes no infrastructure | `-o`, `--out FILE`, `--allow-backend-drift`, `--no-color` |
| `rcp deploy plan.json` | Executes a saved plan, phase by phase | Yes | `--recipe FILE`, `--approve-replace`, `--no-color` |
| `rcp status [name]` | Shows lifecycle, last order, evaluation and drift from the state store | No | `--recipe FILE`, `--no-color` |
| `rcp evaluate [name]` | Runs the checks now | Yes, read-only | `--recipe FILE`, `--no-color` |
| `rcp reconcile [name]` | Reports drift from a backend plan, check-mode playbooks and the checks | Yes, read-only | `--recipe FILE`, `--no-color` |

`--no-color` is accepted by every command except doctor. The `-out` spelling used by OpenTofu users is accepted as well.

Exit codes are part of the contract, so scripts can tell the cases apart:

- `0`: valid, applied, or evaluated without failures
- `1`: the Recipe has errors, an evaluation failed, or drift was found
- `2`: a wrong invocation, unreadable input, or a run that could not finish

Example session:

```bash
make build
./bin/rcp validate examples/webapp-production.rcp
./bin/rcp lock examples/webapp-production.rcp
./bin/rcp plan examples/webapp-production.rcp -o plan.json
./bin/rcp deploy plan.json --recipe examples/webapp-production.rcp
./bin/rcp status webapp-production --recipe examples/webapp-production.rcp
```

## Testing and development

The module targets Go 1.26.0, as set in `go.mod`. The Makefile holds every routine task:

| Target | Runs |
| --- | --- |
| `make tools` | Installs the pinned golangci-lint v2.15.0 and nilaway |
| `make build` | Builds `bin/rcp` from `./cmd/rcp` |
| `make test` | `go test -race ./...` |
| `make lint` | golangci-lint, configured in `.golangci.yml` |
| `make nilaway` | Nil-pointer analysis for the `radiant/rac` packages |
| `make check` | Lint, nil analysis and tests |
| `make golden` | Rewrites golden files after an intended change to diagnostics |

`make golden` rewrites the golden files for Recipe diagnostics (`recipe/testdata/invalid/*.golden`) and for `recipe`, `resolve`, `backend/tofu` and `backend/ansible`. Review the diff after `make golden` before committing it.

CI (`.github/workflows/ci.yml`) runs on every push to `main` and on every pull request. It checks that `go mod tidy -diff` is clean, then runs lint, nil analysis, the race-enabled tests, and `rcp validate` on every file in `examples/`.

At the time of writing, the test suite has 102 test functions across the packages. A local `go test ./...` run passed every package with a test file. The Ansible tests take about 20 seconds because they run `ansible-playbook`. The tests in `backend/ansible/real_test.go` skip when `ansible-playbook` is not installed.

Shared test helpers live in `internal/testkit`.

## Known gaps

These points are open in the code as of 2026-11-07:

- **Uncommitted work.** The `status`, `evaluate` and `reconcile` commands, the `evaluate/` and `receipt/` packages, `state/history.go` and `deploy/observe.go` are not yet committed. Many other files are modified.
- **`rcp migrate` does not exist.** Changes of class `migrate` are blocked, and the messages tell the user to run `rcp migrate`. No way to run them is implemented.
- **`--allow-destroy` does not exist.** Changes of class `forbidden` are refused, and the message names this flag. No override is implemented.
- **Reconcile reports only.** `reconcile` never repairs drift. The v0.3 scope accepts only `mode = "report"`.
- **Narrow adapter set.** Only Hetzner, Cloudflare, nginx, Node, Docker, PostgreSQL and Redis are supported, on Ubuntu 24.04 only.
- **Secrets come from environment variables only.** Vault, Infisical and SOPS are planned.
- **Partial language.** Blocks listed under Language and model are reported as unsupported.
- **Spec and scope differ.** The design document is *Recipe as Code (RaC): Concept & Architecture* v0.2. The code targets the v0.3 MVP, and the README says so.

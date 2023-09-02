# RaC — Recipe as Code

RaC turns an application's operational contract, the Recipe (`.rcp`), into a
running, verified environment by driving tools teams already use: OpenTofu or
Terraform, and Ansible. It is the engine underneath Radiant Stack.

Design: *Recipe as Code (RaC): Concept & Architecture* v0.2 (Claude Docs).

## Status

Early MVP work towards v0.3. Implemented so far:

- `rcp validate [recipe.rcp]` parses a Recipe (HCL) and validates it against
  the schema. It makes no network calls.
- `rcp lock [recipe.rcp]` maps each block to a capability, picks an adapter
  and a backend, and pins them in the lock next to the Recipe
  (`recipe.rcp` → `recipe.lock`). An existing lock is honoured; a missing
  locked backend is an error, never a silent fallback.
- `rcp lock update` re-selects adapters and re-pins versions, keeping the
  backend choice.
- `rcp doctor [recipe.rcp]` shows detected backends and checks them against
  the lock.
- `rcp plan [recipe.rcp] [-out plan.json]` resolves and locks the Recipe,
  diffs it against the last applied state in `.rac/state.db`, classifies every
  change (no-op, in-place, restart, replace, migrate, forbidden) and orders the
  work into phases. It changes no infrastructure and never writes state.
- `rcp deploy plan.json [--recipe recipe.rcp] [--approve-replace]` runs a
  saved plan through Infrastructure, Wait for host, Host stack, TLS and
  Application, and stops before Evaluate. It refuses a stale plan and ungated
  changes, checks credentials and secrets before creating anything, holds a
  per-deployment lease, stops if OpenTofu would delete anything the RaC plan
  did not approve, and pins the host key on first contact.

Credentials come from `HCLOUD_TOKEN` and `CLOUDFLARE_API_TOKEN`; secrets come
from `RAC_SECRET_*` variables named after their path, so
`secret("production/app/postgres")` reads `RAC_SECRET_PRODUCTION_APP_POSTGRES`.
None of them is stored by RaC, but the DNS token stays on the host in
`/etc/rac/cloudflare.ini` because certificate renewal needs it.

## Usage

```bash
make build
./bin/rcp validate examples/webapp-production.rcp
```

Exit codes: `0` valid, `1` the Recipe has errors, `2` wrong invocation.

## Layout

| Path | Purpose |
|---|---|
| `cmd/rcp` | CLI entry point |
| `internal/cli` | Command tree (cobra) |
| `recipe` | Schema, parser and validation; importable by Radiant Stack |
| `recipe/support.go` | Everything specific to the v0.3 scope |
| `adapter` | Adapter manifests and the compiled-in v0.3 registry |
| `backend` | Backend specs and detection (tofu, terraform, ansible-playbook) |
| `lock` | Reading and canonically writing the lock file |
| `resolve` | Capability → adapter → backend resolution |
| `model` | Desired model: the Recipe and its resolution as resources |
| `plan` | Diff, change classes and gates, phases, plan file |
| `plan/classify.go` | Change classification rules, readable as a table |
| `state` | Orchestration state store (SQLite, pure Go): applied model, phase records, outputs, lease |
| `backend/tofu` | OpenTofu adapters (Hetzner, Cloudflare), workspace rendering, runner, delete guardrail |
| `backend/ansible` | Host workspace rendering, secrets for a phase, ansible-playbook runner |
| `backend/sshhost` | Waiting for SSH and cloud-init, host key pinning |
| `adapter/roles` | Ansible roles embedded in the binary; part of each adapter's checksum |
| `secrets` | secret() resolution; environment variables for now |
| `deploy` | Approval gates (`ApprovedPlan`), stale-plan check, preflight, phase executor |
| `internal/deploykey` | The dedicated ed25519 deploy key in `.rac/deploy_key` |
| `recipe/testdata/invalid` | Invalid Recipes with golden diagnostics |
| `examples` | Valid example Recipes, checked by tests and CI |

## Development

```bash
make tools   # install pinned golangci-lint and nilaway
make check   # lint, nil analysis, tests with the race detector
make golden  # rewrite golden files after an intended diagnostics change
```

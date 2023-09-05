# RaC User Guide

RaC reads one Recipe file that describes your application. It then builds the server, DNS, certificate and app for you. You run a few `rcp` commands, and you review each step before anything changes.

As of 2026-11-07.

## Before you start

You need:

- **Go 1.26** and **GNU make**, to build `rcp` from source.
- **OpenTofu 1.8 or later**, or **Terraform 1.5 or later**, to create servers and DNS records.
- **Ansible 2.16 or later**, which provides `ansible-playbook`, to configure the server.
- **A Hetzner Cloud API token**, and **a Cloudflare API token** that can edit DNS for your domain.
- **A domain managed by Cloudflare.**

RaC creates its own SSH key, so you do not set up SSH yourself. Servers must run Ubuntu 24.04, which is the only operating system RaC supports in this release.

## Install rcp

Run these commands in the repository folder. The build writes the binary to `bin/rcp`.

```bash
make build
./bin/rcp --version
```

To run `rcp` from any folder, copy `bin/rcp` to a folder on your `PATH`. The examples in this guide use `./bin/rcp`.

You only need `make tools` if you work on RaC itself. It installs the linters, not the tools that deploy an application.

## Write your first Recipe

A Recipe describes what your application needs. Copy `examples/webapp-production.rcp` to `recipe.rcp`, then change these values:

1. The `recipe` name, which also names the deployment.
2. `domain.hostname`, the public name of your app.
3. `application.repository` and `application.ref`, the Git repository and branch to deploy.
4. The `process` blocks, so each `command` starts your app.
5. Remove the `datastore` blocks you do not use. Keep the `runtime` block: an application needs one, and this release supports `node` and `container`.

A minimal Recipe looks like this:

```hcl
recipe "my-app" {
  version = "1.0.0"

  domain {
    hostname = "app.example.com"
    provider = "cloudflare"
    tls      = true
  }

  server {
    provider = "hetzner"
    size     = "4cpu-8gb"
    location = "nbg1"
    os {
      name    = "ubuntu"
      version = "24.04"
    }
  }

  proxy "nginx" {
    source = "distro"
  }

  runtime "node" {
    version = "22"
  }

  application "app" {
    repository = "git@example.com:company/my-app.git"
    ref        = "main"

    build {
      commands = ["npm ci", "npm run build"]
    }

    process "web" {
      command = "node dist/server.js"
      port    = 3000
    }
  }

  evaluate {
    http "health" {
      path   = "/health"
      expect = 200
    }
  }
}
```

The `evaluate` block lists checks that run after each deploy. Here the app must answer `/health` with status 200.

The `ref` decides what you deploy. A Recipe that follows a branch reports drift when that branch moves.

## Check and lock the Recipe

Run these three commands before you plan anything. None of them changes infrastructure.

```bash
./bin/rcp validate recipe.rcp
./bin/rcp lock recipe.rcp
./bin/rcp doctor recipe.rcp
```

- **`validate`** checks the syntax and the schema. It makes no network calls. A valid Recipe prints `Recipe my-app@1.0.0 is valid.` An invalid one prints the file, the line and the reason.
- **`lock`** chooses an adapter and a backend for each part of the Recipe, then writes `recipe.lock` next to it. Commit the lock file with the Recipe, so everyone deploys with the same choices.
- **`doctor`** lists the backends installed on your machine, with their versions, and checks them against the lock.

When you want newer adapters or backend versions, run `./bin/rcp lock update recipe.rcp`. It keeps the backend you chose before.

## Preview changes with plan

Run `plan` and save the result. It resolves and locks the Recipe, compares it with the last applied state, and changes no infrastructure.

```bash
./bin/rcp plan recipe.rcp -o plan.json
```

A first deploy of the example Recipe prints something like this, trimmed:

```text
Phase 1  Infrastructure  (opentofu)
  + server  hetzner-server  create  in-place
  + domain  cloudflare-dns  create  in-place

Phase 3  Host stack  (ansible)
  + proxy.nginx   nginx-ubuntu  create  in-place
  + runtime.node  node-ubuntu   create  in-place

Changes  7 to create, 0 to update, 0 to replace, 0 to destroy, 0 unchanged
Gate     every change runs without approval
```

Read the output like this:

- Each `+` line is one resource. It shows the adapter, the action (create, update, replace or destroy) and the change class (`in-place` here).
- Each phase is a step that `deploy` runs, in order. The name in brackets is the tool that runs it.
- The `Gate` line says whether any change needs your approval. The section Approvals and change classes explains the gates.

`plan.json` is what `deploy` runs. If the Recipe, the lock or the applied state changes after you save the plan, `deploy` refuses it as a stale plan. Run `plan` again, then deploy the new file. `-out` also works, as in OpenTofu.

## Deploy a saved plan

Deploy the plan file you saved, with the Recipe it came from:

```bash
./bin/rcp deploy plan.json --recipe recipe.rcp
```

`deploy` runs the phases in order: Infrastructure, Wait for host, Host stack, TLS, Application and Evaluate. It prints each phase as it runs. Before it creates anything, it checks that the credentials and secrets are present. It also holds a lease on the deployment, so only one deploy of the same deployment runs at a time.

Two safety rules apply:

- If `tofu` would delete anything the plan did not approve, `deploy` stops.
- The first time it reaches the server, `deploy` pins the server's SSH host key. If the key changes later, the deploy stops rather than trusting the new key.

The result is one of two states:

- **READY**: every check in the Evaluate phase passed. The deployment is now recorded as applied.
- **FAILED**: a phase or a check failed. The deployment is not recorded as applied. Fix the cause, then run `plan` again and deploy the new plan.

Each deploy leaves a receipt in `.rac/receipts/`. Changes of class `replace` need your approval. Pass `--approve-replace` to allow them, as in the second command below:

```bash
./bin/rcp deploy plan.json --recipe recipe.rcp --approve-replace
```

## Check a running deployment

Three commands look at a deployment after it is live. The name defaults to the one in the Recipe.

```bash
./bin/rcp status --recipe recipe.rcp
./bin/rcp evaluate --recipe recipe.rcp
./bin/rcp reconcile --recipe recipe.rcp
```

- **`status`** shows what RaC already knows: the lifecycle state, the last applied version, the last order, and the last evaluation and drift report. It reads the state store only, so it makes no network calls. Before the first deploy it prints `nothing deployed yet`.
- **`evaluate`** runs the checks now. It reads the environment and changes nothing. It needs the deploy key from the first deploy, so run it only after a deploy.
- **`reconcile`** compares the running environment with what was applied. It uses a backend plan, check-mode playbooks and the checks. It reports drift but repairs nothing. In this release, reconcile runs in report mode only.

A passing `evaluate` or `reconcile` moves a deployment to `HEALTHY`. A failing one moves it to `DEGRADED`. Both commands exit with code `1` when they find a failure or drift, so you can use them in a script.

## Credentials and secrets

RaC does not store your tokens or secrets. You set them as environment variables in the shell or the CI system that runs `rcp`:

```bash
export HCLOUD_TOKEN="<your Hetzner token>"
export CLOUDFLARE_API_TOKEN="<your Cloudflare token>"
export RAC_SECRET_PRODUCTION_APP_POSTGRES="<the Postgres password>"
```

Each `secret("<path>")` in a Recipe reads the variable named after its path. Capital letters and digits stay, lower-case letters become upper case, and every other character becomes `_`. So `secret("production/app/postgres")` reads `RAC_SECRET_PRODUCTION_APP_POSTGRES`. A secret value is held in memory only while the phase that needs it runs.

Two things to know:

- The Cloudflare token is copied to `/etc/rac/cloudflare.ini` on the server, because certificate renewal needs it. Rotate the token if you retire the server.
- The `.rac/` folder holds the state store, the deploy key and the rendered workspaces. It is already in `.gitignore`. Never commit `.rac/deploy_key`.

## Approvals and change classes

Every change has a class. The class decides whether `deploy` may run it.

| Class | What it means | What you do |
| --- | --- | --- |
| `no-op` | Nothing differs | Nothing |
| `in-place` | Updated without interruption, such as a new certificate | Nothing; it runs |
| `restart` | Updated with a short interruption, such as a server resize or a new release | Nothing; it runs |
| `replace` | Recreated, with no data at risk | Approve it with `--approve-replace` |
| `migrate` | Data must move or change, such as a Postgres major upgrade | Blocked. This release has no `rcp migrate`, so do not deploy the plan |
| `forbidden` | Would destroy production data | Refused. This release has no override |

A resource with several changes takes the highest class among them. Read the `Gate` line of `plan` first. If it says a change is blocked or refused, change the Recipe so that the change is no longer needed.

## Troubleshooting and exit codes

Every command exits with one of three codes, so scripts can tell the cases apart:

- `0`: success
- `1`: the Recipe has errors, an evaluation failed, or drift was found
- `2`: a wrong command or flag, unreadable input, or a run that could not finish

| What you see | Likely cause | What to do |
| --- | --- | --- |
| Errors with a file and line number from `validate` | The Recipe has a syntax or schema error | Fix the line shown, then run `validate` again |
| `Missing runtime` | An `application` has no `runtime` block | Add a `runtime` block. This release supports `node` and `container` |
| `stale plan` from `deploy` | The Recipe, the lock or the applied state changed after `plan` | Run `plan` again and deploy the new file |
| `needs approval (--approve-replace)` | The plan has a change of class `replace` | Add `--approve-replace` to `deploy` |
| `nothing has been applied` from `evaluate` or `reconcile` | No successful deploy exists yet | Deploy first, then check |
| `host key changed` | The server presents a different SSH key from the pinned one | Check that the server is the one you expect before going on |
| `<tool> not found on PATH` | OpenTofu, Terraform or Ansible is not installed | Install it, then check with `rcp doctor` |
| `Backend version outside the lock` | An installed backend does not match the locked version range | Install a matching version, or see the note below |
| `Not supported in RaC v0.3` | The Recipe uses a block that belongs to a later release | Remove the block. The list is in the technical documentation, under Language and model |
| A deploy ends in `FAILED` | A phase or a check failed | Run `rcp status`, then read the receipt in `.rac/receipts/` |

`lock` and `plan` accept `--allow-backend-drift`, which accepts an installed backend that falls outside the locked version range. Use it only when you have checked that version yourself.

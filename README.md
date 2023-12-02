# Recipe as Code

Describe an application's environment in one file. `rcp` provisions it, deploys the app and checks that it actually works, by driving the tools you already use: OpenTofu or Terraform, and Ansible.

> [!WARNING]
> **This is `1.0.0-alpha.2`.** `rcp deploy` and `rcp destroy` have run end to end only against stand-in tools, never against a real cloud provider. The Recipe language, the lock and the plan file can still change. Try it on something you can afford to lose. See [Status](#status) for what is proven and what is not.

## Why RaC

Deploying one web app usually touches a Terraform module, a playbook, a CI pipeline, a monitoring tool and a wiki page. Each one is right on its own, but they share no model. So the server IP gets copied into an inventory by hand, success means exit code 0, and a hand-edited NGINX config goes unnoticed until something breaks.

Kubernetes solved this with controllers. Plain VMs, where plenty of web apps still run, have nothing like them.

A Recipe is the contract that is missing: what an application needs, how its parts relate, and what healthy means. `rcp` works out how to satisfy it, hands the real work to OpenTofu and Ansible, passes outputs between them, and judges the result against the Recipe.

RaC fits when your workloads run on VMs, your stack is mainstream (web processes, workers, a relational database, a cache), and your team already trusts OpenTofu and Ansible. It does not replace those tools, and it is not a general-purpose infrastructure language.

## A Recipe

```hcl
recipe "webapp" {
  version = "1.0.0"

  domain {
    hostname = "app.example.com"
    provider = "cloudflare"
    tls      = true
  }

  server {
    provider = "aws"
    type     = "t3.medium"
    location = "ap-southeast-1"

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

  datastore "postgresql" {
    version     = "18"
    role        = "primary"
    credentials = secret("production/app/postgres")
  }

  application "app" {
    repository = "git@example.com:company/app.git"
    ref        = "main"

    build {
      commands = ["npm ci", "npm run build"]
    }

    process "web" {
      command = "node dist/server.js"
      port    = 3000
    }

    environment = {
      NODE_ENV     = "production"
      DATABASE_URL = datastore.postgresql.url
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

That is the whole contract. You write no inventory, no NGINX config and no systemd unit. `datastore.postgresql.url` is filled in at deploy time, and `secret()` reads its value from the environment, so it never enters the file.

The ingredients (`domain`, `server`, `proxy`, `runtime`, `datastore`) say what the application needs, and `evaluate` adds to the checks `rcp` derives by itself. Complete examples are in [`examples/`](examples), including [the same app shipped as a container image](examples/webapp-container.rcp).

## Getting started

### Build

There are no binary releases yet. You need Go 1.26 or later and GNU make. `go.mod` names Go 1.27.4 as the toolchain, so an older Go downloads 1.27.4 the first time it builds `rcp`, unless you set `GOTOOLCHAIN=local`.

```bash
git clone https://github.com/zapragartiast/rac.git
cd rac
make build
./bin/rcp --version
```

### Try it without a cloud account

```bash
mkdir demo && cd demo
cp ../examples/webapp-production.rcp recipe.rcp

../bin/rcp validate
../bin/rcp doctor
../bin/rcp plan -out plan.json
```

`validate` needs nothing else and makes no network calls. `doctor` and `plan` need OpenTofu 1.8 or later, or Terraform 1.5 or later, and Ansible 2.16 or later. `plan` changes no infrastructure. It pins your tools in `recipe.lock` and shows what a deploy would do:

```text
Recipe       webapp-production@1.0.0
Lock         recipe.lock created
Backends     opentofu 1.13.8, ansible 2.21.5
Compared to  nothing deployed yet

Phase 1  Infrastructure  (opentofu)
  + server  aws-server      create  in-place
  + domain  cloudflare-dns  create  in-place

Phase 2  Wait for host  (rac)

Phase 3  Host stack  (ansible)
  + proxy.nginx           nginx-ubuntu     create  in-place
  + runtime.node          node-ubuntu      create  in-place
  + datastore.postgresql  postgresql-pgdg  create  in-place
  + datastore.redis       redis-ubuntu     create  in-place

Phase 4  TLS  (ansible)
  + tls  certbot-cloudflare  create  in-place

Phase 5  Application  (ansible)
  + app                   app-systemd  create  in-place
  + app.process.web       app-systemd  create  in-place
  + app.process.worker    app-systemd  create  in-place
  + app.schedule.cleanup  app-systemd  create  in-place

Phase 6  Evaluate  (rac)

Changes  11 to create, 0 to update, 0 to replace, 0 to destroy, 0 unchanged
Gate     every change runs without approval
Plan     saved to plan.json; run it with rcp deploy
```

### Deploy

> [!CAUTION]
> This creates real resources that your provider bills you for.

You need a domain managed by Cloudflare, a Cloudflare API token that can edit its DNS, and AWS credentials that the AWS CLI can use. Set `hostname` and `repository` in the Recipe to your own, then:

```bash
export AWS_PROFILE="<your AWS CLI profile>"
export CLOUDFLARE_API_TOKEN="<your Cloudflare token>"
export RAC_SECRET_PRODUCTION_APP_POSTGRES="<the Postgres password>"

../bin/rcp plan -out plan.json
../bin/rcp deploy plan.json
```

`deploy` checks credentials and secrets before it creates anything. If one is missing, it stops here:

```text
Error: nothing was started:
  CLOUDFLARE_API_TOKEN is not set; the provider needs it to authenticate
  secret "production/app/postgres" is not available: set RAC_SECRET_PRODUCTION_APP_POSTGRES
```

When you are done, delete what you created. You type the deployment name to confirm, and `--allow-destroy` is needed because the server holds data:

```bash
../bin/rcp plan -destroy -out destroy.json
../bin/rcp destroy destroy.json --allow-destroy
```

Never commit `.rac/`. It holds the state store, the deploy key and the OpenTofu workspace. `rcp` writes a `.gitignore` inside it that keeps git out, and refuses a `.rac` it did not make itself.

New to RaC? The [tutorial](docs/tutorial.md) builds a Recipe from scratch, one block at a time. The [user guide](docs/user-guide.md) walks through all of this, including the [credentials for each provider](docs/user-guide.md#choose-a-server-provider).

## How it works

```text
recipe.rcp ──▶ rcp lock ──▶ recipe.lock ──▶ rcp plan ──▶ plan.json ──▶ rcp deploy ──▶ Receipt
```

| Command | What it does | Changes infrastructure |
| --- | --- | --- |
| `rcp validate` | Parses a Recipe and checks it against the schema and rules. No network | No |
| `rcp doctor` | Shows the tools it found and applies the rules of `rcp lock` to each phase | No |
| `rcp lock`, `rcp lock update` | Resolves what the Recipe needs and pins it in `recipe.lock` | No |
| `rcp plan` | Diffs the Recipe against the last applied state and classifies every change | No |
| `rcp deploy` | Runs a saved plan, phase by phase | **Yes** |
| `rcp destroy` | Runs a saved destroy plan from `rcp plan -destroy` | **Yes** |
| `rcp status` | Shows the lifecycle state, last Order, evaluation and drift report. No network | No |
| `rcp evaluate` | Runs the checks once. Needs no provider credentials or secrets | No |
| `rcp reconcile` | Reports drift, using a backend plan, check-mode playbooks and the checks | No |

Exit codes are part of the contract. `0` means success. `1` means a file was read and is wrong, or a check found a problem. `2` means wrong usage, an unreadable file, or a run that could not finish.

One run of a plan is an Order. It goes through six phases, and RaC delegates everything that creates or configures something:

| Phase | Tool | Does |
| --- | --- | --- |
| 1. Infrastructure | OpenTofu or Terraform | Creates the server and DNS records |
| 2. Wait for host | Built-in SSH | Waits for SSH and cloud-init, then pins the host key |
| 3. Host stack | Ansible | Installs the proxy, the runtime and the datastores |
| 4. TLS | Ansible (Certbot) | Issues the certificate |
| 5. Application | Ansible | Clones, builds, runs release commands, installs processes and schedules |
| 6. Evaluate | Built-in | Runs the derived and explicit checks |

Exit code 0 from a tool is not success here. Only a passing evaluation records the deployment as applied and marks it `READY`. Anything else marks it `FAILED`. Either way, every run that started leaves a Receipt in `.rac/receipts/`.

Every change in a plan has a class, and the class decides whether it may run:

| Class | Example | Gate |
| --- | --- | --- |
| `no-op` | Nothing differs | Runs |
| `in-place` | New certificate, changed schedule | Runs |
| `restart` | Server resize, new application release | Runs |
| `replace` | Hostname change | Needs `--approve-replace` |
| `migrate` | Postgres major upgrade | Blocked |
| `forbidden` | Removing a resource that holds data | Needs `--allow-destroy` and the deployment name typed |

## Safety

- **What you review is what runs.** `deploy` takes only a saved plan. It makes the plan again from the Recipe, the lock and the applied state, and refuses a stale or edited file.
- **No surprise deletes.** `rcp` reads OpenTofu's own plan before applying, and stops if it would delete or replace anything the RaC plan did not approve.
- **A Recipe is untrusted input, and so is a lock.** A Recipe holds literals, references and `secret()` calls, not computation, so `rcp` running on someone else's Recipe does not run their code on your machine. Values are escaped where they reach Ansible, OpenTofu and shell commands. See [what a Recipe may hold](docs/user-guide.md#what-a-recipe-may-hold).
- **Secrets are not stored.** Tokens and secrets come from the environment, and the Recipe, lock, plan, state and Receipts do not hold them. Ansible reads them from a `0600` file in a private directory made for that one playbook run and removed when it ends, including when you press Ctrl-C or CI cancels the job.
- **Only a `.rac` that `rcp` made.** A `.rac` from a repository, an archive or a cache could make OpenTofu or Ansible run code on your machine. `rcp` refuses one that is open to other users or owned by someone else, and refuses OpenTofu configuration it did not write in the workspace.
- **Your shell settings do not weaken it.** `ANSIBLE_*` variables, such as `ANSIBLE_HOST_KEY_CHECKING=False`, and `TF_CLI_ARGS*` are not passed on, and the server address must be an IP address before it reaches `ssh`.
- **A dedicated deploy key.** RaC creates its own ed25519 key and pins the host key on first contact. A changed host key stops the run.
- **One run at a time.** Each deployment holds a lease while it runs.

Four things you should know before you trust it:

- `command`, `commands` and `environment` values are free text. They run on your server as the application, so deploying someone else's Recipe runs their commands there.
- RaC logs in to the server as root over SSH, on every provider.
- When the application's `repository` is fetched over SSH, your SSH agent is forwarded to the server for the Application phase, so that `git` there can use your keys. Root on that server can use them for as long as the phase runs.
- Your application's secrets reach the server, and so does the Cloudflare token, which stays in `/etc/rac/cloudflare.ini` because certificate renewal needs it. Rotate it when you retire the server.

## What it supports

| Area | Supported |
| --- | --- |
| Server providers | AWS, Google Cloud |
| DNS and TLS | Cloudflare, Certbot |
| Host | One server, Ubuntu 24.04 |
| Proxy | NGINX |
| Runtimes | Node.js, containers (Docker) |
| Datastores | PostgreSQL with pgvector, Redis |
| Tools driven | OpenTofu 1.8 or later, or Terraform 1.5 or later, and Ansible 2.16 or later |

## Status

**Tested:**

- The whole deploy flow, through all six phases, against stand-in tools.
- `rcp destroy`, including its gate and the typed confirmation, against stand-in tools.
- Hostile Recipes and locks, including a fuzz target for the lock parser.
- The Ansible output with a real `ansible-playbook`, for syntax, templates and escaping, with no remote host.

**Not proven yet:**

- Neither AWS nor Google Cloud has created a real server yet. Their schemas can be checked with `RAC_TOFU_VALIDATE=1`, but that is not the same thing.
- The hardened Ansible roles have not run on a real Ubuntu host or against a real PostgreSQL.
- The Ansible escaping is tested on ansible-core 2.21.5, while the minimum allowed is 2.16.

**Not built yet:**

- `rcp migrate`. Changes of class `migrate` cannot run, although their messages name it.
- Drift repair and continuous reconciliation. `rcp reconcile` reports on demand and changes nothing.
- Continuing a failed deploy where it stopped. A second run goes through every phase again and relies on OpenTofu and Ansible to converge.
- Multiple servers, other operating systems and other DNS providers.
- Secret stores. Vault, Infisical and SOPS are planned; only environment variables work today.
- Shared state for teams. The state store is a local SQLite file.
- Kubernetes placement, Platform Recipes and Cuisines. `validate` recognises these and refuses them with `Not supported in this release`.

**Rough edges:**

- Some provider rules, such as a size with no mapping, are checked only when `deploy` starts. `validate` and `plan` accept them, but nothing is created when they fail.
- Port clashes pass `validate`, such as `port = 80` with a proxy.

The full list is under [Known gaps](docs/technical-documentation.md#known-gaps).

## Documentation

- [Tutorial](docs/tutorial.md): build your first Recipe step by step, without a cloud account until the last part.
- [Examples](examples/README.md): ready-made Recipes for AWS and Google Cloud.
- [User guide](docs/user-guide.md): write a Recipe, plan a change, deploy it and check it.
- [Technical documentation](docs/technical-documentation.md): architecture, CLI reference, testing and known gaps.
- [Changelog](CHANGELOG.md): what each version contains.

## Development

```bash
make tools   # install the pinned golangci-lint, nilaway and govulncheck
make check   # lint, nil analysis, known vulnerabilities, tests with the race detector
make golden  # rewrite golden files after an intended diagnostics change
```

CI runs on every push to `main` and every pull request. It checks `go mod tidy -diff`, runs `make check`, and validates every file in `examples/`.

Two checks run only when you ask for them:

```bash
RAC_TOFU_VALIDATE=1 go test ./backend/tofu -run Validate   # downloads every provider
go test ./lock -run '^$' -fuzz=FuzzParse -fuzztime=60s
```

A Recipe flows through the packages in this order: `recipe` → `resolve` → `lock` → `model` → `plan` → `deploy`, which uses `backend/*` for changes, `evaluate` to judge the result, and `state` and `receipt` to record it. The [architecture section](docs/technical-documentation.md#architecture) covers each package.

## License

RaC is licensed under the [Apache License 2.0](LICENSE).

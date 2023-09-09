# RaC Technical Documentation

RaC (Recipe as Code) turns an application's operational contract, the Recipe (`.rcp`), into a running, verified environment. It drives tools teams already use: OpenTofu or Terraform for infrastructure, and Ansible for host configuration. RaC is the engine underneath Radiant Stack.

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
| `internal/source` | Size, line and nesting limits applied before a Recipe or a lock is parsed |
| `recipe` | Schema, HCL parser, validation, cron conversion (`recipe/cron.go`) and the checks for what this release supports (`recipe/support.go`) |
| `adapter` | Adapter manifests and the compiled-in registry |
| `resolve` | Capability → adapter → backend resolution |
| `lock` | Reads and writes the lock file canonically |
| `model` | Desired model: the Recipe as resources |
| `plan` | Diff, change classes and gates, phases, plan file |
| `deploy` | Approval gates, stale-plan check, preflight, phase executor, drift report |
| `backend/tofu` | OpenTofu adapters (Hetzner and Cloudflare in `adapters.go`, the other server providers in `servers.go`), workspace rendering, runner, delete guardrail |
| `backend/ansible` | Host workspace rendering with values tagged `!unsafe` (`yaml.go`), phase secrets, `ansible-playbook` runner |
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
| `server` | `provider` (one of nine, see Server providers), `size` or `type`, `location`, `image` (Contabo only), `os` |
| `proxy "nginx"` | `source`, such as `distro` |
| `runtime "node"` or `"container"` | `version` (node) or `engine` (container) |
| `datastore "postgresql"` or `"redis"` | `version`, `role`, `extensions`, `credentials` |
| `application "<name>"` | `repository`, `ref`, `build`, `release`, `process`, `schedule`, `environment` |
| `evaluate` | `http` checks with `path` and `expect` status |
| `reconcile` | `mode` (`report`), `max_attempts`, `window` |

Values can refer to other resources, such as `datastore.postgresql.url`. `secret("production/app/postgres")` reads a credential at run time. The Recipe never stores the value.

This release accepts only part of the language. Each of these is reported as unsupported, not as an unknown block:

- `cluster`, `service`, `uses`, `output` and `observe` blocks
- A Recipe without an `application` block (a Platform Recipe)
- Runtimes other than `node` and `container`
- Reconcile modes other than `report`

See `examples/webapp-production.rcp` for a complete Recipe.

### Limits on a Recipe

A Recipe can come from someone else, and RaC treats it as untrusted input. The HCL parser recurses on its input, and a stack overflow in Go is fatal and cannot be recovered. So `internal/source` checks the raw text before parsing, using tokens and no recursion. `recipe.Parse`, `lock.Parse` and expressions read back from a plan or the state all go through it.

| Limit | Value |
| --- | --- |
| File size | 1 MiB |
| Line length | 16 KiB |
| Nesting of brackets, blocks and template sequences | 32 levels |
| Operators, list brackets and template controls in one file | 1024 |

`source.Read` also refuses anything that is not a regular file, because opening a FIFO blocks. Diagnostics stop at 50 errors, because each one scans the file for its source line. Control characters, bidirectional overrides and invalid UTF-8 are masked before printing, so a Recipe cannot drive the operator's terminal. Masking keeps byte offsets, so source ranges stay right.

### What a lock may hold

`recipe.lock` usually arrives with the repository, so `lock.Parse` treats it as untrusted too. `rcp` only ever writes plain strings there, so that is all it accepts. The check runs before decoding, because decoding evaluates expressions. Before this check, a 6 KB lock with nested `for` expressions passed 3 GB of memory in 6 seconds, and `constraint = 1e100000000` was still running after 45 seconds.

| Rule | Error |
| --- | --- |
| Every value is a string with no interpolation. Numbers, references, function calls, lists and templates are refused | `Expression not allowed in lock` |
| Values and labels hold no control or formatting characters, which includes line breaks | `Invalid lock value` |
| A `backend` names a backend this `rcp` can drive | `Unknown backend in lock` |
| A phase has at most one `backend`. Reading past a second one would pick a backend by file order, so a lock merged from two branches could move a deployment from OpenTofu to Terraform | `Conflicting backends in lock` |
| A `constraint` parses as a version constraint | `Invalid constraint in lock` |

These errors stop every command that reads the lock. A lock written by `rcp` passes them unchanged.

A backend's `constraint` is a record of the range used, not an input. Every run computes the range from this `rcp` and the adapters, so a lock cannot widen it to excuse an unsupported version. `rcp lock` rewrites a value that differs, and `rcp doctor` reports the difference.

### Values a Recipe may hold

`checkNoComputation` in `recipe/expr.go` runs before decoding, because decoding evaluates expressions. It is an allowlist. Literals, references, `secret()` calls, lists, objects and strings that interpolate references or calls pass. Everything else is an error: parentheses, operators, conditionals, `for`, splats and index expressions. A number whose binary exponent is beyond ±128 is refused as well, because printing `1e100000000` as a string takes minutes.

Without computation, the checks below cannot be bypassed by wrapping a value, and a value cannot fail only when a deploy evaluates it.

| Value | Rule | Why |
| --- | --- | --- |
| Sensitive `environment` names | No literal string or number. `sensitiveKeyRe` lists the names | The value would enter the Recipe and the state store |
| URLs in `environment` | No password in any URL, and no user in an HTTP URL | Same |
| Line breaks in `environment` | Refused | An environment file cannot hold them |
| `repository` | `https://`, `ssh://` or `user@host:path`, with no credentials. Plain `http://` and local paths are refused | Git runs a program for `ext::` URLs, and takes an argument starting with `-` as an option, including a host in `ssh://-oProxyCommand=...` |
| `ref`, `image` | Fixed shapes that start with a letter or digit | They reach `git` and `docker` |
| `server.type`, `server.location`, `server.image` | Letters, digits and a few separators | They reach `main.tf.json`. `location` allows capitals because Contabo uses `SIN` |
| `recipe` name | At most 59 characters, ending in a letter or digit | It becomes `rac-<name>`, and Google Cloud allows 63 characters |
| `application` name | At most 28 characters. Not `postgres`, `template0`, `template1`, `public` or `none`, and no `pg-` or `pg_` prefix | It becomes a directory, a Linux user (`rac-<name>`, 32 characters), a systemd unit, and a PostgreSQL role and database |
| `process`, `schedule` and `http` names | At most 64 characters | They become unit names and check IDs |
| `cron` | `recipe.OnCalendar` must convert it, with each field in range | A deploy uses the same function, so `validate` refuses what a deploy could not render |
| `replicas` | 1 to 256 | A larger number is a mistake |
| `build` and `release` commands | None empty | An empty command fails on the host |
| `http` checks | Need a proxy or a web process with a port | Otherwise the check can only fail, after the deploy |
| Secret paths | No segment starts with `.` | A path cannot climb out of a secret store |

`command`, `commands` and literal `environment` values stay free text. They run on the server as the application, which is what a Recipe is for.

### Where values are used

Each place that uses a value is protected on its own, because `state.db` can be edited after validation and no single check should have to hold alone.

| Where | Risk | Protection |
| --- | --- | --- |
| Ansible playbooks and the secrets file | Ansible runs strings through Jinja on the control machine, where `lookup('pipe', ...)` runs a command, even under `--check` | Every value is tagged `!unsafe`, which is why these files are flow-style YAML and not JSON. The secrets file is `rac-secrets-*.yml`, mode 0600 |
| `main.tf.json` | OpenTofu evaluates `${...}` and `%{...}` in strings, so `file()` reads local files during plan | `tofu.Render` refuses both in every model attribute and in the Recipe name. Only adapter code writes references, through `ref` |
| Commands on the host | Evaluate runs them as root | `evaluate` quotes unit names and database names |
| Roles | Option injection and SQL keywords | The roles use `argv`, with `--` for `git ls-remote`, and quote image names and SQL identifiers |

`inventory.json` is still plain JSON. It holds the host address from the provider and local paths, and no value from the Recipe.

## Deployment flow

A deployment moves through five commands. Only `deploy` changes infrastructure.

1. `rcp validate` parses the Recipe and checks it against the schema and the rules in Values a Recipe may hold. It makes no network calls.
2. `rcp lock` resolves each capability to an adapter and a backend, then pins them in `recipe.lock`.
3. `rcp plan -o plan.json` diffs the Recipe against the last applied state, classifies each change and orders the work into phases. It changes no infrastructure.
4. `rcp deploy plan.json` runs the phases in order. It refuses a stale plan, a plan that differs from what its sources produce, and any change that is not allowed to run.
5. `rcp evaluate` and `rcp reconcile` check the running environment later, without changing it.

`rcp plan -destroy -o destroy.json` and `rcp destroy destroy.json` tear the deployment down; see Teardown.

`rcp deploy` takes nothing in `plan.json` on trust. It compares the recorded digests first, which gives the clearer message when a source changed. It then makes the plan again with the code `rcp plan` uses and compares the two, part by part, after decoding, so reformatting the file does no harm. Any difference is refused before anything starts. The message names the parts that differ and never their values. What runs from there on is the plan made from the sources.

This works because a plan holds no timestamps and records the backend version the lock pins rather than the one installed, so plan and deploy can run on different machines. It is a comparison, not a signature. A Recipe, lock and plan changed together pass, and reviewing the Recipe in Git is what guards that. A plan saved by another version of `rcp` is refused if that version would plan differently.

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
| forbidden | Needs `--allow-destroy` and the deployment name | Removing a data-bearing resource |

A deployment has one lifecycle state, stored in the state store:

- `PENDING`: never deployed
- `DEPLOYING`: a deploy is running
- `READY`: the last deploy passed its evaluation
- `HEALTHY`: the last evaluation or reconcile passed
- `DEGRADED`: the last evaluation or reconcile failed
- `FAILED`: the last deploy or destroy did not finish or did not pass
- `DESTROYING`: a destroy is running
- `DESTROYED`: the last destroy finished

Only a passing evaluation marks a deployment as applied. Every run that started leaves a receipt in `.rac/receipts/` and in the state store.

### Forbidden changes

`--allow-destroy` lets changes of class `forbidden` through the gate, on `rcp deploy` and `rcp destroy` alike. It never works alone: the CLI then asks for the deployment name on the terminal, or takes it from `--confirm NAME`. Without a terminal and without `--confirm`, it refuses rather than wait for input. The gate runs first, so nobody types a name for a run that would be refused anyway. A typed name that does not match changes nothing. `--allow-destroy` does not let a `migrate` change through.

Removing a datastore with `deploy` stops tracking it and leaves it installed on the host, as for any removed host component; the phase detail names it.

### Teardown

`plan.NewDestroy` makes a destroy plan. Its `removed` field holds the model being torn down, and its `desired` model is empty; a plan with `removed` is a destroy plan, which `rcp deploy` refuses and `rcp destroy` requires. The removed model is the last applied one followed by every resource the Recipe has that was never recorded, because a first deploy that failed may have created a server without being applied. Every resource is a `destroy` change, classified as a removal is. Running a destroy plan approves its `replace` changes; its `forbidden` ones, which include the server since it inherits data-bearing, need `--allow-destroy`.

The plan has one phase, Infrastructure. `Executor.Destroy` renders the Infrastructure workspace of the removed model, runs `plan -destroy` and `show`, refuses any backend change other than a delete and any delete of an address no RaC resource owns, then applies. No playbook runs and no secret is resolved: what Ansible configured lives on the server. On success it calls `Store.Forget`, which removes the applied model, the outputs with the pinned host key, and the phase records, and sets the lifecycle to `DESTROYED`. Orders, receipts and observation history stay. On failure after `apply` started, the lifecycle is `FAILED` and the applied state stays, so the same plan stays fresh and running it again deletes what is left. On failure before `apply`, the order and receipt are `FAILED` but the lifecycle goes back to what it was, unless that was `DEPLOYING` or `DESTROYING` from a run that was killed.

Before it starts, `Destroy` looks for `terraform.tfstate` in the workspace, the file of the local backend the rendered workspaces use:

| Applied in RaC | State file | Result |
| --- | --- | --- |
| No | No | Refused with `ErrNothingToDestroy`; no order |
| Yes | No | Refused with `ErrBackendStateLost`, naming the server from the outputs; no order. With `--forget`, the phase is `forgotten`: nothing reaches the backend, no credentials are needed, and RaC forgets the deployment |
| Either | Yes | Destroy as above. `--forget` is refused |

An empty state file with something applied is the recovery case: an earlier destroy deleted everything but could not record it. The backend reports nothing to delete and `Destroy` finishes the job. The CLI makes the first check itself before it opens anything, so a destroy where nothing was deployed creates no `.rac` directory and no deploy key.

The confirmation prompt shows the Recipe's absolute path, and the server's provider, ID, address and location from the plan and the outputs. For a deploy that removes a datastore it says that RaC stops managing it and that it stays installed with its data, since the roles uninstall nothing. The prompt is masked like diagnostics, since outputs come from the provider.

## Running on the operator's machine

`rcp` drives OpenTofu, Terraform, Ansible and ssh on the operator's machine with the operator's credentials, so what reaches those programs is guarded as carefully as what reaches the server. A penetration test on 2026-11-08 ran these attacks with the real tools; each guard below has a regression test that starts from the exploit.

| Attack | Guard | Where |
| --- | --- | --- |
| A `.rac` from a repository, archive or cache with planted files: `host_vars` that set `ansible_ssh_executable`, `.tf` files with a `data "external"` that runs during plan, a provisioner that runs during apply, or an override that sends the provider token elsewhere | `racdir.Check` refuses a `.rac` that is a link, not a directory, owned by another user, or open to group or others, which is how git and archives leave it under a umask of 022 or 002. `racdir.Ensure` makes it `0700` with a `.gitignore` of `*`. The state store, read-only or not, and the deploy key go through it | `internal/racdir` |
| Files planted next to a playbook | Every playbook runs in a new `0700` directory from `ansible.NewRunDir`, outside `.rac`, holding the workspace and the secrets file, removed when the run ends | `backend/ansible`, `deploy/host.go` |
| Configuration planted in the OpenTofu workspace, which has to persist for its state | `tofu.CheckWorkspace`, called by every `Init`, refuses `.tf`, `.tf.json`, `.tofu`, `.tofu.json`, `.tfvars` and `.tfvars.json` files other than `main.tf.json`, links, and directories other than `.terraform` | `backend/tofu/runner.go` |
| A server address such as `-oProxyCommand=…`: Ansible puts the host on the ssh command line without `--`. OpenSSH 9.6 and later refuse the host that follows; older versions run the command | `server.ipv4` must be an IPv4 address and `server.ipv6` an IPv6 address, written the plain way, when the outputs are stored and again before the address is used | `deploy/host.go` |
| A link planted at a temporary file name, written through | Temporary files get random names from `os.CreateTemp` | `writeIfChanged` |
| Ctrl-C or SIGTERM leaving the secrets file, the backend and the lease behind | Backends run in their own process group. The first signal cancels the run's context, which interrupts the group once, waits up to `backend.StopGrace` (five minutes), and then kills it. The run ends as a failed one. A second signal interrupts the groups again, removes every run directory and exits with 130 | `backend/exec.go`, `internal/cli/interrupt.go` |
| `ANSIBLE_HOST_KEY_CHECKING=False` in the environment: Ansible puts `StrictHostKeyChecking=no` ahead of rcp's `=yes`, and ssh takes the first | Inherited `ANSIBLE_*` variables are dropped; `ANSIBLE_HOST_KEY_CHECKING=True` is set | `ansible.Runner` |
| `TF_CLI_ARGS*` changing what a plan means, `TF_WORKSPACE` moving the state | Dropped from OpenTofu's environment | `tofu.BaseEnv` |

A relative `PATH` entry, such as `.`, never supplies a backend binary, and a backend's own configuration file in the working directory is not read; both were tested and held.

## Backends and adapters

An adapter is a compiled-in manifest. It says which capability it provides, which backend runs it, which Ansible role it uses and which outputs it returns. When two adapters provide the same capability, the first one in the registry wins, so resolution is deterministic.

An adapter's checksum covers its role files. A change to a role changes the checksum, so `make golden` rewrites `resolve/testdata/webapp-production.lock`, and an existing lock fails with `Locked adapter changed` until its owner runs `rcp lock update`.

| Adapter | Provides | Backend | Notes |
| --- | --- | --- | --- |
| `hetzner-server` | `compute.server/hetzner` | OpenTofu or Terraform (`hcloud` provider) | Outputs `id`, `ipv4`, `ipv6` |
| `digitalocean-server` | `compute.server/digitalocean` | OpenTofu or Terraform (`digitalocean/digitalocean`) | Outputs `id`, `ipv4`, `ipv6` |
| `linode-server` | `compute.server/linode` | OpenTofu or Terraform (`linode/linode`) | Outputs `id`, `ipv4`, `ipv6` |
| `vultr-server` | `compute.server/vultr` | OpenTofu or Terraform (`vultr/vultr`) | Outputs `id`, `ipv4`, `ipv6` |
| `gcp-server` | `compute.server/gcp` | OpenTofu or Terraform (`hashicorp/google`) | Outputs `id`, `ipv4` |
| `aws-server` | `compute.server/aws` | OpenTofu or Terraform (`hashicorp/aws`) | Outputs `id`, `ipv4` |
| `contabo-server` | `compute.server/contabo` | OpenTofu or Terraform (`contabo/contabo`) | Outputs `id`, `ipv4` |
| `upcloud-server` | `compute.server/upcloud` | OpenTofu or Terraform (`UpCloudLtd/upcloud`) | Outputs `id`, `ipv4` |
| `exoscale-server` | `compute.server/exoscale` | OpenTofu or Terraform (`exoscale/exoscale`) | Outputs `id`, `ipv4` |
| `cloudflare-dns` | `dns.record/cloudflare` | OpenTofu or Terraform (`cloudflare` provider) | Outputs `fqdn` |
| `certbot-cloudflare` | `tls.certificate/cloudflare` | Ansible, role `certbot` | Outputs certificate and key paths |
| `nginx-ubuntu` | `proxy.nginx` | Ansible, role `nginx` | Option `source = "distro"` |
| `node-ubuntu` | `runtime.node` | Ansible, role `node` | Node versions 20, 22 and 24 |
| `docker-ubuntu` | `runtime.container` | Ansible, role `docker` | Option `engine = "docker"` |
| `app-systemd` | `app.processes` | Ansible, role `app` | Runs processes as systemd services and schedules as timers. Outputs `release_id` |
| `app-container` | `app.processes` | Ansible, role `app` | Used with the `container` runtime |
| `postgresql-pgdg` | Postgres datastore | Ansible, role `postgresql` | Supports extensions such as `pgvector` |
| `redis-ubuntu` | Redis datastore | Ansible, role `redis` | Cache role |

All adapters target Ubuntu 24.04. Backend minimum versions are OpenTofu 1.8, Terraform 1.5 and Ansible 2.16. `rcp doctor` shows which backends are installed and whether each phase can use them.

`rcp doctor` calls `resolve.CheckBackends`, which runs the same selection code as `rcp lock`, so the two give the same answer about backends: a pinned backend must be installed in a version inside the computed range, it never falls back to another backend, and a phase with no pin needs one usable backend. Doctor detects each backend once and judges from that result. It checks backends only. Whether the lock still fits the Recipe and this `rcp`'s adapters is what `rcp lock` reports. Naming a Recipe that does not exist is an error, so a mistyped path in a pipeline cannot pass the weaker check meant for a machine with no lock.

### Backend detection

`backend.SystemDetector` looks each binary up on PATH and runs its version command. `lock`, `plan` and `deploy` all depend on it, so it has to return whatever the binary does:

| Guard | Value | Reason |
| --- | --- | --- |
| Timeout | 10 seconds per backend | A version command has no reason to take longer |
| `WaitDelay` | 2 seconds | Killing a wrapper script does not kill the program it started, and that program still holds stdout. Without this, `rcp` waits for the pipe however long it stays open |
| Stdout | 64 KiB, then the pipe closes and detection fails | A wrapper that keeps writing filled 3.7 GB in about a second before this limit |
| Stderr | First 16 KiB kept, the rest discarded | Noise on stderr must not fail a command whose answer is fine. One line of it becomes the reason shown to the operator |
| Version | Starts with a digit, at most 64 characters of letters, digits and `.+~_-` | The value is written to the lock and printed |
| `ANSIBLE_CONFIG` | An empty temporary file | A deployment points this at its workspace's config. Without it, detection reads `ansible.cfg` from the working directory, which can belong to a repository just cloned. Such a file could create a file through `log_path`, or fail detection when it is malformed |

Detection runs in the working directory on purpose, because version managers such as asdf and tfenv choose a version from it, and a deployment runs below it. A binary found through a relative PATH entry is refused, and the reason says so. A command that answers and exits while something it started keeps the pipe open still counts as an answer. With three backends, the worst case for one round of detection is about 36 seconds.

### Server providers

The `server` block's `provider` picks the server adapter. Server adapters differ in how they read the block:

| `provider` | `location` example | Sizes | Credentials |
| --- | --- | --- | --- |
| `hetzner` | `nbg1` (default) | Yes | `HCLOUD_TOKEN` |
| `digitalocean` | `sgp1` | Yes | `DIGITALOCEAN_TOKEN` |
| `linode` | `ap-south` | Yes | `LINODE_TOKEN` |
| `vultr` | `sgp` | Yes | `VULTR_API_KEY` |
| `gcp` | `asia-southeast1-b` (a zone) | Yes | `GOOGLE_PROJECT`, plus the usual Google credentials |
| `aws` | `ap-southeast-1` | Yes | The usual AWS credentials |
| `contabo` | `SIN` | No: `type` and `image` required | `CNTB_OAUTH2_CLIENT_ID`, `CNTB_OAUTH2_CLIENT_SECRET`, `CNTB_OAUTH2_USER`, `CNTB_OAUTH2_PASS` |
| `upcloud` | `sg-sin1` | Yes | `UPCLOUD_TOKEN`, or `UPCLOUD_USERNAME` and `UPCLOUD_PASSWORD` |
| `exoscale` | `ch-gva-2` | Yes | `EXOSCALE_API_KEY`, `EXOSCALE_API_SECRET` |

Rules that differ by provider:

- `location` is required everywhere except Hetzner, which defaults to `nbg1`.
- A size is mapped to a provider type only where the table in `backend/tofu/servers.go` lists it, and only for `2cpu-4gb` and `4cpu-8gb`. Other providers take `type` from the Recipe.
- The `image` attribute is accepted only by Contabo. Any other adapter refuses it, because it would otherwise be silently ignored.
- On Google Cloud, `location` must be a zone, and RaC derives the region from it. An address, such as `europe`, is refused.
- RaC logs in as root over SSH on every provider. On AWS, Google Cloud, Exoscale and UpCloud, a cloud-init config allows root login with the deploy key only.
- AWS, Google Cloud and Exoscale deny traffic by default. RaC opens ports 22, 80 and 443 to `0.0.0.0/0` and nothing else. Vultr gets the same ports through UFW rules in cloud-init, if UFW is present.
- AWS and Google Cloud use the default network. AWS and Google Cloud reserve a static address (an Elastic IP and a static external address), so a resize keeps it.
- Contabo sells monthly contracts. `period` is one month, and removing the server cancels the contract rather than stopping a meter. `image` is the ID of an Ubuntu image, listed with `cntb get images`.

No adapter has created a real server yet, Hetzner included. The provider schemas are checked by `TestProvidersValidate`, which is skipped unless `RAC_TOFU_VALIDATE=1` is set. With that variable set, the test downloads every provider.

### Credentials

RaC reads credentials from the environment and stores none of them:

- The variables for the chosen server provider, listed in Server providers. Hetzner uses `HCLOUD_TOKEN`.
- `CLOUDFLARE_API_TOKEN` for Cloudflare DNS
- `RAC_SECRET_<PATH>` for each `secret("<path>")`. For example, `secret("production/app/postgres")` reads `RAC_SECRET_PRODUCTION_APP_POSTGRES`. Vault, Infisical and SOPS are planned.

The Cloudflare token is written to `/etc/rac/cloudflare.ini` on the host, because certificate renewal needs it.

RaC deploys with its own ed25519 key in `.rac/deploy_key`. Only the public key is sent to the provider. The host key is pinned on first contact.

## CLI reference

The binary is `rcp`. Build it with `make build`, which writes `bin/rcp`. Commands that take a Recipe default to `recipe.rcp` in the current directory.

| Command | What it does | Network | Main flags |
| --- | --- | --- | --- |
| `rcp validate [recipe.rcp]` | Parses and validates the Recipe | No | `--no-color` |
| `rcp doctor [recipe.rcp]` | Lists detected backends and versions, and applies the rules of `rcp lock` to each phase. Writes nothing | Local | |
| `rcp lock [recipe.rcp]` | Resolves adapters and backends, pins them in `recipe.lock` | Local | `--allow-backend-drift` |
| `rcp lock update [recipe.rcp]` | Re-selects adapters and re-pins versions, keeping the backend choice | Local | `--allow-backend-drift` |
| `rcp plan [recipe.rcp]` | Locks the Recipe and shows classified changes | Changes no infrastructure | `-o`, `--out FILE`, `--destroy`, `--allow-backend-drift`, `--no-color` |
| `rcp deploy plan.json` | Executes a saved plan, phase by phase | Yes | `--recipe FILE`, `--approve-replace`, `--allow-destroy`, `--confirm NAME`, `--allow-backend-drift`, `--no-color` |
| `rcp destroy plan.json` | Executes a saved destroy plan: deletes the server and DNS record | Yes | `--recipe FILE`, `--allow-destroy`, `--confirm NAME`, `--forget`, `--allow-backend-drift`, `--no-color` |
| `rcp status [name]` | Shows lifecycle, last order, evaluation and drift from the state store | No | `--recipe FILE`, `--no-color` |
| `rcp evaluate [name]` | Runs the checks now | Yes, read-only | `--recipe FILE`, `--no-color` |
| `rcp reconcile [name]` | Reports drift from a backend plan, check-mode playbooks and the checks | Yes, read-only | `--recipe FILE`, `--no-color` |

`--no-color` is accepted by every command except doctor. The `-out`, `-destroy` and `-destroy=true` spellings used by OpenTofu users are accepted as well.

Exit codes are part of the contract, so scripts can tell the cases apart:

- `0`: valid, applied, or evaluated without failures
- `1`: the Recipe or the lock has errors, doctor found a phase with no usable backend, an evaluation failed, or drift was found
- `2`: a wrong invocation, unreadable input, or a run that could not finish, which includes doctor failing to write its report

Unreadable input means a Recipe or lock that could not be read at all: it is missing, is not a regular file, lacks permission, or is larger than 1 MiB. A file that was read and is wrong is `1`, which includes a line over the limit. Every command gives the same answer, so a script can tell a problem with the pipeline from a problem with the file. `source.ReadFailure` marks the diagnostic, and `Execute` turns the mark into the exit code. A Recipe's lock not existing yet is neither: it is how a first run starts.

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

The module needs Go 1.26.0 or later and names Go 1.27.3 as its toolchain, both in `go.mod`. The toolchain line makes CI, and any build with `GOTOOLCHAIN=auto`, use a Go whose standard library has the security fixes up to 1.27.3, rather than the first 1.26 release. The Makefile holds every routine task:

| Target | Runs |
| --- | --- |
| `make tools` | Installs the pinned golangci-lint v2.15.0, nilaway and govulncheck v1.9.0 |
| `make build` | Builds `bin/rcp` from `./cmd/rcp` |
| `make test` | `go test -race ./...` |
| `make lint` | golangci-lint, configured in `.golangci.yml` |
| `make nilaway` | Nil-pointer analysis for the `radiant/rac` packages |
| `make vuln` | govulncheck: fails when `rcp` calls code with a known vulnerability, in its modules or the standard library. It reads the database at vuln.go.dev, so it needs the network |
| `make check` | Lint, nil analysis, known vulnerabilities and tests |
| `make golden` | Rewrites golden files after an intended change to diagnostics |

`make golden` rewrites the golden files for Recipe diagnostics (`recipe/testdata/invalid/*.golden`) and for `recipe`, `resolve`, `backend/tofu` and `backend/ansible`. Review the diff after `make golden` before committing it.

CI (`.github/workflows/ci.yml`) runs on every push to `main` and on every pull request. It checks that `go mod tidy -diff` is clean, then runs lint, nil analysis, the race-enabled tests, and `rcp validate` on every file in `examples/`.

At the time of writing, the test suite has 195 test functions across the packages, one of them a fuzz target. A local `go test ./...` run passed every package with a test file. The Ansible tests take about 30 seconds because they run `ansible-playbook`. The tests in `backend/ansible/real_test.go` and the real-playbook tests in `backend/ansible/unsafe_test.go` skip when `ansible-playbook` is not installed.

Hostile input has its own tests. `recipe/hostile_test.go` holds the values a review found accepted, the legitimate values the rules must keep accepting, and 1 MiB files shaped to exhaust the stack or the CPU. A stack overflow there kills the test binary instead of failing one test. `TestRecipeValuesAreNeverTemplated` in `backend/ansible/unsafe_test.go` runs the real playbook and secrets file through Ansible and checks that a `lookup('pipe', ...)` value never runs. `TestTheAttackWorksWithoutTheTag` shows that the same value runs when it has no tag.

`backend/detect_test.go` runs `SystemDetector` against real shell scripts: wrappers that outlive their timeout, runaway output, and failures that must explain themselves. `TestRealAnsibleIgnoresConfigInTheWorkingDirectory` does the same with the real Ansible and skips when it is not installed. `TestDoctorAgreesWithLock` in `internal/cli/doctor_test.go` runs `doctor` and `rcp lock` on the same edited locks and requires the same exit code. `internal/cli/exitcode_test.go` runs every command that reads a Recipe or a lock against an unreadable one, and checks that wrong content stays `1`. `FuzzParse` in `lock/lock_test.go` checks that no input panics or stalls the lock parser, and that whatever it accepts survives being written and read again. Run it longer with `go test ./lock -run '^$' -fuzz=FuzzParse -fuzztime=60s`.

`internal/cli/plan_integrity_test.go` edits each part of a saved plan and checks that `deploy` refuses it before any backend is called. It also checks what the refusal stands on: making a plan is repeatable, a reformatted file still runs, and plan and deploy can run on machines with different tool versions inside the locked range.

A test that measures time has to allow for the machine. With the race detector, the same test took about six times longer on a CI runner than on a laptop. So a time limit is only there to catch a blow-up, far above the normal time and far below what the failure would take. Prefer checking the result where one proves the point, as `TestDiagnosticsAreCapped` does by counting what was printed.

The server adapter tests in `backend/tofu/servers_test.go` render every provider from a Recipe and check its refusals. `TestProvidersValidate` in the same file needs `RAC_TOFU_VALIDATE=1`, as described under Server providers.

Shared test helpers live in `internal/testkit`.

The version lives in `Version` in `internal/cli/root.go`. A release changes it, adds a section to `CHANGELOG.md`, and tags the commit `v<version>`. `TestVersion` in `internal/cli/release_test.go` fails when the code, the changelog and the README disagree, and `TestRecipeInTheReadmeIsValid` validates the Recipe the README shows.

## Known gaps

These points are open in the code as of 2026-11-07:

- **`rcp migrate` does not exist.** Changes of class `migrate` are blocked, and the messages tell the user to run `rcp migrate`. No way to run them is implemented.
- **`rcp destroy` is unproven against a real provider.** It has run only against stand-in tools. A destroy plan's workspace is rendered from the applied model, so if a failed deploy switched the server provider, OpenTofu's state holds resources whose provider the workspace no longer configures, and the destroy fails until the Recipe matches what was created.
- **Destroy leaves two things behind.** The Let's Encrypt certificate is not revoked, and the Cloudflare token that was on the server is not rotated.
- **Destroy reads data sources.** `plan -destroy` refreshes the workspace's data sources: the Cloudflare zone, and the image lookups of AWS, Vultr and Exoscale. If one no longer resolves, for example because the zone was removed from the account, the destroy fails before deleting anything. Verified against OpenTofu 1.13.8 and Terraform 1.17.1 with built-in resources only: a destroy plan lists no data sources among its changes, but a provider's refresh has not been tried.
- **A `.rac` checked out under a umask of 077 looks like one rcp made.** git then leaves it `0700`, so `racdir.Check` cannot tell. The `.gitignore` rcp writes keeps a `.rac` out of a repository by accident, but not one committed on purpose.
- **The `.terraform` directory is trusted.** `CheckWorkspace` does not look inside it. Provider binaries planted there, with a lock file that matches them, would run; only the `.rac` check stands in front of that.
- **A forced kill leaves secrets behind.** `kill -9`, or a machine that loses power, leaves the run directory with its secrets file in the temporary directory. A backend killed after `StopGrace` may leave processes it started.
- **Agent forwarding.** An application fetched over SSH gets the operator's SSH agent forwarded to root on the server for the Application phase.
- **Plan freshness is checked before the lease.** `deploy` and `destroy` compare the saved plan with the state store, then take the lease in the executor. A run that finishes in between is caught only by OpenTofu's own lock.
- **Reconcile reports only.** `reconcile` never repairs drift. This release accepts only `mode = "report"`.
- **Server providers are unproven.** Nine providers have adapters, and none has created a real server. `rcp deploy` has run end to end only against stand-in tools. See Server providers.
- **Provider rules run at deploy time.** The size mapping, the `image` rule, the Google Cloud zone format and the Contabo image requirement are checked when the Infrastructure phase renders the workspace. `validate`, `lock` and `plan` accept Recipes that `deploy` then refuses. Verified by running `plan`: it succeeds for `size = "8cpu-16gb"` on `aws` and for a Google Cloud region in place of a zone. Rendering happens at the start of the Infrastructure phase, before OpenTofu runs, so a refused Recipe creates nothing.
- **Port clashes pass `validate`.** `port = 80` with a proxy, or `port = 5432` with PostgreSQL, is accepted, although both would want the same port on the host. This has not been run on a real host.
- **The hardened roles are unproven on a real host.** The `argv` calls, the image quoting and the quoted SQL identifiers have passed syntax checks only. They have not run on Ubuntu or against a real PostgreSQL.
- **`!unsafe` is tested on one Ansible version.** The tests ran on ansible-core 2.21.5, while the minimum is Ansible 2.16.
- **Doctor checks backends only.** A passing `rcp doctor` does not mean the lock fits. `Locked adapter changed` and `Recipe differs from the lock` come only from `rcp lock` and `rcp plan`.
- **A timed-out version command can leave a process behind.** `rcp` stops waiting for a program a wrapper started, and does not kill it. Starting version commands in their own process group would kill it, but Ctrl-C would then no longer reach them.
- **Detection has not met a real version manager.** Wrappers are tested with shell scripts that behave like asdf and tfenv shims, not with those tools.
- **Narrow scope otherwise.** Cloudflare is the only DNS provider. nginx, Node, Docker, PostgreSQL and Redis are the only proxy, runtime and datastores. Everything runs on Ubuntu 24.04 only.
- **Secrets come from environment variables only.** Vault, Infisical and SOPS are planned.
- **Partial language.** Blocks listed under Language and model are reported as unsupported.
- **Spec and scope differ.** The design document is *Recipe as Code (RaC): Concept & Architecture* v0.2. This release is what that document calls the v0.3 MVP, plus eight more server providers that it leaves out of scope. The document is not in this repository.

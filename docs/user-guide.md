# RaC User Guide

RaC reads one Recipe file that describes your application. It then builds the server, DNS, certificate and app for you. You run a few `rcp` commands, and you review each step before anything changes.

RaC is in alpha. `rcp deploy` has run end to end only against stand-in tools, never against a real provider, so try it on something you can afford to lose.

## Before you start

You need:

- **Go 1.26** and **GNU make**, to build `rcp` from source. An older Go than 1.27.3 downloads Go 1.27.3 the first time it builds, because `go.mod` names it as the toolchain; set `GOTOOLCHAIN=local` to build with your own.
- **OpenTofu 1.8 or later**, or **Terraform 1.5 or later**, to create servers and DNS records.
- **Ansible 2.16 or later**, which provides `ansible-playbook`, to configure the server.
- **An API token for your server provider**, such as a Hetzner Cloud token. The section Choose a server provider lists the variables for each provider.
- **A Cloudflare API token** that can edit DNS for your domain.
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

## What a Recipe may hold

A Recipe can come from someone else, so opening or planning one must not run their code on your machine. `validate` refuses the values below before anything is created.

Each value is one of these:

- A literal, such as `"production"` or `3000`
- A reference to another part of the Recipe, such as `datastore.redis.url`
- A secret, such as `secret("production/app/postgres")`
- A string that combines them, such as `"http://${server.ipv4}:8080/"`

Parentheses, operators, conditionals, `for` and splats are errors, because a Recipe states values and does not compute them.

Other rules apply to specific values:

| Value | Rule |
| --- | --- |
| Secrets in `environment` | A name that looks sensitive, such as `DB_PASSWORD`, `SESSION_KEY`, `JWT` or `SENTRY_DSN`, cannot hold a literal string or number. Use `secret("<path>")`. This also catches harmless names such as `TOKEN_TTL` |
| URLs in `environment` | A URL cannot hold a password, and an `http://` or `https://` URL cannot hold a token. `"postgres://app:${secret("db/pw")}@host/app"` is fine |
| Line breaks in `environment` | A value cannot contain one, because an environment file cannot hold it |
| `repository` | `https://host/path`, `ssh://host/path` or `user@host:path`, with no password or token. Plain `http://` and local paths are refused. Fetch a private repository over SSH |
| `ref` | A branch, tag or commit: letters, digits, `.`, `_`, `/` and `-`, starting with a letter or digit |
| `image` in `application` | A full image reference with an exact tag or digest, such as `registry.example.com/company/app:1.4.2` |
| `recipe` name | At most 59 characters: lower-case letters, digits and `-`, starting with a letter and ending with a letter or digit |
| `application` name | At most 28 characters: lower-case letters, digits, `_` and `-`, starting with a letter. It cannot be `postgres`, `template0`, `template1`, `public` or `none`, or start with `pg-` or `pg_` |
| `process`, `schedule` and `http` names | At most 64 characters, with the same letters as an `application` name |
| `cron` | Five fields of numbers, `*`, lists, ranges and `*/step`, within each field's range. Day names such as `MON` are refused; use `1` |
| `replicas` | From 1 to 256 |
| `commands` in `build` and `release` | None may be empty |
| `http` check | Needs a `proxy` block or a `process "web"` with a port, so there is something to request |

The file itself can be at most 1 MiB, with lines of at most 16 KiB and at most 32 levels of nesting. `recipe.lock` has the same limits. It also holds plain strings only, with one known backend for each phase. `rcp` writes it that way, so this only matters if someone edits or merges it by hand.

`command` and `commands` stay free text, and so do the literal values in `environment`. They run on the server as your application, so text such as `docker inspect --format '{{.State}}'` works as written.

## Choose a server provider

The `provider` in the `server` block decides where your server is created. The examples use Hetzner. RaC supports nine providers in this release:

| `provider` | `location` example | Abstract sizes mapped | Credentials to set |
| --- | --- | --- | --- |
| `hetzner` | `nbg1` (optional, defaults to `nbg1`) | 2 (see catalog) | `HCLOUD_TOKEN` |
| `digitalocean` | `sgp1` | 2 (see catalog) | `DIGITALOCEAN_TOKEN` |
| `linode` | `ap-south` | 2 (see catalog) | `LINODE_TOKEN` |
| `vultr` | `sgp` | 2 (see catalog) | `VULTR_API_KEY` |
| `gcp` | `asia-southeast1-b` (a zone, not a region) | 2 (see catalog) | `GOOGLE_PROJECT`, plus your usual Google credentials |
| `aws` | `ap-southeast-1` | 2 (see catalog) | Your usual AWS credentials |
| `contabo` | `SIN` | None: set `type` and `image` | `CNTB_OAUTH2_CLIENT_ID`, `CNTB_OAUTH2_CLIENT_SECRET`, `CNTB_OAUTH2_USER`, `CNTB_OAUTH2_PASS` |
| `upcloud` | `sg-sin1` | 2 (see catalog) | `UPCLOUD_TOKEN`, or `UPCLOUD_USERNAME` and `UPCLOUD_PASSWORD` |
| `exoscale` | `ch-gva-2` | 2 (see catalog) | `EXOSCALE_API_KEY`, `EXOSCALE_API_SECRET` |

The full list of locations and types for each provider is in the [provider catalog](providers/README.md).

Keep these points in mind:

- Every provider except Hetzner needs a `location`.
- A size such as `4cpu-8gb` is mapped to a provider server type only where the table in the code lists it. For any other size, set `type` to the provider's own type name, such as `s-4vcpu-8gb` on DigitalOcean.
- Contabo sells monthly contracts. `period` is one month, and removing the server cancels the contract rather than stopping a meter. Find your `image` ID with `cntb get images`.
- AWS, Google Cloud and Exoscale block all traffic by default. RaC opens ports 22, 80 and 443 to everyone and nothing else. An app port without a proxy in front of it is not reachable from outside.
- No provider has created a real server yet, Hetzner included. Check your first deploy closely.

Some provider rules, such as a size with no mapping or a missing Contabo image, are checked only when `deploy` starts the Infrastructure phase. `validate` and `plan` do not catch them. The troubleshooting table lists the messages.

## Check and lock the Recipe

Run these three commands before you plan anything. None of them changes infrastructure.

```bash
./bin/rcp validate recipe.rcp
./bin/rcp lock recipe.rcp
./bin/rcp doctor recipe.rcp
```

- **`validate`** checks the syntax and the schema. It makes no network calls. A valid Recipe prints `Recipe my-app@1.0.0 is valid.` An invalid one prints the file, the line and the reason, for at most 50 errors, and says how many more it left out. The section What a Recipe may hold lists what it refuses.
- **`lock`** chooses an adapter and a backend for each part of the Recipe, then writes `recipe.lock` next to it. Commit the lock file with the Recipe, so everyone deploys with the same choices.
- **`doctor`** lists the backends installed on your machine, with their versions, and tells you whether `lock`, `plan` and `deploy` can use them. It applies the same rules as `lock`, and changes nothing. It checks backends only, so run `lock` to find out whether the lock still fits the Recipe. Naming a Recipe that does not exist is an error. With no argument and no `recipe.rcp`, it still checks your machine.

When you want newer adapters or backend versions, run `./bin/rcp lock update recipe.rcp`. It keeps the backend you chose before.

You need the same command after upgrading `rcp`, if `lock` or `plan` reports `Locked adapter changed`. An adapter's checksum covers its Ansible role, so a changed role means the lock no longer matches. RaC stops rather than accept the change for you. Commit the updated lock.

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

Do not edit `plan.json` by hand. `deploy` makes the plan again from the Recipe, the lock and the applied state, and refuses a file that differs from the result. To change what runs, change the Recipe and run `plan` again. Reformatting the file does no harm.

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

## Tear a deployment down

To delete a deployment, plan the teardown and run that plan, the same way you deploy:

```bash
./bin/rcp plan -destroy recipe.rcp -out destroy.json
./bin/rcp destroy destroy.json --recipe recipe.rcp --allow-destroy
```

`plan -destroy` lists everything the deployment has, as `destroy`, and changes nothing. `destroy` checks the plan against the Recipe, the lock and the state store exactly as `deploy` does, then runs one OpenTofu destroy of the server and the DNS record. Everything on the server goes with it: the proxy, the runtime, the datastores, the certificate and the application.

Two things guard it:

- **`--allow-destroy`.** Removing anything that holds data is class `forbidden`. On one server that is the server itself, as well as each datastore, so a destroy almost always needs this flag.
- **The deployment name.** Every destroy asks you to type the deployment name, such as `webapp-production`. Before it asks, it shows the Recipe's full path and the server it reaches, such as `hetzner server 4242 at 203.0.113.10 in nbg1, serving app.example.com`, so copies of one Recipe in a staging and a production directory cannot be mistaken for each other. Where nobody can type, as in CI, pass the name with `--confirm webapp-production` instead. Without a terminal and without `--confirm`, `destroy` refuses.

`destroy` needs the provider credentials, as `deploy` does, but no secrets. If your OpenTofu or Terraform is newer than the lock allows, pass `--allow-backend-drift` to `plan` and to `destroy`.

When it succeeds, the deployment is `DESTROYED`: RaC forgets what was applied and the pinned host key, and the next `plan` starts from `nothing deployed yet`. When it fails after OpenTofu started deleting, the deployment is `FAILED` and keeps what was applied, so you can run the same plan again and OpenTofu deletes what is left. When it fails before anything was deleted, for example because `tofu init` could not download a provider, the deployment keeps the state it had, such as `HEALTHY`. Either way, `destroy` leaves a receipt.

A first deploy that failed is never recorded as applied, but it may have created a server that you pay for. `plan -destroy` covers that case too: it destroys what the Recipe describes as well as what was applied. Where nothing was ever deployed, `destroy` says so and creates nothing.

### When OpenTofu's state is gone

OpenTofu keeps the record of your server in `.rac/workspaces/infra-opentofu/terraform.tfstate` (`infra-terraform` with Terraform). That file is not a cache: if it is gone, OpenTofu no longer knows the server exists. `destroy` then refuses, because it would delete nothing while the server keeps running and billing. The message names the server RaC recorded:

```text
Error: OpenTofu's state is gone: RaC applied webapp-production, with server 4242 at 203.0.113.10, but .rac/workspaces/infra-opentofu holds no OpenTofu state, so nothing would be deleted. Nothing was started. ...
```

Restore `terraform.tfstate` from a backup and plan the destroy again. If you have no backup, delete the server in the provider console yourself, then run the same plan with `--forget`. RaC then forgets the deployment without deleting anything, and the receipt names the server you were to delete. `--forget` is refused while the state file is there.

The Let's Encrypt certificate is not revoked, and the Cloudflare token that was on the server is not rotated. Rotate the token yourself.

## Credentials and secrets

RaC does not store your tokens or secrets. You set them as environment variables in the shell or the CI system that runs `rcp`:

```bash
export HCLOUD_TOKEN="<your Hetzner token>"
export CLOUDFLARE_API_TOKEN="<your Cloudflare token>"
export RAC_SECRET_PRODUCTION_APP_POSTGRES="<the Postgres password>"
```

For another server provider, set the variables listed for it in Choose a server provider.

Each `secret("<path>")` in a Recipe reads the variable named after its path. Capital letters and digits stay, lower-case letters become upper case, and every other character becomes `_`. So `secret("production/app/postgres")` reads `RAC_SECRET_PRODUCTION_APP_POSTGRES`. A secret value is used only while the phase that needs it runs. Ansible reads it from a file that only you can read, in a private directory `rcp` makes for that one playbook run and removes when it ends.

If you press Ctrl-C, or your CI system cancels the job, `rcp` asks the running step to stop, then ends the run like any failed run: it removes the secrets, writes the receipt and frees the deployment. OpenTofu finishes the provider call it is in first, which can take a few minutes while a server is being created. Press Ctrl-C a second time to stop at once; `rcp` still removes the secrets, but OpenTofu may not have saved its state, and the deployment stays locked for up to an hour. Only a forced kill, such as `kill -9` or a machine that loses power, can leave a secrets file behind in the temporary directory.

Three things to know:

- The Cloudflare token is copied to `/etc/rac/cloudflare.ini` on the server, because certificate renewal needs it. Rotate the token when you retire the server, including after `rcp destroy`.
- The `.rac/` folder holds the state store, the deploy key and the OpenTofu workspace. Never commit it or share it. `rcp` makes it readable by you alone, writes a `.gitignore` inside it so that git leaves it out, and refuses a `.rac` that is open to other users or owned by someone else: one that came from a repository, an archive or a CI cache could make OpenTofu or Ansible run code on your machine, or send your tokens elsewhere. It also refuses OpenTofu configuration in the workspace that it did not write, such as an `override.tf`.
- `rcp` ignores `ANSIBLE_*` variables in your environment, such as `ANSIBLE_HOST_KEY_CHECKING=False`, which would otherwise turn off the host key check, and `TF_CLI_ARGS`, `TF_CLI_ARGS_<command>` and `TF_WORKSPACE`. Other `TF_` variables, such as `TF_PLUGIN_CACHE_DIR` and `TF_CLI_CONFIG_FILE`, still apply.
- When the application's `repository` is an SSH address, your SSH agent is forwarded to the server during the Application phase, so that `git` there can clone with your keys. Root on that server can use the agent while the phase runs. Load only the key the repository needs into the agent, or fetch over `https://` from a public repository.

## Approvals and change classes

Every change has a class. The class decides whether `deploy` may run it.

| Class | What it means | What you do |
| --- | --- | --- |
| `no-op` | Nothing differs | Nothing |
| `in-place` | Updated without interruption, such as a new certificate | Nothing; it runs |
| `restart` | Updated with a short interruption, such as a server resize or a new release | Nothing; it runs |
| `replace` | Recreated, with no data at risk | Approve it with `--approve-replace` |
| `migrate` | Data must move or change, such as a Postgres major upgrade | Blocked. This release has no `rcp migrate`, so do not deploy the plan |
| `forbidden` | Would destroy production data | Refused unless you pass `--allow-destroy` and type the deployment name |

A resource with several changes takes the highest class among them. Read the `Gate` line of `plan` first. If it says a change is blocked or refused, change the Recipe so that the change is no longer needed.

## Troubleshooting and exit codes

Every command exits with one of three codes, so scripts can tell the cases apart:

- `0`: success
- `1`: the Recipe or the lock has errors, `doctor` found a phase with no usable backend, an evaluation failed, or drift was found
- `2`: a wrong command or flag, unreadable input, or a run that could not finish

| What you see | Likely cause | What to do |
| --- | --- | --- |
| Errors with a file and line number from `validate` | The Recipe has a syntax or schema error | Fix the line shown, then run `validate` again |
| `Missing runtime` | An `application` has no `runtime` block | Add a `runtime` block. This release supports `node` and `container` |
| `Cannot read Recipe` or `Cannot read lock` | The file is missing, is not a regular file, lacks read permission, or is larger than 1 MiB. The exit code is `2`, because the problem is the path or the file and not what it says. A lock that does not exist yet is fine | Check the path and the file |
| `Line too long` or `File too complex` | The file breaks a limit in What a Recipe may hold | Shorten the line or remove the nesting |
| `Expression not allowed` | A value computes something, for example with parentheses or an operator | Write a literal, a reference or `secret("<path>")` |
| `Literal secret in Recipe` | A sensitive name holds a literal, or a URL holds a password or token | Use `secret("<path>")`, or refer to an output such as `datastore.postgresql.url` |
| `Invalid repository` | The address has credentials, or is not an `https://`, `ssh://` or `user@host:path` address | Use one of those forms. Fetch a private repository over SSH |
| `Invalid application name` or `Reserved application name` | The label is too long, has other characters, or cannot name a PostgreSQL role and database | Choose a name that follows What a Recipe may hold |
| `Invalid cron expression` | A field is out of range or uses a form RaC cannot convert, such as `MON` | Use numbers, `*`, lists, ranges and `*/step` |
| `Locked adapter changed` from `lock` or `plan` | This `rcp` ships a different version of an adapter than the lock pins, usually after an upgrade | Run `rcp lock update`, then commit the lock |
| `was not made by rcp on this machine` | `.rac` is open to other users, owned by someone else, or a link. It came from a repository, an archive or a cache, or someone changed its mode | If it came from anywhere else, delete it. If you made it yourself, run `chmod 700 .rac` |
| `holds what rcp did not write` | A configuration file, link or folder in `.rac/workspaces/infra-*` that `rcp` did not put there | Remove it if you do not know where it came from |
| `stale plan` from `deploy` | The Recipe, the lock or the applied state changed after `plan` | Run `plan` again and deploy the new file |
| `plan does not match its sources` from `deploy` | `plan.json` was edited, or another version of `rcp` made it | Run `plan` again and deploy the new file |
| `needs approval (--approve-replace)` | The plan has a change of class `replace` | Add `--approve-replace` to `deploy` |
| `nothing has been applied` from `evaluate` or `reconcile` | No successful deploy exists yet | Deploy first, then check |
| `host key changed` | The server presents a different SSH key from the pinned one | Check that the server is the one you expect before going on |
| `Invalid location` from `validate`, such as `"nbg_1" is not a location name` | A location holds something other than letters, digits and hyphens, or starts with a hyphen | Use the provider's own location code, such as `nbg1` on Hetzner or `SIN` on Contabo |
| `size "<size>" has no <Provider> server type` from `deploy` | The abstract size has no mapping for that provider | Set `type` to a provider type, such as `s-4vcpu-8gb` on DigitalOcean |
| `the <Provider> adapter needs location` from `deploy` | The provider has no default location | Set `location`, as in Choose a server provider |
| `the Contabo adapter needs image` from `deploy` | Contabo has no image lookup | Set `image` to an Ubuntu image ID, listed with `cntb get images` |
| `the <Provider> adapter takes its image from the os block; remove image` from `deploy` | `image` is set on a provider that does not use it | Remove `image`. Only Contabo accepts it |
| `location "<value>" is not a Google Cloud zone` from `deploy` | The Google Cloud location is a region, not a zone | Use a zone such as `asia-southeast1-b` |
| `<tool> not found on PATH` | OpenTofu, Terraform or Ansible is not installed | Install it, then check with `rcp doctor` |
| `<tool> is only on a relative PATH entry` | The tool was found through a PATH entry such as `.`, and RaC does not run those, so a repository cannot plant one | Install it in an absolute directory, or remove the relative entry from `PATH` |
| `<tool> did not report its version within 10s` | The tool or a wrapper around it hangs | Run `<tool> --version` yourself to see where it stops |
| `<tool> printed more than 65536 bytes` | A wrapper is broken or is not the real tool | Run `which <tool>` and check what it is |
| `<tool> failed to report its version` | The tool cannot start. The rest of the line is its own message, for example that Ansible needs a UTF-8 locale | Fix what the message says, such as setting `LC_ALL=C.UTF-8` |
| `recipe: stat <path>` or `recipe: <path> is not a regular file` from `doctor` | The Recipe you named does not exist. The exit code is `2` | Check the path |
| `Expression not allowed in lock` or `Invalid lock value` | `recipe.lock` holds something `rcp` never writes. It may have been edited by hand or may have come from someone you do not trust | Read the line shown. If the file is wrong, restore it from version control, or delete it and run `rcp lock` |
| `Conflicting backends in lock` | The lock pins two backends for one phase, usually after a merge | Keep the backend that created this deployment and delete the other block |
| `Unknown backend in lock` or `Invalid constraint in lock` | A `backend` block in the lock is wrong | Correct the block, or delete the lock and run `rcp lock` |
| `Backend version outside the lock` | An installed backend is outside the version range this `rcp` and its adapters accept | Install a matching version, or see the note below |
| `Not supported in this release` | The Recipe uses a block that belongs to a later release | Remove the block. The list is in the technical documentation, under Language and model |
| A deploy ends in `FAILED` | A phase or a check failed | Run `rcp status`, then read the receipt in `.rac/receipts/` |

`lock` and `plan` accept `--allow-backend-drift`, which accepts an installed backend that falls outside the locked version range. Use it only when you have checked that version yourself.

# Tutorial: your first Recipe

This tutorial builds one Recipe in four small steps, from a single web app to an app with a domain, HTTPS, a database, a worker and a nightly job. You check and plan each step on your own machine, without a cloud account. Only the last part creates real resources, and you can stop before it.

It takes about 30 minutes. When you finish you will know how to:

- write a Recipe and read what each block does
- find mistakes with `rcp validate` before anything runs
- read a plan and know what `rcp deploy` would do
- pass secrets without writing them in the Recipe
- deploy, check and tear down a deployment

The [user guide](user-guide.md) is the reference for every command. This page is the guided tour.

> [!NOTE]
> RaC is in alpha. `rcp deploy` has run end to end only against stand-in tools, never against a real cloud provider. Do part 6 on an account you can afford to experiment with.

## What a Recipe is

A Recipe is one file, usually `recipe.rcp`, that describes what your application needs to run: a server, a runtime such as Node.js, a database, the commands that start the app, and the checks that prove it works. You describe *what* you want. RaC works out *how*: it drives OpenTofu to create the server and DNS record, and Ansible to set up the server and the app.

Every Recipe is made of blocks:

| Block | Answers | Needed? |
| --- | --- | --- |
| `recipe "<name>"` | What is this deployment called, and which version of it is this | Always |
| `server` | Where does it run: provider, size, location, operating system | Always |
| `runtime` | What does the app run on: `node` or `container` | With an `application` |
| `application` | Where does the code come from, how is it built, which processes run | Always in this release |
| `proxy` | Is there an NGINX in front of the app | When the app serves web traffic |
| `domain` | Which hostname points at the server, and does it get HTTPS | Optional |
| `datastore` | Which databases run next to the app: `postgresql`, `redis` | Optional |
| `evaluate` | Which checks must pass after a deploy | Optional, but recommended |

## Before you start

For parts 1 to 5 you need:

- `rcp`, built from this repository with `make build`. See [Install rcp](user-guide.md#install-rcp).
- OpenTofu 1.8 or later (or Terraform 1.5 or later) and Ansible 2.16 or later. `rcp plan` only asks them for their versions, so they need no credentials yet.

Make a folder for the tutorial and work in it:

```bash
mkdir hello-rac && cd hello-rac
```

The commands below call `rcp`. If it is not on your `PATH`, write the path to it instead, such as `../bin/rcp`.

## Part 1: one server and one app

Create `recipe.rcp` with this content:

```hcl
recipe "hello-rac" {
  version = "0.1.0"

  server {
    provider = "aws"
    size     = "2cpu-4gb"
    location = "ap-southeast-1"

    os {
      name    = "ubuntu"
      version = "24.04"
    }
  }

  proxy "nginx" {}

  runtime "node" {
    version = "22"
  }

  application "app" {
    repository = "https://github.com/your-org/hello-rac.git"
    ref        = "main"

    build {
      commands = ["npm ci"]
    }

    process "web" {
      command = "node server.js"
      port    = 3000
    }

    environment = {
      NODE_ENV = "production"
      PORT     = "3000"
    }
  }

  evaluate {
    http "home" {
      path   = "/"
      expect = 200
    }
  }
}
```

What each part does:

- **`recipe "hello-rac"`** names the deployment. `version` is your own version of the Recipe, and every receipt records it.
- **`server`** asks AWS for an Ubuntu 24.04 server with 2 vCPU and 4 GB of memory in Singapore (`ap-southeast-1`). `2cpu-4gb` is an abstract size that RaC maps to `t3.medium` on AWS. For a size RaC has no mapping for, set `type` to the provider's own type name instead, such as `type = "t3.large"`. The [provider catalog](providers/README.md) lists every type and location.
- **`proxy "nginx" {}`** puts NGINX in front of the app on port 80 and forwards requests to the `web` process.
- **`runtime "node"`** installs Node.js 22. The exact version that gets installed is recorded in `recipe.lock`.
- **`application "app"`** clones the repository at `main`, runs `npm ci`, then starts `node server.js` as a service that listens on port 3000. Each `process` block becomes a systemd service that is restarted whenever it stops.
- **`environment`** sets variables for every process.
- **`evaluate`** says what "working" means: after a deploy, a request for `/` must return status 200. A deploy only counts as successful when every check passes.

There is no `domain` block yet, so the app will answer on the server's IP address over plain HTTP.

### Check it

```bash
rcp validate
```

```text
Recipe hello-rac@0.1.0 is valid.
```

`validate` reads `recipe.rcp` from the current folder, checks it against the language rules and makes no network calls.

### Plan it

```bash
rcp plan -out plan.json
```

```text
Recipe       hello-rac@0.1.0
Lock         recipe.lock created
Backends     opentofu 1.13.9, ansible 2.22.0
Compared to  nothing deployed yet

Phase 1  Infrastructure  (opentofu)
  + server  aws-server  create  in-place

Phase 2  Wait for host  (rac)

Phase 3  Host stack  (ansible)
  + proxy.nginx   nginx-ubuntu  create  in-place
  + runtime.node  node-ubuntu   create  in-place

Phase 4  Application  (ansible)
  + app              app-systemd  create  in-place
  + app.process.web  app-systemd  create  in-place

Phase 5  Evaluate  (rac)

Changes  5 to create, 0 to update, 0 to replace, 0 to destroy, 0 unchanged
Gate     every change runs without approval
Plan     saved to plan.json; run it with rcp deploy
```

Your backend versions may differ. How to read it:

- **Phases** are the steps `deploy` runs, in order. The tool in brackets runs that step: OpenTofu creates the server, RaC waits for it to boot, and Ansible sets it up.
- **Each `+` line** is one thing to create. The second column is the adapter, the piece of RaC that knows how to build it: `aws-server` creates an AWS server, `nginx-ubuntu` installs NGINX on Ubuntu.
- **`in-place`** is the change class. It says how risky the change is. Creating something new is always `in-place`.
- **`Gate`** says whether anything needs your approval. Here nothing does.

`plan` also wrote `recipe.lock`. It records which adapters and tool versions this Recipe uses. Commit it with the Recipe, so everyone who deploys gets the same result. `plan.json` is what `rcp deploy` will run.

## Part 2: a domain with HTTPS

Add a `domain` block after `version`, and raise the version:

```hcl
recipe "hello-rac" {
  version = "0.2.0"

  domain {
    hostname = "hello.example.com"
    provider = "cloudflare"
    tls      = true
  }

  server {
    # unchanged
  }
  # the rest is unchanged
}
```

- **`hostname`** is the public name of the app. RaC creates a DNS record in Cloudflare that points it at the server.
- **`tls = true`** gets a free certificate from Let's Encrypt and renews it. NGINX then serves HTTPS.

Plan again:

```bash
rcp validate
rcp plan -out plan.json
```

Two new lines appear. The domain is created in the Infrastructure phase, together with the server, and the certificate gets a phase of its own:

```text
Phase 1  Infrastructure  (opentofu)
  + server  aws-server      create  in-place
  + domain  cloudflare-dns  create  in-place
...
Phase 4  TLS  (ansible)
  + tls  certbot-cloudflare  create  in-place
...
Changes  7 to create, 0 to update, 0 to replace, 0 to destroy, 0 unchanged
```

To deploy this step later you need a domain managed by Cloudflare and a Cloudflare API token that can edit its DNS.

## Part 3: a database and secrets

Most apps need a database and a few passwords. Add a `datastore` block after `runtime`, a `release` block in `application`, and two more variables:

```hcl
  datastore "postgresql" {
    version     = "18"
    role        = "primary"
    credentials = secret("hello/postgres")
  }

  application "app" {
    repository = "https://github.com/your-org/hello-rac.git"
    ref        = "main"

    build {
      commands = ["npm ci"]
    }

    release {
      commands = ["npm run migrate"]
    }

    process "web" {
      command = "node server.js"
      port    = 3000
    }

    environment = {
      NODE_ENV       = "production"
      PORT           = "3000"
      DATABASE_URL   = datastore.postgresql.url
      SESSION_SECRET = secret("hello/session")
    }
  }
```

Three new ideas:

- **`datastore "postgresql"`** installs PostgreSQL 18 on the same server and creates a database and a role for the app, with the password from `credentials`.
- **`release`** commands run once for each new release, that is each new commit, after the build and before the app switches to it. Database migrations belong here. A deploy of a commit that already ran them does not run them again.
- **References and secrets.** `datastore.postgresql.url` is filled in by RaC with the database's connection URL. `secret("hello/session")` is read from your environment when the deploy runs, so the value never appears in the Recipe, the lock, the plan or a receipt.

A secret's path becomes the name of an environment variable: upper-case, with every other character turned into `_`, after `RAC_SECRET_`. So:

| In the Recipe | Environment variable |
| --- | --- |
| `secret("hello/postgres")` | `RAC_SECRET_HELLO_POSTGRES` |
| `secret("hello/session")` | `RAC_SECRET_HELLO_SESSION` |

Validate and plan again. A new line appears in Host stack:

```text
  + datastore.postgresql  postgresql-pgdg  create  in-place
```

### What if you write the password directly?

Try replacing `secret("hello/session")` with `"abc123"` and run `rcp validate`:

```text
Error: Literal secret in Recipe

  on recipe.rcp line 54, in recipe "hello-rac":
  54:       SESSION_SECRET = "abc123"

SESSION_SECRET looks like a secret but is written as a literal. Use secret("<path>") so the value
never enters the Recipe, the lock or a receipt.
```

RaC refuses a literal value in a variable whose name looks sensitive, such as one containing `PASSWORD`, `SECRET`, `TOKEN` or `API_KEY`. Put `secret("hello/session")` back.

## Part 4: a worker, a schedule and a health check

Add a second process, a scheduled job and a second check:

```hcl
    process "web" {
      command = "node server.js"
      port    = 3000
    }

    process "worker" {
      command = "node worker.js"
    }

    schedule "nightly-report" {
      command = "node report.js"
      cron    = "0 2 * * *"
    }
```

```hcl
  evaluate {
    http "home" {
      path   = "/"
      expect = 200
    }

    http "health" {
      path   = "/health"
      expect = 200
    }
  }
```

- **`process "worker"`** has no `port`, so it is a background process. Add `replicas = 2` to run two copies.
- **`schedule`** runs a command on a timer. `cron` takes the usual five fields; `0 2 * * *` means every day at 02:00 server time.
- **A second `http` check** gives you one more signal after each deploy.

The plan now has ten resources:

```text
Phase 5  Application  (ansible)
  + app                          app-systemd  create  in-place
  + app.process.web              app-systemd  create  in-place
  + app.process.worker           app-systemd  create  in-place
  + app.schedule.nightly-report  app-systemd  create  in-place
...
Changes  10 to create, 0 to update, 0 to replace, 0 to destroy, 0 unchanged
```

The finished Recipe is in [`examples/hello-rac.rcp`](../examples/hello-rac.rcp).

## Part 5: common mistakes

`rcp validate` shows the file, the line and how to fix it. These are the mistakes new users make most, with the message each one gives:

| Mistake | Message |
| --- | --- |
| `version = "latest"` in `runtime` | `Floating version`: write a constraint such as `"22"` or `"~> 18.1"`; the exact version is pinned in `recipe.lock` |
| `repository` without `ref` | `Missing ref`: an application built from a repository needs a branch, tag or commit |
| `size = "small"` | `Invalid server size`: use `"<n>cpu-<n>gb"`, such as `"4cpu-8gb"`, or set `type` |
| `datastore.postgres.url` when the block is `datastore "postgresql"` | `Reference to undeclared ingredient`: the name after `datastore.` must match the block's label |
| A password written as a literal | `Literal secret in Recipe`: use `secret("<path>")` |
| `proxy` without a `process "web"` that has a `port` | `Proxy has no upstream` |

Some provider rules are checked only when `deploy` starts, not by `validate` or `plan`. The most common one is a `size` that has no mapping for your provider, such as `8cpu-16gb`. Set `type` in that case. The [troubleshooting table](user-guide.md#troubleshooting-and-exit-codes) lists every message.

## Part 6: deploy, check and clean up

> [!CAUTION]
> This part creates a real server and DNS record that your provider bills you for. Delete them at the end.

You need:

- AWS credentials that the AWS CLI can use, such as a profile in `~/.aws/config`
- A domain managed by Cloudflare, and an API token that can edit its DNS
- A Git repository for your app. Change `repository` and `hostname` in the Recipe to your own

Set the credentials and secrets in your shell:

```bash
export AWS_PROFILE="<your AWS CLI profile>"
export CLOUDFLARE_API_TOKEN="<your Cloudflare token>"
export RAC_SECRET_HELLO_POSTGRES="<a password for PostgreSQL>"
export RAC_SECRET_HELLO_SESSION="<a long random string>"
```

### Deploy

Plan again, read the plan, then deploy it:

```bash
rcp plan -out plan.json
rcp deploy plan.json
```

If something is missing, `deploy` stops before it creates anything and lists every problem at once:

```text
Error: nothing was started:
  CLOUDFLARE_API_TOKEN is not set; the provider needs it to authenticate
  secret "hello/postgres" is not available: set RAC_SECRET_HELLO_POSTGRES
  secret "hello/session" is not available: set RAC_SECRET_HELLO_SESSION
```

Otherwise it runs the phases in order and prints each one. A first deploy takes several minutes, most of it creating the server and installing packages. It ends in one of two states:

- **READY**: every phase ran and every check passed.
- **FAILED**: a phase or a check failed. Read the error, fix the cause, then run `plan` and `deploy` again. Every step is safe to repeat, so the next run picks up the work again.

### Check it

```bash
rcp status
rcp evaluate
```

`status` shows what RaC recorded, without contacting the server. `evaluate` runs the checks in `evaluate` again, right now. Open `https://hello.example.com` in a browser too.

### Make a change

Edit the Recipe, for example change `ref` to a new tag or add `replicas = 2` to the worker, then plan and deploy again:

```bash
rcp plan -out plan.json
rcp deploy plan.json
```

This time `plan` compares the Recipe with what is deployed, and shows only what differs, as an update instead of a create. Read the `Gate` line before you deploy. Some changes need your approval:

- **`restart`** changes, such as a new release or a bigger server, cause a short interruption and run without approval.
- **`replace`** changes recreate something and need `rcp deploy plan.json --approve-replace`.
- **`migrate`** and **`forbidden`** changes put data at risk, such as a PostgreSQL major upgrade or removing the database. This release blocks them. Change the Recipe back.

[Approvals and change classes](user-guide.md#approvals-and-change-classes) explains every class.

### Clean up

Delete everything the tutorial created:

```bash
rcp plan -destroy -out destroy.json
rcp destroy destroy.json --allow-destroy
```

`--allow-destroy` is needed because the server holds a database. `destroy` asks you to type the deployment name, `hello-rac`, before it deletes anything. Then rotate the Cloudflare token, because a copy of it was on the server for certificate renewal.

Never commit the `.rac/` folder that `rcp` created. It holds the state of your deployment and its SSH key.

## Where to go next

- The [examples](../examples/README.md) show other shapes of Recipe: a container image, a worker with no website, Google Cloud.
- The [user guide](user-guide.md) covers every command, flag and message.
- The [provider catalog](providers/README.md) lists the locations and server types for AWS and Google Cloud.

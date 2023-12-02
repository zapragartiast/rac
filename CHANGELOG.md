# Changelog

Notable changes to RaC are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **A tutorial for new users**, `docs/tutorial.md`. It builds one Recipe in four steps, from one app to a domain with HTTPS, PostgreSQL, secrets, a worker and a schedule, with `validate` and `plan` output at each step, then deploys, checks and tears it down.
- **Three more examples**, listed in `examples/README.md`: `minimal.rcp` (a website with no domain), `hello-rac.rcp` (the tutorial's Recipe) and `queue-worker.rcp` (a Google Cloud container worker with no website and an explicit `type`).
- `TestExamplesRender` renders every example through the provider adapters and the playbooks, so an example that `deploy` would refuse fails the tests.

### Security

- **`go.mod` names Go 1.27.4 as the toolchain**, up from 1.27.3. Go 1.27.4 fixes
  GO-2026-6859, a crash of the HTTP/1 server in `net/http` through a header race in
  `MaxBytesReader`. `rcp` runs no HTTP server, but govulncheck reaches `net/http`
  through the HTTP checks of `rcp evaluate`, so `make vuln` and CI failed on 1.27.3.

## [1.0.0-alpha.2] - 2023-12-01

Narrows the server providers to AWS and Google Cloud, so that the first deploys
against a real provider have two adapters to prove instead of nine, and closes a gap
in host key pinning. Like the versions before it, it has run only against stand-in
tools, never against a real cloud provider.

### Changed

- **`rcp --help` groups its commands** under Recipe, Deployment, Observation and
  Tooling, in the order of the workflow rather than alphabetically. Its first line
  names the version, the commit it was built from (marked `-dirty` for a modified
  tree), the Go version and the platform. Help is colored only on a terminal, and
  never when `NO_COLOR` is set or `TERM` is `dumb`.

### Removed

- **Server providers other than AWS and Google Cloud.** The Hetzner, DigitalOcean,
  Linode, Vultr, Contabo, UpCloud and Exoscale adapters and their catalog pages are gone,
  so testing can concentrate on two providers. A Recipe that names one of them now fails
  at `rcp lock` and `rcp plan` with `No adapter for capability`. `location` has no
  default any more, because only the Hetzner adapter had one. Locks made with
  `hetzner-server` need `rcp lock update` after the Recipe moves to `aws` or `gcp`.
- The examples now use AWS (`webapp-production.rcp`, `ap-southeast-1`) and Google Cloud
  (`webapp-container.rcp`, `asia-southeast1-b`).

### Security

- **A rerun of a plan that replaces the server verifies the host key it pinned.** Before,
  every run of such a plan dropped the pin, so after a run that failed past Wait for host,
  the rerun accepted any key at the server's address and sent secrets and the forwarded
  SSH agent to it. The pin is now dropped only when OpenTofu returns a different server
  id. Found by a source audit.

## [1.0.0-alpha.1] - 2026-11-08

Adds `rcp destroy` and closes attacks through the operator's machine: a `.rac` from
elsewhere, settings in the shell, and secrets left behind by an interrupted run.
Like 1.0.0-alpha, it has run only against stand-in tools, never against a real
cloud provider.

### Added

- **`rcp destroy`:** runs a destroy plan made with `rcp plan -destroy`. It deletes the
  server and the DNS record through OpenTofu or Terraform, checks the plan against
  its sources as `rcp deploy` does, and refuses any backend change other than a
  delete it approved. A destroy that succeeds marks the deployment `DESTROYED` and
  forgets its applied state and pinned host key. It also covers a first deploy that
  failed and was never recorded.
- **`--allow-destroy` and `--confirm`:** changes of class `forbidden` now run on
  `rcp deploy` and `rcp destroy` with `--allow-destroy` and the deployment name,
  typed at the terminal or passed with `--confirm`. The prompt shows the Recipe's
  path and the server it reaches.
- **`rcp destroy --forget`:** when OpenTofu's state file is gone, `destroy` refuses
  and names the server RaC recorded. `--forget` makes RaC forget the deployment
  without deleting anything, once you have deleted the server yourself.
- **`--allow-backend-drift` on `rcp deploy` and `rcp destroy`**, so a plan saved with
  that flag can run.

### Security

From a penetration test on 2026-11-08. Each fix has a regression test that starts from the exploit.

- **A `.rac` that `rcp` did not make is refused.** One from a repository, an archive or a
  cache could run code on the operator's machine through OpenTofu and Ansible, or send
  provider tokens elsewhere. `rcp` now makes `.rac` with mode `0700` and a `.gitignore`,
  and refuses one that is a link, open to other users, or owned by someone else.
- **Ansible runs in a new private directory for every playbook**, outside `.rac`, so
  nothing planted next to a playbook is loaded. The secrets file lives there too.
- **The OpenTofu workspace is checked before every run.** Configuration `rcp` did not
  write, such as an `override.tf`, is refused.
- **Ctrl-C and SIGTERM stop a run cleanly.** The backend is interrupted once and the run
  ends as a failed one, with its secrets removed, its receipt written and its lease
  released. Before, the secrets file stayed on disk.
- **`ANSIBLE_*` variables are no longer passed to Ansible.** `ANSIBLE_HOST_KEY_CHECKING=False`
  turned off the pinned host key check. `TF_CLI_ARGS*` and `TF_WORKSPACE` are no longer
  passed to OpenTofu.
- **The server address must be an IP address.** A value starting with `-` reached the
  ssh command line as an option, which older OpenSSH versions would run.
- **Temporary files get random names**, so a planted link is never written through.
- SSH agent forwarding during the Application phase is now documented.

### Changed

- `rcp plan` names the command that runs a saved plan, and accepts `-destroy=true`.
- Ansible no longer uses `.rac/workspaces/host-ansible`. A directory left there by
  1.0.0-alpha is not read and can be deleted.
- `make check` and CI run govulncheck, which fails on a known vulnerability in code
  `rcp` calls. `make check` now needs the network.
- `go.mod` names Go 1.27.3 as the toolchain. CI used to build and test with Go
  1.26.0, the first 1.26 release; an older local Go now downloads 1.27.3 unless
  `GOTOOLCHAIN=local` is set.

## [1.0.0-alpha] - 2023-09-07

The first tagged version. It covers all work up to this point, which the design
document calls the v0.3 MVP, plus eight more server providers. Until `1.0.0`, the
Recipe language, the lock, the plan file and the CLI can change between versions.

`rcp deploy` has run end to end only against stand-in tools, never against a real
cloud provider. Treat this version as something to try, not to rely on.

### Added

- **Commands:** `validate`, `doctor`, `lock`, `lock update`, `plan`, `deploy`,
  `status`, `evaluate` and `reconcile`.
- **Recipe language:** one HCL file with `domain`, `server`, `proxy`, `runtime`,
  `datastore`, `application`, `evaluate` and `reconcile` blocks.
- **Stack:** Ubuntu 24.04 on one server, NGINX, Node.js or containers, PostgreSQL
  with pgvector, Redis, and TLS through Certbot with Cloudflare DNS.
- **Server providers:** Hetzner, DigitalOcean, Linode, Vultr, Google Cloud, AWS,
  Contabo, UpCloud and Exoscale.
- **Tools driven:** OpenTofu 1.8 or later, or Terraform 1.5 or later, and Ansible
  2.16 or later.
- **Deployment:** six phases, classified changes with approval gates, a local state
  store, a lease per deployment, and a receipt for every run that started.
- **Safety:** Recipes and locks treated as untrusted input, saved plans compared
  with their sources before they run, a guardrail against deletes the plan did not
  approve, a pinned host key, and a dedicated deploy key.
- **License:** Apache License 2.0.

### Known limitations

- `rcp migrate` and `--allow-destroy` do not exist, so changes of class `migrate`
  and `forbidden` cannot run.
- `rcp reconcile` reports drift and repairs nothing.
- A failed deploy runs every phase again rather than continuing where it stopped.

The full list is under
[Known gaps](docs/technical-documentation.md#known-gaps).

[1.0.0-alpha.2]: https://github.com/zapragartiast/rac/releases/tag/v1.0.0-alpha.2
[1.0.0-alpha.1]: https://github.com/zapragartiast/rac/releases/tag/v1.0.0-alpha.1
[1.0.0-alpha]: https://github.com/zapragartiast/rac/releases/tag/v1.0.0-alpha

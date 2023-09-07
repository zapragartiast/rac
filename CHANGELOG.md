# Changelog

Notable changes to RaC are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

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

[1.0.0-alpha]: https://github.com/zapragartiast/rac/releases/tag/v1.0.0-alpha

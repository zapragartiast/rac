# RaC Documentation

RaC (Recipe as Code) turns an application's operational contract, the Recipe (`.rcp`), into a running, verified environment. The `rcp` command drives OpenTofu or Terraform for infrastructure and Ansible for host configuration.

| Document | For | Read it to learn |
| --- | --- | --- |
| [User guide](user-guide.md) | People who deploy applications with `rcp` | How to write a Recipe, plan a change, deploy it and check it |
| [Technical documentation](technical-documentation.md) | Developers who work on RaC | How the packages fit together, the CLI reference, testing and known gaps |
| [Provider catalog](providers/README.md) | People who choose a server provider | Which `location` codes and `size` or `type` values each provider offers |

The repository [`README.md`](../README.md) has the project overview and status, and [`CHANGELOG.md`](../CHANGELOG.md) records each release.

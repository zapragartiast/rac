# RaC Documentation

RaC (Recipe as Code) turns an application's operational contract, the Recipe (`.rcp`), into a running, verified environment. The `rcp` command drives OpenTofu or Terraform for infrastructure and Ansible for host configuration.

| Document | For | Read it to learn |
| --- | --- | --- |
| [Tutorial](tutorial.md) | People new to RaC | How to build a Recipe step by step, plan it without a cloud account, then deploy and clean up |
| [User guide](user-guide.md) | People who deploy applications with `rcp` | How to write a Recipe, plan a change, deploy it and check it |
| [Technical documentation](technical-documentation.md) | Developers who work on RaC | How the packages fit together, the CLI reference, testing and known gaps |
| [Provider catalog](providers/README.md) | People who choose a server provider | Which `location` codes and `size` or `type` values each provider offers |

Ready-made Recipes are in [`examples/`](../examples/README.md). The repository [`README.md`](../README.md) has the project overview and status, and [`CHANGELOG.md`](../CHANGELOG.md) records each release.

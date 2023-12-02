# Example Recipes

Each file here is a complete Recipe. Copy one to `recipe.rcp` in a new folder, change the values marked below, and run `rcp validate` and `rcp plan`. Neither needs a cloud account. New to RaC? Start with the [tutorial](../docs/tutorial.md).

| Example | Provider | What it shows | Credentials for `deploy` |
| --- | --- | --- | --- |
| [`minimal.rcp`](minimal.rcp) | AWS | The smallest website: one server, a Node.js app and NGINX, reached by IP address over HTTP. No domain | AWS |
| [`hello-rac.rcp`](hello-rac.rcp) | AWS | The tutorial's final Recipe: a domain with HTTPS, PostgreSQL, a worker, a nightly job, two secrets and two checks | AWS, Cloudflare, `RAC_SECRET_HELLO_POSTGRES`, `RAC_SECRET_HELLO_SESSION` |
| [`webapp-production.rcp`](webapp-production.rcp) | AWS | A full web app built from source: PostgreSQL with pgvector, Redis, two worker replicas and a scheduled cleanup | AWS, Cloudflare, `RAC_SECRET_PRODUCTION_APP_POSTGRES` |
| [`webapp-container.rcp`](webapp-container.rcp) | Google Cloud | The same app shipped as a prebuilt container image instead of built from source | `GOOGLE_PROJECT` and Google credentials, Cloudflare, `RAC_SECRET_PRODUCTION_APP_POSTGRES` |
| [`queue-worker.rcp`](queue-worker.rcp) | Google Cloud | A background job runner with no website: a container image, a Redis queue, three worker replicas and an explicit server `type` | `GOOGLE_PROJECT` and Google credentials, `RAC_SECRET_JOBS_SMTP` |

## What to change before a deploy

- **`recipe` name:** it names the deployment, so give each environment its own, such as `shop-staging` and `shop-production`.
- **`domain.hostname`:** a name in a Cloudflare zone you control.
- **`application.repository` and `ref`**, or **`image`:** your own code. `image` needs an exact tag or digest, never `latest`.
- **`process` commands and `port`:** what starts your app and the port the `web` process listens on.
- **`server.location`:** a location near your users. For Google Cloud it is a zone, such as `asia-southeast1-b`, not a region.
- **`server.size` or `server.type`:** only `2cpu-4gb` and `4cpu-8gb` are mapped to provider types. For anything else, set `type`, such as `t3.large` on AWS or `e2-standard-2` on Google Cloud. The [provider catalog](../docs/providers/README.md) lists every type.

## Mixing pieces

The blocks are independent, so you can combine them:

- Moving an example to the other provider takes `provider`, `location` and, if you use one, `type`. `size` stays the same.
- Remove the `domain` block to serve over HTTP on the server's address. TLS needs a domain.
- Remove the `proxy` block when no process serves web traffic. `http` checks then need a `process "web"` with a `port`, or no checks at all.
- `runtime "node"` builds from `repository`; `runtime "container"` runs an `image`. An application uses one or the other.

`go test ./plan/ -run TestExamplesRender` checks that every file here resolves and renders for its provider, so a new example has to pass it too.

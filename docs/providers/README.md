# Server provider catalog

This catalog lists the `location` codes and the `size` or `type` values for each server provider that RaC supports. Each page says what it verified and how to refresh it. Values change, so check the provider's own tools before you write a Recipe.

The data came from public sources. Nothing was checked against a provider account.

| Provider | `provider` | Locations | Types | Coverage | Page |
| --- | --- | --- | --- | --- | --- |
| Google Cloud | `gcp` | 41 regions, 124 zones | 546 predefined | Zones and predefined types from the docs; no custom types | [gcp.md](gcp.md) |
| AWS | `aws` | 34 | 1,249 | Regions from the public index; types from the `us-east-1` price list | [aws.md](aws.md) |

## How to read the pages

- `location` is the value RaC writes in the `location` attribute. Some providers call it a region or a zone in their own docs; the tables use the name RaC expects.
- `size` is an abstract name such as `2cpu-4gb`. RaC maps it to a provider type only where the page's mapping table lists it. Every other size needs `type`, which is the provider's own name for the type.
- A type can exist in one location and not another. Check the provider's tools for the location you choose.

## Checking a size before you deploy

Run the provider's list command, or the public endpoint where one exists, and confirm the type is there. RaC checks the `size` mapping only when `deploy` reaches the Infrastructure phase. See [user guide](../user-guide.md#choose-a-server-provider).

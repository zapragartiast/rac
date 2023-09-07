# Contabo

Contabo's catalog is not in any public source this snapshot could read. Its marketing page names the regions below but gives no API codes, and the product IDs that RaC uses as `type` (for example `V45`, the repo's example) come from the Contabo API, which needs a login.

**Snapshot:** 2026-11-08. **Coverage:** not complete. Locations are marketing names only, without the API codes that `location` takes. Types are not listed.

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| none | |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

Regions named on [contabo.com](https://contabo.com/en/vps/): Europe, United Kingdom, United States, Singapore, Japan, Australia, India. The page says "9 Regions, 11 Locations", but it lists these seven groups only.

The repo's example uses `SIN` for Singapore. Confirm the exact codes with the API before you use them.

## Sizes (`type`)

Not listed. Contabo products are not sized by a stable name, so the RaC adapter needs `type` (a product ID) and `image` (an image ID) from the Recipe.

## Sources

- Marketing page: https://contabo.com/en/vps/ (no product IDs)

## How to refresh

The Contabo CLI (`cntb`) reads the product and image lists after login. The repo's user guide already uses `cntb get images`. Check `cntb --help` for the product and region commands, which were not run here.

## Notes

- Credentials: `CNTB_OAUTH2_CLIENT_ID`, `CNTB_OAUTH2_CLIENT_SECRET`, `CNTB_OAUTH2_USER`, `CNTB_OAUTH2_PASS`.
- A Contabo server is a monthly contract. Removing the server cancels it.

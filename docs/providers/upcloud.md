# UpCloud

UpCloud's catalog is not in this snapshot. The public pricing page is blocked to automated clients by a bot check, and the zone and plan endpoints return `401` without credentials.

**Snapshot:** 2026-11-08. **Coverage:** not verified. No zones and no plans are listed.

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| none | |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

Not listed. The repo's example uses `sg-sin1`. A search turned up no source for that zone ID, so confirm it against the API.

## Sizes (`type`)

Not listed. The repo's adapter maps `2cpu-4gb` to `2xCPU-4GB` and `4cpu-8gb` to `4xCPU-8GB`, but those plan names are not checked here.

## Sources

- API documentation: https://upcloudltd.github.io/upcloud-openapi-spec/api/plan (seen in a search result; not fetched)

## How to refresh

With credentials set (`UPCLOUD_USERNAME` and `UPCLOUD_PASSWORD`, or a token):

```bash
curl -s -u "$UPCLOUD_USERNAME:$UPCLOUD_PASSWORD" https://api.upcloud.com/1.3/zone
curl -s -u "$UPCLOUD_USERNAME:$UPCLOUD_PASSWORD" https://api.upcloud.com/1.3/plan
```

These calls have not been run against a real account.

## Notes

- `UPCLOUD_TOKEN`, or `UPCLOUD_USERNAME` and `UPCLOUD_PASSWORD`.
- The repo's adapter sets the disk from the plan: 80 GB for `2xCPU-4GB` and 160 GB for `4xCPU-8GB`. Those values come from the repo code, not from UpCloud.

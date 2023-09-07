# Exoscale

Full catalog from Exoscale's public API, read from the `ch-gva-2` endpoint.

**Snapshot:** 2026-11-08. **Coverage:** complete (8 zones, 49 types).

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `standard.medium` |
| `4cpu-8gb` | `standard.large` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Code (`location`) |
| --- |
| at-vie-1 |
| at-vie-2 |
| bg-sof-1 |
| ch-dk-2 |
| ch-gva-2 |
| de-fra-1 |
| de-muc-1 |
| hr-zag-1 |

## Sizes (`type`)

<details>
<summary>49 types</summary>

| Type (`type`) | vCPU | RAM | Zones | Account status |
| --- | --- | --- | --- | --- |
| cpu.extra-large | 8 | 16 GiB | 8 | Available |
| cpu.huge | 16 | 32 GiB | 8 | Available |
| cpu.mega | 32 | 64 GiB | 8 | Needs authorization |
| cpu.titan | 40 | 128 GiB | 8 | Needs authorization |
| cpu.titan48c | 48 | 128 GiB | 8 | Needs authorization |
| cpu.colossus | 80 | 320 GiB | 8 | Needs authorization |
| gpu2.small | 12 | 56 GiB | 1 | Needs authorization |
| gpu2.medium | 16 | 90 GiB | 1 | Needs authorization |
| gpu2.large | 24 | 120 GiB | 1 | Needs authorization |
| gpu2.huge | 48 | 225 GiB | 1 | Needs authorization |
| gpu3.small | 12 | 56 GiB | 1 | Needs authorization |
| gpu3.medium | 24 | 120 GiB | 1 | Needs authorization |
| gpu3.large | 48 | 224 GiB | 1 | Needs authorization |
| gpu3.huge | 96 | 448 GiB | 1 | Needs authorization |
| gpu3080ti.small | 12 | 56 GiB | 1 | Needs authorization |
| gpu3080ti.medium | 24 | 112 GiB | 1 | Needs authorization |
| gpu3080ti.large | 48 | 224 GiB | 1 | Needs authorization |
| gpua30.small | 12 | 56 GiB | 1 | Needs authorization |
| gpua30.medium | 16 | 90 GiB | 1 | Needs authorization |
| gpua30.large | 24 | 120 GiB | 1 | Needs authorization |
| gpua30.huge | 48 | 225 GiB | 1 | Needs authorization |
| gpua5000.small | 12 | 56 GiB | 1 | Needs authorization |
| gpua5000.medium | 24 | 112 GiB | 1 | Needs authorization |
| gpua5000.large | 48 | 224 GiB | 1 | Needs authorization |
| gpub300.huge | 248 | 2560 GiB | 1 | Needs authorization |
| gpurtx6000pro.small | 36 | 120 GiB | 4 | Needs authorization |
| gpurtx6000pro.medium | 72 | 240 GiB | 4 | Needs authorization |
| gpurtx6000pro.large | 144 | 480 GiB | 4 | Needs authorization |
| gpurtx6000pro.huge | 248 | 960 GiB | 4 | Needs authorization |
| memory.extra-large | 2 | 16 GiB | 8 | Available |
| memory.huge | 4 | 32 GiB | 8 | Available |
| memory.mega | 8 | 64 GiB | 8 | Needs authorization |
| memory.titan | 12 | 128 GiB | 8 | Needs authorization |
| standard.micro | 1 | 512 MiB | 8 | Available |
| standard.tiny | 1 | 1 GiB | 8 | Available |
| standard.small | 2 | 2 GiB | 8 | Available |
| standard.medium | 2 | 4 GiB | 8 | Available |
| standard.large | 4 | 8 GiB | 8 | Available |
| standard.extra-large | 4 | 16 GiB | 8 | Available |
| standard.huge | 8 | 32 GiB | 8 | Available |
| standard.mega | 12 | 64 GiB | 8 | Needs authorization |
| standard.titan | 16 | 128 GiB | 8 | Needs authorization |
| standard.jumbo | 24 | 225 GiB | 8 | Needs authorization |
| standard.colossus | 40 | 320 GiB | 8 | Needs authorization |
| storage.extra-large | 4 | 16 GiB | 7 | Available |
| storage.huge | 8 | 32 GiB | 7 | Available |
| storage.mega | 12 | 64 GiB | 7 | Needs authorization |
| storage.titan | 16 | 128 GiB | 7 | Needs authorization |
| storage.jumbo | 24 | 225 GiB | 7 | Needs authorization |

</details>

## Sources

- Zones: https://api-ch-gva-2.exoscale.com/v2/zone
- Types: https://api-ch-gva-2.exoscale.com/v2/instance-type

## How to refresh

```bash
curl -s https://api-ch-gva-2.exoscale.com/v2/zone
curl -s https://api-ch-gva-2.exoscale.com/v2/instance-type
```

## Notes

- Token variables are `EXOSCALE_API_KEY` and `EXOSCALE_API_SECRET`.
- The `Account status` column comes from the `authorized` field. Types marked *Needs authorization* are not usable on this account until Exoscale grants access, so a `deploy` would fail for them.
- A zone is the `location`, for example `ch-gva-2`.

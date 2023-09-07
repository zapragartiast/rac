# Hetzner Cloud

Locations come from Hetzner's documentation. Types come from Hetzner's public product pages, because the API needs a token. The product pages do not say what the `not available` label means, so it is copied as shown.

**Snapshot:** 2026-11-08. **Coverage:** locations complete (6); types from product pages, 26 listed. Not verified against the API.

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `cpx22` |
| `4cpu-8gb` | `cpx32` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Code (`location`) | Location | Cloud products offered |
| --- | --- | --- |
| fsn1 | Falkenstein, Germany | CAX, CX, CPX, CCX |
| nbg1 | Nuremberg, Germany | CAX, CX, CPX, CCX |
| hel1 | Helsinki, Finland | CAX, CX, CPX, CCX |
| ash | Ashburn, VA, USA | CPX, CCX |
| hil | Hillsboro, OR, USA | CPX, CCX |
| sin | Singapore | CPX, CCX |

The `Cloud products offered` column lists the families the regional availability table shows. CX and CAX are sold only in the EU locations. CPX and CCX are sold in all six.

## Sizes (`type`)

| Type (`type`) | Class | vCPU | CPU | RAM | Disk | Label on hetzner.com |
| --- | --- | --- | --- | --- | --- | --- |
| cax11 | Cost-Optimized, shared Ampere ARM | 2 | Ampere® | 4 GB | 40 GB | not available |
| cax21 | Cost-Optimized, shared Ampere ARM | 4 | Ampere® | 8 GB | 80 GB | not available |
| cax31 | Cost-Optimized, shared Ampere ARM | 8 | Ampere® | 16 GB | 160 GB | not available |
| cax41 | Cost-Optimized, shared Ampere ARM | 16 | Ampere® | 32 GB | 320 GB | not available |
| cx23 | Cost-Optimized, shared Intel/AMD | 2 | Intel®/AMD | 4 GB | 40 GB | not available |
| cx33 | Cost-Optimized, shared Intel/AMD | 4 | Intel®/AMD | 8 GB | 80 GB | not available |
| cx43 | Cost-Optimized, shared Intel/AMD | 8 | Intel®/AMD | 16 GB | 160 GB | not available |
| cx53 | Cost-Optimized, shared Intel/AMD | 16 | Intel®/AMD | 32 GB | 320 GB | not available |
| ccx13 | General Purpose, dedicated AMD | 2 | AMD | 8 GB | 80 GB |  |
| ccx23 | General Purpose, dedicated AMD | 4 | AMD | 16 GB | 160 GB |  |
| ccx33 | General Purpose, dedicated AMD | 8 | AMD | 32 GB | 240 GB |  |
| ccx43 | General Purpose, dedicated AMD | 16 | AMD | 64 GB | 360 GB |  |
| ccx53 | General Purpose, dedicated AMD | 32 | AMD | 128 GB | 600 GB |  |
| ccx63 | General Purpose, dedicated AMD | 48 | AMD | 192 GB | 960 GB |  |
| cpx02 | Regular Performance, shared AMD | 1 | AMD | 1 GB | 20 GB | New |
| cpx11 | Regular Performance, shared AMD | 2 | AMD | 2 GB | 40 GB |  |
| cpx12 | Regular Performance, shared AMD | 1 | AMD | 2 GB | 40 GB |  |
| cpx21 | Regular Performance, shared AMD | 3 | AMD | 4 GB | 80 GB |  |
| cpx22 | Regular Performance, shared AMD | 2 | AMD | 4 GB | 80 GB |  |
| cpx31 | Regular Performance, shared AMD | 4 | AMD | 8 GB | 160 GB |  |
| cpx32 | Regular Performance, shared AMD | 4 | AMD | 8 GB | 160 GB |  |
| cpx41 | Regular Performance, shared AMD | 8 | AMD | 16 GB | 240 GB |  |
| cpx42 | Regular Performance, shared AMD | 8 | AMD | 16 GB | 320 GB |  |
| cpx51 | Regular Performance, shared AMD | 16 | AMD | 32 GB | 360 GB |  |
| cpx52 | Regular Performance, shared AMD | 12 | AMD | 24 GB | 480 GB |  |
| cpx62 | Regular Performance, shared AMD | 16 | AMD | 32 GB | 640 GB |  |

## Sources

- Locations: https://docs.hetzner.com/cloud/general/locations/
- Types: https://www.hetzner.com/cloud/cost-optimized, https://www.hetzner.com/cloud/regular-performance, https://www.hetzner.com/cloud/general-purpose

## How to refresh

```bash
hcloud server-type list
hcloud location list
```

The `hcloud` commands need `HCLOUD_TOKEN` or an active context.

## Notes

- Token variable is `HCLOUD_TOKEN`. `nbg1` is the default `location`.
- The `validate` example message in `recipe/validate.go` mentions `cx22`. This page lists `CX23` and no `CX22`.
- `New` marks a type the page calls new.

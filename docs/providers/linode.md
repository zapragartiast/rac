# Linode (Akamai Cloud)

Full catalog from Linode's public API. Both endpoints need no token.

**Snapshot:** 2026-11-08. **Coverage:** complete (33 regions, 75 types).

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `g6-standard-2` |
| `4cpu-8gb` | `g6-standard-4` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Location code (`location`) | Location | Country |
| --- | --- | --- |
| ap-northeast | Tokyo 2, JP | JP |
| ap-south | Singapore, SG | SG |
| ap-southeast | Sydney, AU | AU |
| ap-west | Mumbai, IN | IN |
| au-mel | Melbourne, AU | AU |
| br-gru | Sao Paulo, BR | BR |
| ca-central | Toronto, CA | CA |
| de-fra-2 | Frankfurt 2, DE | DE |
| es-mad | Madrid, ES | ES |
| eu-central | Frankfurt, DE | DE |
| eu-west | London, UK | GB |
| fr-par | Paris, FR | FR |
| fr-par-2 | Paris 2, FR | FR |
| gb-lon | London 2, UK | GB |
| id-cgk | Jakarta, ID | ID |
| in-bom-2 | Mumbai 2, IN | IN |
| in-maa | Chennai, IN | IN |
| it-mil | Milan, IT | IT |
| jp-osa | Osaka, JP | JP |
| jp-tyo-3 | Tokyo 3, JP | JP |
| nl-ams | Amsterdam, NL | NL |
| se-sto | Stockholm, SE | SE |
| sg-sin-2 | Singapore 2, SG | SG |
| us-central | Dallas, TX | US |
| us-east | Newark, NJ | US |
| us-iad | Washington, DC | US |
| us-iad-2 | Washington 2, DC | US |
| us-lax | Los Angeles, CA | US |
| us-mia | Miami, FL | US |
| us-ord | Chicago, IL | US |
| us-sea | Seattle, WA | US |
| us-southeast | Atlanta, GA | US |
| us-west | Fremont, CA | US |

## Sizes (`type`)

<details>
<summary>75 types</summary>

| Type (`type`) | Class | vCPU | RAM | Disk | Transfer |
| --- | --- | --- | --- | --- | --- |
| g6-nanode-1 | nanode | 1 | 1 GB | 25 GB | 1 TB |
| g6-standard-1 | standard | 1 | 2 GB | 50 GB | 2 TB |
| g6-standard-2 | standard | 2 | 4 GB | 80 GB | 4 TB |
| g6-standard-4 | standard | 4 | 8 GB | 160 GB | 5 TB |
| g6-standard-6 | standard | 6 | 16 GB | 320 GB | 8 TB |
| g6-standard-8 | standard | 8 | 32 GB | 640 GB | 16 TB |
| g6-standard-16 | standard | 16 | 64 GB | 1280 GB | 20 TB |
| g6-standard-20 | standard | 20 | 96 GB | 1920 GB | 20 TB |
| g6-standard-24 | standard | 24 | 128 GB | 2560 GB | 20 TB |
| g6-standard-32 | standard | 32 | 192 GB | 3840 GB | 20 TB |
| g7-highmem-1 | highmem | 2 | 24 GB | 20 GB | 5 TB |
| g7-highmem-2 | highmem | 2 | 48 GB | 40 GB | 6 TB |
| g7-highmem-4 | highmem | 4 | 90 GB | 90 GB | 7 TB |
| g7-highmem-8 | highmem | 8 | 150 GB | 200 GB | 8 TB |
| g7-highmem-16 | highmem | 16 | 300 GB | 340 GB | 9 TB |
| g6-dedicated-2 | dedicated | 2 | 4 GB | 80 GB | 4 TB |
| g6-dedicated-4 | dedicated | 4 | 8 GB | 160 GB | 5 TB |
| g6-dedicated-8 | dedicated | 8 | 16 GB | 320 GB | 6 TB |
| g6-dedicated-16 | dedicated | 16 | 32 GB | 640 GB | 7 TB |
| g6-dedicated-32 | dedicated | 32 | 64 GB | 1280 GB | 8 TB |
| g6-dedicated-48 | dedicated | 48 | 96 GB | 1920 GB | 9 TB |
| g6-dedicated-50 | dedicated | 50 | 128 GB | 2500 GB | 10 TB |
| g6-dedicated-56 | dedicated | 56 | 256 GB | 5000 GB | 11 TB |
| g1-gpu-rtx6000-1 | gpu | 8 | 32 GB | 640 GB | 16 TB |
| g1-gpu-rtx6000-2 | gpu | 16 | 64 GB | 1280 GB | 20 TB |
| g1-gpu-rtx6000-3 | gpu | 20 | 96 GB | 1920 GB | 20 TB |
| g1-gpu-rtx6000-4 | gpu | 24 | 128 GB | 2560 GB | 20 TB |
| g7-premium-2 | premium | 2 | 4 GB | 80 GB | 4 TB |
| g7-premium-4 | premium | 4 | 8 GB | 160 GB | 5 TB |
| g7-premium-8 | premium | 8 | 16 GB | 320 GB | 6 TB |
| g7-premium-16 | premium | 16 | 32 GB | 640 GB | 7 TB |
| g7-premium-32 | premium | 32 | 64 GB | 1280 GB | 8 TB |
| g7-premium-48 | premium | 48 | 96 GB | 1920 GB | 9 TB |
| g7-premium-50 | premium | 50 | 128 GB | 2500 GB | 10 TB |
| g7-premium-56 | premium | 56 | 256 GB | 5000 GB | 11 TB |
| g2-gpu-rtx4000a1-s | gpu | 4 | 16 GB | 512 GB | 0 |
| g2-gpu-rtx4000a1-m | gpu | 8 | 32 GB | 512 GB | 0 |
| g2-gpu-rtx4000a1-l | gpu | 16 | 64 GB | 512 GB | 0 |
| g2-gpu-rtx4000a1-xl | gpu | 32 | 128 GB | 512 GB | 0 |
| g2-gpu-rtx4000a2-s | gpu | 8 | 32 GB | 1024 GB | 0 |
| g2-gpu-rtx4000a2-m | gpu | 16 | 64 GB | 1024 GB | 0 |
| g2-gpu-rtx4000a2-hs | gpu | 16 | 64 GB | 2048 GB | 0 |
| g2-gpu-rtx4000a4-s | gpu | 32 | 128 GB | 2048 GB | 0 |
| g2-gpu-rtx4000a4-m | gpu | 48 | 196 GB | 2048 GB | 0 |
| g1-accelerated-netint-vpu-t1u1-s | accelerated | 8 | 16 GB | 200 GB | 0 |
| g1-accelerated-netint-vpu-t1u1-m | accelerated | 12 | 24 GB | 300 GB | 0 |
| g1-accelerated-netint-vpu-t1u2-s | accelerated | 12 | 24 GB | 300 GB | 0 |
| g1-accelerated-netint-vpu-t1u8-s | accelerated | 48 | 96 GB | 300 GB | 0 |
| g1-accelerated-netint-vpu-t1u8-m | accelerated | 64 | 128 GB | 300 GB | 0 |
| g1-accelerated-netint-vpu-t1u8-l | accelerated | 96 | 192 GB | 300 GB | 0 |
| g8-dedicated-4-2 | dedicated | 2 | 4 GB | 41 GB | 0 |
| g8-dedicated-8-4 | dedicated | 4 | 8 GB | 82 GB | 0 |
| g8-dedicated-16-8 | dedicated | 8 | 16 GB | 164 GB | 0 |
| g8-dedicated-32-16 | dedicated | 16 | 32 GB | 328 GB | 0 |
| g8-dedicated-64-32 | dedicated | 32 | 64 GB | 655 GB | 0 |
| g8-dedicated-96-48 | dedicated | 48 | 96 GB | 983 GB | 0 |
| g8-dedicated-128-64 | dedicated | 64 | 128 GB | 1311 GB | 0 |
| g8-dedicated-256-128 | dedicated | 128 | 256 GB | 2621 GB | 0 |
| g8-dedicated-512-256 | dedicated | 256 | 512 GB | 5243 GB | 0 |
| g8-dedicated-8-2 | dedicated | 2 | 8 GB | 82 GB | 0 |
| g8-dedicated-16-4 | dedicated | 4 | 16 GB | 164 GB | 0 |
| g8-dedicated-32-8 | dedicated | 8 | 32 GB | 328 GB | 0 |
| g8-dedicated-64-16 | dedicated | 16 | 64 GB | 655 GB | 0 |
| g8-dedicated-96-24 | dedicated | 24 | 96 GB | 983 GB | 0 |
| g8-dedicated-128-32 | dedicated | 32 | 128 GB | 1311 GB | 0 |
| g8-dedicated-256-64 | dedicated | 64 | 256 GB | 2621 GB | 0 |
| g8-dedicated-512-128 | dedicated | 128 | 512 GB | 5243 GB | 0 |
| g7-dedicated-4-2 | dedicated | 2 | 4 GB | 80 GB | 4 TB |
| g7-dedicated-8-4 | dedicated | 4 | 8 GB | 160 GB | 5 TB |
| g7-dedicated-16-8 | dedicated | 8 | 16 GB | 320 GB | 6 TB |
| g7-dedicated-32-16 | dedicated | 16 | 32 GB | 640 GB | 7 TB |
| g7-dedicated-64-32 | dedicated | 32 | 64 GB | 1280 GB | 8 TB |
| g7-dedicated-96-48 | dedicated | 48 | 96 GB | 1920 GB | 9 TB |
| g7-dedicated-128-50 | dedicated | 50 | 128 GB | 2500 GB | 10 TB |
| g7-dedicated-256-56 | dedicated | 56 | 256 GB | 5000 GB | 11 TB |

</details>

## Sources

- Regions: https://api.linode.com/v4/regions
- Types: https://api.linode.com/v4/linode/types

## How to refresh

```bash
curl -s https://api.linode.com/v4/regions
curl -s https://api.linode.com/v4/linode/types
```

## Notes

- The token variable is `LINODE_TOKEN`. Set `location` explicitly; this provider has no default.
- `Class` is Linode's plan family: `standard`, `dedicated`, `highmem`, `premium`, `gpu`, `accelerated`, and so on.

# Vultr

Full catalog from Vultr's public API. Both endpoints need no token. Each plan lists the locations where it is sold in its own `locations` field, which this page only counts.

**Snapshot:** 2026-11-08. **Coverage:** complete (33 locations, 140 plans).

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `vc2-2c-4gb` |
| `4cpu-8gb` | `vc2-4c-8gb` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Location code (`location`) | City | Country | Continent |
| --- | --- | --- | --- |
| ams | Amsterdam | NL | Europe |
| atl | Atlanta | US | North America |
| blr | Bangalore | IN | Asia |
| bom | Mumbai | IN | Asia |
| cdg | Paris | FR | Europe |
| del | Delhi NCR | IN | Asia |
| dfw | Dallas | US | North America |
| ewr | New Jersey | US | North America |
| fra | Frankfurt | DE | Europe |
| hnl | Honolulu | US | North America |
| icn | Seoul | KR | Asia |
| itm | Osaka | JP | Asia |
| jnb | Johannesburg | ZA | Africa |
| lax | Los Angeles | US | North America |
| lhr | London | GB | Europe |
| mad | Madrid | ES | Europe |
| man | Manchester | GB | Europe |
| mel | Melbourne | AU | Australia |
| mex | Mexico City | MX | North America |
| mia | Miami | US | North America |
| mxp | Milan | IT | Europe |
| nrt | Tokyo | JP | Asia |
| ord | Chicago | US | North America |
| sao | São Paulo | BR | South America |
| scl | Santiago | CL | South America |
| sea | Seattle | US | North America |
| sgp | Singapore | SG | Asia |
| sjc | Silicon Valley | US | North America |
| sto | Stockholm | SE | Europe |
| syd | Sydney | AU | Australia |
| tlv | Tel Aviv | IL | Asia |
| waw | Warsaw | PL | Europe |
| yto | Toronto | CA | North America |

## Sizes (`type`)

<details>
<summary>140 plans</summary>

| Plan (`type`) | Family | vCPU | RAM | Disk | Bandwidth per month | Locations |
| --- | --- | --- | --- | --- | --- | --- |
| vc2-1c-0.5gb-free | vc2 | 1 | 512 MB | 10 GB | 0 GB | 3 |
| vc2-1c-0.5gb-v6 | vc2 | 1 | 512 MB | 10 GB | 512 GB | 2 |
| vc2-1c-0.5gb | vc2 | 1 | 512 MB | 10 GB | 512 GB | 1 |
| vc2-1c-1gb | vc2 | 1 | 1 GB | 25 GB | 1024 GB | 31 |
| vc2-1c-2gb | vc2 | 1 | 2 GB | 55 GB | 2048 GB | 31 |
| vc2-2c-2gb | vc2 | 2 | 2 GB | 65 GB | 3072 GB | 31 |
| vc2-2c-4gb | vc2 | 2 | 4 GB | 80 GB | 3072 GB | 31 |
| vc2-4c-8gb | vc2 | 4 | 8 GB | 160 GB | 4096 GB | 31 |
| vc2-6c-16gb | vc2 | 6 | 16 GB | 320 GB | 5120 GB | 31 |
| vc2-8c-32gb | vc2 | 8 | 32 GB | 640 GB | 6144 GB | 31 |
| vc2-16c-64gb | vc2 | 16 | 64 GB | 1280 GB | 10240 GB | 28 |
| vc2-24c-96gb | vc2 | 24 | 96 GB | 1600 GB | 15360 GB | 26 |
| vcg-l40s-16c-180g-48vram | vcg | 16 | 180 GB | 1200 GB | 10240 GB | 0 |
| vcg-l40s-32c-375g-96vram | vcg | 32 | 375 GB | 2200 GB | 10240 GB | 0 |
| vcg-l40s-64c-750g-192vram | vcg | 64 | 750 GB | 2600 GB | 15360 GB | 0 |
| vcg-a16-6c-60g-16vram | vdm | 6 | 60 GB | 350 GB | 6144 GB | 9 |
| vcg-a16-12c-120g-32vram | vdm | 12 | 120 GB | 700 GB | 10240 GB | 9 |
| vcg-a100-12c-120g-80vram | vdm | 12 | 120 GB | 1400 GB | 10240 GB | 1 |
| vcg-a40-24c-120g-48vram | vdm | 24 | 120 GB | 1400 GB | 15360 GB | 1 |
| vcg-a40-96c-480g-192vram | vdm | 96 | 480 GB | 1400 GB | 61440 GB | 0 |
| vcg-a16-96c-960g-256vram | vdm | 96 | 960 GB | 1700 GB | 25600 GB | 0 |
| vcg-a100-96c-960g-640vram | vdm | 96 | 960 GB | 2200 GB | 25600 GB | 0 |
| vcg-h100-216c-1914gb-640vram | vdm | 216 | 1883.91 GB | 13312 GB | 2048 GB | 0 |
| vcg-b200-248c-2826g-1536vram | vdm | 248 | 2826 GB | 13312 GB | 15360 GB | 0 |
| vcg-b200-248c-2826g-1536vram-roce | vdm | 248 | 2826 GB | 13312 GB | 15360 GB | 0 |
| vcg-mi355x-252c-2872g-2304vram | vdm | 252 | 2872 GB | 14336 GB | 15360 GB | 0 |
| vcg-mi325x-252c-2872g-1536vram | vdm | 252 | 2872 GB | 14336 GB | 15360 GB | 0 |
| vhf-1c-1gb | vhf | 1 | 1 GB | 32 GB | 1024 GB | 31 |
| vhf-1c-2gb | vhf | 1 | 2 GB | 64 GB | 2048 GB | 31 |
| vhf-2c-2gb | vhf | 2 | 2 GB | 80 GB | 3072 GB | 31 |
| vhf-2c-4gb | vhf | 2 | 4 GB | 128 GB | 3072 GB | 31 |
| vhf-3c-8gb | vhf | 3 | 8 GB | 256 GB | 4096 GB | 30 |
| vhf-4c-16gb | vhf | 4 | 16 GB | 384 GB | 5120 GB | 26 |
| vhf-6c-24gb | vhf | 6 | 24 GB | 448 GB | 6144 GB | 24 |
| vhf-8c-32gb | vhf | 8 | 32 GB | 512 GB | 7168 GB | 22 |
| vhf-12c-48gb | vhf | 12 | 48 GB | 768 GB | 8192 GB | 17 |
| vhf-16c-58gb | vhf | 16 | 58 GB | 1024 GB | 9216 GB | 16 |
| vhp-1c-1gb-amd | vhp | 1 | 1 GB | 25 GB | 2048 GB | 31 |
| vhp-1c-1gb-intel | vhp | 1 | 1 GB | 25 GB | 2048 GB | 31 |
| vhp-1c-2gb-amd | vhp | 1 | 2 GB | 50 GB | 3072 GB | 31 |
| vhp-1c-2gb-intel | vhp | 1 | 2 GB | 50 GB | 3072 GB | 32 |
| vhp-2c-2gb-amd | vhp | 2 | 2 GB | 60 GB | 4096 GB | 31 |
| vhp-2c-2gb-intel | vhp | 2 | 2 GB | 60 GB | 4096 GB | 32 |
| vhp-2c-4gb-amd | vhp | 2 | 4 GB | 100 GB | 5120 GB | 31 |
| vhp-2c-4gb-intel | vhp | 2 | 4 GB | 100 GB | 5120 GB | 32 |
| vhp-4c-8gb-amd | vhp | 4 | 8 GB | 180 GB | 6144 GB | 30 |
| vhp-4c-8gb-intel | vhp | 4 | 8 GB | 180 GB | 6144 GB | 32 |
| vhp-4c-12gb-amd | vhp | 4 | 12 GB | 260 GB | 7168 GB | 30 |
| vhp-4c-12gb-intel | vhp | 4 | 12 GB | 260 GB | 7168 GB | 32 |
| vhp-8c-16gb-amd | vhp | 8 | 16 GB | 350 GB | 8192 GB | 30 |
| vhp-8c-16gb-intel | vhp | 8 | 16 GB | 350 GB | 8192 GB | 32 |
| vhp-12c-24gb-amd | vhp | 12 | 24 GB | 500 GB | 12288 GB | 29 |
| vhp-12c-24gb-intel | vhp | 12 | 24 GB | 500 GB | 12288 GB | 32 |
| voc-c-1c-2gb-25s-amd | voc | 1 | 2 GB | 25 GB | 4096 GB | 35 |
| voc-g-1c-4gb-30s-amd | voc | 1 | 4 GB | 30 GB | 4096 GB | 35 |
| voc-m-1c-8gb-50s-amd | voc | 1 | 8 GB | 50 GB | 5120 GB | 35 |
| voc-s-1c-8gb-150s-amd | voc | 1 | 8 GB | 150 GB | 4096 GB | 35 |
| voc-c-2c-4gb-50s-amd | voc | 2 | 4 GB | 50 GB | 5120 GB | 34 |
| voc-c-2c-4gb-75s-amd | voc | 2 | 4 GB | 75 GB | 5120 GB | 34 |
| voc-g-2c-8gb-50s-amd | voc | 2 | 8 GB | 50 GB | 5120 GB | 34 |
| voc-m-2c-16gb-100s-amd | voc | 2 | 16 GB | 100 GB | 6144 GB | 34 |
| voc-m-2c-16gb-200s-amd | voc | 2 | 16 GB | 200 GB | 6144 GB | 34 |
| voc-s-2c-16gb-320s-amd | voc | 2 | 16 GB | 320 GB | 6144 GB | 34 |
| voc-m-2c-16gb-400s-amd | voc | 2 | 16 GB | 400 GB | 6144 GB | 34 |
| voc-s-2c-16gb-480s-amd | voc | 2 | 16 GB | 480 GB | 6144 GB | 34 |
| voc-c-4c-8gb-75s-amd | voc | 4 | 8 GB | 75 GB | 6144 GB | 34 |
| voc-c-4c-8gb-150s-amd | voc | 4 | 8 GB | 150 GB | 6144 GB | 34 |
| voc-g-4c-16gb-80s-amd | voc | 4 | 16 GB | 80 GB | 6144 GB | 34 |
| voc-m-4c-32gb-200s-amd | voc | 4 | 32 GB | 200 GB | 8192 GB | 34 |
| voc-m-4c-32gb-400s-amd | voc | 4 | 32 GB | 400 GB | 8192 GB | 34 |
| voc-s-4c-32gb-640s-amd | voc | 4 | 32 GB | 640 GB | 7168 GB | 33 |
| voc-m-4c-32gb-800s-amd | voc | 4 | 32 GB | 800 GB | 8192 GB | 33 |
| voc-s-4c-32gb-960s-amd | voc | 4 | 32 GB | 960 GB | 7168 GB | 33 |
| voc-c-8c-16gb-150s-amd | voc | 8 | 16 GB | 150 GB | 7168 GB | 33 |
| voc-c-8c-16gb-300s-amd | voc | 8 | 16 GB | 300 GB | 7168 GB | 33 |
| voc-g-8c-32gb-160s-amd | voc | 8 | 32 GB | 160 GB | 7168 GB | 33 |
| voc-m-8c-64gb-400s-amd | voc | 8 | 64 GB | 400 GB | 9216 GB | 33 |
| voc-m-8c-64gb-800s-amd | voc | 8 | 64 GB | 800 GB | 9216 GB | 32 |
| voc-s-8c-64gb-1280s-amd | voc | 8 | 64 GB | 1280 GB | 8192 GB | 32 |
| voc-m-8c-64gb-1600s-amd | voc | 8 | 64 GB | 1600 GB | 9216 GB | 32 |
| voc-s-8c-64gb-1920s-amd | voc | 8 | 64 GB | 1920 GB | 8192 GB | 32 |
| voc-c-16c-32gb-300s-amd | voc | 16 | 32 GB | 300 GB | 8192 GB | 29 |
| voc-c-16c-32gb-500s-amd | voc | 16 | 32 GB | 500 GB | 8192 GB | 29 |
| voc-g-16c-64gb-320s-amd | voc | 16 | 64 GB | 320 GB | 8192 GB | 29 |
| voc-m-16c-128gb-800s-amd | voc | 16 | 128 GB | 800 GB | 10240 GB | 29 |
| voc-m-16c-128gb-1600s-amd | voc | 16 | 128 GB | 1600 GB | 10240 GB | 29 |
| voc-s-16c-128gb-2560s-amd | voc | 16 | 128 GB | 2560 GB | 9216 GB | 29 |
| voc-m-16c-128gb-3200s-amd | voc | 16 | 128 GB | 3200 GB | 10240 GB | 29 |
| voc-s-16c-128gb-3840s-amd | voc | 16 | 128 GB | 3840 GB | 9216 GB | 29 |
| voc-g-24c-96gb-480s-amd | voc | 24 | 96 GB | 480 GB | 9216 GB | 27 |
| voc-m-24c-192gb-1200s-amd | voc | 24 | 192 GB | 1200 GB | 11264 GB | 27 |
| voc-m-24c-192gb-2400s-amd | voc | 24 | 192 GB | 2400 GB | 11264 GB | 27 |
| voc-s-24c-192gb-3840s-amd | voc | 24 | 192 GB | 3840 GB | 10240 GB | 27 |
| voc-m-24c-192gb-4800s-amd | voc | 24 | 192 GB | 4800 GB | 11264 GB | 27 |
| voc-s-24c-192gb-5760s-amd | voc | 24 | 192 GB | 5760 GB | 10240 GB | 22 |
| voc-c-32c-64gb-500s-amd | voc | 32 | 64 GB | 500 GB | 9216 GB | 25 |
| voc-c-32c-64gb-1000s-amd | voc | 32 | 64 GB | 1000 GB | 10240 GB | 25 |
| voc-g-32c-128gb-640s-amd | voc | 32 | 128 GB | 640 GB | 9216 GB | 25 |
| voc-m-32c-256gb-1600s-amd | voc | 32 | 256 GB | 1600 GB | 12288 GB | 25 |
| voc-m-32c-256gb-3200s-amd | voc | 32 | 256 GB | 3200 GB | 12288 GB | 25 |
| voc-s-32c-256gb-5760s-amd | voc | 32 | 256 GB | 5760 GB | 12288 GB | 21 |
| voc-g-40c-160gb-768s-amd | voc | 40 | 160 GB | 768 GB | 10240 GB | 25 |
| voc-g-64c-192gb-960s-amd | voc | 64 | 192 GB | 960 GB | 11264 GB | 16 |
| voc-g-96c-256gb-1280s-amd | voc | 96 | 256 GB | 1280 GB | 12288 GB | 9 |
| vx1-g-2c-8g | vx1 | 2 | 8 GB | 1 GB | 5120 GB | 9 |
| vx1-g-2c-8g-120s | vx1 | 2 | 8 GB | 120 GB | 5120 GB | 12 |
| vx1-m-2c-16g | vx1 | 2 | 16 GB | 1 GB | 5120 GB | 9 |
| vx1-m-2c-16g-120s | vx1 | 2 | 16 GB | 120 GB | 5120 GB | 12 |
| vx1-g-4c-16g | vx1 | 4 | 16 GB | 1 GB | 6144 GB | 9 |
| vx1-g-4c-16g-240s | vx1 | 4 | 16 GB | 240 GB | 6144 GB | 12 |
| vx1-m-4c-32gb | vx1 | 4 | 32 GB | 1 GB | 6144 GB | 9 |
| vx1-m-4c-32g-240s | vx1 | 4 | 32 GB | 240 GB | 6144 GB | 12 |
| vx1-g-8c-32g | vx1 | 8 | 32 GB | 1 GB | 7168 GB | 9 |
| vx1-g-8c-32g-480s | vx1 | 8 | 32 GB | 480 GB | 7168 GB | 12 |
| vx1-m-8c-64gb | vx1 | 8 | 64 GB | 1 GB | 7168 GB | 9 |
| vx1-m-8c-64g-480s | vx1 | 8 | 64 GB | 480 GB | 7168 GB | 12 |
| vx1-g-16c-64g | vx1 | 16 | 64 GB | 1 GB | 8192 GB | 9 |
| vx1-g-16c-64g-960s | vx1 | 16 | 64 GB | 960 GB | 8192 GB | 12 |
| vx1-m-16c-128gb | vx1 | 16 | 128 GB | 1 GB | 8192 GB | 9 |
| vx1-m-16c-128g-960s | vx1 | 16 | 128 GB | 960 GB | 8192 GB | 11 |
| vx1-g-32c-128g | vx1 | 32 | 128 GB | 1 GB | 9216 GB | 9 |
| vx1-g-32c-128g-1920s | vx1 | 32 | 128 GB | 1920 GB | 9216 GB | 4 |
| vx1-m-32c-256gb | vx1 | 32 | 256 GB | 1 GB | 9216 GB | 9 |
| vx1-m-32c-256g-1920s | vx1 | 32 | 256 GB | 1920 GB | 9216 GB | 4 |
| vx1-g-48c-192g | vx1 | 48 | 192 GB | 1 GB | 9216 GB | 6 |
| vx1-g-48c-192g-2880s | vx1 | 48 | 192 GB | 2880 GB | 9216 GB | 4 |
| vx1-m-48c-384gb | vx1 | 48 | 384 GB | 1 GB | 10240 GB | 6 |
| vx1-m-48c-384g-2880s | vx1 | 48 | 384 GB | 2880 GB | 9216 GB | 4 |
| vx1-g-64c-256g | vx1 | 64 | 256 GB | 1 GB | 10240 GB | 6 |
| vx1-g-64c-256g-3840s | vx1 | 64 | 256 GB | 3840 GB | 10240 GB | 2 |
| vx1-m-64c-512gb | vx1 | 64 | 512 GB | 1 GB | 10240 GB | 4 |
| vx1-m-64c-512g-3840s | vx1 | 64 | 512 GB | 3840 GB | 10240 GB | 2 |
| vx1-g-96c-384g | vx1 | 96 | 384 GB | 1 GB | 10240 GB | 3 |
| vx1-g-96c-384g-5760s | vx1 | 96 | 384 GB | 5760 GB | 10240 GB | 0 |
| vx1-m-96c-768gb | vx1 | 96 | 768 GB | 1 GB | 10240 GB | 1 |
| vx1-m-96c-768g-5760s | vx1 | 96 | 768 GB | 5760 GB | 10240 GB | 0 |
| vx1-g-192c-768g | vx1 | 192 | 768 GB | 1 GB | 10240 GB | 2 |
| vx1-g-192c-768g-11520s | vx1 | 192 | 768 GB | 11520 GB | 10240 GB | 0 |
| vx1-m-192c-1536g-11520s | vx1 | 192 | 1430 GB | 10720 GB | 10240 GB | 0 |
| vx1-m-192c-1536gb | vx1 | 192 | 1435 GB | 1 GB | 10240 GB | 0 |

</details>

## Sources

- Locations: https://api.vultr.com/v2/regions
- Plans: https://api.vultr.com/v2/plans

## How to refresh

```bash
curl -s "https://api.vultr.com/v2/regions?per_page=500"
curl -s "https://api.vultr.com/v2/plans?per_page=500"
```

## Notes

- Token variable is `VULTR_API_KEY`.
- `vhp`, `vhf`, `voc`, `vc2` and `vx1` are plan families. The `vcg-*` GPU plans show 0 locations in this snapshot.

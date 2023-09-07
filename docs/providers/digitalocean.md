# DigitalOcean

Regions come from DigitalOcean's documentation. Size slugs come from the Droplet pricing page. Both are public, but the page is not an API listing, so an account can have a different set.

**Snapshot:** 2026-11-08. **Coverage:** regions complete (16); sizes from the pricing page, 82 slugs. The `c-` (CPU-Optimized) and `so-` (Storage-Optimized) families did not appear on that page.

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `s-2vcpu-4gb` |
| `4cpu-8gb` | `s-4vcpu-8gb` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Region slug (`location`) | Location | Datacenter |
| --- | --- | --- |
| nyc1 | New York City, United States | NYC1 |
| nyc2 | New York City, United States | NYC2 |
| nyc3 | New York City, United States | NYC3 |
| ams3 | Amsterdam, the Netherlands | AMS3 |
| sfo2 | San Francisco, United States | SFO2 |
| sfo3 | San Francisco, United States | SFO3 |
| sgp1 | Singapore | SGP1 |
| lon1 | London, United Kingdom | LON1 |
| fra1 | Frankfurt, Germany | FRA1 |
| tor1 | Toronto, Canada | TOR1 |
| blr1 | Bangalore, India | BLR1 |
| syd1 | Sydney, Australia | SYD1 |
| atl1 | Atlanta, United States | ATL1 |
| ric1 | Richmond, United States | RIC1 |
| mkc1 | Kansas City, United States | MKC1 |
| mem1 | Memphis, United States | MEM1 |

## Sizes (`type`)

<details>
<summary>82 size slugs</summary>

| Size slug (`size`) | Family | vCPU | RAM | Extra disk | CPU |
| --- | --- | --- | --- | --- | --- |
| g-2vcpu-8gb | General Purpose | 2 | 8 GB |  | Default |
| g-2vcpu-8gb-intel | General Purpose | 2 | 8 GB |  | INTEL |
| g-4vcpu-16gb | General Purpose | 4 | 16 GB |  | Default |
| g-4vcpu-16gb-intel | General Purpose | 4 | 16 GB |  | INTEL |
| g-8vcpu-32gb | General Purpose | 8 | 32 GB |  | Default |
| g-8vcpu-32gb-intel | General Purpose | 8 | 32 GB |  | INTEL |
| g-16vcpu-64gb | General Purpose | 16 | 64 GB |  | Default |
| g-16vcpu-64gb-intel | General Purpose | 16 | 64 GB |  | INTEL |
| g-32vcpu-128gb | General Purpose | 32 | 128 GB |  | Default |
| g-32vcpu-128gb-intel | General Purpose | 32 | 128 GB |  | INTEL |
| g-40vcpu-160gb | General Purpose | 40 | 160 GB |  | Default |
| g-48vcpu-192gb-intel | General Purpose | 48 | 192 GB |  | INTEL |
| g-60vcpu-240gb-intel | General Purpose | 60 | 240 GB |  | INTEL |
| gd-2vcpu-8gb | General Purpose + NVMe | 2 | 8 GB |  | Default |
| gd-2vcpu-8gb-intel | General Purpose + NVMe | 2 | 8 GB |  | INTEL |
| gd-4vcpu-16gb | General Purpose + NVMe | 4 | 16 GB |  | Default |
| gd-4vcpu-16gb-intel | General Purpose + NVMe | 4 | 16 GB |  | INTEL |
| gd-8vcpu-32gb | General Purpose + NVMe | 8 | 32 GB |  | Default |
| gd-8vcpu-32gb-intel | General Purpose + NVMe | 8 | 32 GB |  | INTEL |
| gd-16vcpu-64gb | General Purpose + NVMe | 16 | 64 GB |  | Default |
| gd-16vcpu-64gb-intel | General Purpose + NVMe | 16 | 64 GB |  | INTEL |
| gd-32vcpu-128gb | General Purpose + NVMe | 32 | 128 GB |  | Default |
| gd-32vcpu-128gb-intel | General Purpose + NVMe | 32 | 128 GB |  | INTEL |
| gd-40vcpu-160gb | General Purpose + NVMe | 40 | 160 GB |  | Default |
| gd-48vcpu-192gb-intel | General Purpose + NVMe | 48 | 192 GB |  | INTEL |
| gd-60vcpu-240gb-intel | General Purpose + NVMe | 60 | 240 GB |  | INTEL |
| m-2vcpu-16gb | Memory-Optimized | 2 | 16 GB |  | Default |
| m-2vcpu-16gb-intel | Memory-Optimized | 2 | 16 GB |  | INTEL |
| m-4vcpu-32gb | Memory-Optimized | 4 | 32 GB |  | Default |
| m-4vcpu-32gb-intel | Memory-Optimized | 4 | 32 GB |  | INTEL |
| m-8vcpu-64gb | Memory-Optimized | 8 | 64 GB |  | Default |
| m-8vcpu-64gb-intel | Memory-Optimized | 8 | 64 GB |  | INTEL |
| m-16vcpu-128gb | Memory-Optimized | 16 | 128 GB |  | Default |
| m-16vcpu-128gb-intel | Memory-Optimized | 16 | 128 GB |  | INTEL |
| m-24vcpu-192gb | Memory-Optimized | 24 | 192 GB |  | Default |
| m-24vcpu-192gb-intel | Memory-Optimized | 24 | 192 GB |  | INTEL |
| m-32vcpu-256gb | Memory-Optimized | 32 | 256 GB |  | Default |
| m-32vcpu-256gb-intel | Memory-Optimized | 32 | 256 GB |  | INTEL |
| m-48vcpu-384gb-intel | Memory-Optimized | 48 | 384 GB |  | INTEL |
| s-1vcpu-1gb | Basic (shared) | 1 | 1 GB |  | Default |
| s-1vcpu-1gb-35gb-intel | Basic (shared) | 1 | 1 GB | 35 GB | INTEL |
| s-1vcpu-1gb-amd | Basic (shared) | 1 | 1 GB |  | AMD |
| s-1vcpu-1gb-intel | Basic (shared) | 1 | 1 GB |  | INTEL |
| s-1vcpu-2gb | Basic (shared) | 1 | 2 GB |  | Default |
| s-1vcpu-2gb-70gb-intel | Basic (shared) | 1 | 2 GB | 70 GB | INTEL |
| s-1vcpu-2gb-amd | Basic (shared) | 1 | 2 GB |  | AMD |
| s-1vcpu-2gb-intel | Basic (shared) | 1 | 2 GB |  | INTEL |
| s-2vcpu-2gb | Basic (shared) | 2 | 2 GB |  | Default |
| s-2vcpu-2gb-90gb-intel | Basic (shared) | 2 | 2 GB | 90 GB | INTEL |
| s-2vcpu-2gb-amd | Basic (shared) | 2 | 2 GB |  | AMD |
| s-2vcpu-2gb-intel | Basic (shared) | 2 | 2 GB |  | INTEL |
| s-2vcpu-4gb | Basic (shared) | 2 | 4 GB |  | Default |
| s-2vcpu-4gb-120gb-intel | Basic (shared) | 2 | 4 GB | 120 GB | INTEL |
| s-2vcpu-4gb-amd | Basic (shared) | 2 | 4 GB |  | AMD |
| s-2vcpu-4gb-intel | Basic (shared) | 2 | 4 GB |  | INTEL |
| s-2vcpu-8gb-160gb-intel | Basic (shared) | 2 | 8 GB | 160 GB | INTEL |
| s-2vcpu-8gb-amd | Basic (shared) | 2 | 8 GB |  | AMD |
| s-4vcpu-8gb | Basic (shared) | 4 | 8 GB |  | Default |
| s-4vcpu-8gb-240gb-intel | Basic (shared) | 4 | 8 GB | 240 GB | INTEL |
| s-4vcpu-8gb-amd | Basic (shared) | 4 | 8 GB |  | AMD |
| s-4vcpu-8gb-intel | Basic (shared) | 4 | 8 GB |  | INTEL |
| s-4vcpu-16gb-320gb-intel | Basic (shared) | 4 | 16 GB | 320 GB | INTEL |
| s-4vcpu-16gb-amd | Basic (shared) | 4 | 16 GB |  | AMD |
| s-8vcpu-16gb | Basic (shared) | 8 | 16 GB |  | Default |
| s-8vcpu-16gb-480gb-intel | Basic (shared) | 8 | 16 GB | 480 GB | INTEL |
| s-8vcpu-16gb-amd | Basic (shared) | 8 | 16 GB |  | AMD |
| s-8vcpu-16gb-intel | Basic (shared) | 8 | 16 GB |  | INTEL |
| s-8vcpu-32gb-640gb-intel | Basic (shared) | 8 | 32 GB | 640 GB | INTEL |
| s-8vcpu-32gb-amd | Basic (shared) | 8 | 32 GB |  | AMD |
| so-2vcpu-16gb | Storage-Optimized | 2 | 16 GB |  | Default |
| so-2vcpu-16gb-intel | Storage-Optimized | 2 | 16 GB |  | INTEL |
| so-4vcpu-32gb | Storage-Optimized | 4 | 32 GB |  | Default |
| so-4vcpu-32gb-intel | Storage-Optimized | 4 | 32 GB |  | INTEL |
| so-8vcpu-64gb | Storage-Optimized | 8 | 64 GB |  | Default |
| so-8vcpu-64gb-intel | Storage-Optimized | 8 | 64 GB |  | INTEL |
| so-16vcpu-128gb | Storage-Optimized | 16 | 128 GB |  | Default |
| so-16vcpu-128gb-intel | Storage-Optimized | 16 | 128 GB |  | INTEL |
| so-24vcpu-192gb | Storage-Optimized | 24 | 192 GB |  | Default |
| so-24vcpu-192gb-intel | Storage-Optimized | 24 | 192 GB |  | INTEL |
| so-32vcpu-256gb | Storage-Optimized | 32 | 256 GB |  | Default |
| so-32vcpu-256gb-intel | Storage-Optimized | 32 | 256 GB |  | INTEL |
| so-48vcpu-384gb-intel | Storage-Optimized | 48 | 384 GB |  | INTEL |

</details>

## Sources

- Regions: https://docs.digitalocean.com/platform/regional-availability/
- Sizes: https://www.digitalocean.com/pricing/droplets

## How to refresh

```bash
doctl compute region list
doctl compute size list
```

The same data is on `GET /v2/sizes` and `GET /v2/regions`. Both need `DIGITALOCEAN_TOKEN`.

## Notes

- Token variable is `DIGITALOCEAN_TOKEN`.
- Slugs with `-intel` or `-amd` pick the CPU. A slug with an extra `-NNgb` part adds that much disk.
- Some sizes show *Limited availability* in some regions on the regional page, for example Premium AMD CPUs in SFO2. Check `doctl compute size list` before you pick one.

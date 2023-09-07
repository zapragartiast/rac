# AWS (EC2)

Regions come from AWS's public region index. Instance types come from the public EC2 price list for `us-east-1`, filtered to Linux, shared tenancy, and used capacity. A type that is not in `us-east-1` is not listed here, and not every listed type is offered in every region.

**Snapshot:** 2026-11-08. **Coverage:** regions: standard commercial regions from the public index (34), local zones, Wavelength and GovCloud excluded. Types: 1249 from `us-east-1`. Not verified against `DescribeInstanceTypes`.

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `t3.medium` |
| `4cpu-8gb` | `c6a.xlarge` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Region code (`location`) |
| --- |
| af-south-1 |
| ap-east-1 |
| ap-east-2 |
| ap-northeast-1 |
| ap-northeast-2 |
| ap-northeast-3 |
| ap-south-1 |
| ap-south-2 |
| ap-southeast-1 |
| ap-southeast-2 |
| ap-southeast-3 |
| ap-southeast-4 |
| ap-southeast-5 |
| ap-southeast-6 |
| ap-southeast-7 |
| ca-central-1 |
| ca-west-1 |
| eu-central-1 |
| eu-central-2 |
| eu-north-1 |
| eu-south-1 |
| eu-south-2 |
| eu-west-1 |
| eu-west-2 |
| eu-west-3 |
| il-central-1 |
| me-central-1 |
| me-south-1 |
| mx-central-1 |
| sa-east-1 |
| us-east-1 |
| us-east-2 |
| us-west-1 |
| us-west-2 |

Some regions are opt-in. An account must enable them before `plan` or `deploy` can use them.

## Sizes (`type`)

<details>
<summary>1249 instance types</summary>

| Type (`type`) | vCPU | Memory | Instance storage | Current generation |
| --- | --- | --- | --- | --- |
| a1.2xlarge | 8 | 16 GiB | EBS only | No |
| a1.4xlarge | 16 | 32 GiB | EBS only | No |
| a1.large | 2 | 4 GiB | EBS only | No |
| a1.medium | 1 | 2 GiB | EBS only | No |
| a1.xlarge | 4 | 8 GiB | EBS only | No |
| c1.medium | 2 | 1.7 GiB | 1 x 350 SSD | No |
| c1.xlarge | 8 | 7 GiB | 4 x 420 SSD | No |
| c3.2xlarge | 8 | 15 GiB | 2 x 80 SSD | No |
| c3.4xlarge | 16 | 30 GiB | 2 x 160 SSD | No |
| c3.8xlarge | 32 | 60 GiB | 2 x 320 SSD | No |
| c3.large | 2 | 3.75 GiB | 2 x 16 SSD | No |
| c3.xlarge | 4 | 7.5 GiB | 2 x 40 SSD | No |
| c4.2xlarge | 8 | 15 GiB | EBS only | Yes |
| c4.4xlarge | 16 | 30 GiB | EBS only | Yes |
| c4.8xlarge | 36 | 60 GiB | EBS only | Yes |
| c4.large | 2 | 3.75 GiB | EBS only | Yes |
| c4.xlarge | 4 | 7.5 GiB | EBS only | Yes |
| c5.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c5.18xlarge | 72 | 144 GiB | EBS only | Yes |
| c5.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c5.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c5.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c5.9xlarge | 36 | 72 GiB | EBS only | Yes |
| c5.large | 2 | 4 GiB | EBS only | Yes |
| c5.xlarge | 4 | 8 GiB | EBS only | Yes |
| c5a.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c5a.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c5a.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c5a.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c5a.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c5a.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c5a.large | 2 | 4 GiB | EBS only | Yes |
| c5a.xlarge | 4 | 8 GiB | EBS only | Yes |
| c5ad.12xlarge | 48 | 96 GiB | 2 x 900 NVMe SSD | Yes |
| c5ad.16xlarge | 64 | 128 GiB | 2 x 1200 NVMe SSD | Yes |
| c5ad.24xlarge | 96 | 192 GiB | 2 x 1900 NVMe SSD | Yes |
| c5ad.2xlarge | 8 | 16 GiB | 1 x 300 NVMe SSD | Yes |
| c5ad.4xlarge | 16 | 32 GiB | 2 x 300 NVMe SSD | Yes |
| c5ad.8xlarge | 32 | 64 GiB | 2 x 600 NVMe SSD | Yes |
| c5ad.large | 2 | 4 GiB | 1 x 75 NVMe SSD | Yes |
| c5ad.xlarge | 4 | 8 GiB | 1 x 150 NVMe SSD | Yes |
| c5d.12xlarge | 48 | 96 GiB | 2 x 900 NVMe SSD | Yes |
| c5d.18xlarge | 72 | 144 GiB | 2 x 900 NVMe SSD | Yes |
| c5d.24xlarge | 96 | 192 GiB | 4 x 900 NVMe SSD | Yes |
| c5d.2xlarge | 8 | 16 GiB | 1 x 200 NVMe SSD | Yes |
| c5d.4xlarge | 16 | 32 GiB | 1 x 400 NVMe SSD | Yes |
| c5d.9xlarge | 36 | 72 GiB | 1 x 900 NVMe SSD | Yes |
| c5d.large | 2 | 4 GiB | 1 x 50 NVMe SSD | Yes |
| c5d.xlarge | 4 | 8 GiB | 1 x 100 NVMe SSD | Yes |
| c5n.18xlarge | 72 | 192 GiB | EBS only | Yes |
| c5n.2xlarge | 8 | 21 GiB | EBS only | Yes |
| c5n.4xlarge | 16 | 42 GiB | EBS only | Yes |
| c5n.9xlarge | 36 | 96 GiB | EBS only | Yes |
| c5n.large | 2 | 5.25 GiB | EBS only | Yes |
| c5n.xlarge | 4 | 10.5 GiB | EBS only | Yes |
| c6a.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c6a.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c6a.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c6a.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c6a.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c6a.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c6a.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c6a.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c6a.large | 2 | 4 GiB | EBS only | Yes |
| c6a.xlarge | 4 | 8 GiB | EBS only | Yes |
| c6g.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c6g.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c6g.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c6g.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c6g.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c6g.large | 2 | 4 GiB | EBS only | Yes |
| c6g.medium | 1 | 2 GiB | EBS only | Yes |
| c6g.xlarge | 4 | 8 GiB | EBS only | Yes |
| c6gd.12xlarge | 48 | 96 GiB | 2 x 1425 NVMe SSD | Yes |
| c6gd.16xlarge | 64 | 128 GiB | 2 x 1900 NVMe SSD | Yes |
| c6gd.2xlarge | 8 | 16 GiB | 1 x 475 NVMe SSD | Yes |
| c6gd.4xlarge | 16 | 32 GiB | 1 x 950 NVMe SSD | Yes |
| c6gd.8xlarge | 32 | 64 GiB | 1 x 1900 NVMe SSD | Yes |
| c6gd.large | 2 | 4 GiB | 1 x 118 NVMe SSD | Yes |
| c6gd.medium | 1 | 2 GiB | 1 x 59 NVMe SSD | Yes |
| c6gd.xlarge | 4 | 8 GiB | 1 x 237 NVMe SSD | Yes |
| c6gn.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c6gn.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c6gn.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c6gn.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c6gn.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c6gn.large | 2 | 4 GiB | EBS only | Yes |
| c6gn.medium | 1 | 2 GiB | EBS only | Yes |
| c6gn.xlarge | 4 | 8 GiB | EBS only | Yes |
| c6i.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c6i.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c6i.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c6i.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c6i.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c6i.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c6i.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c6i.large | 2 | 4 GiB | EBS only | Yes |
| c6i.xlarge | 4 | 8 GiB | EBS only | Yes |
| c6id.12xlarge | 48 | 96 GiB | 2 x 1425 NVMe SSD | Yes |
| c6id.16xlarge | 64 | 128 GiB | 2 x 1900 NVMe SSD | Yes |
| c6id.24xlarge | 96 | 192 GiB | 4 x 1425 NVMe SSD | Yes |
| c6id.2xlarge | 8 | 16 GiB | 1 x 474 NVMe SSD | Yes |
| c6id.32xlarge | 128 | 256 GiB | 4 x 1900 NVMe SSD | Yes |
| c6id.4xlarge | 16 | 32 GiB | 1 x 950 NVMe SSD | Yes |
| c6id.8xlarge | 32 | 64 GiB | 1 x 1900 NVMe SSD | Yes |
| c6id.large | 2 | 4 GiB | 1 x 118 NVMe SSD | Yes |
| c6id.xlarge | 4 | 8 GiB | 1 x 237 NVMe SSD | Yes |
| c6in.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c6in.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c6in.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c6in.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c6in.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c6in.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c6in.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c6in.large | 2 | 4 GiB | EBS only | Yes |
| c6in.xlarge | 4 | 8 GiB | EBS only | Yes |
| c7a.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c7a.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c7a.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c7a.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c7a.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c7a.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c7a.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c7a.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c7a.large | 2 | 4 GiB | EBS only | Yes |
| c7a.medium | 1 | 2 GiB | EBS only | Yes |
| c7a.xlarge | 4 | 8 GiB | EBS only | Yes |
| c7g.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c7g.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c7g.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c7g.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c7g.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c7g.large | 2 | 4 GiB | EBS only | Yes |
| c7g.medium | 1 | 2 GiB | EBS only | Yes |
| c7g.xlarge | 4 | 8 GiB | EBS only | Yes |
| c7gd.12xlarge | 48 | 96 GiB | 2 x 1425 NVMe SSD | Yes |
| c7gd.16xlarge | 64 | 128 GiB | 2 x 1900 NVMe SSD | Yes |
| c7gd.2xlarge | 8 | 16 GiB | 1 x 475 NVMe SSD | Yes |
| c7gd.4xlarge | 16 | 32 GiB | 1 x 950 NVMe SSD | Yes |
| c7gd.8xlarge | 32 | 64 GiB | 1 x 1900 NVMe SSD | Yes |
| c7gd.large | 2 | 4 GiB | 1 x 118 NVMe SSD | Yes |
| c7gd.medium | 1 | 2 GiB | 1 x 59 NVMe SSD | Yes |
| c7gd.xlarge | 4 | 8 GiB | 1 x 237 NVMe SSD | Yes |
| c7gn.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c7gn.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c7gn.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c7gn.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c7gn.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c7gn.large | 2 | 4 GiB | EBS only | Yes |
| c7gn.medium | 1 | 2 GiB | EBS only | Yes |
| c7gn.xlarge | 4 | 8 GiB | EBS only | Yes |
| c7i-flex.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c7i-flex.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c7i-flex.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c7i-flex.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c7i-flex.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c7i-flex.large | 2 | 4 GiB | EBS only | Yes |
| c7i-flex.xlarge | 4 | 8 GiB | EBS only | Yes |
| c7i.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c7i.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c7i.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c7i.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c7i.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c7i.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c7i.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c7i.large | 2 | 4 GiB | EBS only | Yes |
| c7i.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8a.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8a.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8a.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8a.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8a.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8a.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8a.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8a.large | 2 | 4 GiB | EBS only | Yes |
| c8a.medium | 1 | 2 GiB | EBS only | Yes |
| c8a.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8g.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8g.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8g.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8g.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8g.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8g.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8g.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8g.large | 2 | 4 GiB | EBS only | Yes |
| c8g.medium | 1 | 2 GiB | EBS only | Yes |
| c8g.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8gb.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8gb.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8gb.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8gb.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8gb.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8gb.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8gb.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8gb.large | 2 | 4 GiB | EBS only | Yes |
| c8gb.medium | 1 | 2 GiB | EBS only | Yes |
| c8gb.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8gd.12xlarge | 48 | 96 GiB | 3 x 950 NVMe SSD | Yes |
| c8gd.16xlarge | 64 | 128 GiB | 2 x 1900 NVMe SSD | Yes |
| c8gd.24xlarge | 96 | 192 GiB | 3 x 1900 NVMe SSD | Yes |
| c8gd.2xlarge | 8 | 16 GiB | 1 x 475 NVMe SSD | Yes |
| c8gd.48xlarge | 192 | 384 GiB | 6 x 1900 NVMe SSD | Yes |
| c8gd.4xlarge | 16 | 32 GiB | 1 x 950 NVMe SSD | Yes |
| c8gd.8xlarge | 32 | 64 GiB | 1 x 1900 NVMe SSD | Yes |
| c8gd.large | 2 | 4 GiB | 1 x 118 NVMe SSD | Yes |
| c8gd.medium | 1 | 2 GiB | 1 x 59 NVMe SSD | Yes |
| c8gd.xlarge | 4 | 8 GiB | 1 x 237 NVMe SSD | Yes |
| c8gn.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8gn.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8gn.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8gn.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8gn.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8gn.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8gn.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8gn.large | 2 | 4 GiB | EBS only | Yes |
| c8gn.medium | 1 | 2 GiB | EBS only | Yes |
| c8gn.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8i-flex.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8i-flex.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8i-flex.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8i-flex.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8i-flex.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8i-flex.large | 2 | 4 GiB | EBS only | Yes |
| c8i-flex.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8i.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8i.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8i.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8i.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8i.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c8i.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8i.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8i.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8i.96xlarge | 384 | 768 GiB | EBS only | Yes |
| c8i.large | 2 | 4 GiB | EBS only | Yes |
| c8i.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8ib.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8ib.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8ib.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8ib.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8ib.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c8ib.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8ib.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8ib.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8ib.96xlarge | 384 | 768 GiB | EBS only | Yes |
| c8ib.large | 2 | 4 GiB | EBS only | Yes |
| c8ib.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8id.12xlarge | 48 | 96 GiB | 1 x 2850 NVMe SSD | Yes |
| c8id.16xlarge | 64 | 128 GiB | 1 x 3800 NVMe SSD | Yes |
| c8id.24xlarge | 96 | 192 GiB | 2 x 2850 NVMe SSD | Yes |
| c8id.2xlarge | 8 | 16 GiB | 1 x 474 NVMe SSD | Yes |
| c8id.32xlarge | 128 | 256 GiB | 2 x 3800 NVMe SSD | Yes |
| c8id.48xlarge | 192 | 384 GiB | 3 x 3800 NVMe SSD | Yes |
| c8id.4xlarge | 16 | 32 GiB | 1 x 950 NVMe SSD | Yes |
| c8id.8xlarge | 32 | 64 GiB | 1 x 1900 NVMe SSD | Yes |
| c8id.96xlarge | 384 | 768 GiB | 6 x 3800 NVMe SSD | Yes |
| c8id.large | 2 | 4 GiB | 1 x 118 NVMe SSD | Yes |
| c8id.xlarge | 4 | 8 GiB | 1 x 237 NVMe SSD | Yes |
| c8in.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8in.16xlarge | 64 | 128 GiB | EBS only | Yes |
| c8in.24xlarge | 96 | 192 GiB | EBS only | Yes |
| c8in.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8in.32xlarge | 128 | 256 GiB | EBS only | Yes |
| c8in.48xlarge | 192 | 384 GiB | EBS only | Yes |
| c8in.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8in.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8in.96xlarge | 384 | 768 GiB | EBS only | Yes |
| c8in.large | 2 | 4 GiB | EBS only | Yes |
| c8in.xlarge | 4 | 8 GiB | EBS only | Yes |
| c8ine.12xlarge | 48 | 96 GiB | EBS only | Yes |
| c8ine.2xlarge | 8 | 16 GiB | EBS only | Yes |
| c8ine.4xlarge | 16 | 32 GiB | EBS only | Yes |
| c8ine.8xlarge | 32 | 64 GiB | EBS only | Yes |
| c8ine.large | 2 | 4 GiB | EBS only | Yes |
| c8ine.xlarge | 4 | 8 GiB | EBS only | Yes |
| c9g.12xlarge | 48 | 96.0 GiB | EBS only | Yes |
| c9g.16xlarge | 64 | 128.0 GiB | EBS only | Yes |
| c9g.24xlarge | 96 | 192.0 GiB | EBS only | Yes |
| c9g.2xlarge | 8 | 16.0 GiB | EBS only | Yes |
| c9g.48xlarge | 192 | 384.0 GiB | EBS only | Yes |
| c9g.4xlarge | 16 | 32.0 GiB | EBS only | Yes |
| c9g.8xlarge | 32 | 64.0 GiB | EBS only | Yes |
| c9g.large | 2 | 4.0 GiB | EBS only | Yes |
| c9g.medium | 1 | 2.0 GiB | EBS only | Yes |
| c9g.xlarge | 4 | 8.0 GiB | EBS only | Yes |
| c9gd.12xlarge | 48 | 96.0 GiB | 3 x 950 NVMe SSD | Yes |
| c9gd.16xlarge | 64 | 128.0 GiB | 1 x 3800 NVMe SSD | Yes |
| c9gd.24xlarge | 96 | 192.0 GiB | 3 x 1900 NVMe SSD | Yes |
| c9gd.2xlarge | 8 | 16.0 GiB | 1 x 474 NVMe SSD | Yes |
| c9gd.48xlarge | 192 | 384.0 GiB | 3 x 3800 NVMe SSD | Yes |
| c9gd.4xlarge | 16 | 32.0 GiB | 1 x 950 NVMe SSD | Yes |
| c9gd.8xlarge | 32 | 64.0 GiB | 1 x 1900 NVMe SSD | Yes |
| c9gd.large | 2 | 4.0 GiB | 1 x 118 NVMe SSD | Yes |
| c9gd.medium | 1 | 2.0 GiB | 1 x 59 NVMe SSD | Yes |
| c9gd.xlarge | 4 | 8.0 GiB | 1 x 237 NVMe SSD | Yes |
| cr1.8xlarge | 32 | 244 GiB | 2 x 120 SSD | No |
| d2.2xlarge | 8 | 61 GiB | 6 x 2000 HDD | No |
| d2.4xlarge | 16 | 122 GiB | 12 x 2000 HDD | No |
| d2.8xlarge | 36 | 244 GiB | 24 x 2000 HDD | No |
| d2.xlarge | 4 | 30.5 GiB | 3 x 2000 HDD | No |
| d3.2xlarge | 8 | 64 GiB | 6 x 2000 HDD | Yes |
| d3.4xlarge | 16 | 128 GiB | 12 x 2000 HDD | Yes |
| d3.8xlarge | 32 | 256 GiB | 24 x 2000 HDD | Yes |
| d3.xlarge | 4 | 32 GiB | 3 x 2000 HDD | Yes |
| d3en.12xlarge | 48 | 192 GiB | 24 x 14000 HDD | Yes |
| d3en.2xlarge | 8 | 32 GiB | 4 x 14000 HDD | Yes |
| d3en.4xlarge | 16 | 64 GiB | 8 x 14000 HDD | Yes |
| d3en.6xlarge | 24 | 96 GiB | 12 x 14000 HDD | Yes |
| d3en.8xlarge | 32 | 128 GiB | 16 x 14000 HDD | Yes |
| d3en.xlarge | 4 | 16 GiB | 2 x 14000 HDD | Yes |
| dl1.24xlarge | 96 | 768 GiB | 4 x 1000 GB NVMe SSD | Yes |
| f1.16xlarge | 64 | 976 GiB | 4 x 940 NVMe SSD | Yes |
| f1.2xlarge | 8 | 122 GiB | 1 x 470 NVMe SSD | Yes |
| f1.4xlarge | 16 | 244 GiB | 1 x 940 NVMe SSD | Yes |
| f2.12xlarge | 48 | 512 GiB | 2 x 950 NVMe SSD | Yes |
| f2.48xlarge | 192 | 2048 GiB | 8 x 950 NVMe SSD | Yes |
| f2.6xlarge | 24 | 256 GiB | 1 x 950 NVMe SSD | Yes |
| g2.2xlarge | 8 | 15 GiB | 1 x 60 SSD | No |
| g2.8xlarge | 32 | 60 GiB | 2 x 120 SSD | No |
| g3.16xlarge | 64 | 488 GiB | EBS only | Yes |
| g3.4xlarge | 16 | 122 GiB | EBS only | Yes |
| g3.8xlarge | 32 | 244 GiB | EBS only | Yes |
| g3s.xlarge | 4 | 30.5 GiB | EBS only | Yes |
| g4ad.16xlarge | 64 | 256 GiB | 2400 GB NVMe SSD | Yes |
| g4ad.2xlarge | 8 | 32 GiB | 300 GB NVMe SSD | Yes |
| g4ad.4xlarge | 16 | 64 GiB | 600 GB NVMe SSD | Yes |
| g4ad.8xlarge | 32 | 128 GiB | 1200 GB NVMe SSD | Yes |
| g4ad.xlarge | 4 | 16 GiB | 150 GB NVMe SSD | Yes |
| g4dn.12xlarge | 48 | 192 GiB | 900 GB NVMe SSD | Yes |
| g4dn.16xlarge | 64 | 256 GiB | 900 GB NVMe SSD | Yes |
| g4dn.2xlarge | 8 | 32 GiB | 225 GB NVMe SSD | Yes |
| g4dn.4xlarge | 16 | 64 GiB | 225 GB NVMe SSD | Yes |
| g4dn.8xlarge | 32 | 128 GiB | 900 GB NVMe SSD | Yes |
| g4dn.xlarge | 4 | 16 GiB | 125 GB NVMe SSD | Yes |
| g5.12xlarge | 48 | 192 GiB | 1 x 3800 GB NVMe SSD | Yes |
| g5.16xlarge | 64 | 256 GiB | 1 x 1900 GB NVMe SSD | Yes |
| g5.24xlarge | 96 | 384 GiB | 1 x 3800 GB NVMe SSD | Yes |
| g5.2xlarge | 8 | 32 GiB | 1 x 450 GB NVMe SSD | Yes |
| g5.48xlarge | 192 | 768 GiB | 2 x 3800 GB NVMe SSD | Yes |
| g5.4xlarge | 16 | 64 GiB | 1 x 600 GB NVMe SSD | Yes |
| g5.8xlarge | 32 | 128 GiB | 1 x 900 GB NVMe SSD | Yes |
| g5.xlarge | 4 | 16 GiB | 1 x 250 GB NVMe SSD | Yes |
| g5g.16xlarge | 64 | 128 GiB | EBS only | Yes |
| g5g.2xlarge | 8 | 16 GiB | EBS only | Yes |
| g5g.4xlarge | 16 | 32 GiB | EBS only | Yes |
| g5g.8xlarge | 32 | 64 GiB | EBS only | Yes |
| g5g.xlarge | 4 | 8 GiB | EBS only | Yes |
| g6.12xlarge | 48 | 192 GiB | 4 X 940 GB NVMe SSD | Yes |
| g6.16xlarge | 64 | 256 GiB | 2 x 940 GB NVMe SSD | Yes |
| g6.24xlarge | 96 | 384 GiB | 4 X 940 GB NVMe SSD | Yes |
| g6.2xlarge | 8 | 32 GiB | 1 x 450 GB NVMe SSD | Yes |
| g6.48xlarge | 192 | 768 GiB | 8 x 940 NVMe SSD | Yes |
| g6.4xlarge | 16 | 64 GiB | 1 x 600 GB NVMe SSD | Yes |
| g6.8xlarge | 32 | 128 GiB | 2 x 450 GB NVMe SSD | Yes |
| g6.xlarge | 4 | 16 GiB | 1 x 250 GB NVMe SSD | Yes |
| g6e.12xlarge | 48 | 384 GiB | 2 x 1900 GB NVMe SSD | Yes |
| g6e.16xlarge | 64 | 512 GiB | 1 x 1900 GB NVMe SSD | Yes |
| g6e.24xlarge | 96 | 768 GiB | 2 x 1900 GB NVMe SSD | Yes |
| g6e.2xlarge | 8 | 64 GiB | 1 x 450 GB NVMe SSD | Yes |
| g6e.48xlarge | 192 | 1536 GiB | 4 x 1900 GB NVMe SSD | Yes |
| g6e.4xlarge | 16 | 128 GiB | 1 x 600 GB NVMe SSD | Yes |
| g6e.8xlarge | 32 | 256 GiB | 1 x 900 GB NVMe SSD | Yes |
| g6e.xlarge | 4 | 32 GiB | 1 x 250 GB NVMe SSD | Yes |
| g6f.2xlarge | 8 | 32 GiB | 1 x 200 NVMe SSD | Yes |
| g6f.4xlarge | 16 | 64 GiB | 1 x 450 NVMe SSD | Yes |
| g6f.large | 2 | 8 GiB | 1 x 100 NVMe SSD | Yes |
| g6f.xlarge | 4 | 16 GiB | 1 x 100 NVMe SSD | Yes |
| g7.12xlarge | 48 | 192.0 GiB | 1x1900 GB NVMe SSD | Yes |
| g7.24xlarge | 96 | 384.0 GiB | 1x3800 GB NVMe SSD | Yes |
| g7.2xlarge | 8 | 32.0 GiB | 1x440 GB NVMe SSD | Yes |
| g7.48xlarge | 192 | 768.0 GiB | 2x3800 GB NVMe SSD | Yes |
| g7.4xlarge | 16 | 64.0 GiB | 1x875 GB NVMe SSD | Yes |
| g7.8xlarge | 32 | 128.0 GiB | 1x930 GB NVMe SSD | Yes |
| g7e.12xlarge | 48 | 512 GiB | 1 x 3800 NVMe SSD | Yes |
| g7e.24xlarge | 96 | 1024 GiB | 2 x 3800 NVMe SSD | Yes |
| g7e.2xlarge | 8 | 64 GiB | 1 x 1900 NVMe SSD | Yes |
| g7e.48xlarge | 192 | 2048 GiB | 4 x 3800 NVMe SSD | Yes |
| g7e.4xlarge | 16 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| g7e.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| gr6.4xlarge | 16 | 128 GiB | 1 x 600 GB NVMe SSD | Yes |
| gr6.8xlarge | 32 | 256 GiB | 2 x 450 GB NVMe SSD | Yes |
| gr6f.4xlarge | 16 | 128 GiB | 1 x 450 NVMe SSD | Yes |
| h1.16xlarge | 64 | 256 GiB | 8 x 2000 HDD | Yes |
| h1.2xlarge | 8 | 32 GiB | 1 x 2000 HDD | Yes |
| h1.4xlarge | 16 | 64 GiB | 2 x 2000 HDD | Yes |
| h1.8xlarge | 32 | 128 GiB | 4 x 2000 HDD | Yes |
| hpc7g.16xlarge | 64 | 128 GiB | EBS only | Yes |
| hpc7g.4xlarge | 16 | 128 GiB | EBS only | Yes |
| hpc7g.8xlarge | 32 | 128 GiB | EBS only | Yes |
| i2.2xlarge | 8 | 61 GiB | 2 x 800 SSD | No |
| i2.4xlarge | 16 | 122 GiB | 4 x 800 SSD | No |
| i2.8xlarge | 32 | 244 GiB | 8 x 800 SSD | No |
| i2.xlarge | 4 | 30.5 GiB | 1 x 800 SSD | No |
| i3.16xlarge | 64 | 488 GiB | 8 x 1900 NVMe SSD | Yes |
| i3.2xlarge | 8 | 61 GiB | 1 x 1900 NVMe SSD | Yes |
| i3.4xlarge | 16 | 122 GiB | 2 x 1900 NVMe SSD | Yes |
| i3.8xlarge | 32 | 244 GiB | 4 x 1900 NVMe SSD | Yes |
| i3.large | 2 | 15.25 GiB | 1 x 475 NVMe SSD | Yes |
| i3.xlarge | 4 | 30.5 GiB | 1 x 950 NVMe SSD | Yes |
| i3en.12xlarge | 48 | 384 GiB | 4 x 7500 NVMe SSD | Yes |
| i3en.24xlarge | 96 | 768 GiB | 8 x 7500 NVMe SSD | Yes |
| i3en.2xlarge | 8 | 64 GiB | 2 x 2500 NVMe SSD | Yes |
| i3en.3xlarge | 12 | 96 GiB | 1 x 7500 NVMe SSD | Yes |
| i3en.6xlarge | 24 | 192 GiB | 2 x 7500 NVMe SSD | Yes |
| i3en.large | 2 | 16 GiB | 1 x 1250 NVMe SSD | Yes |
| i3en.xlarge | 4 | 32 GiB | 1 x 2500 NVMe SSD | Yes |
| i4g.16xlarge | 64 | 512 GiB | 4 x 3750 SSD | Yes |
| i4g.2xlarge | 8 | 64 GiB | 1 x 1875 SSD | Yes |
| i4g.4xlarge | 16 | 128 GiB | 1 x 3750 SSD | Yes |
| i4g.8xlarge | 32 | 256 GiB | 2 x 3750 SSD | Yes |
| i4g.large | 2 | 16 GiB | 1 x 468 SSD | Yes |
| i4g.xlarge | 4 | 32 GiB | 1 x 937 SSD | Yes |
| i4i.12xlarge | 48 | 384 GiB | 3 x 3750 NVMe SSD | Yes |
| i4i.16xlarge | 64 | 512 GiB | 4 x 3750 NVMe SSD | Yes |
| i4i.24xlarge | 96 | 768 GiB | 6 x 3750 NVMe SSD | Yes |
| i4i.2xlarge | 8 | 64 GiB | 1 x 1875 NVMe SSD | Yes |
| i4i.32xlarge | 128 | 1024 GiB | 8 x 3750 SSD | Yes |
| i4i.4xlarge | 16 | 128 GiB | 1 x 3750 NVMe SSD | Yes |
| i4i.8xlarge | 32 | 256 GiB | 2 x 3750 NVMe SSD | Yes |
| i4i.large | 2 | 16 GiB | 1 x 468 NVMe SSD | Yes |
| i4i.xlarge | 4 | 32 GiB | 1 x 937 NVMe SSD | Yes |
| i7i.12xlarge | 48 | 384 GiB | 3 x 3750 NVMe SSD | Yes |
| i7i.16xlarge | 64 | 512 GiB | 4 x 3750 NVMe SSD | Yes |
| i7i.24xlarge | 96 | 768 GiB | 6 x 3750 NVMe SSD | Yes |
| i7i.2xlarge | 8 | 64 GiB | 1 x 1875 NVMe SSD | Yes |
| i7i.48xlarge | 192 | 1536 GiB | 12 x 3750 NVMe SSD | Yes |
| i7i.4xlarge | 16 | 128 GiB | 1 x 3750 NVMe SSD | Yes |
| i7i.8xlarge | 32 | 256 GiB | 2 x 3750 NVMe SSD | Yes |
| i7i.large | 2 | 16 GiB | 1 x 468 NVMe SSD | Yes |
| i7i.xlarge | 4 | 32 GiB | 1 x 937 NVMe SSD | Yes |
| i7ie.12xlarge | 48 | 384 GiB | 4 x 7500 NVMe SSD | Yes |
| i7ie.18xlarge | 72 | 576 GiB | 6 x 7500 NVMe SSD | Yes |
| i7ie.24xlarge | 96 | 768 GiB | 8 x 7500 NVMe SSD | Yes |
| i7ie.2xlarge | 8 | 64 GiB | 2 x 2500 NVMe SSD | Yes |
| i7ie.3xlarge | 12 | 96 GiB | 1 x 7500 NVMe SSD | Yes |
| i7ie.48xlarge | 192 | 1536 GiB | 16 x 7500 NVMe SSD | Yes |
| i7ie.6xlarge | 24 | 192 GiB | 2 x 7500 NVMe SSD | Yes |
| i7ie.large | 2 | 16 GiB | 1 x 1250 NVMe SSD | Yes |
| i7ie.xlarge | 4 | 32 GiB | 1 x 2500 NVMe SSD | Yes |
| i8g.12xlarge | 48 | 384 GiB | 3 x 3750GB | Yes |
| i8g.16xlarge | 64 | 512 GiB | 4 x 3750GB | Yes |
| i8g.24xlarge | 96 | 768 GiB | 6 x 3750GB | Yes |
| i8g.2xlarge | 8 | 64 GiB | 1 x 1875GB | Yes |
| i8g.48xlarge | 192 | 1536 GiB | 12 x 3750GB | Yes |
| i8g.4xlarge | 16 | 128 GiB | 1 x 3750GB | Yes |
| i8g.8xlarge | 32 | 256 GiB | 2 x 3750GB | Yes |
| i8g.large | 2 | 16 GiB | 1 x 468GB | Yes |
| i8g.xlarge | 4 | 32 GiB | 1 x 937GB | Yes |
| i8ge.12xlarge | 48 | 384 GiB | 4 x 7500 NVMe SSD | Yes |
| i8ge.18xlarge | 72 | 576 GiB | 6 x 7500 NVMe SSD | Yes |
| i8ge.24xlarge | 96 | 768 GiB | 8 x 7500 NVMe SSD | Yes |
| i8ge.2xlarge | 8 | 64 GiB | 2 x 2500 NVMe SSD | Yes |
| i8ge.3xlarge | 12 | 96 GiB | 1 x 7500 NVMe SSD | Yes |
| i8ge.48xlarge | 192 | 1536 GiB | 16 x 7500 NVMe SSD | Yes |
| i8ge.6xlarge | 24 | 192 GiB | 2 x 7500 NVMe SSD | Yes |
| i8ge.large | 2 | 16 GiB | 1 x 1250 NVMe SSD | Yes |
| i8ge.xlarge | 4 | 32 GiB | 1 x 2500 NVMe SSD | Yes |
| im4gn.16xlarge | 64 | 256 GiB | 4 x 7500 SSD | Yes |
| im4gn.2xlarge | 8 | 32 GiB | 1 x 3750 SSD | Yes |
| im4gn.4xlarge | 16 | 64 GiB | 1 x 7500 SSD | Yes |
| im4gn.8xlarge | 32 | 128 GiB | 2 x 7500 SSD | Yes |
| im4gn.large | 2 | 8 GiB | 1 x 937 SSD | Yes |
| im4gn.xlarge | 4 | 16 GiB | 1 x 1875 SSD | Yes |
| inf1.24xlarge | 96 | 192 GiB | EBS only | Yes |
| inf1.2xlarge | 8 | 16 GiB | EBS only | Yes |
| inf1.6xlarge | 24 | 48 GiB | EBS only | Yes |
| inf1.xlarge | 4 | 8 GiB | EBS only | Yes |
| inf2.24xlarge | 96 | 384 GiB | EBS only | Yes |
| inf2.48xlarge | 192 | 768 GiB | EBS only | Yes |
| inf2.8xlarge | 32 | 128 GiB | EBS only | Yes |
| inf2.xlarge | 4 | 16 GiB | EBS only | Yes |
| is4gen.2xlarge | 8 | 48 GiB | 1 x 7500 SSD | Yes |
| is4gen.4xlarge | 16 | 96 GiB | 2 x 7500 SSD | Yes |
| is4gen.8xlarge | 32 | 192 GiB | 4 x 7500 SSD | Yes |
| is4gen.large | 2 | 12 GiB | 1 x 1875 SSD | Yes |
| is4gen.medium | 1 | 6 GiB | 1 x 937 SSD | Yes |
| is4gen.xlarge | 4 | 24 GiB | 1 x 3750 SSD | Yes |
| m1.large | 2 | 7.5 GiB | 2 x 420 SSD | No |
| m1.medium | 1 | 3.75 GiB | 1 x 410 SSD | No |
| m1.small | 1 | 1.7 GiB | 1 x 160 SSD | No |
| m1.xlarge | 4 | 15 GiB | 4 x 420 SSD | No |
| m2.2xlarge | 4 | 34.2 GiB | 1 x 850 SSD | No |
| m2.4xlarge | 8 | 68.4 GiB | 2 x 840 SSD | No |
| m2.xlarge | 2 | 17.1 GiB | 1 x 420 SSD | No |
| m3.2xlarge | 8 | 30 GiB | 2 x 80 SSD | No |
| m3.large | 2 | 7.5 GiB | 1 x 32 SSD | No |
| m3.medium | 1 | 3.75 GiB | 1 x 4 SSD | No |
| m3.xlarge | 4 | 15 GiB | 2 x 40 SSD | No |
| m4.10xlarge | 40 | 160 GiB | EBS only | Yes |
| m4.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m4.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m4.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m4.large | 2 | 8 GiB | EBS only | Yes |
| m4.xlarge | 4 | 16 GiB | EBS only | Yes |
| m5.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m5.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m5.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m5.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m5.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m5.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m5.large | 2 | 8 GiB | EBS only | Yes |
| m5.xlarge | 4 | 16 GiB | EBS only | Yes |
| m5a.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m5a.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m5a.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m5a.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m5a.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m5a.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m5a.large | 2 | 8 GiB | EBS only | Yes |
| m5a.xlarge | 4 | 16 GiB | EBS only | Yes |
| m5ad.12xlarge | 48 | 192 GiB | 2 x 900 NVMe SSD | Yes |
| m5ad.16xlarge | 64 | 256 GiB | 4 x 600 NVMe SSD | Yes |
| m5ad.24xlarge | 96 | 384 GiB | 4 x 900 NVMe SSD | Yes |
| m5ad.2xlarge | 8 | 32 GiB | 1 x 300 NVMe SSD | Yes |
| m5ad.4xlarge | 16 | 64 GiB | 2 x 300 NVMe SSD | Yes |
| m5ad.8xlarge | 32 | 128 GiB | 2 x 600 NVMe SSD | Yes |
| m5ad.large | 2 | 8 GiB | 1 x 75 NVMe SSD | Yes |
| m5ad.xlarge | 4 | 16 GiB | 1 x 150 NVMe SSD | Yes |
| m5d.12xlarge | 48 | 192 GiB | 2 x 900 NVMe SSD | Yes |
| m5d.16xlarge | 64 | 256 GiB | 4 x 600 NVMe SSD | Yes |
| m5d.24xlarge | 96 | 384 GiB | 4 x 900 NVMe SSD | Yes |
| m5d.2xlarge | 8 | 32 GiB | 1 x 300 NVMe SSD | Yes |
| m5d.4xlarge | 16 | 64 GiB | 2 x 300 NVMe SSD | Yes |
| m5d.8xlarge | 32 | 128 GiB | 2 x 600 NVMe SSD | Yes |
| m5d.large | 2 | 8 GiB | 1 x 75 NVMe SSD | Yes |
| m5d.xlarge | 4 | 16 GiB | 1 x 150 NVMe SSD | Yes |
| m5dn.12xlarge | 48 | 192 GiB | 2 x 900 GB NVMe SSD | Yes |
| m5dn.16xlarge | 64 | 256 GiB | 4 x 600 NVMe SSD | Yes |
| m5dn.24xlarge | 96 | 384 GiB | 4 x 900 NVMe SSD | Yes |
| m5dn.2xlarge | 8 | 32 GiB | 1 x 300 NVMe SSD | Yes |
| m5dn.4xlarge | 16 | 64 GiB | 2 x 300 NVMe SSD | Yes |
| m5dn.8xlarge | 32 | 128 GiB | 2 x 600 NVMe SSD | Yes |
| m5dn.large | 2 | 8 GiB | 1 x 75 NVMe SSD | Yes |
| m5dn.xlarge | 4 | 16 GiB | 1 x 150 NVMe SSD | Yes |
| m5n.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m5n.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m5n.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m5n.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m5n.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m5n.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m5n.large | 2 | 8 GiB | EBS only | Yes |
| m5n.xlarge | 4 | 16 GiB | EBS only | Yes |
| m5zn.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m5zn.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m5zn.3xlarge | 12 | 48 GiB | EBS only | Yes |
| m5zn.6xlarge | 24 | 96 GiB | EBS only | Yes |
| m5zn.large | 2 | 8 GiB | EBS only | Yes |
| m5zn.xlarge | 4 | 16 GiB | EBS only | Yes |
| m6a.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m6a.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m6a.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m6a.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m6a.32xlarge | 128 | 512 GiB | EBS only | Yes |
| m6a.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m6a.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m6a.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m6a.large | 2 | 8 GiB | EBS only | Yes |
| m6a.xlarge | 4 | 16 GiB | EBS only | Yes |
| m6g.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m6g.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m6g.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m6g.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m6g.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m6g.large | 2 | 8 GiB | EBS only | Yes |
| m6g.medium | 1 | 4 GiB | EBS only | Yes |
| m6g.xlarge | 4 | 16 GiB | EBS only | Yes |
| m6gd.12xlarge | 48 | 192 GiB | 2 x 1425 NVMe SSD | Yes |
| m6gd.16xlarge | 64 | 256 GiB | 2 x 1900 NVMe SSD | Yes |
| m6gd.2xlarge | 8 | 32 GiB | 1 x 475 NVMe SSD | Yes |
| m6gd.4xlarge | 16 | 64 GiB | 1 x 950 NVMe SSD | Yes |
| m6gd.8xlarge | 32 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| m6gd.large | 2 | 8 GiB | 1 x 118 NVMe SSD | Yes |
| m6gd.medium | 1 | 4 GiB | 1 x 59 NVMe SSD | Yes |
| m6gd.xlarge | 4 | 16 GiB | 1 x 237 NVMe SSD | Yes |
| m6i.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m6i.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m6i.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m6i.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m6i.32xlarge | 128 | 512 GiB | EBS only | Yes |
| m6i.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m6i.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m6i.large | 2 | 8 GiB | EBS only | Yes |
| m6i.xlarge | 4 | 16 GiB | EBS only | Yes |
| m6id.12xlarge | 48 | 192 GiB | 2 x 1425 NVMe SSD | Yes |
| m6id.16xlarge | 64 | 256 GiB | 2 x 1900 NVMe SSD | Yes |
| m6id.24xlarge | 96 | 384 GiB | 4 x 1425 NVMe SSD | Yes |
| m6id.2xlarge | 8 | 32 GiB | 1 x 474 NVMe SSD | Yes |
| m6id.32xlarge | 128 | 512 GiB | 4 x 1900 NVMe SSD | Yes |
| m6id.4xlarge | 16 | 64 GiB | 1 x 950 NVMe SSD | Yes |
| m6id.8xlarge | 32 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| m6id.large | 2 | 8 GiB | 1 x 118 NVMe SSD | Yes |
| m6id.xlarge | 4 | 16 GiB | 1 x 237 NVMe SSD | Yes |
| m6idn.12xlarge | 48 | 192 GiB | 2 x 1425 NVMe SSD | Yes |
| m6idn.16xlarge | 64 | 256 GiB | 2 x 1900 NVMe SSD | Yes |
| m6idn.24xlarge | 96 | 384 GiB | 4 x 1425 NVMe SSD | Yes |
| m6idn.2xlarge | 8 | 32 GiB | 1 x 474 NVMe SSD | Yes |
| m6idn.32xlarge | 128 | 512 GiB | 4 x 1900 NVMe SSD | Yes |
| m6idn.4xlarge | 16 | 64 GiB | 1 x 950 NVMe SSD | Yes |
| m6idn.8xlarge | 32 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| m6idn.large | 2 | 8 GiB | 1 x 118 NVMe SSD | Yes |
| m6idn.xlarge | 4 | 16 GiB | 1 x 237 NVMe SSD | Yes |
| m6in.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m6in.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m6in.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m6in.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m6in.32xlarge | 128 | 512 GiB | EBS only | Yes |
| m6in.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m6in.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m6in.large | 2 | 8 GiB | EBS only | Yes |
| m6in.xlarge | 4 | 16 GiB | EBS only | Yes |
| m7a.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m7a.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m7a.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m7a.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m7a.32xlarge | 128 | 512 GiB | EBS only | Yes |
| m7a.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m7a.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m7a.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m7a.large | 2 | 8 GiB | EBS only | Yes |
| m7a.medium | 1 | 4 GiB | EBS only | Yes |
| m7a.xlarge | 4 | 16 GiB | EBS only | Yes |
| m7g.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m7g.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m7g.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m7g.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m7g.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m7g.large | 2 | 8 GiB | EBS only | Yes |
| m7g.medium | 1 | 4 GiB | EBS only | Yes |
| m7g.xlarge | 4 | 16 GiB | EBS only | Yes |
| m7gd.12xlarge | 48 | 192 GiB | 2 x 1425 NVMe SSD | Yes |
| m7gd.16xlarge | 64 | 256 GiB | 2 x 1900 NVMe SSD | Yes |
| m7gd.2xlarge | 8 | 32 GiB | 1 x 475 NVMe SSD | Yes |
| m7gd.4xlarge | 16 | 64 GiB | 1 x 950 NVMe SSD | Yes |
| m7gd.8xlarge | 32 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| m7gd.large | 2 | 8 GiB | 1 x 118 NVMe SSD | Yes |
| m7gd.medium | 1 | 4 GiB | 1 x 59 NVMe SSD | Yes |
| m7gd.xlarge | 4 | 16 GiB | 1 x 237 NVMe SSD | Yes |
| m7i-flex.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m7i-flex.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m7i-flex.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m7i-flex.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m7i-flex.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m7i-flex.large | 2 | 8 GiB | EBS only | Yes |
| m7i-flex.xlarge | 4 | 16 GiB | EBS only | Yes |
| m7i.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m7i.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m7i.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m7i.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m7i.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m7i.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m7i.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m7i.large | 2 | 8 GiB | EBS only | Yes |
| m7i.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8a.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8a.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m8a.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m8a.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m8a.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m8a.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m8a.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m8a.large | 2 | 8 GiB | EBS only | Yes |
| m8a.medium | 1 | 4 GiB | EBS only | Yes |
| m8a.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8azn.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8azn.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m8azn.3xlarge | 12 | 48 GiB | EBS only | Yes |
| m8azn.6xlarge | 24 | 96 GiB | EBS only | Yes |
| m8azn.large | 2 | 8 GiB | EBS only | Yes |
| m8azn.medium | 1 | 4 GiB | EBS only | Yes |
| m8azn.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8g.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8g.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m8g.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m8g.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m8g.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m8g.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m8g.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m8g.large | 2 | 8 GiB | EBS only | Yes |
| m8g.medium | 1 | 4 GiB | EBS only | Yes |
| m8g.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8gb.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8gb.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m8gb.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m8gb.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m8gb.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m8gb.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m8gb.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m8gb.large | 2 | 8 GiB | EBS only | Yes |
| m8gb.medium | 1 | 4 GiB | EBS only | Yes |
| m8gb.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8gd.12xlarge | 48 | 192 GiB | 3 x 950 NVMe SSD | Yes |
| m8gd.16xlarge | 64 | 256 GiB | 2 x 1900 NVMe SSD | Yes |
| m8gd.24xlarge | 96 | 384 GiB | 3 x 1900 NVMe SSD | Yes |
| m8gd.2xlarge | 8 | 32 GiB | 1 x 475 NVMe SSD | Yes |
| m8gd.48xlarge | 192 | 768 GiB | 6 x 1900 NVMe SSD | Yes |
| m8gd.4xlarge | 16 | 64 GiB | 1 x 950 NVMe SSD | Yes |
| m8gd.8xlarge | 32 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| m8gd.large | 2 | 8 GiB | 1 x 118 NVMe SSD | Yes |
| m8gd.medium | 1 | 4 GiB | 1 x 59 NVMe SSD | Yes |
| m8gd.xlarge | 4 | 16 GiB | 1 x 237 NVMe SSD | Yes |
| m8gn.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8gn.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m8gn.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m8gn.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m8gn.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m8gn.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m8gn.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m8gn.large | 2 | 8 GiB | EBS only | Yes |
| m8gn.medium | 1 | 4 GiB | EBS only | Yes |
| m8gn.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8i-flex.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8i-flex.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m8i-flex.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m8i-flex.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m8i-flex.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m8i-flex.large | 2 | 8 GiB | EBS only | Yes |
| m8i-flex.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8i.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m8i.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m8i.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m8i.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m8i.32xlarge | 128 | 512 GiB | EBS only | Yes |
| m8i.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m8i.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m8i.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m8i.96xlarge | 384 | 1536 GiB | EBS only | Yes |
| m8i.large | 2 | 8 GiB | EBS only | Yes |
| m8i.xlarge | 4 | 16 GiB | EBS only | Yes |
| m8ib.12xlarge | 48 | 192.0 GiB | EBS only | Yes |
| m8ib.16xlarge | 64 | 256.0 GiB | EBS only | Yes |
| m8ib.24xlarge | 96 | 384.0 GiB | EBS only | Yes |
| m8ib.2xlarge | 8 | 32.0 GiB | EBS only | Yes |
| m8ib.32xlarge | 128 | 512.0 GiB | EBS only | Yes |
| m8ib.48xlarge | 192 | 768.0 GiB | EBS only | Yes |
| m8ib.4xlarge | 16 | 64.0 GiB | EBS only | Yes |
| m8ib.8xlarge | 32 | 128.0 GiB | EBS only | Yes |
| m8ib.96xlarge | 384 | 1536.0 GiB | EBS only | Yes |
| m8ib.large | 2 | 8.0 GiB | EBS only | Yes |
| m8ib.xlarge | 4 | 16.0 GiB | EBS only | Yes |
| m8id.12xlarge | 48 | 192 GiB | 1 x 2850 NVMe SSD | Yes |
| m8id.16xlarge | 64 | 256 GiB | 1 x 3800 NVMe SSD | Yes |
| m8id.24xlarge | 96 | 384 GiB | 2 x 2850 NVMe SSD | Yes |
| m8id.2xlarge | 8 | 32 GiB | 1 x 474 NVMe SSD | Yes |
| m8id.32xlarge | 128 | 512 GiB | 2 x 3800 NVMe SSD | Yes |
| m8id.48xlarge | 192 | 768 GiB | 3 x 3800 NVMe SSD | Yes |
| m8id.4xlarge | 16 | 64 GiB | 1 x 950 NVMe SSD | Yes |
| m8id.8xlarge | 32 | 128 GiB | 1 x 1900 NVMe SSD | Yes |
| m8id.96xlarge | 384 | 1536 GiB | 6 x 3800 NVMe SSD | Yes |
| m8id.large | 2 | 8 GiB | 1 x 118 NVMe SSD | Yes |
| m8id.xlarge | 4 | 16 GiB | 1 x 237 NVMe SSD | Yes |
| m8idb.12xlarge | 48 | 192.0 GiB | 1 x 2850 NVMe SSD | Yes |
| m8idb.16xlarge | 64 | 256.0 GiB | 1 x 3800 NVMe SSD | Yes |
| m8idb.24xlarge | 96 | 384.0 GiB | 2 x 2850 NVMe SSD | Yes |
| m8idb.2xlarge | 8 | 32.0 GiB | 1 x 474 NVMe SSD | Yes |
| m8idb.32xlarge | 128 | 512.0 GiB | 2 x 3800 NVMe SSD | Yes |
| m8idb.48xlarge | 192 | 768.0 GiB | 3 x 3800 NVMe SSD | Yes |
| m8idb.4xlarge | 16 | 64.0 GiB | 1 x 950 NVMe SSD | Yes |
| m8idb.8xlarge | 32 | 128.0 GiB | 1 x 1900 NVMe SSD | Yes |
| m8idb.96xlarge | 384 | 1536.0 GiB | 6 x 3800 NVMe SSD | Yes |
| m8idb.large | 2 | 8.0 GiB | 1 x 118 NVMe SSD | Yes |
| m8idb.xlarge | 4 | 16.0 GiB | 1 x 237 NVMe SSD | Yes |
| m8idn.12xlarge | 48 | 192.0 GiB | 1 x 2850 NVMe SSD | Yes |
| m8idn.16xlarge | 64 | 256.0 GiB | 1 x 3800 NVMe SSD | Yes |
| m8idn.24xlarge | 96 | 384.0 GiB | 2 x 2850 NVMe SSD | Yes |
| m8idn.2xlarge | 8 | 32.0 GiB | 1 x 474 NVMe SSD | Yes |
| m8idn.32xlarge | 128 | 512.0 GiB | 2 x 3800 NVMe SSD | Yes |
| m8idn.48xlarge | 192 | 768.0 GiB | 3 x 3800 NVMe SSD | Yes |
| m8idn.4xlarge | 16 | 64.0 GiB | 1 x 950 NVMe SSD | Yes |
| m8idn.8xlarge | 32 | 128.0 GiB | 1 x 1900 NVMe SSD | Yes |
| m8idn.96xlarge | 384 | 1536.0 GiB | 6 x 3800 NVMe SSD | Yes |
| m8idn.large | 2 | 8.0 GiB | 1 x 118 NVMe SSD | Yes |
| m8idn.xlarge | 4 | 16.0 GiB | 1 x 237 NVMe SSD | Yes |
| m8in.12xlarge | 48 | 192.0 GiB | EBS only | Yes |
| m8in.16xlarge | 64 | 256.0 GiB | EBS only | Yes |
| m8in.24xlarge | 96 | 384.0 GiB | EBS only | Yes |
| m8in.2xlarge | 8 | 32.0 GiB | EBS only | Yes |
| m8in.32xlarge | 128 | 512.0 GiB | EBS only | Yes |
| m8in.48xlarge | 192 | 768.0 GiB | EBS only | Yes |
| m8in.4xlarge | 16 | 64.0 GiB | EBS only | Yes |
| m8in.8xlarge | 32 | 128.0 GiB | EBS only | Yes |
| m8in.96xlarge | 384 | 1536.0 GiB | EBS only | Yes |
| m8in.large | 2 | 8.0 GiB | EBS only | Yes |
| m8in.xlarge | 4 | 16.0 GiB | EBS only | Yes |
| m8ine.12xlarge | 48 | 192.0 GiB | EBS only | Yes |
| m8ine.2xlarge | 8 | 32.0 GiB | EBS only | Yes |
| m8ine.4xlarge | 16 | 64.0 GiB | EBS only | Yes |
| m8ine.8xlarge | 32 | 128.0 GiB | EBS only | Yes |
| m8ine.large | 2 | 8.0 GiB | EBS only | Yes |
| m8ine.xlarge | 4 | 16.0 GiB | EBS only | Yes |
| m9g.12xlarge | 48 | 192 GiB | EBS only | Yes |
| m9g.16xlarge | 64 | 256 GiB | EBS only | Yes |
| m9g.24xlarge | 96 | 384 GiB | EBS only | Yes |
| m9g.2xlarge | 8 | 32 GiB | EBS only | Yes |
| m9g.48xlarge | 192 | 768 GiB | EBS only | Yes |
| m9g.4xlarge | 16 | 64 GiB | EBS only | Yes |
| m9g.8xlarge | 32 | 128 GiB | EBS only | Yes |
| m9g.large | 2 | 8 GiB | EBS only | Yes |
| m9g.medium | 1 | 4 GiB | EBS only | Yes |
| m9g.xlarge | 4 | 16 GiB | EBS only | Yes |
| m9gd.12xlarge | 48 | 192.0 GiB | 3 x 950 NVMe SSD | Yes |
| m9gd.16xlarge | 64 | 256.0 GiB | 1 x 3800 NVMe SSD | Yes |
| m9gd.24xlarge | 96 | 384.0 GiB | 3 x 1900 NVMe SSD | Yes |
| m9gd.2xlarge | 8 | 32.0 GiB | 1 x 474 NVMe SSD | Yes |
| m9gd.48xlarge | 192 | 768.0 GiB | 3 x 3800 NVMe SSD | Yes |
| m9gd.4xlarge | 16 | 64.0 GiB | 1 x 950 NVMe SSD | Yes |
| m9gd.8xlarge | 32 | 128.0 GiB | 1 x 1900 NVMe SSD | Yes |
| m9gd.large | 2 | 8.0 GiB | 1 x 118 NVMe SSD | Yes |
| m9gd.medium | 1 | 4.0 GiB | 1 x 59 NVMe SSD | Yes |
| m9gd.xlarge | 4 | 16.0 GiB | 1 x 237 NVMe SSD | Yes |
| p2.16xlarge | 64 | 732 GiB | EBS only | Yes |
| p2.8xlarge | 32 | 488 GiB | EBS only | Yes |
| p2.xlarge | 4 | 61 GiB | EBS only | Yes |
| p3.16xlarge | 64 | 488 GiB | EBS only | Yes |
| p3.2xlarge | 8 | 61 GiB | EBS only | Yes |
| p3.8xlarge | 32 | 244 GiB | EBS only | Yes |
| p3dn.24xlarge | 96 | 768 GiB | 2 x 900 NVMe SSD | Yes |
| p4d.24xlarge | 96 | 1152 GiB | 8 x 1000 SSD | Yes |
| p4de.24xlarge | 96 | 1152 GiB | 8 x 1000 SSD | Yes |
| p5.48xlarge | 192 | 2048 GiB | 8 x 3840 GB SSD | Yes |
| p5.4xlarge | 16 | 256 GiB | 1 x 3840 GB SSD | Yes |
| p5en.48xlarge | 192 | 2048 GiB | 8 x 3840 NVMe SSD | Yes |
| p6-b200.48xlarge | 192 | 2048 GiB | 8 x 3840 NVMe SSD | Yes |
| p6-b300.48xlarge | 192 | 4096 GiB | 8 x 3840 NVMe SSD | Yes |
| r3.2xlarge | 8 | 61 GiB | 1 x 160 SSD | No |
| r3.4xlarge | 16 | 122 GiB | 1 x 320 SSD | No |
| r3.8xlarge | 32 | 244 GiB | 2 x 320 SSD | No |
| r3.large | 2 | 15.25 GiB | 1 x 32 SSD | No |
| r3.xlarge | 4 | 30.5 GiB | 1 x 80 SSD | No |
| r4.16xlarge | 64 | 488 GiB | EBS only | Yes |
| r4.2xlarge | 8 | 61 GiB | EBS only | Yes |
| r4.4xlarge | 16 | 122 GiB | EBS only | Yes |
| r4.8xlarge | 32 | 244 GiB | EBS only | Yes |
| r4.large | 2 | 15.25 GiB | EBS only | Yes |
| r4.xlarge | 4 | 30.5 GiB | EBS only | Yes |
| r5.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r5.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r5.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r5.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r5.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r5.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r5.large | 2 | 16 GiB | EBS only | Yes |
| r5.xlarge | 4 | 32 GiB | EBS only | Yes |
| r5a.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r5a.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r5a.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r5a.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r5a.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r5a.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r5a.large | 2 | 16 GiB | EBS only | Yes |
| r5a.xlarge | 4 | 32 GiB | EBS only | Yes |
| r5ad.12xlarge | 48 | 384 GiB | 2 x 900 NVMe SSD | Yes |
| r5ad.16xlarge | 64 | 512 GiB | 4 x 600 NVMe SSD | Yes |
| r5ad.24xlarge | 96 | 768 GiB | 4 x 900 NVMe SSD | Yes |
| r5ad.2xlarge | 8 | 64 GiB | 1 x 300 NVMe SSD | Yes |
| r5ad.4xlarge | 16 | 128 GiB | 2 x 300 NVMe SSD | Yes |
| r5ad.8xlarge | 32 | 256 GiB | 2 x 600 NVMe SSD | Yes |
| r5ad.large | 2 | 16 GiB | 1 x 75 NVMe SSD | Yes |
| r5ad.xlarge | 4 | 32 GiB | 1 x 150 NVMe SSD | Yes |
| r5b.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r5b.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r5b.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r5b.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r5b.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r5b.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r5b.large | 2 | 16 GiB | EBS only | Yes |
| r5b.xlarge | 4 | 32 GiB | EBS only | Yes |
| r5d.12xlarge | 48 | 384 GiB | 2 x 900 NVMe SSD | Yes |
| r5d.16xlarge | 64 | 512 GiB | 4 x 600 NVMe SSD | Yes |
| r5d.24xlarge | 96 | 768 GiB | 4 x 900 NVMe SSD | Yes |
| r5d.2xlarge | 8 | 64 GiB | 1 x 300 NVMe SSD | Yes |
| r5d.4xlarge | 16 | 128 GiB | 2 x 300 NVMe SSD | Yes |
| r5d.8xlarge | 32 | 256 GiB | 2 x 600 NVMe SSD | Yes |
| r5d.large | 2 | 16 GiB | 1 x 75 NVMe SSD | Yes |
| r5d.xlarge | 4 | 32 GiB | 1 x 150 NVMe SSD | Yes |
| r5dn.12xlarge | 48 | 384 GiB | 2 x 900 GB NVMe SSD | Yes |
| r5dn.16xlarge | 64 | 512 GiB | 4 x 600 NVMe SSD | Yes |
| r5dn.24xlarge | 96 | 768 GiB | 4 x 900 NVMe SSD | Yes |
| r5dn.2xlarge | 8 | 64 GiB | 1 x 300 NVMe SSD | Yes |
| r5dn.4xlarge | 16 | 128 GiB | 2 x 300 NVMe SSD | Yes |
| r5dn.8xlarge | 32 | 256 GiB | 2 x 600 NVMe SSD | Yes |
| r5dn.large | 2 | 16 GiB | 1 x 75 NVMe SSD | Yes |
| r5dn.xlarge | 4 | 32 GiB | 1 x 150 NVMe SSD | Yes |
| r5n.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r5n.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r5n.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r5n.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r5n.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r5n.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r5n.large | 2 | 16 GiB | EBS only | Yes |
| r5n.xlarge | 4 | 32 GiB | EBS only | Yes |
| r6a.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r6a.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r6a.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r6a.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r6a.32xlarge | 128 | 1024 GiB | EBS only | Yes |
| r6a.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r6a.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r6a.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r6a.large | 2 | 16 GiB | EBS only | Yes |
| r6a.xlarge | 4 | 32 GiB | EBS only | Yes |
| r6g.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r6g.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r6g.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r6g.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r6g.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r6g.large | 2 | 16 GiB | EBS only | Yes |
| r6g.medium | 1 | 8 GiB | EBS only | Yes |
| r6g.xlarge | 4 | 32 GiB | EBS only | Yes |
| r6gd.12xlarge | 48 | 384 GiB | 2 x 1425 NVMe SSD | Yes |
| r6gd.16xlarge | 64 | 512 GiB | 2 x 1900 NVMe SSD | Yes |
| r6gd.2xlarge | 8 | 64 GiB | 1 x 475 NVMe SSD | Yes |
| r6gd.4xlarge | 16 | 128 GiB | 1 x 950 NVMe SSD | Yes |
| r6gd.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| r6gd.large | 2 | 16 GiB | 1 x 118 NVMe SSD | Yes |
| r6gd.medium | 1 | 8 GiB | 1 x 59 NVMe SSD | Yes |
| r6gd.xlarge | 4 | 32 GiB | 1 x 237 NVMe SSD | Yes |
| r6i.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r6i.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r6i.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r6i.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r6i.32xlarge | 128 | 1024 GiB | EBS only | Yes |
| r6i.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r6i.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r6i.large | 2 | 16 GiB | EBS only | Yes |
| r6i.xlarge | 4 | 32 GiB | EBS only | Yes |
| r6id.12xlarge | 48 | 384 GiB | 2 x 1425 NVMe SSD | Yes |
| r6id.16xlarge | 64 | 512 GiB | 2 x 1900 NVMe SSD | Yes |
| r6id.24xlarge | 96 | 768 GiB | 4 x 1425 NVMe SSD | Yes |
| r6id.2xlarge | 8 | 64 GiB | 1 x 474 NVMe SSD | Yes |
| r6id.32xlarge | 128 | 1024 GiB | 4 x 1900 NVMe SSD | Yes |
| r6id.4xlarge | 16 | 128 GiB | 1 x 950 NVMe SSD | Yes |
| r6id.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| r6id.large | 2 | 16 GiB | 1 x 118 NVMe SSD | Yes |
| r6id.xlarge | 4 | 32 GiB | 1 x 237 NVMe SSD | Yes |
| r6idn.12xlarge | 48 | 384 GiB | 2 x 1425 NVMe SSD | Yes |
| r6idn.16xlarge | 64 | 512 GiB | 2 x 1900 NVMe SSD | Yes |
| r6idn.24xlarge | 96 | 768 GiB | 4 x 1425 NVMe SSD | Yes |
| r6idn.2xlarge | 8 | 64 GiB | 1 x 474 NVMe SSD | Yes |
| r6idn.32xlarge | 128 | 1024 GiB | 4 x 1900 NVMe SSD | Yes |
| r6idn.4xlarge | 16 | 128 GiB | 1 x 950 NVMe SSD | Yes |
| r6idn.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| r6idn.large | 2 | 16 GiB | 1 x 118 NVMe SSD | Yes |
| r6idn.xlarge | 4 | 32 GiB | 1 x 237 NVMe SSD | Yes |
| r6in.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r6in.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r6in.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r6in.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r6in.32xlarge | 128 | 1024 GiB | EBS only | Yes |
| r6in.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r6in.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r6in.large | 2 | 16 GiB | EBS only | Yes |
| r6in.xlarge | 4 | 32 GiB | EBS only | Yes |
| r7a.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r7a.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r7a.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r7a.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r7a.32xlarge | 128 | 1024 GiB | EBS only | Yes |
| r7a.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r7a.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r7a.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r7a.large | 2 | 16 GiB | EBS only | Yes |
| r7a.medium | 1 | 8 GiB | EBS only | Yes |
| r7a.xlarge | 4 | 32 GiB | EBS only | Yes |
| r7g.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r7g.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r7g.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r7g.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r7g.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r7g.large | 2 | 16 GiB | EBS only | Yes |
| r7g.medium | 1 | 8 GiB | EBS only | Yes |
| r7g.xlarge | 4 | 32 GiB | EBS only | Yes |
| r7gd.12xlarge | 48 | 384 GiB | 2 x 1425 NVMe SSD | Yes |
| r7gd.16xlarge | 64 | 512 GiB | 2 x 1900 NVMe SSD | Yes |
| r7gd.2xlarge | 8 | 64 GiB | 1 x 475 NVMe SSD | Yes |
| r7gd.4xlarge | 16 | 128 GiB | 1 x 950 NVMe SSD | Yes |
| r7gd.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| r7gd.large | 2 | 16 GiB | 1 x 118 NVMe SSD | Yes |
| r7gd.medium | 1 | 8 GiB | 1 x 59 NVMe SSD | Yes |
| r7gd.xlarge | 4 | 32 GiB | 1 x 237 NVMe SSD | Yes |
| r7i.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r7i.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r7i.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r7i.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r7i.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r7i.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r7i.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r7i.large | 2 | 16 GiB | EBS only | Yes |
| r7i.xlarge | 4 | 32 GiB | EBS only | Yes |
| r7iz.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r7iz.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r7iz.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r7iz.32xlarge | 128 | 1024 GiB | EBS only | Yes |
| r7iz.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r7iz.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r7iz.large | 2 | 16 GiB | EBS only | Yes |
| r7iz.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8a.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r8a.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r8a.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r8a.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r8a.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r8a.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r8a.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r8a.large | 2 | 16 GiB | EBS only | Yes |
| r8a.medium | 1 | 8 GiB | EBS only | Yes |
| r8a.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8g.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r8g.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r8g.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r8g.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r8g.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r8g.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r8g.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r8g.large | 2 | 16 GiB | EBS only | Yes |
| r8g.medium | 1 | 8 GiB | EBS only | Yes |
| r8g.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8gb.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r8gb.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r8gb.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r8gb.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r8gb.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r8gb.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r8gb.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r8gb.large | 2 | 16 GiB | EBS only | Yes |
| r8gb.medium | 1 | 8 GiB | EBS only | Yes |
| r8gb.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8gd.12xlarge | 48 | 384 GiB | 3 x 950 NVMe SSD | Yes |
| r8gd.16xlarge | 64 | 512 GiB | 2 x 1900 NVMe SSD | Yes |
| r8gd.24xlarge | 96 | 768 GiB | 3 x 1900 NVMe SSD | Yes |
| r8gd.2xlarge | 8 | 64 GiB | 1 x 475 NVMe SSD | Yes |
| r8gd.48xlarge | 192 | 1536 GiB | 6 x 1900 NVMe SSD | Yes |
| r8gd.4xlarge | 16 | 128 GiB | 1 x 950 NVMe SSD | Yes |
| r8gd.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| r8gd.large | 2 | 16 GiB | 1 x 118 NVMe SSD | Yes |
| r8gd.medium | 1 | 8 GiB | 1 x 59 NVMe SSD | Yes |
| r8gd.xlarge | 4 | 32 GiB | 1 x 237 NVMe SSD | Yes |
| r8gn.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r8gn.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r8gn.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r8gn.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r8gn.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r8gn.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r8gn.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r8gn.large | 2 | 16 GiB | EBS only | Yes |
| r8gn.medium | 1 | 8 GiB | EBS only | Yes |
| r8gn.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8i-flex.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r8i-flex.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r8i-flex.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r8i-flex.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r8i-flex.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r8i-flex.large | 2 | 16 GiB | EBS only | Yes |
| r8i-flex.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8i.12xlarge | 48 | 384 GiB | EBS only | Yes |
| r8i.16xlarge | 64 | 512 GiB | EBS only | Yes |
| r8i.24xlarge | 96 | 768 GiB | EBS only | Yes |
| r8i.2xlarge | 8 | 64 GiB | EBS only | Yes |
| r8i.32xlarge | 128 | 1024 GiB | EBS only | Yes |
| r8i.48xlarge | 192 | 1536 GiB | EBS only | Yes |
| r8i.4xlarge | 16 | 128 GiB | EBS only | Yes |
| r8i.8xlarge | 32 | 256 GiB | EBS only | Yes |
| r8i.96xlarge | 384 | 3072 GiB | EBS only | Yes |
| r8i.large | 2 | 16 GiB | EBS only | Yes |
| r8i.xlarge | 4 | 32 GiB | EBS only | Yes |
| r8ib.12xlarge | 48 | 384.0 GiB | EBS only | Yes |
| r8ib.16xlarge | 64 | 512.0 GiB | EBS only | Yes |
| r8ib.24xlarge | 96 | 768.0 GiB | EBS only | Yes |
| r8ib.2xlarge | 8 | 64.0 GiB | EBS only | Yes |
| r8ib.32xlarge | 128 | 1024.0 GiB | EBS only | Yes |
| r8ib.48xlarge | 192 | 1536.0 GiB | EBS only | Yes |
| r8ib.4xlarge | 16 | 128.0 GiB | EBS only | Yes |
| r8ib.8xlarge | 32 | 256.0 GiB | EBS only | Yes |
| r8ib.96xlarge | 384 | 3072.0 GiB | EBS only | Yes |
| r8ib.large | 2 | 16.0 GiB | EBS only | Yes |
| r8ib.xlarge | 4 | 32.0 GiB | EBS only | Yes |
| r8id.12xlarge | 48 | 384 GiB | 1 x 2850 NVMe SSD | Yes |
| r8id.16xlarge | 64 | 512 GiB | 1 x 3800 NVMe SSD | Yes |
| r8id.24xlarge | 96 | 768 GiB | 2 x 2850 NVMe SSD | Yes |
| r8id.2xlarge | 8 | 64 GiB | 1 x 474 NVMe SSD | Yes |
| r8id.32xlarge | 128 | 1024 GiB | 2 x 3800 NVMe SSD | Yes |
| r8id.48xlarge | 192 | 1536 GiB | 3 x 3800 NVMe SSD | Yes |
| r8id.4xlarge | 16 | 128 GiB | 1 x 950 NVMe SSD | Yes |
| r8id.8xlarge | 32 | 256 GiB | 1 x 1900 NVMe SSD | Yes |
| r8id.96xlarge | 384 | 3072 GiB | 6 x 3800 NVMe SSD | Yes |
| r8id.large | 2 | 16 GiB | 1 x 118 NVMe SSD | Yes |
| r8id.xlarge | 4 | 32 GiB | 1 x 237 NVMe SSD | Yes |
| r8idb.12xlarge | 48 | 384.0 GiB | 1 x 2850 NVMe SSD | Yes |
| r8idb.16xlarge | 64 | 512.0 GiB | 1 x 3800 NVMe SSD | Yes |
| r8idb.24xlarge | 96 | 768.0 GiB | 2 x 2850 NVMe SSD | Yes |
| r8idb.2xlarge | 8 | 64.0 GiB | 1 x 474 NVMe SSD | Yes |
| r8idb.32xlarge | 128 | 1024.0 GiB | 2 x 3800 NVMe SSD | Yes |
| r8idb.48xlarge | 192 | 1536.0 GiB | 3 x 3800 NVMe SSD | Yes |
| r8idb.4xlarge | 16 | 128.0 GiB | 1 x 950 NVMe SSD | Yes |
| r8idb.8xlarge | 32 | 256.0 GiB | 1 x 1900 NVMe SSD | Yes |
| r8idb.96xlarge | 384 | 3072.0 GiB | 6 x 3800 NVMe SSD | Yes |
| r8idb.large | 2 | 16.0 GiB | 1 x 118 NVMe SSD | Yes |
| r8idb.xlarge | 4 | 32.0 GiB | 1 x 237 NVMe SSD | Yes |
| r8idn.12xlarge | 48 | 384.0 GiB | 1 x 2850 NVMe SSD | Yes |
| r8idn.16xlarge | 64 | 512.0 GiB | 1 x 3800 NVMe SSD | Yes |
| r8idn.24xlarge | 96 | 768.0 GiB | 2 x 2850 NVMe SSD | Yes |
| r8idn.2xlarge | 8 | 64.0 GiB | 1 x 474 NVMe SSD | Yes |
| r8idn.32xlarge | 128 | 1024.0 GiB | 2 x 3800 NVMe SSD | Yes |
| r8idn.48xlarge | 192 | 1536.0 GiB | 3 x 3800 NVMe SSD | Yes |
| r8idn.4xlarge | 16 | 128.0 GiB | 1 x 950 NVMe SSD | Yes |
| r8idn.8xlarge | 32 | 256.0 GiB | 1 x 1900 NVMe SSD | Yes |
| r8idn.96xlarge | 384 | 3072.0 GiB | 6 x 3800 NVMe SSD | Yes |
| r8idn.large | 2 | 16.0 GiB | 1 x 118 NVMe SSD | Yes |
| r8idn.xlarge | 4 | 32.0 GiB | 1 x 237 NVMe SSD | Yes |
| r8in.12xlarge | 48 | 384.0 GiB | EBS only | Yes |
| r8in.16xlarge | 64 | 512.0 GiB | EBS only | Yes |
| r8in.24xlarge | 96 | 768.0 GiB | EBS only | Yes |
| r8in.2xlarge | 8 | 64.0 GiB | EBS only | Yes |
| r8in.32xlarge | 128 | 1024.0 GiB | EBS only | Yes |
| r8in.48xlarge | 192 | 1536.0 GiB | EBS only | Yes |
| r8in.4xlarge | 16 | 128.0 GiB | EBS only | Yes |
| r8in.8xlarge | 32 | 256.0 GiB | EBS only | Yes |
| r8in.96xlarge | 384 | 3072.0 GiB | EBS only | Yes |
| r8in.large | 2 | 16.0 GiB | EBS only | Yes |
| r8in.xlarge | 4 | 32.0 GiB | EBS only | Yes |
| r9g.12xlarge | 48 | 384.0 GiB | EBS only | Yes |
| r9g.16xlarge | 64 | 512.0 GiB | EBS only | Yes |
| r9g.24xlarge | 96 | 768.0 GiB | EBS only | Yes |
| r9g.2xlarge | 8 | 64.0 GiB | EBS only | Yes |
| r9g.48xlarge | 192 | 1536.0 GiB | EBS only | Yes |
| r9g.4xlarge | 16 | 128.0 GiB | EBS only | Yes |
| r9g.8xlarge | 32 | 256.0 GiB | EBS only | Yes |
| r9g.large | 2 | 16.0 GiB | EBS only | Yes |
| r9g.medium | 1 | 8.0 GiB | EBS only | Yes |
| r9g.xlarge | 4 | 32.0 GiB | EBS only | Yes |
| r9gd.12xlarge | 48 | 384.0 GiB | 3 x 950 NVMe SSD | Yes |
| r9gd.16xlarge | 64 | 512.0 GiB | 1 x 3800 NVMe SSD | Yes |
| r9gd.24xlarge | 96 | 768.0 GiB | 3 x 1900 NVMe SSD | Yes |
| r9gd.2xlarge | 8 | 64.0 GiB | 1 x 474 NVMe SSD | Yes |
| r9gd.48xlarge | 192 | 1536.0 GiB | 3 x 3800 NVMe SSD | Yes |
| r9gd.4xlarge | 16 | 128.0 GiB | 1 x 950 NVMe SSD | Yes |
| r9gd.8xlarge | 32 | 256.0 GiB | 1 x 1900 NVMe SSD | Yes |
| r9gd.large | 2 | 16.0 GiB | 1 x 118 NVMe SSD | Yes |
| r9gd.medium | 1 | 8.0 GiB | 1 x 59 NVMe SSD | Yes |
| r9gd.xlarge | 4 | 32.0 GiB | 1 x 237 NVMe SSD | Yes |
| t1.micro | 1 | 0.613 GiB | EBS only | No |
| t2.2xlarge | 8 | 32 GiB | EBS only | Yes |
| t2.large | 2 | 8 GiB | EBS only | Yes |
| t2.medium | 2 | 4 GiB | EBS only | Yes |
| t2.micro | 1 | 1 GiB | EBS only | Yes |
| t2.nano | 1 | 0.5 GiB | EBS only | Yes |
| t2.small | 1 | 2 GiB | EBS only | Yes |
| t2.xlarge | 4 | 16 GiB | EBS only | Yes |
| t3.2xlarge | 8 | 32 GiB | EBS only | Yes |
| t3.large | 2 | 8 GiB | EBS only | Yes |
| t3.medium | 2 | 4 GiB | EBS only | Yes |
| t3.micro | 2 | 1 GiB | EBS only | Yes |
| t3.nano | 2 | 0.5 GiB | EBS only | Yes |
| t3.small | 2 | 2 GiB | EBS only | Yes |
| t3.xlarge | 4 | 16 GiB | EBS only | Yes |
| t3a.2xlarge | 8 | 32 GiB | EBS only | Yes |
| t3a.large | 2 | 8 GiB | EBS only | Yes |
| t3a.medium | 2 | 4 GiB | EBS only | Yes |
| t3a.micro | 2 | 1 GiB | EBS only | Yes |
| t3a.nano | 2 | 0.5 GiB | EBS only | Yes |
| t3a.small | 2 | 2 GiB | EBS only | Yes |
| t3a.xlarge | 4 | 16 GiB | EBS only | Yes |
| t4g.2xlarge | 8 | 32 GiB | EBS only | Yes |
| t4g.large | 2 | 8 GiB | EBS only | Yes |
| t4g.medium | 2 | 4 GiB | EBS only | Yes |
| t4g.micro | 2 | 1 GiB | EBS only | Yes |
| t4g.nano | 2 | 0.5 GiB | EBS only | Yes |
| t4g.small | 2 | 2 GiB | EBS only | Yes |
| t4g.xlarge | 4 | 16 GiB | EBS only | Yes |
| t8i.medium | 2 | 4.0 GiB | EBS only | Yes |
| t8i.micro | 2 | 1.0 GiB | EBS only | Yes |
| t8i.nano | 2 | 0.5 GiB | EBS only | Yes |
| t8i.small | 2 | 2.0 GiB | EBS only | Yes |
| trn1.2xlarge | 8 | 32 GiB | 1 x 475 NVMe SSD | Yes |
| trn1.32xlarge | 128 | 512 GiB | 4 x 1900 NVMe SSD | Yes |
| trn1n.32xlarge | 128 | 512 GiB | 4 x 1900 NVMe SSD | Yes |
| u-12tb1.112xlarge | 448 | 12288 GiB | EBS only | No |
| u-18tb1.112xlarge | 448 | 18432 GiB | EBS only | No |
| u-24tb1.112xlarge | 448 | 24576 GiB | EBS only | No |
| u-3tb1.56xlarge | 224 | 3072 GiB | EBS only | Yes |
| u-6tb1.112xlarge | 448 | 6144 GiB | EBS only | Yes |
| u-6tb1.56xlarge | 224 | 6144 GiB | EBS only | Yes |
| u-9tb1.112xlarge | 448 | 9216 GiB | EBS only | No |
| u7i-12tb.224xlarge | 896 | 12288 GiB | EBS only | Yes |
| u7i-6tb.112xlarge | 448 | 6144 GiB | EBS only | Yes |
| u7i-8tb.112xlarge | 448 | 8192 GiB | EBS only | Yes |
| u7in-16tb.224xlarge | 896 | 16384 GiB | EBS only | Yes |
| u7in-24tb.224xlarge | 896 | 24576 GiB | EBS only | Yes |
| u7in-32tb.224xlarge | 896 | 32768 GiB | EBS only | Yes |
| vt1.24xlarge | 96 | 192 GiB | EBS only | Yes |
| vt1.3xlarge | 12 | 24 GiB | EBS only | Yes |
| vt1.6xlarge | 24 | 48 GiB | EBS only | Yes |
| x1.16xlarge | 64 | 976 GiB | 1 x 1920 SSD | Yes |
| x1.32xlarge | 128 | 1952 GiB | 2 x 1920 SSD | Yes |
| x1e.16xlarge | 64 | 1952 GiB | 1 x 1920 SSD | Yes |
| x1e.2xlarge | 8 | 244 GiB | 1 x 240 SSD | Yes |
| x1e.32xlarge | 128 | 3904 GiB | 2 x 1920 SSD | Yes |
| x1e.4xlarge | 16 | 488 GiB | 1 x 480 SSD | Yes |
| x1e.8xlarge | 32 | 976 GiB | 1 x 960 SSD | Yes |
| x1e.xlarge | 4 | 122 GiB | 1 x 120 SSD | Yes |
| x2gd.12xlarge | 48 | 768 GiB | 2 x 1425 SSD | Yes |
| x2gd.16xlarge | 64 | 1024 GiB | 2 x 1900 SSD | Yes |
| x2gd.2xlarge | 8 | 128 GiB | 1 x 474 SSD | Yes |
| x2gd.4xlarge | 16 | 256 GiB | 1 x 950 SSD | Yes |
| x2gd.8xlarge | 32 | 512 GiB | 1 x 1900 SSD | Yes |
| x2gd.large | 2 | 32 GiB | 1 x 118 SSD | Yes |
| x2gd.medium | 1 | 16 GiB | 1 x 59 SSD | Yes |
| x2gd.xlarge | 4 | 64 GiB | 1 x 237 SSD | Yes |
| x2idn.16xlarge | 64 | 1024 GiB | 1 x 1900 NVMe SSD | Yes |
| x2idn.24xlarge | 96 | 1536 GiB | 2 x 1425 NVMe SSD | Yes |
| x2idn.32xlarge | 128 | 2048 GiB | 2 x 1900 NVMe SSD | Yes |
| x2iedn.16xlarge | 64 | 2048 GiB | 1 x 1900 NVMe SSD | Yes |
| x2iedn.24xlarge | 96 | 3072 GiB | 2 x 1425 NVMe SSD | Yes |
| x2iedn.2xlarge | 8 | 256 GiB | 1 x 237 NVMe SSD | Yes |
| x2iedn.32xlarge | 128 | 4096 GiB | 2 x 1900 NVMe SSD | Yes |
| x2iedn.4xlarge | 16 | 512 GiB | 1 x 475 NVMe SSD | Yes |
| x2iedn.8xlarge | 32 | 1024 GiB | 1 x 950 NVMe SSD | Yes |
| x2iedn.xlarge | 4 | 128 GiB | 1 x 118 NVMe SSD | Yes |
| x2iezn.12xlarge | 48 | 1536 GiB | EBS only | Yes |
| x2iezn.2xlarge | 8 | 256 GiB | EBS only | Yes |
| x2iezn.4xlarge | 16 | 512 GiB | EBS only | Yes |
| x2iezn.6xlarge | 24 | 768 GiB | EBS only | Yes |
| x2iezn.8xlarge | 32 | 1024 GiB | EBS only | Yes |
| x8g.12xlarge | 48 | 768 GiB | EBS only | Yes |
| x8g.16xlarge | 64 | 1024 GiB | EBS only | Yes |
| x8g.24xlarge | 96 | 1536 GiB | EBS only | Yes |
| x8g.2xlarge | 8 | 128 GiB | EBS only | Yes |
| x8g.48xlarge | 192 | 3072 GiB | EBS only | Yes |
| x8g.4xlarge | 16 | 256 GiB | EBS only | Yes |
| x8g.8xlarge | 32 | 512 GiB | EBS only | Yes |
| x8g.large | 2 | 32 GiB | EBS only | Yes |
| x8g.medium | 1 | 16 GiB | EBS only | Yes |
| x8g.xlarge | 4 | 64 GiB | EBS only | Yes |
| x8i.12xlarge | 48 | 768 GiB | EBS only | Yes |
| x8i.16xlarge | 64 | 1024 GiB | EBS only | Yes |
| x8i.24xlarge | 96 | 1536 GiB | EBS only | Yes |
| x8i.2xlarge | 8 | 128 GiB | EBS only | Yes |
| x8i.32xlarge | 128 | 2048 GiB | EBS only | Yes |
| x8i.48xlarge | 192 | 3072 GiB | EBS only | Yes |
| x8i.4xlarge | 16 | 256 GiB | EBS only | Yes |
| x8i.64xlarge | 256 | 4096 GiB | EBS only | Yes |
| x8i.8xlarge | 32 | 512 GiB | EBS only | Yes |
| x8i.96xlarge | 384 | 6144 GiB | EBS only | Yes |
| x8i.large | 2 | 32 GiB | EBS only | Yes |
| x8i.xlarge | 4 | 64 GiB | EBS only | Yes |
| z1d.12xlarge | 48 | 384 GiB | 2 x 900 NVMe SSD | Yes |
| z1d.2xlarge | 8 | 64 GiB | 1 x 300 NVMe SSD | Yes |
| z1d.3xlarge | 12 | 96 GiB | 1 x 450 NVMe SSD | Yes |
| z1d.6xlarge | 24 | 192 GiB | 1 x 900 NVMe SSD | Yes |
| z1d.large | 2 | 16 GiB | 1 x 75 NVMe SSD | Yes |
| z1d.xlarge | 4 | 32 GiB | 1 x 150 NVMe SSD | Yes |

</details>

## Sources

- Regions: https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/region_index.json
- Types: https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AmazonEC2/current/us-east-1/index.json

## How to refresh

```bash
aws ec2 describe-regions --all-regions
aws ec2 describe-instance-types
aws ec2 describe-instance-type-offerings --location-type region --filters Name=instance-type,Values=c6a.xlarge
```

The `aws` commands need your AWS credentials. Commands were not run in this snapshot.

## Notes

- AWS credentials follow the usual chain (variables, profiles, roles).
- The `Instance storage` column comes from the price list. `EBS only` means no instance store.
- `Current generation` is the price list's own flag.

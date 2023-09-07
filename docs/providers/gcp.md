# Google Cloud (Compute Engine)

Zones and predefined machine types come from Google's documentation. Custom machine types are not listed here: `e2-custom-4-8192` in the repo mapping is a custom type that these pages do not list.

**Snapshot:** 2026-11-08. **Coverage:** zones complete (124 zones in 41 regions); machine types from the five family pages, 546 predefined types. Not verified against the API.

## Abstract sizes mapped by RaC

RaC maps only these abstract sizes for this provider. For any other size, set `type` to a provider type name.

| `size` | Provider `type` |
| --- | --- |
| `2cpu-4gb` | `e2-medium` |
| `4cpu-8gb` | `e2-custom-4-8192` |

If `size` has no entry here and `type` is not set, `deploy` stops in the Infrastructure phase with a message that asks you to set `type`. `validate` and `plan` do not catch it.

## Locations (`location`)

| Region (`location`) | Location | Zones |
| --- | --- | --- |
| africa-south1 | Johannesburg, South Africa | a, b, c |
| asia-east1 | Changhua County, Taiwan, APAC | a, b, c |
| asia-east2 | Hong Kong, APAC | a, b, c |
| asia-northeast1 | Tokyo, Japan, APAC | a, b, c |
| asia-northeast2 | Osaka, Japan, APAC | a, b, c |
| asia-northeast3 | Seoul, South Korea, APAC | a, b, c |
| asia-south1 | Mumbai, India, APAC | a, b, c |
| asia-south2 | Delhi, India, APAC | a, b, c |
| asia-southeast1 | Jurong West, Singapore, APAC | a, b, c |
| asia-southeast2 | Jakarta, Indonesia, APAC | a, b, c |
| asia-southeast3 | Bangkok, Thailand, APAC | a, b, c |
| australia-southeast1 | Sydney, Australia, APAC | a, b, c |
| australia-southeast2 | Melbourne, Australia, APAC | a, b, c |
| europe-central2 | Warsaw, Poland, Europe | a, b, c |
| europe-north1 | Hamina, Finland, Europe | a, b, c |
| europe-north2 | Stockholm, Sweden, Europe | a, b, c |
| europe-southwest1 | Madrid, Spain, Europe | a, b, c |
| europe-west1 | St. Ghislain, Belgium, Europe | b, c, d |
| europe-west2 | London, England, Europe | a, b, c |
| europe-west3 | Frankfurt, Germany, Europe | a, b, c |
| europe-west4 | Eemshaven, Netherlands, Europe | a, b, c |
| europe-west6 | Zurich, Switzerland, Europe | a, b, c |
| europe-west8 | Milan, Italy, Europe | a, b, c |
| europe-west9 | Paris, France, Europe | a, b, c |
| me-central1 | Doha, Qatar, Middle East | a, b, c |
| me-central2 | Dammam, Saudi Arabia, Middle East | a, b, c |
| me-west1 | Tel Aviv, Israel, Middle East | a, b, c |
| northamerica-northeast1 | Montréal, Québec, North America | a, b, c |
| northamerica-northeast2 | Toronto, Ontario, North America | a, b, c |
| northamerica-south1 | Queretaro, Mexico, North America | a, b, c |
| southamerica-east1 | Osasco, São Paulo, Brazil, South America | a, b, c |
| southamerica-west1 | Santiago, Chile, South America | a, b, c |
| us-central1 | Council Bluffs, Iowa, North America | a, b, c, f |
| us-east1 | Moncks Corner, South Carolina, North America | b, c, d |
| us-east4 | Ashburn, Virginia, North America | a, b, c |
| us-east5 | Columbus, Ohio, North America | a, b, c |
| us-south1 | Dallas, Texas, North America | a, b, c |
| us-west1 | The Dalles, Oregon, North America | a, b, c |
| us-west2 | Los Angeles, California, North America | a, b, c |
| us-west3 | Salt Lake City, Utah, North America | a, b, c |
| us-west4 | Las Vegas, Nevada, North America | a, b, c |

`location` must be a **zone**, for example `europe-west1-b`. RaC derives the region from it.

## Sizes (`type`)

<details>
<summary>546 machine types</summary>

| Machine type (`type`) | Machine family | vCPU | Memory (GB) |
| --- | --- | --- | --- |
| c4d-standard-2 | General-purpose | 2 | 7 |
| c4d-standard-4 | General-purpose | 4 | 15 |
| c4d-standard-8 | General-purpose | 8 | 31 |
| c4d-standard-16 | General-purpose | 16 | 62 |
| c4d-standard-32 | General-purpose | 32 | 124 |
| c4d-standard-48 | General-purpose | 48 | 186 |
| c4d-standard-64 | General-purpose | 64 | 248 |
| c4d-standard-96 | General-purpose | 96 | 372 |
| c4d-standard-192 | General-purpose | 192 | 744 |
| c4d-standard-384 | General-purpose | 384 | 1,488 |
| c4d-standard-384-metal2 | General-purpose | 384 | 1,536 |
| c4d-highcpu-2 | General-purpose | 2 | 3 |
| c4d-highcpu-4 | General-purpose | 4 | 7 |
| c4d-highcpu-8 | General-purpose | 8 | 15 |
| c4d-highcpu-16 | General-purpose | 16 | 30 |
| c4d-highcpu-32 | General-purpose | 32 | 60 |
| c4d-highcpu-48 | General-purpose | 48 | 90 |
| c4d-highcpu-64 | General-purpose | 64 | 120 |
| c4d-highcpu-96 | General-purpose | 96 | 180 |
| c4d-highcpu-192 | General-purpose | 192 | 360 |
| c4d-highcpu-384 | General-purpose | 384 | 720 |
| c4d-highcpu-384-metal2 | General-purpose | 384 | 768 |
| c4d-highmem-2 | General-purpose | 2 | 15 |
| c4d-highmem-4 | General-purpose | 4 | 31 |
| c4d-highmem-8 | General-purpose | 8 | 63 |
| c4d-highmem-16 | General-purpose | 16 | 126 |
| c4d-highmem-32 | General-purpose | 32 | 252 |
| c4d-highmem-48 | General-purpose | 48 | 378 |
| c4d-highmem-64 | General-purpose | 64 | 504 |
| c4d-highmem-96 | General-purpose | 96 | 756 |
| c4d-highmem-192 | General-purpose | 192 | 1,512 |
| c4d-highmem-384 | General-purpose | 384 | 3,024 |
| c4d-highmem-384-metal2 | General-purpose | 384 | 3,072 |
| c4d-standard-8-lssd | General-purpose | 8 | 31 |
| c4d-standard-16-lssd | General-purpose | 16 | 62 |
| c4d-standard-32-lssd | General-purpose | 32 | 124 |
| c4d-standard-48-lssd | General-purpose | 48 | 186 |
| c4d-standard-64-lssd | General-purpose | 64 | 248 |
| c4d-standard-96-lssd | General-purpose | 96 | 372 |
| c4d-standard-192-lssd | General-purpose | 192 | 744 |
| c4d-standard-384-lssd | General-purpose | 384 | 1,488 |
| c4d-highmem-8-lssd | General-purpose | 8 | 63 |
| c4d-highmem-16-lssd | General-purpose | 16 | 126 |
| c4d-highmem-32-lssd | General-purpose | 32 | 252 |
| c4d-highmem-48-lssd | General-purpose | 48 | 378 |
| c4d-highmem-64-lssd | General-purpose | 64 | 504 |
| c4d-highmem-96-lssd | General-purpose | 96 | 756 |
| c4d-highmem-192-lssd | General-purpose | 192 | 1,512 |
| c4d-highmem-384-lssd | General-purpose | 384 | 3,024 |
| c4a-standard-1 | General-purpose | 1 | 4 |
| c4a-standard-2 | General-purpose | 2 | 8 |
| c4a-standard-4 | General-purpose | 4 | 16 |
| c4a-standard-8 | General-purpose | 8 | 32 |
| c4a-standard-16 | General-purpose | 16 | 64 |
| c4a-standard-32 | General-purpose | 32 | 128 |
| c4a-standard-48 | General-purpose | 48 | 192 |
| c4a-standard-64 | General-purpose | 64 | 256 |
| c4a-standard-72 | General-purpose | 72 | 288 |
| c4a-highcpu-1 | General-purpose | 1 | 2 |
| c4a-highcpu-2 | General-purpose | 2 | 4 |
| c4a-highcpu-4 | General-purpose | 4 | 8 |
| c4a-highcpu-8 | General-purpose | 8 | 16 |
| c4a-highcpu-16 | General-purpose | 16 | 32 |
| c4a-highcpu-32 | General-purpose | 32 | 64 |
| c4a-highcpu-48 | General-purpose | 48 | 96 |
| c4a-highcpu-64 | General-purpose | 64 | 128 |
| c4a-highcpu-72 | General-purpose | 72 | 144 |
| c4a-highmem-1 | General-purpose | 1 | 8 |
| c4a-highmem-2 | General-purpose | 2 | 16 |
| c4a-highmem-4 | General-purpose | 4 | 32 |
| c4a-highmem-8 | General-purpose | 8 | 64 |
| c4a-highmem-16 | General-purpose | 16 | 128 |
| c4a-highmem-32 | General-purpose | 32 | 256 |
| c4a-highmem-48 | General-purpose | 48 | 384 |
| c4a-highmem-64 | General-purpose | 64 | 512 |
| c4a-highmem-72 | General-purpose | 72 | 576 |
| c4a-highmem-96-metal | General-purpose | 96 | 768 |
| c4a-standard-4-lssd | General-purpose | 4 | 16 |
| c4a-standard-8-lssd | General-purpose | 8 | 32 |
| c4a-standard-16-lssd | General-purpose | 16 | 64 |
| c4a-standard-32-lssd | General-purpose | 32 | 128 |
| c4a-standard-48-lssd | General-purpose | 48 | 192 |
| c4a-standard-64-lssd | General-purpose | 64 | 256 |
| c4a-standard-72-lssd | General-purpose | 72 | 288 |
| c4a-highmem-4-lssd | General-purpose | 4 | 32 |
| c4a-highmem-8-lssd | General-purpose | 8 | 64 |
| c4a-highmem-16-lssd | General-purpose | 16 | 128 |
| c4a-highmem-32-lssd | General-purpose | 32 | 256 |
| c4a-highmem-48-lssd | General-purpose | 48 | 384 |
| c4a-highmem-64-lssd | General-purpose | 64 | 512 |
| c4a-highmem-72-lssd | General-purpose | 72 | 576 |
| c4-standard-2 | General-purpose | 2 | 7 |
| c4-standard-4 | General-purpose | 4 | 15 |
| c4-standard-8 | General-purpose | 8 | 30 |
| c4-standard-16 | General-purpose | 16 | 60 |
| c4-standard-24 | General-purpose | 24 | 90 |
| c4-standard-32 | General-purpose | 32 | 120 |
| c4-standard-48 | General-purpose | 48 | 180 |
| c4-standard-96 | General-purpose | 96 | 360 |
| c4-standard-144 | General-purpose | 144 | 540 |
| c4-standard-192 | General-purpose | 192 | 720 |
| c4-standard-288 | General-purpose | 288 | 1,080 |
| c4-standard-288-metal | General-purpose | 288 | 1,080 |
| c4-highcpu-2 | General-purpose | 2 | 4 |
| c4-highcpu-4 | General-purpose | 4 | 8 |
| c4-highcpu-8 | General-purpose | 8 | 16 |
| c4-highcpu-16 | General-purpose | 16 | 32 |
| c4-highcpu-24 | General-purpose | 24 | 48 |
| c4-highcpu-32 | General-purpose | 32 | 64 |
| c4-highcpu-48 | General-purpose | 48 | 96 |
| c4-highcpu-96 | General-purpose | 96 | 192 |
| c4-highcpu-144 | General-purpose | 144 | 288 |
| c4-highcpu-192 | General-purpose | 192 | 384 |
| c4-highcpu-288 | General-purpose | 288 | 576 |
| c4-highmem-2 | General-purpose | 2 | 15 |
| c4-highmem-4 | General-purpose | 4 | 31 |
| c4-highmem-8 | General-purpose | 8 | 62 |
| c4-highmem-16 | General-purpose | 16 | 124 |
| c4-highmem-24 | General-purpose | 24 | 186 |
| c4-highmem-32 | General-purpose | 32 | 248 |
| c4-highmem-48 | General-purpose | 48 | 372 |
| c4-highmem-96 | General-purpose | 96 | 744 |
| c4-highmem-144 | General-purpose | 144 | 1,116 |
| c4-highmem-192 | General-purpose | 192 | 1,488 |
| c4-highmem-288 | General-purpose | 288 | 2,232 |
| c4-highmem-288-metal | General-purpose | 288 | 2,232 |
| c4-standard-4-lssd | General-purpose | 4 | 15 |
| c4-standard-8-lssd | General-purpose | 8 | 30 |
| c4-standard-16-lssd | General-purpose | 16 | 60 |
| c4-standard-24-lssd | General-purpose | 24 | 90 |
| c4-standard-32-lssd | General-purpose | 32 | 120 |
| c4-standard-48-lssd | General-purpose | 48 | 180 |
| c4-standard-96-lssd | General-purpose | 96 | 360 |
| c4-standard-144-lssd | General-purpose | 144 | 540 |
| c4-standard-192-lssd | General-purpose | 192 | 720 |
| c4-standard-288-lssd | General-purpose | 288 | 1,080 |
| c4-standard-288-lssd-metal | General-purpose | 288 | 1,080 |
| c4-highmem-4-lssd | General-purpose | 4 | 31 |
| c4-highmem-8-lssd | General-purpose | 8 | 62 |
| c4-highmem-16-lssd | General-purpose | 16 | 124 |
| c4-highmem-24-lssd | General-purpose | 24 | 186 |
| c4-highmem-32-lssd | General-purpose | 32 | 248 |
| c4-highmem-48-lssd | General-purpose | 48 | 372 |
| c4-highmem-96-lssd | General-purpose | 96 | 744 |
| c4-highmem-144-lssd | General-purpose | 144 | 1,116 |
| c4-highmem-192-lssd | General-purpose | 192 | 1,488 |
| c4-highmem-288-lssd | General-purpose | 288 | 2,232 |
| c4-highmem-288-lssd-metal | General-purpose | 288 | 2,232 |
| n4d-standard-2 | General-purpose | 2 | 8 |
| n4d-standard-4 | General-purpose | 4 | 16 |
| n4d-standard-8 | General-purpose | 8 | 32 |
| n4d-standard-16 | General-purpose | 16 | 64 |
| n4d-standard-32 | General-purpose | 32 | 128 |
| n4d-standard-48 | General-purpose | 48 | 192 |
| n4d-standard-64 | General-purpose | 64 | 256 |
| n4d-standard-80 | General-purpose | 80 | 320 |
| n4d-standard-96 | General-purpose | 96 | 384 |
| n4d-highcpu-2 | General-purpose | 2 | 4 |
| n4d-highcpu-4 | General-purpose | 4 | 8 |
| n4d-highcpu-8 | General-purpose | 8 | 16 |
| n4d-highcpu-16 | General-purpose | 16 | 32 |
| n4d-highcpu-32 | General-purpose | 32 | 64 |
| n4d-highcpu-48 | General-purpose | 48 | 96 |
| n4d-highcpu-64 | General-purpose | 64 | 128 |
| n4d-highcpu-80 | General-purpose | 80 | 160 |
| n4d-highcpu-96 | General-purpose | 96 | 192 |
| n4d-highmem-2 | General-purpose | 2 | 16 |
| n4d-highmem-4 | General-purpose | 4 | 32 |
| n4d-highmem-8 | General-purpose | 8 | 64 |
| n4d-highmem-16 | General-purpose | 16 | 128 |
| n4d-highmem-32 | General-purpose | 32 | 256 |
| n4d-highmem-48 | General-purpose | 48 | 384 |
| n4d-highmem-64 | General-purpose | 64 | 512 |
| n4d-highmem-80 | General-purpose | 80 | 640 |
| n4d-highmem-96 | General-purpose | 96 | 768 |
| n4a-standard-1 | General-purpose | 1 | 4 |
| n4a-standard-2 | General-purpose | 2 | 8 |
| n4a-standard-4 | General-purpose | 4 | 16 |
| n4a-standard-8 | General-purpose | 8 | 32 |
| n4a-standard-16 | General-purpose | 16 | 64 |
| n4a-standard-32 | General-purpose | 32 | 128 |
| n4a-standard-48 | General-purpose | 48 | 192 |
| n4a-standard-64 | General-purpose | 64 | 256 |
| n4a-highcpu-1 | General-purpose | 1 | 2 |
| n4a-highcpu-2 | General-purpose | 2 | 4 |
| n4a-highcpu-4 | General-purpose | 4 | 8 |
| n4a-highcpu-8 | General-purpose | 8 | 16 |
| n4a-highcpu-16 | General-purpose | 16 | 32 |
| n4a-highcpu-32 | General-purpose | 32 | 64 |
| n4a-highcpu-48 | General-purpose | 48 | 96 |
| n4a-highcpu-64 | General-purpose | 64 | 128 |
| n4a-highmem-1 | General-purpose | 1 | 8 |
| n4a-highmem-2 | General-purpose | 2 | 16 |
| n4a-highmem-4 | General-purpose | 4 | 32 |
| n4a-highmem-8 | General-purpose | 8 | 64 |
| n4a-highmem-16 | General-purpose | 16 | 128 |
| n4a-highmem-32 | General-purpose | 32 | 256 |
| n4a-highmem-48 | General-purpose | 48 | 384 |
| n4a-highmem-64 | General-purpose | 64 | 512 |
| n4-standard-2 | General-purpose | 2 | 8 |
| n4-standard-4 | General-purpose | 4 | 16 |
| n4-standard-8 | General-purpose | 8 | 32 |
| n4-standard-16 | General-purpose | 16 | 64 |
| n4-standard-32 | General-purpose | 32 | 128 |
| n4-standard-48 | General-purpose | 48 | 192 |
| n4-standard-64 | General-purpose | 64 | 256 |
| n4-standard-80 | General-purpose | 80 | 320 |
| n4-highcpu-2 | General-purpose | 2 | 4 |
| n4-highcpu-4 | General-purpose | 4 | 8 |
| n4-highcpu-8 | General-purpose | 8 | 16 |
| n4-highcpu-16 | General-purpose | 16 | 32 |
| n4-highcpu-32 | General-purpose | 32 | 64 |
| n4-highcpu-48 | General-purpose | 48 | 96 |
| n4-highcpu-64 | General-purpose | 64 | 128 |
| n4-highcpu-80 | General-purpose | 80 | 160 |
| n4-highmem-2 | General-purpose | 2 | 16 |
| n4-highmem-4 | General-purpose | 4 | 32 |
| n4-highmem-8 | General-purpose | 8 | 64 |
| n4-highmem-16 | General-purpose | 16 | 128 |
| n4-highmem-32 | General-purpose | 32 | 256 |
| n4-highmem-48 | General-purpose | 48 | 384 |
| n4-highmem-64 | General-purpose | 64 | 512 |
| n4-highmem-80 | General-purpose | 80 | 640 |
| c3d-standard-4 | General-purpose | 4 | 16 |
| c3d-standard-8 | General-purpose | 8 | 32 |
| c3d-standard-16 | General-purpose | 16 | 64 |
| c3d-standard-30 | General-purpose | 30 | 120 |
| c3d-standard-60 | General-purpose | 60 | 240 |
| c3d-standard-90 | General-purpose | 90 | 360 |
| c3d-standard-180 | General-purpose | 180 | 720 |
| c3d-standard-360 | General-purpose | 360 | 1,440 |
| c3d-highcpu-4 | General-purpose | 4 | 8 |
| c3d-highcpu-8 | General-purpose | 8 | 16 |
| c3d-highcpu-16 | General-purpose | 16 | 32 |
| c3d-highcpu-30 | General-purpose | 30 | 59 |
| c3d-highcpu-60 | General-purpose | 60 | 118 |
| c3d-highcpu-90 | General-purpose | 90 | 177 |
| c3d-highcpu-180 | General-purpose | 180 | 354 |
| c3d-highcpu-360 | General-purpose | 360 | 708 |
| c3d-highmem-4 | General-purpose | 4 | 32 |
| c3d-highmem-8 | General-purpose | 8 | 64 |
| c3d-highmem-16 | General-purpose | 16 | 128 |
| c3d-highmem-30 | General-purpose | 30 | 240 |
| c3d-highmem-60 | General-purpose | 60 | 480 |
| c3d-highmem-90 | General-purpose | 90 | 720 |
| c3d-highmem-180 | General-purpose | 180 | 1,440 |
| c3d-highmem-360 | General-purpose | 360 | 2,880 |
| c3d-standard-8-lssd | General-purpose | 8 | 32 |
| c3d-standard-16-lssd | General-purpose | 16 | 64 |
| c3d-standard-30-lssd | General-purpose | 30 | 120 |
| c3d-standard-60-lssd | General-purpose | 60 | 240 |
| c3d-standard-90-lssd | General-purpose | 90 | 360 |
| c3d-standard-180-lssd | General-purpose | 180 | 720 |
| c3d-standard-360-lssd | General-purpose | 360 | 1440 |
| c3d-highmem-8-lssd | General-purpose | 8 | 64 |
| c3d-highmem-16-lssd | General-purpose | 16 | 128 |
| c3d-highmem-30-lssd | General-purpose | 30 | 240 |
| c3d-highmem-60-lssd | General-purpose | 60 | 480 |
| c3d-highmem-90-lssd | General-purpose | 90 | 720 |
| c3d-highmem-180-lssd | General-purpose | 180 | 1440 |
| c3d-highmem-360-lssd | General-purpose | 360 | 2880 |
| c3-standard-4 | General-purpose | 4 | 16 |
| c3-standard-8 | General-purpose | 8 | 32 |
| c3-standard-22 | General-purpose | 22 | 88 |
| c3-standard-44 | General-purpose | 44 | 176 |
| c3-standard-88 | General-purpose | 88 | 352 |
| c3-standard-176 | General-purpose | 176 | 704 |
| c3-highcpu-4 | General-purpose | 4 | 8 |
| c3-highcpu-8 | General-purpose | 8 | 16 |
| c3-highcpu-22 | General-purpose | 22 | 44 |
| c3-highcpu-44 | General-purpose | 44 | 88 |
| c3-highcpu-88 | General-purpose | 88 | 176 |
| c3-highcpu-176 | General-purpose | 176 | 352 |
| c3-highmem-4 | General-purpose | 4 | 32 |
| c3-highmem-8 | General-purpose | 8 | 64 |
| c3-highmem-22 | General-purpose | 22 | 176 |
| c3-highmem-44 | General-purpose | 44 | 352 |
| c3-highmem-88 | General-purpose | 88 | 704 |
| c3-highmem-176 | General-purpose | 176 | 1408 |
| c3-standard-4-lssd | General-purpose | 4 | 16 |
| c3-standard-8-lssd | General-purpose | 8 | 32 |
| c3-standard-22-lssd | General-purpose | 22 | 88 |
| c3-standard-44-lssd | General-purpose | 44 | 176 |
| c3-standard-88-lssd | General-purpose | 88 | 352 |
| c3-standard-176-lssd | General-purpose | 176 | 704 |
| n2d-standard-2 | General-purpose | 2 | 8 |
| n2d-standard-4 | General-purpose | 4 | 16 |
| n2d-standard-8 | General-purpose | 8 | 32 |
| n2d-standard-16 | General-purpose | 16 | 64 |
| n2d-standard-32 | General-purpose | 32 | 128 |
| n2d-standard-48 | General-purpose | 48 | 192 |
| n2d-standard-64 | General-purpose | 64 | 256 |
| n2d-standard-80 | General-purpose | 80 | 320 |
| n2d-standard-96 | General-purpose | 96 | 384 |
| n2d-standard-128 | General-purpose | 128 | 512 |
| n2d-standard-224 | General-purpose | 224 | 896 |
| n2d-highmem-2 | General-purpose | 2 | 16 |
| n2d-highmem-4 | General-purpose | 4 | 32 |
| n2d-highmem-8 | General-purpose | 8 | 64 |
| n2d-highmem-16 | General-purpose | 16 | 128 |
| n2d-highmem-32 | General-purpose | 32 | 256 |
| n2d-highmem-48 | General-purpose | 48 | 384 |
| n2d-highmem-64 | General-purpose | 64 | 512 |
| n2d-highmem-80 | General-purpose | 80 | 640 |
| n2d-highmem-96 | General-purpose | 96 | 768 |
| n2d-highcpu-2 | General-purpose | 2 | 2 |
| n2d-highcpu-4 | General-purpose | 4 | 4 |
| n2d-highcpu-8 | General-purpose | 8 | 8 |
| n2d-highcpu-16 | General-purpose | 16 | 16 |
| n2d-highcpu-32 | General-purpose | 32 | 32 |
| n2d-highcpu-48 | General-purpose | 48 | 48 |
| n2d-highcpu-64 | General-purpose | 64 | 64 |
| n2d-highcpu-80 | General-purpose | 80 | 80 |
| n2d-highcpu-96 | General-purpose | 96 | 96 |
| n2d-highcpu-128 | General-purpose | 128 | 128 |
| n2d-highcpu-224 | General-purpose | 224 | 224 |
| n2-standard-2 | General-purpose | 2 | 8 |
| n2-standard-4 | General-purpose | 4 | 16 |
| n2-standard-8 | General-purpose | 8 | 32 |
| n2-standard-16 | General-purpose | 16 | 64 |
| n2-standard-32 | General-purpose | 32 | 128 |
| n2-standard-48 | General-purpose | 48 | 192 |
| n2-standard-64 | General-purpose | 64 | 256 |
| n2-standard-80 | General-purpose | 80 | 320 |
| n2-standard-96 | General-purpose | 96 | 384 |
| n2-standard-128 | General-purpose | 128 | 512 |
| n2-highmem-2 | General-purpose | 2 | 16 |
| n2-highmem-4 | General-purpose | 4 | 32 |
| n2-highmem-8 | General-purpose | 8 | 64 |
| n2-highmem-16 | General-purpose | 16 | 128 |
| n2-highmem-32 | General-purpose | 32 | 256 |
| n2-highmem-48 | General-purpose | 48 | 384 |
| n2-highmem-64 | General-purpose | 64 | 512 |
| n2-highmem-80 | General-purpose | 80 | 640 |
| n2-highmem-96 | General-purpose | 96 | 768 |
| n2-highmem-128 | General-purpose | 128 | 864 |
| n2-highcpu-2 | General-purpose | 2 | 2 |
| n2-highcpu-4 | General-purpose | 4 | 4 |
| n2-highcpu-8 | General-purpose | 8 | 8 |
| n2-highcpu-16 | General-purpose | 16 | 16 |
| n2-highcpu-32 | General-purpose | 32 | 32 |
| n2-highcpu-48 | General-purpose | 48 | 48 |
| n2-highcpu-64 | General-purpose | 64 | 64 |
| n2-highcpu-80 | General-purpose | 80 | 80 |
| n2-highcpu-96 | General-purpose | 96 | 96 |
| e2-standard-2 | General-purpose | 2 | 8 |
| e2-standard-4 | General-purpose | 4 | 16 |
| e2-standard-8 | General-purpose | 8 | 32 |
| e2-standard-16 | General-purpose | 16 | 64 |
| e2-standard-32 | General-purpose | 32 | 128 |
| e2-highmem-2 | General-purpose | 2 | 16 |
| e2-highmem-4 | General-purpose | 4 | 32 |
| e2-highmem-8 | General-purpose | 8 | 64 |
| e2-highmem-16 | General-purpose | 16 | 128 |
| e2-highcpu-2 | General-purpose | 2 | 2 |
| e2-highcpu-4 | General-purpose | 4 | 4 |
| e2-highcpu-8 | General-purpose | 8 | 8 |
| e2-highcpu-16 | General-purpose | 16 | 16 |
| e2-highcpu-32 | General-purpose | 32 | 32 |
| e2-micro | General-purpose | 2 | 1 |
| e2-small | General-purpose | 2 | 2 |
| e2-medium | General-purpose | 2 | 4 |
| n1-standard-1 | General-purpose | 1 | 3.75 |
| n1-standard-2 | General-purpose | 2 | 7.50 |
| n1-standard-4 | General-purpose | 4 | 15 |
| n1-standard-8 | General-purpose | 8 | 30 |
| n1-standard-16 | General-purpose | 16 | 60 |
| n1-standard-32 | General-purpose | 32 | 120 |
| n1-standard-64 | General-purpose | 64 | 240 |
| n1-standard-96 | General-purpose | 96 | 360 |
| n1-highmem-2 | General-purpose | 2 | 13 |
| n1-highmem-4 | General-purpose | 4 | 26 |
| n1-highmem-8 | General-purpose | 8 | 52 |
| n1-highmem-16 | General-purpose | 16 | 104 |
| n1-highmem-32 | General-purpose | 32 | 208 |
| n1-highmem-64 | General-purpose | 64 | 416 |
| n1-highmem-96 | General-purpose | 96 | 624 |
| n1-highcpu-2 | General-purpose | 2 | 1.80 |
| n1-highcpu-4 | General-purpose | 4 | 3.60 |
| n1-highcpu-8 | General-purpose | 8 | 7.20 |
| n1-highcpu-16 | General-purpose | 16 | 14.4 |
| n1-highcpu-32 | General-purpose | 32 | 28.8 |
| n1-highcpu-64 | General-purpose | 64 | 57.6 |
| n1-highcpu-96 | General-purpose | 96 | 86.4 |
| f1-micro | General-purpose | 1 | 0.60 |
| g1-small | General-purpose | 1 | 1.70 |
| t2a-standard-1 | General-purpose | 1 | 4 |
| t2a-standard-2 | General-purpose | 2 | 8 |
| t2a-standard-4 | General-purpose | 4 | 16 |
| t2a-standard-8 | General-purpose | 8 | 32 |
| t2a-standard-16 | General-purpose | 16 | 64 |
| t2a-standard-32 | General-purpose | 32 | 128 |
| t2a-standard-48 | General-purpose | 48 | 192 |
| t2d-standard-1 | General-purpose | 1 | 4 |
| t2d-standard-2 | General-purpose | 2 | 8 |
| t2d-standard-4 | General-purpose | 4 | 16 |
| t2d-standard-8 | General-purpose | 8 | 32 |
| t2d-standard-16 | General-purpose | 16 | 64 |
| t2d-standard-32 | General-purpose | 32 | 128 |
| t2d-standard-48 | General-purpose | 48 | 192 |
| t2d-standard-60 | General-purpose | 60 | 240 |
| h4d-standard-192 | Compute-optimized | 192 | 720 |
| h4d-highmem-192 | Compute-optimized | 192 | 1,488 |
| h4d-highmem-192-lssd | Compute-optimized | 192 | 1,488 |
| h4d-megamem-192 | Compute-optimized | 192 | 3,024 |
| h4d-megamem-192-lssd | Compute-optimized | 192 | 3,024 |
| h3-standard-88 | Compute-optimized | 88 | 352 |
| c2d-standard-2 | Compute-optimized | 2 | 8 |
| c2d-standard-4 | Compute-optimized | 4 | 16 |
| c2d-standard-8 | Compute-optimized | 8 | 32 |
| c2d-standard-16 | Compute-optimized | 16 | 64 |
| c2d-standard-32 | Compute-optimized | 32 | 128 |
| c2d-standard-56 | Compute-optimized | 56 | 224 |
| c2d-standard-112 | Compute-optimized | 112 | 448 |
| c2d-highcpu-2 | Compute-optimized | 2 | 4 |
| c2d-highcpu-4 | Compute-optimized | 4 | 8 |
| c2d-highcpu-8 | Compute-optimized | 8 | 16 |
| c2d-highcpu-16 | Compute-optimized | 16 | 32 |
| c2d-highcpu-32 | Compute-optimized | 32 | 64 |
| c2d-highcpu-56 | Compute-optimized | 56 | 112 |
| c2d-highcpu-112 | Compute-optimized | 112 | 224 |
| c2d-highmem-2 | Compute-optimized | 2 | 16 |
| c2d-highmem-4 | Compute-optimized | 4 | 32 |
| c2d-highmem-8 | Compute-optimized | 8 | 64 |
| c2d-highmem-16 | Compute-optimized | 16 | 128 |
| c2d-highmem-32 | Compute-optimized | 32 | 256 |
| c2d-highmem-56 | Compute-optimized | 56 | 448 |
| c2d-highmem-112 | Compute-optimized | 112 | 896 |
| c2-standard-4 | Compute-optimized | 4 | 16 |
| c2-standard-8 | Compute-optimized | 8 | 32 |
| c2-standard-16 | Compute-optimized | 16 | 64 |
| c2-standard-30 | Compute-optimized | 30 | 120 |
| c2-standard-60 | Compute-optimized | 60 | 240 |
| x5-688-12t-metal | Memory-optimized | 688 | 12,288 |
| x5-688-16t-metal | Memory-optimized | 688 | 16,384 |
| x4-480-6t-metal | Memory-optimized | 480 | 6,144 |
| x4-480-8t-metal | Memory-optimized | 480 | 8,192 |
| x4-960-12t-metal | Memory-optimized | 960 | 12,288 |
| x4-960-16t-metal | Memory-optimized | 960 | 16,384 |
| m4n-hypermem-2 | Memory-optimized | 2 | 31 |
| m4n-hypermem-4 | Memory-optimized | 4 | 62 |
| m4n-hypermem-8 | Memory-optimized | 8 | 124 |
| m4n-hypermem-16 | Memory-optimized | 16 | 248 |
| m4n-hypermem-32 | Memory-optimized | 32 | 496 |
| m4n-hypermem-64 | Memory-optimized | 64 | 992 |
| m4n-megamem-28 | Memory-optimized | 28 | 372 |
| m4n-megamem-56 | Memory-optimized | 56 | 744 |
| m4n-megamem-112 | Memory-optimized | 112 | 1,488 |
| m4n-megamem-224 | Memory-optimized | 224 | 2,976 |
| m4n-ultramem-28 | Memory-optimized | 28 | 744 |
| m4n-ultramem-56 | Memory-optimized | 56 | 1,488 |
| m4n-ultramem-112 | Memory-optimized | 112 | 2,976 |
| m4n-ultramem-224 | Memory-optimized | 224 | 5,952 |
| m4-hypermem-2 | Memory-optimized | 2 | 248 |
| m4-hypermem-4 | Memory-optimized | 4 | 248 |
| m4-hypermem-8 | Memory-optimized | 8 | 248 |
| m4-hypermem-16 | Memory-optimized | 16 | 248 |
| m4-hypermem-32 | Memory-optimized | 32 | 496 |
| m4-hypermem-64 | Memory-optimized | 64 | 992 |
| m4-megamem-28 | Memory-optimized | 28 | 372 |
| m4-megamem-56 | Memory-optimized | 56 | 744 |
| m4-megamem-112 | Memory-optimized | 112 | 1,488 |
| m4-megamem-224 | Memory-optimized | 224 | 2,976 |
| m4-ultramem-56 | Memory-optimized | 56 | 1,488 |
| m4-ultramem-112 | Memory-optimized | 112 | 2,976 |
| m4-ultramem-224 | Memory-optimized | 224 | 5,952 |
| m3-ultramem-32 | Memory-optimized | 32 | 976 |
| m3-ultramem-64 | Memory-optimized | 64 | 1,952 |
| m3-ultramem-128 | Memory-optimized | 128 | 3,904 |
| m3-megamem-64 | Memory-optimized | 64 | 976 |
| m3-megamem-128 | Memory-optimized | 128 | 1,952 |
| m2-ultramem-208 | Memory-optimized | 208 | 5,888 |
| m2-ultramem-416 | Memory-optimized | 416 | 11,776 |
| m2-megamem-416 | Memory-optimized | 416 | 5,888 |
| m2-hypermem-416 | Memory-optimized | 416 | 8,832 |
| m1-ultramem-40 | Memory-optimized | 40 | 961 |
| m1-ultramem-80 | Memory-optimized | 80 | 1922 |
| m1-ultramem-160 | Memory-optimized | 160 | 3844 |
| m1-megamem-96 | Memory-optimized | 96 | 1433.6 |
| z4m-highmem-16 | Storage-optimized | 16 | 122 |
| z4m-highmem-32 | Storage-optimized | 32 | 244 |
| z4m-highmem-48 | Storage-optimized | 48 | 366 |
| z4m-highmem-192 | Storage-optimized | 192 | 1488 |
| z4m-highmem-192-metal | Storage-optimized | 192 | 1536 |
| z4d-highmem-16-standardlssd | Storage-optimized | 16 | 126 |
| z4d-highmem-32-standardlssd | Storage-optimized | 32 | 252 |
| z4d-highmem-48-standardlssd | Storage-optimized | 48 | 378 |
| z4d-highmem-64-standardlssd | Storage-optimized | 64 | 504 |
| z4d-highmem-96-standardlssd | Storage-optimized | 96 | 756 |
| z4d-highmem-192-standardlssd | Storage-optimized | 192 | 1,512 |
| z4d-highmem-384-standardlssd | Storage-optimized | 384 | 3,024 |
| z4d-highmem-384-standardlssd-metal | Storage-optimized | 384 | 3,072 |
| z4d-highmem-8-highlssd | Storage-optimized | 8 | 63 |
| z4d-highmem-16-highlssd | Storage-optimized | 16 | 126 |
| z4d-highmem-32-highlssd | Storage-optimized | 32 | 252 |
| z4d-highmem-48-highlssd | Storage-optimized | 48 | 378 |
| z4d-highmem-64-highlssd | Storage-optimized | 64 | 504 |
| z4d-highmem-96-highlssd | Storage-optimized | 96 | 756 |
| z4d-highmem-192-highlssd | Storage-optimized | 192 | 1,512 |
| z3-highmem-14-standardlssd | Storage-optimized | 14 | 112 |
| z3-highmem-22-standardlssd | Storage-optimized | 22 | 176 |
| z3-highmem-44-standardlssd | Storage-optimized | 44 | 352 |
| z3-highmem-88-standardlssd | Storage-optimized | 88 | 704 |
| z3-highmem-176-standardlssd | Storage-optimized | 176 | 1,406 |
| z3-highmem-8-highlssd | Storage-optimized | 8 | 64 |
| z3-highmem-16-highlssd | Storage-optimized | 16 | 128 |
| z3-highmem-22-highlssd | Storage-optimized | 22 | 176 |
| z3-highmem-32-highlssd | Storage-optimized | 32 | 256 |
| z3-highmem-44-highlssd | Storage-optimized | 44 | 352 |
| z3-highmem-88-highlssd | Storage-optimized | 88 | 704 |
| z3-highmem-192-highlssd-metal | Storage-optimized | 1923 | 1,536 |
| a5x-highgpu-4g-metal | Accelerator-optimized | 176 | 1,440 |
| a4x-maxgpu-4g-metal | Accelerator-optimized | 144 | 960 |
| a4x-highgpu-4g | Accelerator-optimized | 140 | 884 |
| a4-highgpu-8g | Accelerator-optimized | 224 | 3,968 |
| a3-ultragpu-8g | Accelerator-optimized | 224 | 2,952 |
| a3-megagpu-8g | Accelerator-optimized | 208 | 1,872 |
| a3-highgpu-1g | Accelerator-optimized | 26 | 234 |
| a3-highgpu-2g | Accelerator-optimized | 52 | 468 |
| a3-highgpu-4g | Accelerator-optimized | 104 | 936 |
| a3-highgpu-8g | Accelerator-optimized | 208 | 1,872 |
| a3-edgegpu-8g | Accelerator-optimized | 208 | 1,872 |
| a2-ultragpu-1g | Accelerator-optimized | 12 | 170 |
| a2-ultragpu-2g | Accelerator-optimized | 24 | 340 |
| a2-ultragpu-4g | Accelerator-optimized | 48 | 680 |
| a2-ultragpu-8g | Accelerator-optimized | 96 | 1,360 |
| a2-highgpu-1g | Accelerator-optimized | 12 | 85 |
| a2-highgpu-2g | Accelerator-optimized | 24 | 170 |
| a2-highgpu-4g | Accelerator-optimized | 48 | 340 |
| a2-highgpu-8g | Accelerator-optimized | 96 | 680 |
| a2-megagpu-16g | Accelerator-optimized | 96 | 1,360 |
| g4-standard-6 | Accelerator-optimized | 6 | 22 |
| g4-standard-12 | Accelerator-optimized | 12 | 45 |
| g4-standard-24 | Accelerator-optimized | 24 | 90 |
| g4-standard-48 | Accelerator-optimized | 48 | 180 |
| g4-standard-96 | Accelerator-optimized | 96 | 360 |
| g4-standard-192 | Accelerator-optimized | 192 | 720 |
| g4-standard-384 | Accelerator-optimized | 384 | 1,440 |
| g2-standard-4 | Accelerator-optimized | 4 | 16 |
| g2-standard-8 | Accelerator-optimized | 8 | 32 |
| g2-standard-12 | Accelerator-optimized | 12 | 48 |
| g2-standard-16 | Accelerator-optimized | 16 | 64 |
| g2-standard-24 | Accelerator-optimized | 24 | 96 |
| g2-standard-32 | Accelerator-optimized | 32 | 128 |
| g2-standard-48 | Accelerator-optimized | 48 | 192 |
| g2-standard-96 | Accelerator-optimized | 96 | 384 |

</details>

## Sources

- Zones: https://cloud.google.com/compute/docs/regions-zones
- General-purpose: https://cloud.google.com/compute/docs/general-purpose-machines
- Compute-optimized: https://cloud.google.com/compute/docs/compute-optimized-machines
- Memory-optimized: https://cloud.google.com/compute/docs/memory-optimized-machines
- Storage-optimized: https://cloud.google.com/compute/docs/storage-optimized-machines
- Accelerator-optimized: https://cloud.google.com/compute/docs/accelerator-optimized-machines

## How to refresh

```bash
gcloud compute machine-types list --zones=europe-west1-b
gcloud compute zones list
```

The `gcloud` commands need your Google Cloud login and `GOOGLE_PROJECT`. Commands were not run in this snapshot.

## Notes

- `GOOGLE_PROJECT` is the only RaC variable. Google credentials follow the usual chain.
- A machine type can be missing from some zones. Check with `gcloud` before a deploy.
- The `Zones` column lists the zone letters; the full zone is `<region>-<letter>`.

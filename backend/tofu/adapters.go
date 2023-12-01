package tofu

import (
	"fmt"

	"radiant/rac/model"
)

// cloudflareProvider is pinned to a major version; a new one is a deliberate
// adapter release.
var cloudflareProvider = Provider{Source: "cloudflare/cloudflare", Version: "~> 5.0"}

func cloudflareDNS(r model.Resource, in Inputs) (Fragment, error) {
	ipv4, ok := in.Exports["server.ipv4"]
	if !ok {
		return Fragment{}, fmt.Errorf("the DNS record needs server.ipv4 from the same workspace")
	}
	return Fragment{
		Providers: map[string]Provider{"cloudflare": cloudflareProvider},
		Data: map[string]map[string]any{
			"cloudflare_zone.zone": {"filter": map[string]any{"name": r.Attrs["zone"]}},
		},
		Resources: map[string]map[string]any{
			"cloudflare_dns_record.domain": {
				"zone_id": ref("data.cloudflare_zone.zone.id"),
				"name":    r.Attrs["hostname"],
				"type":    "A",
				"content": ipv4,
				"ttl":     1, // automatic
				"proxied": false,
				"comment": "managed by rac (" + in.Recipe + ")",
			},
		},
		Outputs: map[string]Output{"domain.fqdn": {Value: ref("cloudflare_dns_record.domain.name")}},
		Owners:  map[string]string{"cloudflare_dns_record.domain": r.ID},
		Env:     []string{"CLOUDFLARE_API_TOKEN"},
	}, nil
}

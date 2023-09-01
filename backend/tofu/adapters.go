package tofu

import (
	"fmt"

	"radiant/rac/model"
)

// Provider pins. A new major version is a deliberate adapter release.
var (
	hcloudProvider     = Provider{Source: "hetznercloud/hcloud", Version: "~> 1.45"}
	cloudflareProvider = Provider{Source: "cloudflare/cloudflare", Version: "~> 5.0"}
)

// hetznerSizes maps abstract sizes to Hetzner server types. Only sizes whose
// type was checked against Hetzner's current line-up are listed; for anything
// else the Recipe sets type explicitly. Verify with `hcloud server-type list`.
var hetznerSizes = map[string]string{
	"2cpu-4gb": "cpx22",
	"4cpu-8gb": "cpx32",
}

const hetznerDefaultLocation = "nbg1"

func hetznerServer(r model.Resource, in Inputs) (Fragment, error) {
	if in.DeployKey == "" {
		return Fragment{}, fmt.Errorf("no deploy key")
	}
	serverType := r.Attrs["type"]
	if serverType == "" {
		t, ok := hetznerSizes[r.Attrs["size"]]
		if !ok {
			return Fragment{}, fmt.Errorf("size %q has no Hetzner server type in this adapter; set type, such as \"cpx32\"", r.Attrs["size"])
		}
		serverType = t
	}
	location := r.Attrs["location"]
	if location == "" {
		location = hetznerDefaultLocation
	}
	labels := map[string]string{"managed-by": "rac", "rac-recipe": in.Recipe}

	return Fragment{
		Providers: map[string]Provider{"hcloud": hcloudProvider},
		Resources: map[string]map[string]any{
			"hcloud_ssh_key.rac_deploy": {
				"name":       "rac-" + in.Recipe,
				"public_key": in.DeployKey,
				"labels":     labels,
			},
			"hcloud_server.server": {
				"name":        in.Recipe,
				"server_type": serverType,
				"image":       r.Attrs["os.name"] + "-" + r.Attrs["os.version"],
				"location":    location,
				"ssh_keys":    []string{ref("hcloud_ssh_key.rac_deploy.id")},
				"labels":      labels,
				"public_net":  map[string]any{"ipv4_enabled": true, "ipv6_enabled": true},
			},
		},
		Outputs: map[string]Output{
			"server.id":   {Value: ref("hcloud_server.server.id")},
			"server.ipv4": {Value: ref("hcloud_server.server.ipv4_address")},
			"server.ipv6": {Value: ref("hcloud_server.server.ipv6_address")},
		},
		Exports: map[string]string{"server.ipv4": ref("hcloud_server.server.ipv4_address")},
		Owners: map[string]string{
			"hcloud_ssh_key.rac_deploy": r.ID,
			"hcloud_server.server":      r.ID,
		},
		Env: []string{"HCLOUD_TOKEN"},
	}, nil
}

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

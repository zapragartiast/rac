package tofu

import (
	"errors"
	"fmt"
	"strings"

	"radiant/rac/model"
)

// Provider pins. A new major version is a deliberate adapter release.
var (
	googleProvider = Provider{Source: "hashicorp/google", Version: "~> 8.0"}
	awsProvider    = Provider{Source: "hashicorp/aws", Version: "~> 6.0"}
)

// Abstract sizes per provider. A size is listed only where the type was
// checked to have exactly those CPUs and that memory; for anything else the
// Recipe sets type.
var (
	gcpSizes = map[string]string{"2cpu-4gb": "e2-medium", "4cpu-8gb": "e2-custom-4-8192"}
	awsSizes = map[string]string{"2cpu-4gb": "t3.medium", "4cpu-8gb": "c6a.xlarge"}
)

const (
	// diskGB is the system disk of every server. The AWS and Google defaults,
	// 8 and 10 GB, cannot hold a database.
	diskGB = 40
	// canonicalOwner is Canonical's AWS account, so no one else's AMI matches.
	canonicalOwner = "099720109477"
	// publicNet is who may reach the ports a cloud firewall opens.
	publicNet = "0.0.0.0/0"
)

// publicPorts are what the default-deny firewalls of AWS and Google Cloud must
// open: SSH for RaC itself, HTTP and HTTPS for the proxy. Application ports
// stay closed.
var publicPorts = []int{22, 80, 443}

// serverSpec is what differs in how adapters read the server block.
type serverSpec struct {
	name     string
	sizes    map[string]string
	typeHint string
}

func (s serverSpec) resolve(r model.Resource, in Inputs) (serverType, location string, err error) {
	if in.DeployKey == "" {
		return "", "", errors.New("no deploy key")
	}
	if r.Attrs["image"] != "" {
		return "", "", fmt.Errorf("the %s adapter takes its image from the os block; remove image", s.name)
	}
	serverType = r.Attrs["type"]
	if serverType == "" {
		t, ok := s.sizes[r.Attrs["size"]]
		if !ok {
			return "", "", fmt.Errorf("size %q has no %s server type in this adapter; set type, such as %q", r.Attrs["size"], s.name, s.typeHint)
		}
		serverType = t
	}
	// No adapter has a default location, so that no one gets a server in a
	// region they did not pick.
	location = r.Attrs["location"]
	if location == "" {
		return "", "", fmt.Errorf("the %s adapter needs location", s.name)
	}
	return serverType, location, nil
}

// owned marks every resource of a fragment as part of one RaC resource.
func owned(id string, resources map[string]map[string]any) map[string]string {
	out := make(map[string]string, len(resources))
	for addr := range resources {
		out[addr] = id
	}
	return out
}

// rootCloudConfig makes root reachable with the deploy key on the AWS and
// Google Cloud Ubuntu images, which log in as "ubuntu" and refuse root.
// Everything RaC does on a host runs as root, so the rest of the pipeline does
// not depend on the provider. Passwords stay off: root can log in with this key only.
func rootCloudConfig(deployKey string) string {
	return fmt.Sprintf(`#cloud-config
disable_root: false
ssh_pwauth: false
ssh_authorized_keys:
  - %q
write_files:
  - path: /etc/ssh/sshd_config.d/00-rac.conf
    permissions: "0644"
    content: |
      PermitRootLogin prohibit-password
runcmd:
  - [systemctl, restart, ssh]
`, deployKey)
}

// gcpRegion takes europe-west1-b to europe-west1.
func gcpRegion(zone string) (string, error) {
	i := strings.LastIndex(zone, "-")
	if i <= 0 || strings.Count(zone, "-") < 2 {
		return "", fmt.Errorf("location %q is not a Google Cloud zone, such as \"europe-west1-b\"", zone)
	}
	return zone[:i], nil
}

// gcpServer uses the project's default network, which exists unless someone
// removed it. The address is reserved because resizing stops the instance,
// and an ephemeral address would not survive that. Credentials follow the
// provider's own chain; a missing one stops at plan, before anything is made.
func gcpServer(r model.Resource, in Inputs) (Fragment, error) {
	machine, zone, err := serverSpec{name: "Google Cloud", sizes: gcpSizes, typeHint: "e2-standard-4"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	region, err := gcpRegion(zone)
	if err != nil {
		return Fragment{}, err
	}
	name := "rac-" + in.Recipe
	ports := make([]string, 0, len(publicPorts))
	for _, p := range publicPorts {
		ports = append(ports, fmt.Sprint(p))
	}
	resources := map[string]map[string]any{
		"google_compute_address.server": {"name": name, "region": region},
		"google_compute_firewall.server": {
			"name":          name,
			"network":       "default",
			"source_ranges": []string{publicNet},
			"target_tags":   []string{name},
			"allow":         []map[string]any{{"protocol": "tcp", "ports": ports}},
		},
		"google_compute_instance.server": {
			"name":         in.Recipe,
			"machine_type": machine,
			"zone":         zone,
			"tags":         []string{name},
			"labels":       map[string]string{"managed-by": "rac", "rac-recipe": in.Recipe},
			"boot_disk": map[string]any{"initialize_params": map[string]any{
				"image": "ubuntu-os-cloud/" + r.Attrs["os.name"] + "-" + strings.ReplaceAll(r.Attrs["os.version"], ".", "") + "-lts-amd64",
				"size":  diskGB,
			}},
			"network_interface": []map[string]any{{
				"network":       "default",
				"access_config": []map[string]any{{"nat_ip": ref("google_compute_address.server.address")}},
			}},
			"metadata":                  map[string]string{"user-data": rootCloudConfig(in.DeployKey)},
			"allow_stopping_for_update": true,
			// The image names a family; a newer image must not replace a server.
			"lifecycle": map[string]any{"ignore_changes": []string{"boot_disk[0].initialize_params[0].image"}},
		},
	}
	ipv4 := ref("google_compute_address.server.address")
	return Fragment{
		Providers: map[string]Provider{"google": googleProvider},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("google_compute_instance.server.instance_id")},
			"server.ipv4": {Value: ipv4},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
		Env:     []string{"GOOGLE_PROJECT"},
	}, nil
}

// awsServer uses the region's default VPC. The Elastic IP is there because a
// resize stops the instance, which would otherwise change its address.
// Credentials follow the provider's own chain (variables, profiles, roles);
// a missing one stops at plan, before anything is made.
func awsServer(r model.Resource, in Inputs) (Fragment, error) {
	typ, region, err := serverSpec{name: "AWS", sizes: awsSizes, typeHint: "t3.large"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	name := "rac-" + in.Recipe
	tags := map[string]string{"Name": in.Recipe, "managed-by": "rac", "rac-recipe": in.Recipe}
	rule := func(protocol string, from, to int, description string) map[string]any {
		return map[string]any{
			"description": description, "protocol": protocol, "from_port": from, "to_port": to,
			"cidr_blocks": []string{publicNet}, "ipv6_cidr_blocks": []string{},
			"prefix_list_ids": []string{}, "security_groups": []string{}, "self": false,
		}
	}
	ingress := make([]map[string]any, 0, len(publicPorts))
	for _, p := range publicPorts {
		ingress = append(ingress, rule("tcp", p, p, fmt.Sprintf("port %d", p)))
	}
	resources := map[string]map[string]any{
		"aws_key_pair.rac_deploy": {"key_name": name, "public_key": in.DeployKey, "tags": tags},
		"aws_security_group.server": {
			"name":        name,
			"description": "Managed by rac for " + in.Recipe,
			"ingress":     ingress,
			"egress":      []map[string]any{rule("-1", 0, 0, "all outbound")},
			"tags":        tags,
		},
		"aws_instance.server": {
			"ami":                    ref("data.aws_ami.ubuntu.id"),
			"instance_type":          typ,
			"key_name":               ref("aws_key_pair.rac_deploy.key_name"),
			"vpc_security_group_ids": []string{ref("aws_security_group.server.id")},
			"user_data":              rootCloudConfig(in.DeployKey),
			"root_block_device":      map[string]any{"volume_size": diskGB, "volume_type": "gp3", "encrypted": true},
			"tags":                   tags,
			// most_recent finds a newer AMI every few days; it must not replace
			// a running server.
			"lifecycle": map[string]any{"ignore_changes": []string{"ami"}},
		},
		"aws_eip.server": {"domain": "vpc", "instance": ref("aws_instance.server.id"), "tags": tags},
	}
	ipv4 := ref("aws_eip.server.public_ip")
	return Fragment{
		Providers:      map[string]Provider{"aws": awsProvider},
		ProviderConfig: map[string]map[string]any{"aws": {"region": region}},
		Data: map[string]map[string]any{
			"aws_ami.ubuntu": {
				"most_recent": true,
				"owners":      []string{canonicalOwner},
				"filter": []map[string]any{
					{"name": "name", "values": []string{"ubuntu/images/hvm-ssd-gp3/ubuntu-noble-" + r.Attrs["os.version"] + "-amd64-server-*"}},
				},
			},
		},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("aws_instance.server.id")},
			"server.ipv4": {Value: ipv4},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
	}, nil
}

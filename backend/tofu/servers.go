package tofu

import (
	"errors"
	"fmt"
	"strings"

	"radiant/rac/model"
)

// Provider pins. A new major version is a deliberate adapter release; a 0.x
// provider may break on a minor version, so those pin the minor.
var (
	digitaloceanProvider = Provider{Source: "digitalocean/digitalocean", Version: "~> 2.0"}
	linodeProvider       = Provider{Source: "linode/linode", Version: "~> 4.0"}
	vultrProvider        = Provider{Source: "vultr/vultr", Version: "~> 2.0"}
	googleProvider       = Provider{Source: "hashicorp/google", Version: "~> 8.0"}
	awsProvider          = Provider{Source: "hashicorp/aws", Version: "~> 6.0"}
	contaboProvider      = Provider{Source: "contabo/contabo", Version: "~> 0.1.44"}
	upcloudProvider      = Provider{Source: "UpCloudLtd/upcloud", Version: "~> 5.0"}
	exoscaleProvider     = Provider{Source: "exoscale/exoscale", Version: "~> 0.77"}
)

// Abstract sizes per provider. As with Hetzner, a size is listed only where
// the type was checked to have exactly those CPUs and that memory. Providers
// without a table take type from the Recipe.
var (
	digitaloceanSizes = map[string]string{"2cpu-4gb": "s-2vcpu-4gb", "4cpu-8gb": "s-4vcpu-8gb"}
	linodeSizes       = map[string]string{"2cpu-4gb": "g6-standard-2", "4cpu-8gb": "g6-standard-4"}
	vultrSizes        = map[string]string{"2cpu-4gb": "vc2-2c-4gb", "4cpu-8gb": "vc2-4c-8gb"}
	gcpSizes          = map[string]string{"2cpu-4gb": "e2-medium", "4cpu-8gb": "e2-custom-4-8192"}
	awsSizes          = map[string]string{"2cpu-4gb": "t3.medium", "4cpu-8gb": "c6a.xlarge"}
	upcloudSizes      = map[string]string{"2cpu-4gb": "2xCPU-4GB", "4cpu-8gb": "4xCPU-8GB"}
	exoscaleSizes     = map[string]string{"2cpu-4gb": "standard.medium", "4cpu-8gb": "standard.large"}
	// The disk that comes with each UpCloud plan.
	upcloudDisks = map[string]int{"2xCPU-4GB": 80, "4xCPU-8GB": 160}
)

const (
	// diskGB is the system disk where the provider does not size it by type.
	// The AWS and Google defaults, 8 and 10 GB, cannot hold a database.
	diskGB = 40
	// canonicalOwner is Canonical's AWS account, so no one else's AMI matches.
	canonicalOwner = "099720109477"
	// publicNet is who may reach the ports a cloud firewall opens.
	publicNet = "0.0.0.0/0"
)

// publicPorts are what a provider with a default-deny firewall must open: SSH
// for RaC itself, HTTP and HTTPS for the proxy. Application ports stay closed.
var publicPorts = []int{22, 80, 443}

// serverSpec is what differs in how adapters read the server block.
type serverSpec struct {
	name     string
	sizes    map[string]string
	typeHint string
	// location is the default; empty means the Recipe must choose, so that no
	// one gets a server in a region they did not pick.
	location string
	// usesImage allows the image attribute, which others would silently ignore.
	usesImage bool
}

func (s serverSpec) resolve(r model.Resource, in Inputs) (serverType, location string, err error) {
	if in.DeployKey == "" {
		return "", "", errors.New("no deploy key")
	}
	if r.Attrs["image"] != "" && !s.usesImage {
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
	location = r.Attrs["location"]
	if location == "" {
		location = s.location
	}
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

// rootCloudConfig makes root reachable with the deploy key on images that log
// in as "ubuntu" and refuse root. Everything RaC does on a host runs as root,
// on every provider, so the rest of the pipeline does not depend on the
// provider. Passwords stay off: root can log in with this key only.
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

// ubuntuSlug renders 24.04 as 24-04.
func ubuntuSlug(r model.Resource) string { return strings.ReplaceAll(r.Attrs["os.version"], ".", "-") }

func digitaloceanServer(r model.Resource, in Inputs) (Fragment, error) {
	size, region, err := serverSpec{name: "DigitalOcean", sizes: digitaloceanSizes, typeHint: "s-4vcpu-8gb"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	resources := map[string]map[string]any{
		"digitalocean_ssh_key.rac_deploy": {"name": "rac-" + in.Recipe, "public_key": in.DeployKey},
		"digitalocean_droplet.server": {
			"name":     in.Recipe,
			"size":     size,
			"region":   region,
			"image":    r.Attrs["os.name"] + "-" + ubuntuSlug(r) + "-x64",
			"ssh_keys": []string{ref("digitalocean_ssh_key.rac_deploy.id")},
			"ipv6":     true,
		},
	}
	ipv4 := ref("digitalocean_droplet.server.ipv4_address")
	return Fragment{
		Providers: map[string]Provider{"digitalocean": digitaloceanProvider},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("digitalocean_droplet.server.id")},
			"server.ipv4": {Value: ipv4},
			"server.ipv6": {Value: ref("digitalocean_droplet.server.ipv6_address")},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
		Env:     []string{"DIGITALOCEAN_TOKEN"},
	}, nil
}

func linodeServer(r model.Resource, in Inputs) (Fragment, error) {
	typ, region, err := serverSpec{name: "Linode", sizes: linodeSizes, typeHint: "g6-standard-4"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	resources := map[string]map[string]any{
		"linode_instance.server": {
			"label":           in.Recipe,
			"type":            typ,
			"region":          region,
			"image":           "linode/" + r.Attrs["os.name"] + r.Attrs["os.version"],
			"authorized_keys": []string{in.DeployKey},
			"booted":          true,
			"tags":            []string{"managed-by-rac"},
		},
	}
	ipv4 := ref("linode_instance.server.ip_address")
	return Fragment{
		Providers: map[string]Provider{"linode": linodeProvider},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("linode_instance.server.id")},
			"server.ipv4": {Value: ipv4},
			// Linode includes the prefix length; the other adapters do not.
			"server.ipv6": {Value: ref(`split("/", linode_instance.server.ipv6)[0]`)},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
		Env:     []string{"LINODE_TOKEN"},
	}, nil
}

// vultrFirewallConfig opens the proxy's ports in UFW. Vultr's own documents
// disagree on whether its images enable UFW; these rules are harmless if not.
const vultrFirewallConfig = `#cloud-config
runcmd:
  - [sh, -c, "command -v ufw >/dev/null && ufw allow 80/tcp && ufw allow 443/tcp || true"]
`

func vultrServer(r model.Resource, in Inputs) (Fragment, error) {
	plan, region, err := serverSpec{name: "Vultr", sizes: vultrSizes, typeHint: "vc2-4c-8gb"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	resources := map[string]map[string]any{
		"vultr_ssh_key.rac_deploy": {"name": "rac-" + in.Recipe, "ssh_key": in.DeployKey},
		"vultr_instance.server": {
			"label":            in.Recipe,
			"hostname":         in.Recipe,
			"plan":             plan,
			"region":           region,
			"os_id":            ref("data.vultr_os.ubuntu.id"),
			"ssh_key_ids":      []string{ref("vultr_ssh_key.rac_deploy.id")},
			"enable_ipv6":      true,
			"backups":          "disabled",
			"activation_email": false,
			"user_data":        vultrFirewallConfig,
			"tags":             []string{"managed-by-rac"},
		},
	}
	ipv4 := ref("vultr_instance.server.main_ip")
	return Fragment{
		Providers: map[string]Provider{"vultr": vultrProvider},
		Data: map[string]map[string]any{
			"vultr_os.ubuntu": {"filter": map[string]any{"name": "name", "values": []string{"Ubuntu " + r.Attrs["os.version"] + " LTS x64"}}},
		},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("vultr_instance.server.id")},
			"server.ipv4": {Value: ipv4},
			"server.ipv6": {Value: ref("vultr_instance.server.v6_main_ip")},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
		Env:     []string{"VULTR_API_KEY"},
	}, nil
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

// contaboServer needs type and image from the Recipe: Contabo's products are
// not sized by a stable name, and its provider finds images by ID only.
// Removing the server cancels a monthly contract at Contabo.
func contaboServer(r model.Resource, in Inputs) (Fragment, error) {
	product, region, err := serverSpec{name: "Contabo", typeHint: "V45", usesImage: true}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	if r.Attrs["image"] == "" {
		return Fragment{}, errors.New(`the Contabo adapter needs image, the ID of its Ubuntu image; list them with "cntb get images"`)
	}
	resources := map[string]map[string]any{
		"contabo_secret.rac_deploy": {"name": "rac-" + in.Recipe, "type": "ssh", "value": in.DeployKey},
		"contabo_instance.server": {
			"display_name": in.Recipe,
			"product_id":   product,
			"region":       region,
			"image_id":     r.Attrs["image"],
			"period":       1,
			"default_user": "root",
			"ssh_keys":     []string{ref("tonumber(contabo_secret.rac_deploy.id)")},
		},
	}
	ipv4 := ref("contabo_instance.server.ip_config[0].v4[0].ip")
	return Fragment{
		Providers: map[string]Provider{"contabo": contaboProvider},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("contabo_instance.server.id")},
			"server.ipv4": {Value: ipv4},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
		Env:     []string{"CNTB_OAUTH2_CLIENT_ID", "CNTB_OAUTH2_CLIENT_SECRET", "CNTB_OAUTH2_USER", "CNTB_OAUTH2_PASS"},
	}, nil
}

// upcloudServer leaves credentials to the provider, which takes either a token
// or a username and password; a missing one stops at plan.
func upcloudServer(r model.Resource, in Inputs) (Fragment, error) {
	plan, zone, err := serverSpec{name: "UpCloud", sizes: upcloudSizes, typeHint: "4xCPU-8GB"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	template := map[string]any{"storage": "Ubuntu Server " + r.Attrs["os.version"] + " LTS (Noble Numbat)"}
	disk, ok := upcloudDisks[plan]
	if !ok {
		disk = diskGB
	}
	template["size"] = disk
	resources := map[string]map[string]any{
		"upcloud_server.server": {
			"hostname":          in.Recipe,
			"plan":              plan,
			"zone":              zone,
			"metadata":          true, // cloud-init templates require it
			"template":          template,
			"network_interface": []map[string]any{{"type": "public"}},
			"login":             map[string]any{"user": "root", "keys": []string{in.DeployKey}, "create_password": false},
			"user_data":         rootCloudConfig(in.DeployKey),
			"labels":            map[string]string{"managed-by": "rac", "rac-recipe": in.Recipe},
		},
	}
	ipv4 := ref("upcloud_server.server.network_interface[0].ip_address")
	return Fragment{
		Providers: map[string]Provider{"upcloud": upcloudProvider},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("upcloud_server.server.id")},
			"server.ipv4": {Value: ipv4},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
	}, nil
}

func exoscaleServer(r model.Resource, in Inputs) (Fragment, error) {
	typ, zone, err := serverSpec{name: "Exoscale", sizes: exoscaleSizes, typeHint: "standard.large"}.resolve(r, in)
	if err != nil {
		return Fragment{}, err
	}
	name := "rac-" + in.Recipe
	resources := map[string]map[string]any{
		"exoscale_ssh_key.rac_deploy":    {"name": name, "public_key": in.DeployKey},
		"exoscale_security_group.server": {"name": name},
		"exoscale_compute_instance.server": {
			"name":               in.Recipe,
			"zone":               zone,
			"type":               typ,
			"disk_size":          diskGB,
			"template_id":        ref("data.exoscale_template.ubuntu.id"),
			"ssh_keys":           []string{ref("exoscale_ssh_key.rac_deploy.name")},
			"security_group_ids": []string{ref("exoscale_security_group.server.id")},
			"user_data":          rootCloudConfig(in.DeployKey),
			"labels":             map[string]string{"managed-by": "rac", "rac-recipe": in.Recipe},
			// Exoscale refreshes templates under new IDs; that must not replace
			// a running server.
			"lifecycle": map[string]any{"ignore_changes": []string{"template_id"}},
		},
	}
	for _, p := range publicPorts {
		resources[fmt.Sprintf("exoscale_security_group_rule.port_%d", p)] = map[string]any{
			"security_group_id": ref("exoscale_security_group.server.id"),
			"type":              "INGRESS",
			"protocol":          "TCP",
			"cidr":              publicNet,
			"start_port":        p,
			"end_port":          p,
		}
	}
	ipv4 := ref("exoscale_compute_instance.server.public_ip_address")
	return Fragment{
		Providers: map[string]Provider{"exoscale": exoscaleProvider},
		Data: map[string]map[string]any{
			"exoscale_template.ubuntu": {"zone": zone, "name": "Linux Ubuntu " + r.Attrs["os.version"] + " LTS 64-bit"},
		},
		Resources: resources,
		Outputs: map[string]Output{
			"server.id":   {Value: ref("exoscale_compute_instance.server.id")},
			"server.ipv4": {Value: ipv4},
		},
		Exports: map[string]string{"server.ipv4": ipv4},
		Owners:  owned(r.ID, resources),
		Env:     []string{"EXOSCALE_API_KEY", "EXOSCALE_API_SECRET"},
	}, nil
}

package adapter

// Registry is an ordered set of adapter manifests. When more than one adapter
// accepts a requirement, the first registered wins, so resolution is
// deterministic.
type Registry struct {
	manifests []Manifest
}

// NewRegistry returns a registry holding ms in priority order.
func NewRegistry(ms ...Manifest) *Registry {
	return &Registry{manifests: append([]Manifest(nil), ms...)}
}

// Get returns the adapter with the given name.
func (r *Registry) Get(name string) (Manifest, bool) {
	for _, m := range r.manifests {
		if m.Name == name {
			return m, true
		}
	}
	return Manifest{}, false
}

// Providing returns the adapters that provide capability c, in priority order.
func (r *Registry) Providing(c Capability) []Manifest {
	var out []Manifest
	for _, m := range r.manifests {
		if m.Provides == c.String() {
			out = append(out, m)
		}
	}
	return out
}

var (
	ubuntu2404 = []OS{{Name: "ubuntu", Version: "24.04"}}
	infra      = func(provider string) []BackendSupport {
		return []BackendSupport{
			{Name: "opentofu", MinVersion: "1.8", Provider: provider},
			{Name: "terraform", MinVersion: "1.5", Provider: provider},
		}
	}
	ansible = []BackendSupport{{Name: "ansible", MinVersion: "2.16"}}
)

// server is the manifest of an adapter that creates one Ubuntu server.
func server(name, provider string, outputs ...string) Manifest {
	return Manifest{
		Name: name + "-server", Version: "0.1.0", Provides: "compute.server/" + name,
		Backends: infra(provider), OS: ubuntu2404, Outputs: outputs,
	}
}

// Builtin returns the adapters compiled into this release (the v0.3 scope).
func Builtin() *Registry {
	return NewRegistry(
		Manifest{
			Name: "hetzner-server", Version: "0.1.0", Provides: "compute.server/hetzner",
			Backends: infra("hetznercloud/hcloud"), OS: ubuntu2404,
			Outputs: []string{"id", "ipv4", "ipv6"},
		},
		server("digitalocean", "digitalocean/digitalocean", "id", "ipv4", "ipv6"),
		server("linode", "linode/linode", "id", "ipv4", "ipv6"),
		server("vultr", "vultr/vultr", "id", "ipv4", "ipv6"),
		server("gcp", "hashicorp/google", "id", "ipv4"),
		server("aws", "hashicorp/aws", "id", "ipv4"),
		server("contabo", "contabo/contabo", "id", "ipv4"),
		server("upcloud", "UpCloudLtd/upcloud", "id", "ipv4"),
		server("exoscale", "exoscale/exoscale", "id", "ipv4"),
		Manifest{
			Name: "cloudflare-dns", Version: "0.1.0", Provides: "dns.record/cloudflare",
			Backends: infra("cloudflare/cloudflare"),
			Outputs:  []string{"fqdn"},
		},
		Manifest{
			Name: "certbot-cloudflare", Version: "0.1.0", Role: "certbot", Provides: "tls.certificate/cloudflare",
			Backends: ansible, OS: ubuntu2404,
			Outputs: []string{"cert_path", "key_path"},
		},
		Manifest{
			Name: "nginx-ubuntu", Version: "0.1.0", Role: "nginx", Provides: "proxy.nginx",
			Backends: ansible, OS: ubuntu2404,
			Options: map[string][]string{"source": {"distro"}},
			Outputs: []string{"upstream"},
		},
		Manifest{
			Name: "node-ubuntu", Version: "0.1.0", Role: "node", Provides: "runtime.node",
			Backends: ansible, OS: ubuntu2404, Versions: []string{"20", "22", "24"},
			Outputs: []string{"path"},
		},
		Manifest{
			Name: "docker-ubuntu", Version: "0.1.0", Role: "docker", Provides: "runtime.container",
			Backends: ansible, OS: ubuntu2404,
			Options: map[string][]string{"engine": {"docker"}},
			Outputs: []string{"socket"},
		},
		Manifest{
			Name: "postgresql-pgdg", Version: "0.1.0", Role: "postgresql", Provides: "datastore.postgresql",
			Backends: ansible, OS: ubuntu2404, Versions: []string{"16", "17", "18"},
			Extensions: []string{"pgvector"},
			Options:    map[string][]string{"role": {"primary"}},
			Outputs:    []string{"host", "port", "url"}, DataBearing: true,
			RequiresCredentials: true,
		},
		Manifest{
			Name: "redis-ubuntu", Version: "0.1.0", Role: "redis", Provides: "datastore.redis",
			Backends: ansible, OS: ubuntu2404, Versions: []string{"7", "8"},
			Options: map[string][]string{"role": {"cache", "queue"}},
			Outputs: []string{"host", "port", "url"}, DataBearing: true,
		},
		Manifest{
			Name: "app-systemd", Version: "0.1.0", Role: "app", Provides: "app.processes",
			Backends: ansible, OS: ubuntu2404,
			Options: map[string][]string{"source": {"repository"}, "runtime": {"node", "none"}},
			Outputs: []string{"release_id"},
		},
		Manifest{
			Name: "app-container", Version: "0.1.0", Role: "app", Provides: "app.processes",
			Backends: ansible, OS: ubuntu2404,
			Options: map[string][]string{"source": {"image"}, "runtime": {"container"}},
			Outputs: []string{"release_id"},
		},
	)
}

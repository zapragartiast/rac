package resolve

import (
	"github.com/hashicorp/hcl/v2"

	"radiant/rac/adapter"
	"radiant/rac/recipe"
)

// need is one requirement derived from a Recipe block.
type need struct {
	// source names the block in messages, such as `datastore "postgresql"`.
	source string
	// ref is how other blocks refer to it, such as "datastore.postgresql".
	ref string
	rng hcl.Range
	req adapter.Requirement
}

// requirements maps each Recipe block to a tool-neutral requirement. A Recipe
// never names a backend; it names capabilities and provider choices.
func requirements(r *recipe.Recipe) []need {
	var os *adapter.OS
	if r.Server != nil {
		os = &adapter.OS{Name: r.Server.OS.Name, Version: r.Server.OS.Version}
	}
	var needs []need

	if r.Server != nil {
		needs = append(needs, need{
			source: "server", ref: "server", rng: r.Server.DefRange,
			req: adapter.Requirement{
				Capability: adapter.Capability{Kind: "compute", Name: "server", Provider: r.Server.Provider},
				OS:         os,
			},
		})
	}
	if d := r.Domain; d != nil {
		needs = append(needs, need{
			source: "domain", ref: "domain", rng: d.DefRange,
			req: adapter.Requirement{Capability: adapter.Capability{Kind: "dns", Name: "record", Provider: d.Provider}},
		})
		if d.TLS != nil && *d.TLS {
			needs = append(needs, need{
				source: "domain tls", ref: "tls", rng: d.DefRange,
				req: adapter.Requirement{
					Capability: adapter.Capability{Kind: "tls", Name: "certificate", Provider: d.Provider},
					OS:         os,
				},
			})
		}
	}
	if p := r.Proxy; p != nil {
		needs = append(needs, need{
			source: `proxy "` + p.Label + `"`, ref: "proxy." + p.Label, rng: p.DefRange,
			req: adapter.Requirement{
				Capability: adapter.Capability{Kind: "proxy", Name: p.Label},
				Options:    options("source", p.Source),
				OS:         os,
			},
		})
	}
	if rt := r.Runtime; rt != nil {
		engine := rt.Engine
		if rt.Label == "container" && engine == "" {
			engine = "docker"
		}
		needs = append(needs, need{
			source: `runtime "` + rt.Label + `"`, ref: "runtime." + rt.Label, rng: rt.DefRange,
			req: adapter.Requirement{
				Capability: adapter.Capability{Kind: "runtime", Name: rt.Label},
				Version:    rt.Version,
				Options:    options("engine", engine),
				OS:         os,
			},
		})
	}
	for _, d := range r.Datastores {
		needs = append(needs, need{
			source: `datastore "` + d.Label + `"`, ref: "datastore." + d.Label, rng: d.DefRange,
			req: adapter.Requirement{
				Capability:     adapter.Capability{Kind: "datastore", Name: d.Label},
				Version:        d.Version,
				HasCredentials: recipe.IsSet(d.Credentials),
				Extensions:     d.Extensions,
				Options:        options("role", d.Role),
				OS:             os,
			},
		})
	}
	if a := r.Application; a != nil {
		source := "repository"
		if a.Image != "" {
			source = "image"
		}
		opts := options("source", source)
		if r.Runtime != nil {
			opts["runtime"] = r.Runtime.Label
		}
		needs = append(needs, need{
			source: `application "` + a.Name + `"`, ref: "app", rng: a.DefRange,
			req: adapter.Requirement{
				Capability: adapter.Capability{Kind: "app", Name: "processes"},
				Options:    opts,
				OS:         os,
			},
		})
	}
	return needs
}

// options builds an option map, leaving out an unset value so that an
// adapter's restriction applies only to attributes the Recipe wrote.
func options(key, value string) map[string]string {
	m := map[string]string{}
	if value != "" {
		m[key] = value
	}
	return m
}

// Package model builds the desired model of a deployment: the Recipe and its
// resolution flattened into resources with normalized attributes. The planner
// diffs two models, and the state store keeps the last applied one.
//
// The model holds secret references, never secret values.
package model

import (
	"encoding/json"
	"slices"
	"strconv"

	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

// Kind is the role of a resource in the model.
type Kind string

// Resource kinds. Most mirror the ingredient kinds of the Recipe language;
// processes and schedules belong to the application.
const (
	KindServer    Kind = "server"
	KindDomain    Kind = "domain"
	KindTLS       Kind = "tls"
	KindProxy     Kind = "proxy"
	KindRuntime   Kind = "runtime"
	KindDatastore Kind = "datastore"
	KindApp       Kind = "app"
	KindProcess   Kind = "process"
	KindSchedule  Kind = "schedule"
)

// Resource is one thing a backend creates or configures.
type Resource struct {
	// ID is stable across Recipe versions, such as "datastore.postgresql".
	ID      string `json:"id"`
	Kind    Kind   `json:"kind"`
	Adapter string `json:"adapter"`
	Backend string `json:"backend"`
	// DataBearing is true when replacing or removing the resource loses data.
	// A server inherits it from anything placed on it.
	DataBearing bool `json:"data_bearing"`
	// Attrs are normalized attribute values; lists are JSON-encoded. Empty
	// values are left out.
	Attrs map[string]string `json:"attrs"`
}

// Model is the desired state of one deployment.
type Model struct {
	Recipe    string     `json:"recipe"`
	Version   string     `json:"version"`
	Resources []Resource `json:"resources"`
	// Checks are the explicit checks of the Recipe's evaluate block. They
	// judge the deployment and change nothing, so they are not resources.
	Checks []HTTPCheck `json:"checks,omitempty"`
}

// HTTPCheck requests a path on the application and expects a status code.
type HTTPCheck struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Expect int    `json:"expect"`
}

// Get returns the resource with the given ID.
func (m *Model) Get(id string) (Resource, bool) {
	for _, r := range m.Resources {
		if r.ID == id {
			return r, true
		}
	}
	return Resource{}, false
}

// Build flattens a Recipe and its resolution into a model. src is the Recipe
// source; expressions are recorded as written, so secret() stays a reference.
func Build(r *recipe.Recipe, src []byte, res *resolve.Result) Model {
	bind := map[string]resolve.Binding{}
	for _, b := range res.Bindings {
		bind[b.Source] = b
	}
	m := Model{Recipe: r.Name, Version: r.Version}
	add := func(id string, kind Kind, block string, kv ...string) {
		b := bind[block]
		m.Resources = append(m.Resources, Resource{
			ID: id, Kind: kind, Adapter: b.Adapter.Name, Backend: b.Backend,
			DataBearing: b.Adapter.DataBearing, Attrs: attrs(kv...),
		})
	}

	if s := r.Server; s != nil {
		add("server", KindServer, "server",
			"provider", s.Provider, "size", s.Size, "type", s.Type, "location", s.Location, "image", s.Image,
			"os.name", s.OS.Name, "os.version", s.OS.Version)
	}
	if d := r.Domain; d != nil {
		add("domain", KindDomain, "domain", "provider", d.Provider, "hostname", d.Hostname, "zone", d.EffectiveZone())
		if d.TLS != nil && *d.TLS {
			add("tls", KindTLS, "domain tls", "provider", d.Provider, "hostname", d.Hostname)
		}
	}
	if p := r.Proxy; p != nil {
		add("proxy."+p.Label, KindProxy, `proxy "`+p.Label+`"`, "source", p.Source)
	}
	if rt := r.Runtime; rt != nil {
		block := `runtime "` + rt.Label + `"`
		add("runtime."+rt.Label, KindRuntime, block, "version", bind[block].Resolved, "engine", rt.Engine)
	}
	for _, d := range r.Datastores {
		block := `datastore "` + d.Label + `"`
		ext := slices.Clone(d.Extensions)
		slices.Sort(ext)
		add("datastore."+d.Label, KindDatastore, block,
			"version", bind[block].Resolved, "role", d.Role, "extensions", list(ext),
			"credentials", recipe.ExprSource(d.Credentials, src))
	}
	if a := r.Application; a != nil {
		addApplication(&m, a, src, bind[`application "`+a.Name+`"`])
	}

	if r.Evaluate != nil {
		for _, c := range r.Evaluate.HTTP {
			m.Checks = append(m.Checks, HTTPCheck{Name: c.Name, Path: c.Path, Expect: c.Expect})
		}
	}

	// Single-server topology: everything runs on the server, so replacing the
	// server loses whatever data lives on it.
	for i := range m.Resources {
		if m.Resources[i].Kind == KindServer {
			for _, other := range m.Resources {
				if other.DataBearing && other.Kind != KindServer {
					m.Resources[i].DataBearing = true
				}
			}
		}
	}
	return m
}

func addApplication(m *Model, a *recipe.Application, src []byte, b resolve.Binding) {
	kv := []string{"name", a.Name, "repository", a.Repository, "ref", a.Ref, "image", a.Image, "cuisine", a.Cuisine}
	if a.Build != nil {
		kv = append(kv, "build.toolchain", a.Build.Toolchain, "build.commands", list(a.Build.Commands))
	}
	if a.Release != nil {
		kv = append(kv, "release.commands", list(a.Release.Commands))
	}
	env := a.EnvironmentSource(src)
	names := make([]string, 0, len(env))
	for n := range env {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		kv = append(kv, "env."+n, env[n])
	}
	res := func(id string, kind Kind, kv ...string) Resource {
		return Resource{ID: id, Kind: kind, Adapter: b.Adapter.Name, Backend: b.Backend, Attrs: attrs(kv...)}
	}
	m.Resources = append(m.Resources, res("app", KindApp, kv...))
	for _, p := range a.Processes {
		replicas := 1
		if p.Replicas != nil {
			replicas = *p.Replicas
		}
		port := ""
		if p.Port != nil {
			port = strconv.Itoa(*p.Port)
		}
		m.Resources = append(m.Resources, res("app.process."+p.Name, KindProcess,
			"command", p.Command, "port", port, "replicas", strconv.Itoa(replicas)))
	}
	for _, s := range a.Schedules {
		m.Resources = append(m.Resources, res("app.schedule."+s.Name, KindSchedule,
			"command", s.Command, "cron", s.Cron))
	}
}

// attrs builds an attribute map from key/value pairs, leaving out empty
// values so an omitted optional attribute and an empty one compare equal.
func attrs(kv ...string) map[string]string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i+1] != "" {
			m[kv[i]] = kv[i+1]
		}
	}
	return m
}

func list(xs []string) string {
	if len(xs) == 0 {
		return ""
	}
	b, err := json.Marshal(xs)
	if err != nil {
		panic(err) // a []string always marshals
	}
	return string(b)
}

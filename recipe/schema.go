// Package recipe parses and validates RaC Recipe (.rcp) files.
//
// A Recipe is the operational contract of one application. This package only
// reads and checks it: it never resolves adapters, contacts a network or runs
// a backend. Those steps belong to the resolver and the planner.
package recipe

import (
	"strings"

	"github.com/hashicorp/hcl/v2"
)

// File is the top level of a .rcp file.
type File struct {
	Recipe Recipe `hcl:"recipe,block"`
}

// Recipe is the versioned contract of one application.
type Recipe struct {
	Name      string    `hcl:"name,label"`
	NameRange hcl.Range `hcl:"name,label_range"`
	DefRange  hcl.Range `hcl:",def_range"`

	Version      string    `hcl:"version"`
	VersionRange hcl.Range `hcl:"version,attr_value_range"`

	Domain      *Domain      `hcl:"domain,block"`
	Server      *Server      `hcl:"server,block"`
	Clusters    []Labeled    `hcl:"cluster,block"`
	Proxy       *Proxy       `hcl:"proxy,block"`
	Runtime     *Runtime     `hcl:"runtime,block"`
	Datastores  []*Datastore `hcl:"datastore,block"`
	Services    []Labeled    `hcl:"service,block"`
	Uses        []Labeled    `hcl:"uses,block"`
	Outputs     []Labeled    `hcl:"output,block"`
	Observe     *Unlabeled   `hcl:"observe,block"`
	Application *Application `hcl:"application,block"`
	Evaluate    *Evaluate    `hcl:"evaluate,block"`
	Reconcile   *Reconcile   `hcl:"reconcile,block"`
}

// Domain is the name, DNS record and TLS of the application.
type Domain struct {
	DefRange hcl.Range `hcl:",def_range"`

	Hostname      string    `hcl:"hostname"`
	HostnameRange hcl.Range `hcl:"hostname,attr_value_range"`
	Provider      string    `hcl:"provider"`
	TLS           *bool     `hcl:"tls,optional"`
	// Zone is the DNS zone that holds Hostname. It defaults to the last two
	// labels of Hostname, which is wrong for zones such as example.co.uk.
	Zone      string    `hcl:"zone,optional"`
	ZoneRange hcl.Range `hcl:"zone,attr_value_range"`
}

// EffectiveZone returns Zone, or its default derived from Hostname.
func (d *Domain) EffectiveZone() string {
	if d.Zone != "" {
		return d.Zone
	}
	labels := strings.Split(d.Hostname, ".")
	if len(labels) < 2 {
		return d.Hostname
	}
	return strings.Join(labels[len(labels)-2:], ".")
}

// Server places the application on one virtual machine.
type Server struct {
	DefRange hcl.Range `hcl:",def_range"`

	Provider  string    `hcl:"provider"`
	Size      string    `hcl:"size,optional"`
	SizeRange hcl.Range `hcl:"size,attr_value_range"`
	// Type is a provider-specific instance type that overrides Size.
	Type      string    `hcl:"type,optional"`
	TypeRange hcl.Range `hcl:"type,attr_value_range"`
	// Location is a provider-specific location: an AWS region such as
	// "ap-southeast-1", or a Google Cloud zone such as "asia-southeast1-b".
	// No adapter has a default.
	Location      string    `hcl:"location,optional"`
	LocationRange hcl.Range `hcl:"location,attr_value_range"`
	// Image is a provider-specific image ID, for a provider that cannot find
	// an image from the os block. No adapter in this release takes one; AWS
	// and Google Cloud refuse it and use the os block.
	Image      string    `hcl:"image,optional"`
	ImageRange hcl.Range `hcl:"image,attr_value_range"`
	OS         OS        `hcl:"os,block"`
}

// OS is the operating system of a server.
type OS struct {
	Name         string    `hcl:"name"`
	Version      string    `hcl:"version"`
	VersionRange hcl.Range `hcl:"version,attr_value_range"`
}

// Proxy is the HTTP entry point that forwards requests to processes.
type Proxy struct {
	Label    string    `hcl:"label,label"`
	DefRange hcl.Range `hcl:",def_range"`

	// Source is where the proxy is installed from, such as "distro".
	Source string `hcl:"source,optional"`
}

// Runtime is what executes the application's code.
type Runtime struct {
	Label      string    `hcl:"label,label"`
	LabelRange hcl.Range `hcl:"label,label_range"`
	DefRange   hcl.Range `hcl:",def_range"`

	Version      string    `hcl:"version,optional"`
	VersionRange hcl.Range `hcl:"version,attr_value_range"`
	// Engine is the container engine, only for runtime "container".
	Engine      string    `hcl:"engine,optional"`
	EngineRange hcl.Range `hcl:"engine,attr_value_range"`
}

// Datastore is persistent state with a role.
type Datastore struct {
	Label      string    `hcl:"label,label"`
	LabelRange hcl.Range `hcl:"label,label_range"`
	DefRange   hcl.Range `hcl:",def_range"`

	Version      string    `hcl:"version"`
	VersionRange hcl.Range `hcl:"version,attr_value_range"`
	Role         string    `hcl:"role,optional"`
	RoleRange    hcl.Range `hcl:"role,attr_value_range"`
	Extensions   []string  `hcl:"extensions,optional"`
	// Credentials must be a secret() reference.
	Credentials hcl.Expression `hcl:"credentials,optional"`
}

// Application is the dish being served: the code, how it is built and
// released, and the processes that run it.
type Application struct {
	Name      string    `hcl:"name,label"`
	NameRange hcl.Range `hcl:"name,label_range"`
	DefRange  hcl.Range `hcl:",def_range"`

	Cuisine      string    `hcl:"cuisine,optional"`
	CuisineRange hcl.Range `hcl:"cuisine,attr_value_range"`

	Repository      string    `hcl:"repository,optional"`
	RepositoryRange hcl.Range `hcl:"repository,attr_value_range"`
	Ref             string    `hcl:"ref,optional"`
	RefRange        hcl.Range `hcl:"ref,attr_value_range"`
	Image           string    `hcl:"image,optional"`
	ImageRange      hcl.Range `hcl:"image,attr_value_range"`

	Build     *Build     `hcl:"build,block"`
	Release   *Release   `hcl:"release,block"`
	Processes []Process  `hcl:"process,block"`
	Schedules []Schedule `hcl:"schedule,block"`

	// Environment is an object whose values are literals, secret() calls or
	// references to other ingredients' outputs.
	Environment hcl.Expression `hcl:"environment,optional"`
}

// Build describes how the application is built.
type Build struct {
	DefRange hcl.Range `hcl:",def_range"`

	// Toolchain is a build-time tool such as "go@1.25"; nothing is installed
	// on the host as a runtime.
	Toolchain      string    `hcl:"toolchain,optional"`
	ToolchainRange hcl.Range `hcl:"toolchain,attr_value_range"`
	Commands       []string  `hcl:"commands,optional"`
}

// Release lists commands run once per release, such as migrations.
type Release struct {
	DefRange hcl.Range `hcl:",def_range"`

	Commands []string `hcl:"commands"`
}

// Process is one long-running process type of the application.
type Process struct {
	Name      string    `hcl:"name,label"`
	NameRange hcl.Range `hcl:"name,label_range"`
	DefRange  hcl.Range `hcl:",def_range"`

	Command       string    `hcl:"command"`
	Port          *int      `hcl:"port,optional"`
	PortRange     hcl.Range `hcl:"port,attr_value_range"`
	Replicas      *int      `hcl:"replicas,optional"`
	ReplicasRange hcl.Range `hcl:"replicas,attr_value_range"`
}

// Schedule is a command run on a cron schedule.
type Schedule struct {
	Name      string    `hcl:"name,label"`
	NameRange hcl.Range `hcl:"name,label_range"`
	DefRange  hcl.Range `hcl:",def_range"`

	Command   string    `hcl:"command"`
	Cron      string    `hcl:"cron"`
	CronRange hcl.Range `hcl:"cron,attr_value_range"`
}

// Evaluate holds explicit checks that only the application owner knows.
type Evaluate struct {
	HTTP []HTTPCheck `hcl:"http,block"`
}

// HTTPCheck requests a path on the application and expects a status code.
type HTTPCheck struct {
	Name      string    `hcl:"name,label"`
	NameRange hcl.Range `hcl:"name,label_range"`
	DefRange  hcl.Range `hcl:",def_range"`

	Path        string    `hcl:"path"`
	PathRange   hcl.Range `hcl:"path,attr_value_range"`
	Expect      int       `hcl:"expect"`
	ExpectRange hcl.Range `hcl:"expect,attr_value_range"`
}

// Reconcile is the reconcile policy of the Recipe.
type Reconcile struct {
	DefRange hcl.Range `hcl:",def_range"`

	Mode             string    `hcl:"mode"`
	ModeRange        hcl.Range `hcl:"mode,attr_value_range"`
	MaxAttempts      *int      `hcl:"max_attempts,optional"`
	MaxAttemptsRange hcl.Range `hcl:"max_attempts,attr_value_range"`
	Window           string    `hcl:"window,optional"`
	WindowRange      hcl.Range `hcl:"window,attr_value_range"`
}

// Labeled is a labeled block whose contents this version does not read. It
// exists so a feature planned for a later release is reported as unsupported
// rather than as an unknown block.
type Labeled struct {
	Label    string    `hcl:"label,label"`
	DefRange hcl.Range `hcl:",def_range"`
	Body     hcl.Body  `hcl:",remain"`
}

// Unlabeled is the unlabeled counterpart of Labeled.
type Unlabeled struct {
	DefRange hcl.Range `hcl:",def_range"`
	Body     hcl.Body  `hcl:",remain"`
}

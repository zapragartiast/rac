package recipe

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

var (
	// A Recipe name becomes "rac-<name>" on every provider, and the strictest of
	// them, Google Cloud, allows 63 characters ending in a letter or digit.
	nameRe     = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,57}[a-z0-9])?$`)
	labelRe    = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	semverRe   = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	hostnameRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)
	sizeRe     = regexp.MustCompile(`^\d+cpu-\d+gb$`)
	toolRe     = regexp.MustCompile(`^[a-z][a-z0-9_-]*@[0-9][0-9A-Za-z.+-]*$`)
	pathRe     = regexp.MustCompile(`^/[\x21-\x7e]*$`)
	// AWS uses regions such as "ap-southeast-1", Google Cloud zones such as
	// "europe-west3-a"; other providers differ in case.
	locationRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)
	serverTypeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	osImageRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]*$`)
	// Git runs a program for some URLs (ext::) and takes an argument that starts
	// with '-' as an option, including for a host (ssh://-oProxyCommand=...). So
	// only the shapes below pass, and no shape holds a password or a token.
	repositoryHTTPSRe = regexp.MustCompile(`^https://[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]+)?(/[A-Za-z0-9._~+-]+)+/?$`)
	repositorySSHRe   = regexp.MustCompile(`^ssh://([A-Za-z0-9][A-Za-z0-9._-]*@)?[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]+)?(/[A-Za-z0-9._~+-]+)+/?$`)
	repositorySCPRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*@[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?:[A-Za-z0-9._~/+][A-Za-z0-9._~/+-]*$`)
	gitRefRe          = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)
	// imageRe follows the reference grammar of container registries.
	imageRe = regexp.MustCompile(`^[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*(:[0-9]+)?(/[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*)*(:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?(@sha256:[a-f0-9]{64})?$`)
)

const (
	// maxAppName keeps the system user "rac-<name>" within Linux's 32 characters.
	maxAppName = 28
	// maxProcessName keeps a systemd unit name well within its 255 characters.
	maxProcessName = 64
	// maxReplicas is more than a server can run; a larger number is a mistake.
	maxReplicas = 256
	// maxHostname is the longest name DNS can hold.
	maxHostname = 253
)

// reservedAppNames cannot become a PostgreSQL role and database, which is what
// an application label turns into, along with anything starting with pg_.
var reservedAppNames = map[string]bool{
	"postgres": true, "template0": true, "template1": true, "public": true, "none": true,
}

// floatingVersions are rejected everywhere a version is expected: the exact
// version must come from the lock, never from whatever is newest today.
var floatingVersions = map[string]bool{
	"latest": true, "stable": true, "current": true, "*": true, "x": true,
}

var (
	versionedRuntimes = map[string]bool{"node": true, "python": true, "php": true, "ruby": true, "jvm": true}
	unversioned       = map[string]bool{"none": true, "container": true}
	containerEngines  = map[string]bool{"docker": true, "podman": true}
	datastoreRoles    = map[string]bool{"primary": true, "cache": true, "queue": true}
	reconcileModes    = map[string]bool{"report": true, "safe": true, "full": true}
)

// Validate checks a decoded Recipe against the rules of the Recipe language
// and against what this release of RaC supports. It never touches a network.
func Validate(r *Recipe) hcl.Diagnostics {
	var diags hcl.Diagnostics

	if !nameRe.MatchString(r.Name) {
		diags = append(diags, errorAt(r.NameRange, "Invalid Recipe name",
			"%q must be at most 59 lowercase letters, digits and '-', starting with a letter and ending with a letter or digit.", r.Name))
	}
	if !semverRe.MatchString(r.Version) {
		diags = append(diags, errorAt(r.VersionRange, "Invalid Recipe version",
			"%q is not a semantic version. A Recipe's own version is exact, such as \"1.0.0\".", r.Version))
	}

	if r.Domain != nil {
		diags = append(diags, validateDomain(r.Domain)...)
	}
	if r.Server != nil {
		diags = append(diags, validateServer(r.Server)...)
	}
	if r.Runtime != nil {
		diags = append(diags, validateRuntime(r.Runtime)...)
	}
	diags = append(diags, validateDatastores(r.Datastores)...)
	if r.Application != nil {
		diags = append(diags, validateApplication(r.Application, r)...)
	}
	if r.Evaluate != nil {
		diags = append(diags, validateEvaluate(r.Evaluate)...)
	}
	if r.Reconcile != nil {
		diags = append(diags, validateReconcile(r.Reconcile)...)
	}

	diags = append(diags, validateShape(r)...)
	diags = append(diags, checkSupport(r)...)
	return diags
}

// validateShape checks how the blocks fit together.
func validateShape(r *Recipe) hcl.Diagnostics {
	var diags hcl.Diagnostics
	if r.Server == nil && len(r.Clusters) == 0 {
		diags = append(diags, errorAt(r.DefRange, "Missing placement",
			"A Recipe must place its application with a server block."))
	}
	if r.Application != nil && r.Runtime == nil {
		diags = append(diags, errorAt(r.Application.DefRange, "Missing runtime",
			"An application needs a runtime block, such as runtime \"node\", runtime \"none\" or runtime \"container\"."))
	}
	if r.Proxy != nil && r.Application != nil {
		if web := findProcess(r.Application, "web"); web == nil || web.Port == nil {
			diags = append(diags, errorAt(r.Proxy.DefRange, "Proxy has no upstream",
				"A proxy forwards requests to the application's web process, so the application needs a process \"web\" with a port."))
		}
	}
	if r.Evaluate != nil && len(r.Evaluate.HTTP) > 0 && r.Proxy == nil {
		// Without a proxy, a check asks the web process from the host. With no
		// port to ask, it could only fail after everything was deployed.
		var web *Process
		if r.Application != nil {
			web = findProcess(r.Application, "web")
		}
		if web == nil || web.Port == nil {
			diags = append(diags, errorAt(r.Evaluate.HTTP[0].DefRange, "Nothing to request",
				"An http check goes through the proxy or to the web process, so this Recipe needs a proxy block or a process \"web\" with a port."))
		}
	}
	return diags
}

func validateDomain(d *Domain) hcl.Diagnostics {
	if !hostnameRe.MatchString(d.Hostname) || len(d.Hostname) > maxHostname {
		return hcl.Diagnostics{errorAt(d.HostnameRange, "Invalid hostname",
			"%q is not a fully qualified lowercase hostname, such as \"app.example.com\".", d.Hostname)}
	}
	if d.Zone != "" {
		if !hostnameRe.MatchString(d.Zone) {
			return hcl.Diagnostics{errorAt(d.ZoneRange, "Invalid zone",
				"%q is not a DNS zone name, such as \"example.com\".", d.Zone)}
		}
		if d.Hostname != d.Zone && !strings.HasSuffix(d.Hostname, "."+d.Zone) {
			return hcl.Diagnostics{errorAt(d.ZoneRange, "Hostname outside zone",
				"%q is not inside zone %q.", d.Hostname, d.Zone)}
		}
	}
	return nil
}

func validateServer(s *Server) hcl.Diagnostics {
	var diags hcl.Diagnostics
	switch {
	case s.Size == "" && s.Type == "":
		diags = append(diags, errorAt(s.DefRange, "Missing server size",
			"Set size, such as \"4cpu-8gb\", or a provider-specific type."))
	case s.Size != "" && !sizeRe.MatchString(s.Size):
		diags = append(diags, errorAt(s.SizeRange, "Invalid server size",
			"%q is not an abstract size. Use \"<n>cpu-<n>gb\", such as \"4cpu-8gb\", or set a provider-specific type.", s.Size))
	}
	if s.Type != "" && !serverTypeRe.MatchString(s.Type) {
		diags = append(diags, errorAt(s.TypeRange, "Invalid server type",
			"%q is not a provider instance type, such as \"t3.medium\" on AWS or \"e2-standard-4\" on Google Cloud.", s.Type))
	}
	if s.Location != "" && !locationRe.MatchString(s.Location) {
		diags = append(diags, errorAt(s.LocationRange, "Invalid location",
			"%q is not a location name, such as \"ap-southeast-1\" or \"asia-southeast1-b\".", s.Location))
	}
	if s.Image != "" && !osImageRe.MatchString(s.Image) {
		diags = append(diags, errorAt(s.ImageRange, "Invalid server image",
			"%q is not a provider image ID.", s.Image))
	}
	diags = append(diags, checkVersion(s.OS.Version, s.OS.VersionRange, "os version")...)
	return diags
}

func validateRuntime(rt *Runtime) hcl.Diagnostics {
	var diags hcl.Diagnostics
	switch {
	case versionedRuntimes[rt.Label]:
		if rt.Version == "" {
			diags = append(diags, errorAt(rt.DefRange, "Missing runtime version",
				"runtime %q needs a version constraint, such as version = \"22\".", rt.Label))
		} else {
			diags = append(diags, checkVersion(rt.Version, rt.VersionRange, "runtime version")...)
		}
	case unversioned[rt.Label]:
		if rt.Version != "" {
			diags = append(diags, errorAt(rt.VersionRange, "Unexpected runtime version",
				"runtime %q installs no language runtime on the host, so it takes no version.", rt.Label))
		}
	default:
		diags = append(diags, errorAt(rt.LabelRange, "Unknown runtime",
			"%q is not a runtime. Use node, python, php, ruby, jvm, none or container.", rt.Label))
	}

	if rt.Engine != "" {
		switch {
		case rt.Label != "container":
			diags = append(diags, errorAt(rt.EngineRange, "Unexpected engine",
				"engine applies only to runtime \"container\"."))
		case !containerEngines[rt.Engine]:
			diags = append(diags, errorAt(rt.EngineRange, "Unknown container engine",
				"%q is not a container engine. Use docker or podman.", rt.Engine))
		}
	}
	return diags
}

func validateDatastores(ds []*Datastore) hcl.Diagnostics {
	var diags hcl.Diagnostics
	seen := map[string]bool{}
	for _, d := range ds {
		if seen[d.Label] {
			diags = append(diags, errorAt(d.LabelRange, "Duplicate datastore",
				"datastore %q is declared more than once.", d.Label))
		}
		seen[d.Label] = true

		diags = append(diags, checkVersion(d.Version, d.VersionRange, "datastore version")...)
		if d.Role != "" && !datastoreRoles[d.Role] {
			diags = append(diags, errorAt(d.RoleRange, "Invalid datastore role",
				"%q is not a datastore role. Use primary, cache or queue.", d.Role))
		}
		if isSet(d.Credentials) {
			if call, ok := d.Credentials.(*hclsyntax.FunctionCallExpr); ok && call.Name == "secret" {
				diags = append(diags, checkFunctionCalls(call)...)
			} else {
				diags = append(diags, errorAt(d.Credentials.Range(), "Literal secret in Recipe",
					"credentials must be a secret(\"<path>\") reference, never a literal value."))
			}
		}
	}
	return diags
}

func validateApplication(a *Application, r *Recipe) hcl.Diagnostics {
	diags := validateAppName(a)

	switch {
	case a.Repository != "" && a.Image != "":
		diags = append(diags, errorAt(a.ImageRange, "Conflicting application source",
			"Set either repository and ref, or image, not both."))
	case a.Repository == "" && a.Image == "":
		diags = append(diags, errorAt(a.DefRange, "Missing application source",
			"Set repository and ref to build from source, or image to run a prebuilt container image."))
	case a.Repository != "" && a.Ref == "":
		diags = append(diags, errorAt(a.RepositoryRange, "Missing ref",
			"An application built from a repository needs a ref, such as a branch, tag or commit."))
	}
	if a.Ref != "" && a.Repository == "" {
		diags = append(diags, errorAt(a.RefRange, "Unexpected ref", "ref applies only together with repository."))
	}
	if a.Repository != "" && !validRepository(a.Repository) {
		// The value stays out of the message: it may hold a token.
		diags = append(diags, errorAt(a.RepositoryRange, "Invalid repository",
			"Use https://host/path, ssh://host/path or user@host:path, with no password or token. Fetch a private repository over SSH."))
	}
	if a.Ref != "" && (!gitRefRe.MatchString(a.Ref) || strings.Contains(a.Ref, "..")) {
		diags = append(diags, errorAt(a.RefRange, "Invalid ref",
			"%q is not a branch, tag or commit. It starts with a letter or digit and holds letters, digits, '.', '_', '/' and '-'.", a.Ref))
	}

	if a.Image != "" {
		diags = append(diags, checkImage(a.Image, a.ImageRange)...)
		if a.Build != nil {
			diags = append(diags, errorAt(a.Build.DefRange, "Unexpected build",
				"An application that runs an image is built elsewhere, so it takes no build block."))
		}
	}
	if r.Runtime != nil {
		if r.Runtime.Label == "container" && a.Image == "" && a.Repository != "" {
			diags = append(diags, errorAt(a.RepositoryRange, "Container runtime needs an image",
				"runtime \"container\" runs a prebuilt image. Set image instead of repository."))
		}
		if a.Image != "" && r.Runtime.Label != "container" {
			diags = append(diags, errorAt(a.ImageRange, "Image needs the container runtime",
				"An application with image needs runtime \"container\", not runtime %q.", r.Runtime.Label))
		}
	}

	if a.Build != nil && a.Build.Toolchain != "" && !toolRe.MatchString(a.Build.Toolchain) {
		diags = append(diags, errorAt(a.Build.ToolchainRange, "Invalid toolchain",
			"%q is not a toolchain. Use \"<name>@<version>\", such as \"go@1.25\".", a.Build.Toolchain))
	}
	if a.Build != nil && hasEmptyCommand(a.Build.Commands) {
		diags = append(diags, errorAt(a.Build.DefRange, "Empty command", "build has an empty command."))
	}
	if a.Release != nil && hasEmptyCommand(a.Release.Commands) {
		diags = append(diags, errorAt(a.Release.DefRange, "Empty command", "release has an empty command."))
	}

	if len(a.Processes) == 0 && a.Cuisine == "" {
		diags = append(diags, errorAt(a.DefRange, "No processes",
			"An application needs at least one process block, such as process \"web\"."))
	}
	diags = append(diags, validateProcesses(a.Processes)...)
	diags = append(diags, validateSchedules(a.Schedules)...)
	diags = append(diags, validateEnvironment(a.Environment, r)...)
	return diags
}

// validateAppName guards a label that becomes a directory, a system user, a
// systemd unit, a PostgreSQL role and a database.
func validateAppName(a *Application) hcl.Diagnostics {
	if !labelRe.MatchString(a.Name) || len(a.Name) > maxAppName {
		return hcl.Diagnostics{errorAt(a.NameRange, "Invalid application name",
			"%q must be at most %d lowercase letters, digits, '_' and '-', starting with a letter.", a.Name, maxAppName)}
	}
	sql := strings.ReplaceAll(a.Name, "-", "_")
	if reservedAppNames[sql] || strings.HasPrefix(sql, "pg_") {
		return hcl.Diagnostics{errorAt(a.NameRange, "Reserved application name",
			"%q cannot name a PostgreSQL role and database. Choose another name.", a.Name)}
	}
	return nil
}

func validRepository(s string) bool {
	return repositoryHTTPSRe.MatchString(s) || repositorySSHRe.MatchString(s) || repositorySCPRe.MatchString(s)
}

func hasEmptyCommand(commands []string) bool {
	return slices.ContainsFunc(commands, func(c string) bool { return strings.TrimSpace(c) == "" })
}

func validateProcesses(ps []Process) hcl.Diagnostics {
	var diags hcl.Diagnostics
	seen := map[string]bool{}
	for _, p := range ps {
		if !labelRe.MatchString(p.Name) || len(p.Name) > maxProcessName {
			diags = append(diags, errorAt(p.NameRange, "Invalid process name",
				"%q must be at most %d lowercase letters, digits, '_' and '-', starting with a letter.", p.Name, maxProcessName))
		}
		if seen[p.Name] {
			diags = append(diags, errorAt(p.NameRange, "Duplicate process", "process %q is declared more than once.", p.Name))
		}
		seen[p.Name] = true
		if strings.TrimSpace(p.Command) == "" {
			diags = append(diags, errorAt(p.DefRange, "Empty command", "process %q needs a command.", p.Name))
		}
		if p.Port != nil && (*p.Port < 1 || *p.Port > 65535) {
			diags = append(diags, errorAt(p.PortRange, "Invalid port", "%d is not a TCP port.", *p.Port))
		}
		if p.Replicas != nil && (*p.Replicas < 1 || *p.Replicas > maxReplicas) {
			diags = append(diags, errorAt(p.ReplicasRange, "Invalid replicas", "replicas must be between 1 and %d.", maxReplicas))
		}
		if p.Port != nil && p.Replicas != nil && *p.Replicas > 1 {
			diags = append(diags, errorAt(p.ReplicasRange, "Replicas share a port",
				"process %q listens on port %d, so only one replica can run on a server.", p.Name, *p.Port))
		}
	}
	return diags
}

func validateSchedules(ss []Schedule) hcl.Diagnostics {
	var diags hcl.Diagnostics
	seen := map[string]bool{}
	for _, s := range ss {
		if !labelRe.MatchString(s.Name) || len(s.Name) > maxProcessName {
			diags = append(diags, errorAt(s.NameRange, "Invalid schedule name",
				"%q must be at most %d lowercase letters, digits, '_' and '-', starting with a letter.", s.Name, maxProcessName))
		}
		if seen[s.Name] {
			diags = append(diags, errorAt(s.NameRange, "Duplicate schedule", "schedule %q is declared more than once.", s.Name))
		}
		seen[s.Name] = true
		if strings.TrimSpace(s.Command) == "" {
			diags = append(diags, errorAt(s.DefRange, "Empty command", "schedule %q needs a command.", s.Name))
		}
		if _, err := OnCalendar(s.Cron); err != nil {
			diags = append(diags, errorAt(s.CronRange, "Invalid cron expression", "%s.", err))
		}
	}
	return diags
}

func validateEvaluate(e *Evaluate) hcl.Diagnostics {
	var diags hcl.Diagnostics
	seen := map[string]bool{}
	for _, c := range e.HTTP {
		if !labelRe.MatchString(c.Name) || len(c.Name) > maxProcessName {
			diags = append(diags, errorAt(c.NameRange, "Invalid check name",
				"%q must be at most %d lowercase letters, digits, '_' and '-', starting with a letter.", c.Name, maxProcessName))
		}
		if seen[c.Name] {
			diags = append(diags, errorAt(c.NameRange, "Duplicate check", "http check %q is declared more than once.", c.Name))
		}
		seen[c.Name] = true
		if !pathRe.MatchString(c.Path) {
			diags = append(diags, errorAt(c.PathRange, "Invalid path", "%q must be an absolute path, such as \"/health\".", c.Path))
		}
		if c.Expect < 100 || c.Expect > 599 {
			diags = append(diags, errorAt(c.ExpectRange, "Invalid status code", "%d is not an HTTP status code.", c.Expect))
		}
	}
	return diags
}

func validateReconcile(rc *Reconcile) hcl.Diagnostics {
	var diags hcl.Diagnostics
	if !reconcileModes[rc.Mode] {
		diags = append(diags, errorAt(rc.ModeRange, "Invalid reconcile mode",
			"%q is not a reconcile mode. Use report, safe or full.", rc.Mode))
	}
	if rc.MaxAttempts != nil && *rc.MaxAttempts < 1 {
		diags = append(diags, errorAt(rc.MaxAttemptsRange, "Invalid max_attempts", "max_attempts must be at least 1."))
	}
	if rc.Window != "" {
		if d, err := time.ParseDuration(rc.Window); err != nil || d <= 0 {
			diags = append(diags, errorAt(rc.WindowRange, "Invalid window",
				"%q is not a positive duration, such as \"30m\".", rc.Window))
		}
	}
	return diags
}

// checkVersion accepts a version constraint and rejects floating versions.
func checkVersion(v string, rng hcl.Range, what string) hcl.Diagnostics {
	if floatingVersions[strings.ToLower(strings.TrimSpace(v))] {
		return hcl.Diagnostics{errorAt(rng, "Floating version",
			"%s %q is not allowed. Write a constraint such as \"22\" or \"~> 18.1\"; the exact version is pinned in recipe.lock.", what, v)}
	}
	if _, err := version.NewConstraint(v); err != nil {
		return hcl.Diagnostics{errorAt(rng, "Invalid version constraint",
			"%s %q is not a version constraint, such as \"22\", \">= 18, < 19\" or \"~> 18.1\".", what, v)}
	}
	return nil
}

// checkImage requires a well-formed reference with a pinned tag or digest.
func checkImage(img string, rng hcl.Range) hcl.Diagnostics {
	if !imageRe.MatchString(img) {
		return hcl.Diagnostics{errorAt(rng, "Invalid image",
			"%q is not an image reference, such as \"registry.example.com/company/app:1.4.2\".", img)}
	}
	if strings.Contains(img, "@sha256:") {
		return nil
	}
	name := img[strings.LastIndex(img, "/")+1:]
	i := strings.LastIndex(name, ":")
	if i < 0 {
		return hcl.Diagnostics{errorAt(rng, "Unpinned image",
			"%q has no tag. Add an exact tag, such as :1.4.2, or a digest.", img)}
	}
	if tag := name[i+1:]; floatingVersions[strings.ToLower(tag)] {
		return hcl.Diagnostics{errorAt(rng, "Floating version",
			"Image tag %q is not allowed. Use an exact tag, such as :1.4.2, or a digest.", tag)}
	}
	return nil
}

func findProcess(a *Application, name string) *Process {
	for i := range a.Processes {
		if a.Processes[i].Name == name {
			return &a.Processes[i]
		}
	}
	return nil
}

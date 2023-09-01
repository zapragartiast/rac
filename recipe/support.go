package recipe

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
)

// SupportedRelease is the RaC release whose scope checkSupport enforces.
const SupportedRelease = "v0.3"

// supportedRuntimes are the runtimes the v0.3 MVP proves the role model with.
var supportedRuntimes = map[string]bool{"node": true, "container": true}

// checkSupport reports valid Recipe language that RaC v0.3 cannot realise.
// Everything release-specific lives here, so widening the scope in a later
// release is a change to this file only.
func checkSupport(r *Recipe) hcl.Diagnostics {
	var diags hcl.Diagnostics
	for _, c := range r.Clusters {
		diags = append(diags, unsupportedAt(c.DefRange, "Kubernetes placement (cluster)"))
	}
	for _, s := range r.Services {
		diags = append(diags, unsupportedAt(s.DefRange, fmt.Sprintf("service %q", s.Label)))
	}
	for _, u := range r.Uses {
		diags = append(diags, unsupportedAt(u.DefRange, "Platform Recipes (uses)"))
	}
	for _, o := range r.Outputs {
		diags = append(diags, unsupportedAt(o.DefRange, "Recipe outputs"))
	}
	if r.Observe != nil {
		diags = append(diags, unsupportedAt(r.Observe.DefRange, "observe"))
	}
	if r.Application == nil {
		diags = append(diags, unsupportedAt(r.DefRange, "A Recipe without an application block (a Platform Recipe)"))
	} else if r.Application.Cuisine != "" {
		diags = append(diags, unsupportedAt(r.Application.CuisineRange, "Cuisines"))
	}
	if r.Runtime != nil && !supportedRuntimes[r.Runtime.Label] &&
		(versionedRuntimes[r.Runtime.Label] || unversioned[r.Runtime.Label]) {
		diags = append(diags, unsupportedAt(r.Runtime.LabelRange,
			fmt.Sprintf("runtime %q (v0.3 supports node and container)", r.Runtime.Label)))
	}
	if r.Reconcile != nil && r.Reconcile.Mode != "report" && reconcileModes[r.Reconcile.Mode] {
		diags = append(diags, unsupportedAt(r.Reconcile.ModeRange,
			fmt.Sprintf("reconcile mode %q (v0.3 supports report only)", r.Reconcile.Mode)))
	}
	return diags
}

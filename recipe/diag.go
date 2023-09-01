package recipe

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
)

func errorAt(rng hcl.Range, summary, detail string, args ...any) *hcl.Diagnostic {
	r := rng
	return &hcl.Diagnostic{
		Severity: hcl.DiagError,
		Summary:  summary,
		Detail:   fmt.Sprintf(detail, args...),
		Subject:  &r,
	}
}

// unsupportedAt reports something the language allows but this release of RaC
// cannot realise yet, so it is kept apart from plain mistakes.
func unsupportedAt(rng hcl.Range, what string) *hcl.Diagnostic {
	return errorAt(rng, "Not supported in RaC "+SupportedRelease,
		"%s is part of the Recipe language but is not supported in RaC %s. See the MVP scope in the RaC architecture document.",
		what, SupportedRelease)
}

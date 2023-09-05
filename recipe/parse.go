package recipe

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"

	"radiant/rac/internal/source"
)

// Result is a parsed Recipe together with the source files it came from, which
// a caller needs to render diagnostics with source snippets.
type Result struct {
	// Recipe is nil when the file could not be parsed or decoded.
	Recipe *Recipe
	Files  map[string]*hcl.File
	// Source is the raw Recipe, from which the lock's digest is computed.
	Source []byte
}

// Load reads, parses and validates the Recipe at path.
func Load(path string) (Result, hcl.Diagnostics) {
	src, err := source.Read(path)
	if err != nil {
		return Result{Files: map[string]*hcl.File{}}, source.ReadFailure("Cannot read Recipe", path, err)
	}
	return Parse(path, src)
}

// Parse parses and validates a Recipe from src. filename is used only in
// diagnostics. It makes no network calls and touches no backend.
func Parse(filename string, src []byte) (Result, hcl.Diagnostics) {
	if diags := source.Check(filename, src); diags.HasErrors() {
		return Result{Files: map[string]*hcl.File{filename: {Bytes: src}}, Source: src}, diags
	}

	p := hclparse.NewParser()
	res := Result{Files: p.Files(), Source: src}

	f, diags := p.ParseHCL(src, filename)
	if diags.HasErrors() || f == nil {
		return res, diags
	}

	// Decoding evaluates expressions, so anything that computes is refused
	// first. A body that is not native syntax cannot come from ParseHCL.
	if body, ok := f.Body.(*hclsyntax.Body); ok {
		diags = append(diags, checkNoComputation(body)...)
		if diags.HasErrors() {
			return res, diags
		}
	}

	var file File
	// A nil evaluation context means no variables and no functions: plain
	// attributes must be literals. Expressions that may carry references or
	// secret() are typed hcl.Expression in the schema and checked by Validate.
	diags = append(diags, gohcl.DecodeBody(f.Body, nil, &file)...)
	if diags.HasErrors() {
		return res, diags
	}

	diags = append(diags, Validate(&file.Recipe)...)
	res.Recipe = &file.Recipe
	return res, diags
}

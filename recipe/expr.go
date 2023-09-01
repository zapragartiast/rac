package recipe

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

var (
	secretPathRe = regexp.MustCompile(`^[A-Za-z0-9_-]+(/[A-Za-z0-9_.-]+)*$`)
	envNameRe    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// sensitiveKeyRe matches environment names that must never hold a literal.
	sensitiveKeyRe = regexp.MustCompile(`(?i)(PASSWORD|PASSWD|SECRET|TOKEN|API_?KEY|PRIVATE_?KEY|CREDENTIAL)`)
)

// isSet reports whether an optional hcl.Expression attribute was written in
// the file. gohcl fills a missing one with a synthetic static null expression,
// which is never an hclsyntax.Expression.
func isSet(e hcl.Expression) bool {
	_, ok := e.(hclsyntax.Expression)
	return ok
}

// literalString returns the value of a string literal with no interpolation.
func literalString(e hcl.Expression) (string, bool) {
	switch ex := e.(type) {
	case *hclsyntax.TemplateExpr:
		if !ex.IsStringLiteral() {
			return "", false
		}
	case *hclsyntax.LiteralValueExpr:
	default:
		return "", false
	}
	v, diags := e.Value(nil)
	if diags.HasErrors() || v.IsNull() || !v.IsKnown() || v.Type() != cty.String {
		return "", false
	}
	return v.AsString(), true
}

// checkFunctionCalls requires every function call inside e to be a
// well-formed secret("<path>"). secret() is the only function a Recipe has.
func checkFunctionCalls(e hclsyntax.Expression) hcl.Diagnostics {
	return hclsyntax.VisitAll(e, func(n hclsyntax.Node) hcl.Diagnostics {
		call, ok := n.(*hclsyntax.FunctionCallExpr)
		if !ok {
			return nil
		}
		if call.Name != "secret" {
			return hcl.Diagnostics{errorAt(call.NameRange, "Unknown function",
				"%q is not a Recipe function. The only function is secret(\"<path>\").", call.Name)}
		}
		if len(call.Args) != 1 || call.ExpandFinal {
			return hcl.Diagnostics{errorAt(call.Range(), "Invalid secret reference",
				"secret() takes exactly one argument, the secret's path, for example secret(\"production/app/postgres\").")}
		}
		path, ok := literalString(call.Args[0])
		if !ok {
			return hcl.Diagnostics{errorAt(call.Args[0].Range(), "Invalid secret reference",
				"The secret path must be a plain string literal.")}
		}
		if !secretPathRe.MatchString(path) {
			return hcl.Diagnostics{errorAt(call.Args[0].Range(), "Invalid secret reference",
				"%q is not a valid secret path. Use slash-separated segments of letters, digits, '.', '_' and '-'.", path)}
		}
		return nil
	})
}

// checkReferences requires every reference inside e to point at an
// ingredient declared in the Recipe. Whether the named output exists is the
// adapter's business and is checked at plan time.
func checkReferences(e hcl.Expression, r *Recipe) hcl.Diagnostics {
	var diags hcl.Diagnostics
	for _, tr := range e.Variables() {
		if d := checkReference(tr, r); d != nil {
			diags = append(diags, d)
		}
	}
	return diags
}

func checkReference(tr hcl.Traversal, r *Recipe) *hcl.Diagnostic {
	rng := tr.SourceRange()
	attrs := make([]string, 0, len(tr)-1)
	for _, step := range tr[1:] {
		a, ok := step.(hcl.TraverseAttr)
		if !ok {
			return errorAt(rng, "Invalid reference", "References use dotted names only, such as datastore.postgresql.url.")
		}
		attrs = append(attrs, a.Name)
	}

	root := tr.RootName()
	switch root {
	case "server", "domain":
		if len(attrs) != 1 {
			return errorAt(rng, "Invalid reference", "A reference to %s takes one output name, such as %s.<output>.", root, root)
		}
		if (root == "server" && r.Server == nil) || (root == "domain" && r.Domain == nil) {
			return errorAt(rng, "Reference to undeclared ingredient", "This Recipe has no %s block.", root)
		}
	case "datastore", "runtime", "proxy":
		if len(attrs) != 2 {
			return errorAt(rng, "Invalid reference", "A reference to a %s takes its label and one output name, such as %s.<label>.<output>.", root, root)
		}
		if !hasLabeled(r, root, attrs[0]) {
			return errorAt(rng, "Reference to undeclared ingredient", "This Recipe declares no %s %q.", root, attrs[0])
		}
	case "uses", "service":
		return unsupportedAt(rng, fmt.Sprintf("A reference to %s", root))
	default:
		return errorAt(rng, "Unknown reference",
			"%q is not something a Recipe can refer to. References start with server, domain, proxy, runtime or datastore.", root)
	}
	return nil
}

func hasLabeled(r *Recipe, kind, label string) bool {
	switch kind {
	case "datastore":
		for _, d := range r.Datastores {
			if d.Label == label {
				return true
			}
		}
	case "runtime":
		return r.Runtime != nil && r.Runtime.Label == label
	case "proxy":
		return r.Proxy != nil && r.Proxy.Label == label
	}
	return false
}

// validateEnvironment checks application.environment: an object of
// environment names to literals, secret() calls or references.
func validateEnvironment(e hcl.Expression, r *Recipe) hcl.Diagnostics {
	if !isSet(e) {
		return nil
	}
	obj, ok := e.(*hclsyntax.ObjectConsExpr)
	if !ok {
		return hcl.Diagnostics{errorAt(e.Range(), "Invalid environment",
			"environment must be an object literal, such as { NODE_ENV = \"production\" }.")}
	}

	var diags hcl.Diagnostics
	seen := map[string]bool{}
	for _, item := range obj.Items {
		name, ok := envName(item.KeyExpr)
		if !ok || !envNameRe.MatchString(name) {
			diags = append(diags, errorAt(item.KeyExpr.Range(), "Invalid environment name",
				"Environment names are letters, digits and underscores, and do not start with a digit."))
			continue
		}
		if seen[name] {
			diags = append(diags, errorAt(item.KeyExpr.Range(), "Duplicate environment name", "%s is set more than once.", name))
			continue
		}
		seen[name] = true
		diags = append(diags, validateEnvValue(name, item.ValueExpr, r)...)
	}
	return diags
}

func envName(key hclsyntax.Expression) (string, bool) {
	if kw := hcl.ExprAsKeyword(key); kw != "" {
		return kw, true
	}
	if k, ok := key.(*hclsyntax.ObjectConsKeyExpr); ok {
		return literalString(k.Wrapped)
	}
	return literalString(key)
}

func validateEnvValue(name string, v hclsyntax.Expression, r *Recipe) hcl.Diagnostics {
	switch v.(type) {
	case *hclsyntax.TupleConsExpr, *hclsyntax.ObjectConsExpr:
		return hcl.Diagnostics{errorAt(v.Range(), "Invalid environment value",
			"%s must be a single value, not a list or an object.", name)}
	}

	diags := checkFunctionCalls(v)
	diags = append(diags, checkReferences(v, r)...)

	if lit, ok := literalString(v); ok {
		if sensitiveKeyRe.MatchString(name) && lit != "" {
			diags = append(diags, errorAt(v.Range(), "Literal secret in Recipe",
				"%s looks like a secret but is written as a literal. Use secret(\"<path>\") so the value never enters the Recipe, the lock or a receipt.", name))
		} else if hasURLPassword(lit) {
			diags = append(diags, errorAt(v.Range(), "Literal secret in Recipe",
				"The URL in %s contains a password. Refer to the ingredient's output, such as datastore.postgresql.url, or use secret(\"<path>\").", name))
		}
	}
	return diags
}

func hasURLPassword(s string) bool {
	if !strings.Contains(s, "://") {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.User == nil {
		return false
	}
	_, ok := u.User.Password()
	return ok
}

// ExprSource returns the source text of an expression as written in src, or
// "" when the optional attribute was not set. A secret() call is returned as
// the call itself, never as a value.
func ExprSource(e hcl.Expression, src []byte) string {
	if e == nil || !isSet(e) {
		return ""
	}
	return string(e.Range().SliceBytes(src))
}

// EnvironmentSource returns application.environment as a map of name to the
// value's source text. It assumes the Recipe passed validation.
func (a *Application) EnvironmentSource(src []byte) map[string]string {
	out := map[string]string{}
	obj, ok := a.Environment.(*hclsyntax.ObjectConsExpr)
	if !ok {
		return out
	}
	for _, item := range obj.Items {
		if name, ok := envName(item.KeyExpr); ok {
			out[name] = string(item.ValueExpr.Range().SliceBytes(src))
		}
	}
	return out
}

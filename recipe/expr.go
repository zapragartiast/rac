package recipe

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"

	"radiant/rac/internal/source"
)

var (
	// A segment cannot start with a dot, so a path cannot climb out of wherever
	// a secret store keeps its values.
	secretPathRe = regexp.MustCompile(`^[A-Za-z0-9_-]+(/[A-Za-z0-9_-][A-Za-z0-9_.-]*)*$`)
	envNameRe    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// sensitiveKeyRe matches environment names that must never hold a literal.
	// Short words are anchored to '_', and a bare _KEY is left out, so names such
	// as CACHE_KEY and PASSENGER_LIMIT stay usable.
	sensitiveKeyRe = regexp.MustCompile(`(?i)(PASSWORD|PASSWD|SECRET|TOKEN|CREDENTIAL|` +
		`(API|PRIVATE|ACCESS|SESSION|ENCRYPTION|SIGNING|MASTER)_?KEY|` +
		`(^|_)PASS($|_)|(^|_)PWD$|(^|_)JWT$|(^|_)AUTH$|(^|_)DSN$)`)
	// urlPasswordRe finds user:password@ after a scheme. Finding it in text
	// rather than parsing a URL also covers a URL that is only part of a value.
	urlPasswordRe = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://[^/\s:@]*:[^/\s@]+@`)
	// urlTokenRe finds a lone user in an HTTP URL, which is how a token is sent.
	urlTokenRe = regexp.MustCompile(`(?i)https?://[^/\s:@]+@`)
)

// maxNumberExponent bounds a number literal in binary orders of magnitude.
// Printing 1e100000000 as a string, which decoding does for a string attribute,
// takes more than two minutes.
const maxNumberExponent = 128

// checkNoComputation refuses every expression that computes. A Recipe states
// values: literals, references to other ingredients, and secret(). With nothing
// else allowed, a value cannot hide from the checks below behind parentheses or
// concatenation, cannot fail only when it is evaluated at deploy time, and cannot
// burn CPU in nested for expressions.
func checkNoComputation(n hclsyntax.Node) hcl.Diagnostics {
	return hclsyntax.VisitAll(n, func(n hclsyntax.Node) hcl.Diagnostics {
		switch e := n.(type) {
		case *hclsyntax.LiteralValueExpr:
			if numberTooLarge(e.Val) {
				return hcl.Diagnostics{errorAt(e.Range(), "Number out of range", "This number is too large or too small to be a value.")}
			}
		case *hclsyntax.TemplateExpr:
			for _, part := range e.Parts {
				if !source.IsLiteralText(part) && !isReferenceOrCall(part) {
					return hcl.Diagnostics{computes(part.Range())}
				}
			}
		case *hclsyntax.TemplateWrapExpr:
			if !isReferenceOrCall(e.Wrapped) {
				return hcl.Diagnostics{computes(e.Range())}
			}
		case *hclsyntax.UnaryOpExpr:
			// A negative number is how -1 parses. It stays allowed so that
			// port = -1 is reported as a bad port.
			if !isNegatedNumber(e) {
				return hcl.Diagnostics{computes(e.Range())}
			}
		case *hclsyntax.ScopeTraversalExpr, *hclsyntax.FunctionCallExpr, *hclsyntax.TupleConsExpr,
			*hclsyntax.ObjectConsExpr, *hclsyntax.ObjectConsKeyExpr:
		case hclsyntax.Expression:
			return hcl.Diagnostics{computes(e.Range())}
		}
		return nil
	})
}

func computes(rng hcl.Range) *hcl.Diagnostic {
	return errorAt(rng, "Expression not allowed",
		"A Recipe states values; it does not compute them. Write a literal, a reference such as datastore.redis.url, or secret(\"<path>\").")
}

func numberTooLarge(v cty.Value) bool {
	if v.IsNull() || !v.IsKnown() || v.Type() != cty.Number {
		return false
	}
	f := v.AsBigFloat()
	exp := f.MantExp(nil)
	return f.IsInf() || exp > maxNumberExponent || exp < -maxNumberExponent
}

func isReferenceOrCall(e hclsyntax.Expression) bool {
	switch e.(type) {
	case *hclsyntax.ScopeTraversalExpr, *hclsyntax.FunctionCallExpr:
		return true
	default:
		return false
	}
}

func isNegatedNumber(e *hclsyntax.UnaryOpExpr) bool {
	lit, ok := e.Val.(*hclsyntax.LiteralValueExpr)
	return ok && e.Op == hclsyntax.OpNegate && !lit.Val.IsNull() && lit.Val.Type() == cty.Number
}

// isNumberLiteral reports a number written directly in the Recipe.
func isNumberLiteral(e hclsyntax.Expression) bool {
	switch x := e.(type) {
	case *hclsyntax.LiteralValueExpr:
		return !x.Val.IsNull() && x.Val.Type() == cty.Number
	case *hclsyntax.UnaryOpExpr:
		return isNegatedNumber(x)
	default:
		return false
	}
}

// isSet reports whether an optional hcl.Expression attribute was written in
// the file. gohcl fills a missing one with a synthetic static null expression,
// which is never an hclsyntax.Expression.
func isSet(e hcl.Expression) bool {
	_, ok := e.(hclsyntax.Expression)
	return ok
}

// literalParts returns the text written literally in a string, around any
// interpolation.
func literalParts(e hclsyntax.Expression) []string {
	t, ok := e.(*hclsyntax.TemplateExpr)
	if !ok {
		return nil
	}
	var out []string
	for _, part := range t.Parts {
		if source.IsLiteralText(part) {
			if s, ok := source.LiteralString(part); ok {
				out = append(out, s)
			}
		}
	}
	return out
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
		path, ok := source.LiteralString(call.Args[0])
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
		return source.LiteralString(k.Wrapped)
	}
	return source.LiteralString(key)
}

func validateEnvValue(name string, v hclsyntax.Expression, r *Recipe) hcl.Diagnostics {
	switch e := v.(type) {
	case *hclsyntax.TupleConsExpr, *hclsyntax.ObjectConsExpr:
		return hcl.Diagnostics{errorAt(v.Range(), "Invalid environment value",
			"%s must be a single value, not a list or an object.", name)}
	case *hclsyntax.LiteralValueExpr:
		if e.Val.IsNull() {
			return hcl.Diagnostics{errorAt(v.Range(), "Invalid environment value",
				"%s is null, which an environment cannot hold. Remove it or give it a value.", name)}
		}
	}

	diags := checkFunctionCalls(v)
	diags = append(diags, checkReferences(v, r)...)

	lit, isString := source.LiteralString(v)
	if sensitiveKeyRe.MatchString(name) && ((isString && lit != "") || isNumberLiteral(v)) {
		return append(diags, errorAt(v.Range(), "Literal secret in Recipe",
			"%s looks like a secret but is written as a literal. Use secret(\"<path>\") so the value never enters the Recipe, the lock or a receipt.", name))
	}
	for _, part := range literalParts(v) {
		if hasURLCredentials(part) {
			return append(diags, errorAt(v.Range(), "Literal secret in Recipe",
				"The URL in %s contains a password or token. Refer to the ingredient's output, such as datastore.postgresql.url, or use secret(\"<path>\").", name))
		}
		// A deploy refuses these too, but only after the server exists.
		if strings.ContainsAny(part, "\n\r") {
			return append(diags, errorAt(v.Range(), "Invalid environment value",
				"%s contains a line break, which an environment file cannot hold.", name))
		}
	}
	return diags
}

func hasURLCredentials(s string) bool {
	return urlPasswordRe.MatchString(s) || urlTokenRe.MatchString(s)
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

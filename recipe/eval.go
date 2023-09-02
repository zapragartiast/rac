package recipe

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
	"github.com/zclconf/go-cty/cty/function"
)

// IsSet reports whether an optional expression attribute was written.
func IsSet(e hcl.Expression) bool { return e != nil && isSet(e) }

// SecretRefs returns the secret paths an expression's source text uses,
// sorted and without duplicates.
func SecretRefs(src string) ([]string, error) {
	expr, diags := hclsyntax.ParseExpression([]byte(src), "expression", hcl.InitialPos)
	if diags.HasErrors() {
		return nil, diags
	}
	if expr == nil {
		return nil, fmt.Errorf("%s is not an expression", src)
	}
	var refs []string
	diags = hclsyntax.VisitAll(expr, func(n hclsyntax.Node) hcl.Diagnostics {
		call, ok := n.(*hclsyntax.FunctionCallExpr)
		if !ok || call.Name != "secret" || len(call.Args) != 1 {
			return nil
		}
		if path, ok := literalString(call.Args[0]); ok && !slices.Contains(refs, path) {
			refs = append(refs, path)
		}
		return nil
	})
	if diags.HasErrors() {
		return nil, diags
	}
	slices.Sort(refs)
	return refs, nil
}

// EvalString evaluates an expression's source text to a string at deploy
// time. values holds outputs by dotted name, such as "datastore.redis.url";
// secret resolves secret() calls.
func EvalString(src string, values map[string]string, secret func(string) (string, error)) (string, error) {
	expr, diags := hclsyntax.ParseExpression([]byte(src), "expression", hcl.InitialPos)
	if diags.HasErrors() {
		return "", diags
	}
	if expr == nil {
		return "", fmt.Errorf("%s is not an expression", src)
	}
	ctx := &hcl.EvalContext{
		Variables: nest(values),
		Functions: map[string]function.Function{
			"secret": function.New(&function.Spec{
				Params: []function.Parameter{{Name: "path", Type: cty.String}},
				Type:   function.StaticReturnType(cty.String),
				Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
					v, err := secret(args[0].AsString())
					if err != nil {
						return cty.NilVal, err
					}
					return cty.StringVal(v), nil
				},
			}),
		},
	}
	v, diags := expr.Value(ctx)
	if diags.HasErrors() {
		return "", diags
	}
	s, err := convert.Convert(v, cty.String)
	if err != nil || s.IsNull() || !s.IsKnown() {
		return "", fmt.Errorf("%s does not evaluate to a single value", src)
	}
	return s.AsString(), nil
}

// nest turns dotted names into nested objects for an evaluation context.
func nest(values map[string]string) map[string]cty.Value {
	type node map[string]any
	root := node{}
	for name, v := range values {
		parts := strings.Split(name, ".")
		cur := root
		for _, p := range parts[:len(parts)-1] {
			next, ok := cur[p].(node)
			if !ok {
				next = node{}
				cur[p] = next
			}
			cur = next
		}
		cur[parts[len(parts)-1]] = v
	}
	var build func(node) map[string]cty.Value
	build = func(n node) map[string]cty.Value {
		out := make(map[string]cty.Value, len(n))
		for k, v := range n {
			switch x := v.(type) {
			case string:
				out[k] = cty.StringVal(x)
			case node:
				out[k] = cty.ObjectVal(build(x))
			}
		}
		return out
	}
	return build(root)
}

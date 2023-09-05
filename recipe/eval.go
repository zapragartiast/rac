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

	"radiant/rac/internal/source"
)

// IsSet reports whether an optional expression attribute was written.
func IsSet(e hcl.Expression) bool { return e != nil && isSet(e) }

// parseExpression parses expression text stored in a plan or the state, under
// the same rules as a Recipe, because those files can be edited after a Recipe
// was validated.
func parseExpression(src string) (hclsyntax.Expression, error) {
	const name = "expression"
	if diags := source.Check(name, []byte(src)); diags.HasErrors() {
		return nil, fmt.Errorf("%w", diags)
	}
	expr, diags := hclsyntax.ParseExpression([]byte(src), name, hcl.InitialPos)
	if diags.HasErrors() {
		return nil, fmt.Errorf("%w", diags)
	}
	if expr == nil {
		return nil, fmt.Errorf("%.100s is not an expression", src)
	}
	if diags := checkNoComputation(expr); diags.HasErrors() {
		return nil, fmt.Errorf("%w", diags)
	}
	return expr, nil
}

// SecretRefs returns the secret paths an expression's source text uses,
// sorted and without duplicates.
func SecretRefs(src string) ([]string, error) {
	expr, err := parseExpression(src)
	if err != nil {
		return nil, err
	}
	var refs []string
	diags := hclsyntax.VisitAll(expr, func(n hclsyntax.Node) hcl.Diagnostics {
		call, ok := n.(*hclsyntax.FunctionCallExpr)
		if !ok || call.Name != "secret" || len(call.Args) != 1 {
			return nil
		}
		if path, ok := source.LiteralString(call.Args[0]); ok && !slices.Contains(refs, path) {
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
	expr, err := parseExpression(src)
	if err != nil {
		return "", err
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

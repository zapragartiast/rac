// Package source reads and checks the text of a Recipe or a lock before the
// HCL parser sees it.
//
// The parser recurses on its input and the resulting tree is walked
// recursively, so a small file can exhaust the Go stack. That failure is fatal
// and cannot be recovered, which makes these limits the only defence. They are
// far above anything a real Recipe needs: the examples use 3 levels of nesting
// and no operators.
package source

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

const (
	// MaxBytes is the largest file accepted.
	MaxBytes = 1 << 20
	// MaxLineBytes is the longest line accepted. Diagnostics print the source
	// line they point at, so this also bounds their size.
	MaxLineBytes = 16 << 10
	// MaxNesting is how deeply brackets, blocks and template sequences may nest.
	MaxNesting = 32
	// MaxOperators bounds tokens that deepen an expression without nesting, such
	// as a chain of unary operators, conditionals or index steps.
	MaxOperators = 1024
)

// Read returns the content of a regular file of at most MaxBytes. It looks at
// the file first because opening a FIFO blocks until someone writes to it.
func Read(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	f, err := os.Open(path) //nolint:gosec // reading the file the user named is the point
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	src, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(src) > MaxBytes {
		return nil, fmt.Errorf("%s is larger than the limit of %d bytes", path, MaxBytes)
	}
	return src, nil
}

// unreadable is the Extra of a diagnostic about a file that could not be read,
// as opposed to one that was read and is wrong.
type unreadable struct{}

// ReadFailure reports that the file at path could not be read. The CLI gives this
// its own exit code, so a script can tell a problem with the pipeline, such as a
// wrong path, from a problem with the file's content.
func ReadFailure(summary, path string, err error) hcl.Diagnostics {
	return hcl.Diagnostics{{
		Severity: hcl.DiagError,
		Summary:  summary,
		Detail:   fmt.Sprintf("Reading %s failed: %s.", path, err),
		Extra:    unreadable{},
	}}
}

// IsUnreadable reports whether diags hold a ReadFailure.
func IsUnreadable(diags hcl.Diagnostics) bool {
	for _, d := range diags {
		if d == nil {
			continue
		}
		if _, ok := d.Extra.(unreadable); ok {
			return true
		}
	}
	return false
}

// Check refuses source that is too large or too deeply structured to parse
// safely. It works on tokens, so it uses no recursion and no parse tree.
func Check(filename string, src []byte) hcl.Diagnostics {
	if len(src) > MaxBytes {
		return hcl.Diagnostics{{
			Severity: hcl.DiagError,
			Summary:  "File too large",
			Detail:   fmt.Sprintf("%s has %d bytes. The limit is %d.", filename, len(src), MaxBytes),
		}}
	}
	line := 0
	for l := range bytes.Lines(src) {
		line++
		if len(l) > MaxLineBytes {
			return hcl.Diagnostics{{
				Severity: hcl.DiagError,
				Summary:  "Line too long",
				Detail:   fmt.Sprintf("Line %d of %s has %d bytes. The limit is %d.", line, filename, len(l), MaxLineBytes),
			}}
		}
	}

	// Lexical errors are ignored here: the parser reports them with context.
	tokens, _ := hclsyntax.LexConfig(src, filename, hcl.InitialPos)
	depth, operators := 0, 0
	for i := range tokens {
		t := &tokens[i]
		switch {
		case opens(t.Type):
			depth++
			if depth > MaxNesting {
				return tooComplex(t.Range, fmt.Sprintf("It nests more than %d levels deep.", MaxNesting))
			}
		case closes(t.Type) && depth > 0:
			depth--
		}
		if deepens(t.Type) {
			operators++
			if operators > MaxOperators {
				return tooComplex(t.Range, fmt.Sprintf("It uses more than %d operators or list brackets.", MaxOperators))
			}
		}
	}
	return nil
}

// IsLiteralText reports a piece of a string that is written out literally.
func IsLiteralText(e hclsyntax.Expression) bool {
	lit, ok := e.(*hclsyntax.LiteralValueExpr)
	return ok && !lit.Val.IsNull() && lit.Val.Type() == cty.String
}

// LiteralString returns the value of a string with no interpolation. A heredoc
// of several lines has one part per line, so every part is looked at.
func LiteralString(e hcl.Expression) (string, bool) {
	switch ex := e.(type) {
	case *hclsyntax.TemplateExpr:
		for _, part := range ex.Parts {
			if !IsLiteralText(part) {
				return "", false
			}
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

func tooComplex(rng hcl.Range, detail string) hcl.Diagnostics {
	return hcl.Diagnostics{{Severity: hcl.DiagError, Summary: "File too complex", Detail: detail, Subject: &rng}}
}

func opens(t hclsyntax.TokenType) bool {
	switch t { //nolint:exhaustive // every other token leaves the depth alone
	case hclsyntax.TokenOBrace, hclsyntax.TokenOBrack, hclsyntax.TokenOParen,
		hclsyntax.TokenTemplateInterp, hclsyntax.TokenTemplateControl, hclsyntax.TokenOHeredoc:
		return true
	default:
		return false
	}
}

func closes(t hclsyntax.TokenType) bool {
	switch t { //nolint:exhaustive // every other token leaves the depth alone
	case hclsyntax.TokenCBrace, hclsyntax.TokenCBrack, hclsyntax.TokenCParen,
		hclsyntax.TokenTemplateSeqEnd, hclsyntax.TokenCHeredoc:
		return true
	default:
		return false
	}
}

// deepens reports tokens that add a level to the parse tree without nesting
// brackets. A template control counts because "%{if}" stays open until its
// "%{endif}", long after its own sequence has closed. A list bracket counts
// because "a[b][b][b]" closes each bracket before opening the next.
func deepens(t hclsyntax.TokenType) bool {
	switch t { //nolint:exhaustive // every other token adds no depth
	case hclsyntax.TokenBang, hclsyntax.TokenMinus, hclsyntax.TokenPlus, hclsyntax.TokenStar,
		hclsyntax.TokenSlash, hclsyntax.TokenPercent, hclsyntax.TokenEqualOp, hclsyntax.TokenNotEqual,
		hclsyntax.TokenLessThan, hclsyntax.TokenLessThanEq, hclsyntax.TokenGreaterThan, hclsyntax.TokenGreaterThanEq,
		hclsyntax.TokenAnd, hclsyntax.TokenOr, hclsyntax.TokenQuestion,
		hclsyntax.TokenTemplateControl, hclsyntax.TokenOBrack:
		return true
	default:
		return false
	}
}

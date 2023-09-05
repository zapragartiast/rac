package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"unicode"
	"unicode/utf8"

	"github.com/hashicorp/hcl/v2"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"radiant/rac/recipe"
)

func newValidateCmd() *cobra.Command {
	var noColor bool
	cmd := &cobra.Command{
		Use:   "validate [recipe.rcp]",
		Short: "Parse and validate a Recipe against the schema; makes no network calls",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "recipe.rcp"
			if len(args) == 1 {
				path = args[0]
			}
			res, diags := recipe.Load(path)
			out := cmd.ErrOrStderr()
			if err := writeDiagnostics(out, res.Files, diags, !noColor && isTerminal(out)); err != nil {
				return err
			}
			if diags.HasErrors() {
				return diagnosedError(diags)
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Recipe %s@%s is valid.\n", res.Recipe.Name, res.Recipe.Version)
			return err
		},
	}
	cmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

// maxDiagnostics is how many diagnostics are printed. Each one scans the file
// for its source line, and nobody reads past the first screens anyway.
const maxDiagnostics = 50

func writeDiagnostics(w io.Writer, files map[string]*hcl.File, diags hcl.Diagnostics, color bool) error {
	if len(diags) == 0 {
		return nil
	}
	width := uint(100)
	if f, ok := w.(*os.File); ok {
		if cols, _, err := term.GetSize(int(f.Fd())); err == nil && cols > 0 {
			width = uint(cols)
		}
	}
	shown := diags
	if len(shown) > maxDiagnostics {
		shown = shown[:maxDiagnostics]
	}
	writer := hcl.NewDiagnosticTextWriter(w, printableFiles(files), width, color)
	if err := writer.WriteDiagnostics(printableDiagnostics(shown)); err != nil {
		return err
	}
	if more := len(diags) - len(shown); more > 0 {
		_, err := fmt.Fprintf(w, "... and %d more.\n", more)
		return err
	}
	return nil
}

// printableFiles copies the sources with everything that could drive a terminal
// masked. A Recipe from someone else is text the operator reads in their own
// terminal, and an escape sequence in it could rewrite what they see. Masking
// keeps every byte offset, so the ranges in diagnostics stay right.
func printableFiles(files map[string]*hcl.File) map[string]*hcl.File {
	out := make(map[string]*hcl.File, len(files))
	for name, f := range files {
		if f == nil {
			continue
		}
		masked := *f
		masked.Bytes = maskUnprintable(f.Bytes)
		out[name] = &masked
	}
	return out
}

func printableDiagnostics(diags hcl.Diagnostics) hcl.Diagnostics {
	out := make(hcl.Diagnostics, 0, len(diags))
	for _, d := range diags {
		if d == nil {
			continue
		}
		masked := *d
		masked.Summary = string(maskUnprintable([]byte(d.Summary)))
		masked.Detail = string(maskUnprintable([]byte(d.Detail)))
		out = append(out, &masked)
	}
	return out
}

// maskUnprintable replaces each byte of a control or format character with '?'.
// That covers ESC, the C1 controls and the bidirectional overrides that make
// text read differently from what it is, as well as invalid UTF-8.
func maskUnprintable(src []byte) []byte {
	out := bytes.Clone(src)
	for i := 0; i < len(out); {
		r, size := utf8.DecodeRune(out[i:])
		if !isPrintable(r, size) {
			for j := range size {
				out[i+j] = '?'
			}
		}
		i += size
	}
	return out
}

func isPrintable(r rune, size int) bool {
	switch {
	case r == '\n' || r == '\t' || r == '\r':
		return true
	case r == utf8.RuneError && size == 1:
		return false
	default:
		return !unicode.IsControl(r) && !unicode.Is(unicode.Cf, r)
	}
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

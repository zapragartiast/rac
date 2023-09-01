package cli

import (
	"fmt"
	"io"
	"os"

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
				return errInvalid
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Recipe %s@%s is valid.\n", res.Recipe.Name, res.Recipe.Version)
			return err
		},
	}
	cmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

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
	return hcl.NewDiagnosticTextWriter(w, files, width, color).WriteDiagnostics(diags)
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

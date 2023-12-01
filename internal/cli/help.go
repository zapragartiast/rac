package cli

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

// Command groups, in the order an operator meets them: write a Recipe, ship it,
// watch it, and check the machine that does the work.
var commandGroups = []*cobra.Group{
	{ID: "recipe", Title: "Recipe"},
	{ID: "deploy", Title: "Deployment"},
	{ID: "observe", Title: "Observation"},
	{ID: "tool", Title: "Tooling"},
}

var commandGroup = map[string]string{
	"validate": "recipe", "lock": "recipe", "plan": "recipe",
	"deploy": "deploy", "destroy": "deploy",
	"status": "observe", "evaluate": "observe", "reconcile": "observe",
	"doctor": "tool",
}

func setupHelp(root *cobra.Command) {
	// List commands in the order they are added, which follows the workflow
	// (validate, lock, plan), rather than alphabetically.
	cobra.EnableCommandSorting = false
	root.AddGroup(commandGroups...)
	for _, c := range root.Commands() {
		if id, ok := commandGroup[c.Name()]; ok {
			c.GroupID = id
		}
	}
	root.SetHelpCommandGroupID("tool")
	root.SetCompletionCommandGroupID("tool")
	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		_ = writeHelp(cmd.OutOrStdout(), cmd, helpStyle(cmd.OutOrStdout()))
	})
	root.SetUsageFunc(func(cmd *cobra.Command) error {
		return writeHelp(cmd.OutOrStderr(), cmd, helpStyle(cmd.OutOrStderr()))
	})
}

// style wraps text in SGR sequences, or leaves it alone when color is off.
type style struct{ on bool }

func (s style) wrap(code, text string) string {
	if !s.on || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func (s style) heading(t string) string { return s.wrap("1", t) }
func (s style) name(t string) string    { return s.wrap("36", t) }
func (s style) dim(t string) string     { return s.wrap("2", t) }
func (s style) badge(t string) string   { return s.wrap("1;30;46", " "+t+" ") }

// helpStyle colors help only for a terminal, and never when NO_COLOR is set
// (https://no-color.org) or the terminal says it cannot.
func helpStyle(w io.Writer) style {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return style{}
	}
	return style{on: isTerminal(w)}
}

// buildDetails names the commit and toolchain this binary was built from, so a
// bug report can say exactly which rcp it was.
func buildDetails() string {
	parts := []string{}
	if info, ok := debug.ReadBuildInfo(); ok {
		var rev string
		var dirty bool
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
		if len(rev) > 7 {
			rev = rev[:7]
		}
		if rev != "" {
			if dirty {
				rev += "-dirty"
			}
			parts = append(parts, rev)
		}
	}
	parts = append(parts, runtime.Version(), runtime.GOOS+"/"+runtime.GOARCH)
	return strings.Join(parts, " · ")
}

func writeHelp(w io.Writer, cmd *cobra.Command, s style) error {
	var b strings.Builder
	line := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }

	line("%s %s  %s", s.badge("rcp"), s.heading(Version), s.dim(buildDetails()))
	line("")
	desc := strings.TrimSpace(cmd.Long)
	if desc == "" {
		desc = cmd.Short
	}
	if desc != "" {
		line("%s", desc)
		line("")
	}

	line("%s", s.heading("Usage"))
	if cmd.Runnable() {
		line("  %s", cmd.UseLine())
	}
	if cmd.HasAvailableSubCommands() {
		line("  %s %s", cmd.CommandPath(), s.dim("<command> [flags]"))
	}
	if len(cmd.Aliases) > 0 {
		line("")
		line("%s", s.heading("Aliases"))
		line("  %s", strings.Join(append([]string{cmd.Name()}, cmd.Aliases...), ", "))
	}
	if cmd.HasExample() {
		line("")
		line("%s", s.heading("Examples"))
		line("%s", cmd.Example)
	}

	if cmd.HasAvailableSubCommands() {
		width := 0
		for _, c := range cmd.Commands() {
			if c.IsAvailableCommand() || c.Name() == "help" {
				width = max(width, len(c.Name()))
			}
		}
		section := func(title, groupID string) {
			var rows []string
			for _, c := range cmd.Commands() {
				if c.GroupID != groupID || (!c.IsAvailableCommand() && c.Name() != "help") {
					continue
				}
				pad := strings.Repeat(" ", width-len(c.Name()))
				rows = append(rows, fmt.Sprintf("  %s%s   %s", s.name(c.Name()), pad, c.Short))
			}
			if len(rows) == 0 {
				return
			}
			line("")
			line("%s", s.heading(title))
			for _, r := range rows {
				line("%s", r)
			}
		}
		for _, g := range cmd.Groups() {
			section(g.Title, g.ID)
		}
		section("Commands", "")
	}

	if cmd.HasAvailableLocalFlags() {
		line("")
		line("%s", s.heading("Flags"))
		b.WriteString(cmd.LocalFlags().FlagUsages())
	}
	if cmd.HasAvailableInheritedFlags() {
		line("")
		line("%s", s.heading("Global Flags"))
		b.WriteString(cmd.InheritedFlags().FlagUsages())
	}

	if cmd.HasAvailableSubCommands() {
		line("")
		line("%s", s.dim(fmt.Sprintf("Run %q for more about a command.", cmd.CommandPath()+" <command> --help")))
	}

	_, err := io.WriteString(w, b.String())
	return err
}

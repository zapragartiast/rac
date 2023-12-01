package cli

import (
	"bytes"
	"strings"
	"testing"
)

// Help names the release it came from and groups commands by workflow. Written
// to something that is not a terminal, it carries no escape sequences.
func TestHelpShowsVersionAndGroups(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}, {"help"}, {"plan", "--help"}} {
		var out, errb bytes.Buffer
		if code := Execute(args, &out, &errb); code != exitOK {
			t.Fatalf("%v: exit %d\n%s", args, code, errb.String())
		}
		got := out.String()
		if !strings.Contains(strings.SplitN(got, "\n", 2)[0], Version) {
			t.Errorf("%v: first line does not name %s:\n%s", args, Version, got)
		}
		if strings.Contains(got, "\x1b") {
			t.Errorf("%v: help written to a buffer contains an escape sequence", args)
		}
	}
	var out, errb bytes.Buffer
	Execute(nil, &out, &errb)
	got := out.String()
	last := -1
	for _, want := range []string{"Recipe\n", "  validate", "  lock", "  plan", "Deployment\n", "  deploy", "Observation\n", "  status", "Tooling\n", "  doctor"} {
		i := strings.Index(got, want)
		if i < 0 || i < last {
			t.Errorf("%q missing or out of order in:\n%s", want, got)
		}
		last = i
	}
}

func TestHelpStyleHonoursNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if helpStyle(nil).on {
		t.Error("NO_COLOR set, yet help would be colored")
	}
	if got := (style{on: true}).name("plan"); got != "\x1b[36mplan\x1b[0m" {
		t.Errorf("got %q", got)
	}
}

package ansible

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// unsafeData marks a value that came from a Recipe or a secret. Ansible runs
// every string in a playbook or a vars file through Jinja on the control
// machine, where lookup('pipe', ...) runs a command, so every such string is
// tagged !unsafe and stays data. The tag is why these files are YAML: JSON
// cannot carry one.
type unsafeData struct{ value any }

// plainKey matches a map key that cannot hold Jinja, so it needs no tag. Every
// key RaC writes has this shape; a tag on anything else keeps a key from an
// edited plan from becoming a template.
var plainKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// UnsafeYAML renders v with every string tagged !unsafe. It is flow-style YAML,
// which reads like indented JSON.
func UnsafeYAML(v any) ([]byte, error) { return renderYAML(unsafeData{v}) }

func renderYAML(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeYAML(&buf, v, "", false); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

func writeYAML(b *bytes.Buffer, v any, indent string, tagged bool) error {
	switch x := v.(type) {
	case unsafeData:
		plain, err := plainValue(x.value)
		if err != nil {
			return err
		}
		return writeYAML(b, plain, indent, true)
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case json.Number:
		b.WriteString(x.String())
	case string:
		if tagged {
			b.WriteString("!unsafe ")
		}
		writeYAMLString(b, x)
	case []any:
		return writeYAMLList(b, x, indent, tagged)
	case map[string]any:
		return writeYAMLMap(b, x, indent, tagged)
	default:
		return fmt.Errorf("cannot render %T as YAML", v)
	}
	return nil
}

func writeYAMLList(b *bytes.Buffer, items []any, indent string, tagged bool) error {
	if len(items) == 0 {
		b.WriteString("[]")
		return nil
	}
	inner := indent + "  "
	b.WriteString("[\n")
	for i, item := range items {
		b.WriteString(inner)
		if err := writeYAML(b, item, inner, tagged); err != nil {
			return err
		}
		if i < len(items)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString(indent + "]")
	return nil
}

func writeYAMLMap(b *bytes.Buffer, m map[string]any, indent string, tagged bool) error {
	if len(m) == 0 {
		b.WriteString("{}")
		return nil
	}
	inner := indent + "  "
	keys := slices.Sorted(maps.Keys(m))
	b.WriteString("{\n")
	for i, k := range keys {
		b.WriteString(inner)
		if tagged && !plainKey.MatchString(k) {
			b.WriteString("!unsafe ")
		}
		writeYAMLString(b, k)
		b.WriteString(": ")
		if err := writeYAML(b, m[k], inner, tagged); err != nil {
			return err
		}
		if i < len(keys)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString(indent + "}")
	return nil
}

// writeYAMLString writes a double-quoted scalar in ASCII. PyYAML refuses some
// characters written raw, such as U+007F and the C1 controls, so everything
// outside printable ASCII is escaped.
func writeYAMLString(b *bytes.Buffer, s string) {
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			out.WriteString(`\"`)
		case r == '\\':
			out.WriteString(`\\`)
		case r == '\n':
			out.WriteString(`\n`)
		case r == '\t':
			out.WriteString(`\t`)
		case r == '\r':
			out.WriteString(`\r`)
		case r >= 0x20 && r < 0x7f:
			out.WriteRune(r)
		case r > 0xffff:
			fmt.Fprintf(&out, `\U%08x`, r)
		default:
			fmt.Fprintf(&out, `\u%04x`, r)
		}
	}
	out.WriteByte('"')
	b.WriteString(out.String())
}

// plainValue reduces any JSON-shaped value to the types writeYAML handles.
func plainValue(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

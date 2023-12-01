package tofu_test

import (
	"strings"
	"testing"

	"radiant/rac/backend/tofu"
	"radiant/rac/model"
)

// Strings in main.tf.json are templates, so these would read files on the
// operator's machine during plan. validate refuses them too, but the model can
// also come from an edited plan or state file.
func TestRenderRefusesTemplateSyntax(t *testing.T) {
	for _, value := range []string{`${file("/etc/hosts")}`, `$${file("/etc/hosts")}`, `%{if true}x%{endif}`, `t3.medium${x}`} {
		for _, attr := range []string{"type", "location"} {
			r := serverResource("gcp", map[string]string{"type": "e2-medium", "location": "asia-southeast1-b"})
			r.Attrs[attr] = value
			_, err := tofu.Render([]model.Resource{r}, tofu.Inputs{Recipe: "webapp", DeployKey: deployKey})
			if err == nil || !strings.Contains(err.Error(), "template syntax") {
				t.Errorf("%s = %s: got %v", attr, value, err)
			}
		}
	}
	r := serverResource("aws", map[string]string{"size": "2cpu-4gb", "location": "ap-southeast-1"})
	if _, err := tofu.Render([]model.Resource{r}, tofu.Inputs{Recipe: "${path.cwd}", DeployKey: deployKey}); err == nil {
		t.Error("template syntax in the Recipe name was rendered")
	}
}

// Adapters must still be able to refer to their own resources.
func TestRenderKeepsAdapterReferences(t *testing.T) {
	r := serverResource("aws", map[string]string{"size": "2cpu-4gb", "location": "ap-southeast-1"})
	ws, err := tofu.Render([]model.Resource{r}, tofu.Inputs{Recipe: "webapp", DeployKey: deployKey})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ws.JSON), "${aws_") {
		t.Errorf("no reference in:\n%s", ws.JSON)
	}
}

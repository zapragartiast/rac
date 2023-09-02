package recipe_test

import (
	"errors"
	"strings"
	"testing"

	"radiant/rac/recipe"
)

func TestEvalString(t *testing.T) {
	values := map[string]string{"datastore.redis.url": "redis://x", "server.ipv4": "203.0.113.10"}
	secret := func(p string) (string, error) {
		if p == "ok" {
			return "s3cret", nil
		}
		return "", errors.New("no such secret")
	}
	for src, want := range map[string]string{
		`"production"`:             "production",
		`datastore.redis.url`:      "redis://x",
		`secret("ok")`:             "s3cret",
		`"http://${server.ipv4}/"`: "http://203.0.113.10/",
		`8080`:                     "8080",
	} {
		got, err := recipe.EvalString(src, values, secret)
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v; want %q", src, got, err, want)
		}
	}
	if _, err := recipe.EvalString(`secret("nope")`, values, secret); err == nil || !strings.Contains(err.Error(), "no such secret") {
		t.Errorf("got %v", err)
	}
	if _, err := recipe.EvalString(`datastore.mysql.url`, values, secret); err == nil {
		t.Error("an unknown reference must fail")
	}
}

func TestSecretRefs(t *testing.T) {
	got, err := recipe.SecretRefs(`"${secret("b")}-${secret("a")}-${secret("b")}"`)
	if err != nil || strings.Join(got, ",") != "a,b" {
		t.Errorf("got %v, %v", got, err)
	}
	if got, err := recipe.SecretRefs(`datastore.redis.url`); err != nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}

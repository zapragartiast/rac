package plan

import (
	"encoding/json"
	"slices"

	"radiant/rac/model"
)

// The rules below are the v0.3 adapters' knowledge of their own changes. They
// live in one place so a reviewer can read them as a table; an attribute
// without a rule is treated as Replace, the conservative choice.

// attrClass classifies a change of one attribute of r from before to after.
func attrClass(r model.Resource, attr, before, after string) ChangeClass {
	switch r.Kind {
	case model.KindServer:
		switch attr {
		case "size", "type":
			return Restart // resizing powers the server off and on
		}
		return Replace
	case model.KindDomain:
		return Replace // a new hostname is a new record
	case model.KindTLS:
		return InPlace // a new certificate is issued alongside the old one
	case model.KindProxy:
		return Restart
	case model.KindRuntime:
		return Restart // install the new runtime, restart the processes
	case model.KindDatastore:
		return datastoreClass(r, attr, before, after)
	case model.KindApp, model.KindProcess:
		return Restart // new release, graceful restart
	case model.KindSchedule:
		return InPlace // a timer changes without interrupting anything
	}
	return Replace
}

func datastoreClass(r model.Resource, attr, before, after string) ChangeClass {
	switch r.Adapter {
	case "postgresql-pgdg":
		switch attr {
		case "version", "role":
			return Migrate // a major upgrade or a change of role moves data
		case "credentials":
			return Restart
		case "extensions":
			// Adding an extension is safe; dropping one drops what uses it.
			if isSubset(before, after) {
				return InPlace
			}
			return Migrate
		}
	case "redis-ubuntu":
		switch attr {
		case "version", "role", "credentials":
			return Restart
		}
	}
	return Migrate
}

// destroyClass classifies removing r.
func destroyClass(r model.Resource) ChangeClass {
	switch r.Kind {
	case model.KindProcess:
		return Restart // stopping a process type
	case model.KindSchedule:
		return InPlace
	case model.KindServer, model.KindDomain, model.KindTLS, model.KindProxy,
		model.KindRuntime, model.KindDatastore, model.KindApp:
	}
	if r.DataBearing {
		return Forbidden
	}
	return Replace
}

// escalate applies the data-bearing rule: replacing something that holds
// data is a migration, not a replacement.
func escalate(c ChangeClass, r model.Resource) ChangeClass {
	if c == Replace && r.DataBearing {
		return Migrate
	}
	return c
}

// isSubset reports whether the JSON list a is contained in the JSON list b.
func isSubset(a, b string) bool {
	var xa, xb []string
	if a != "" && json.Unmarshal([]byte(a), &xa) != nil {
		return false
	}
	if b != "" && json.Unmarshal([]byte(b), &xb) != nil {
		return false
	}
	for _, x := range xa {
		if !slices.Contains(xb, x) {
			return false
		}
	}
	return true
}

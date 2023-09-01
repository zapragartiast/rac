package plan

import (
	"encoding/json"
	"fmt"

	"radiant/rac/model"
)

// Stage is a kind of phase. Phases run in stage order; a stage with nothing
// to do in a given Recipe is left out.
type Stage int

// Stages, from section 8 of the architecture. A new stage starts wherever a
// capability needs another backend's output: the server's address, the
// proxy, or every output the application's environment refers to.
const (
	StageInfrastructure Stage = iota
	StageWaitForHost
	StageHostStack
	StageTLS
	StageApplication
	StageEvaluate
)

var stageNames = map[Stage]string{
	StageInfrastructure: "Infrastructure",
	StageWaitForHost:    "Wait for host",
	StageHostStack:      "Host stack",
	StageTLS:            "TLS",
	StageApplication:    "Application",
	StageEvaluate:       "Evaluate",
}

func (s Stage) String() string { return stageNames[s] }

// MarshalJSON writes the stage by name.
func (s Stage) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

// UnmarshalJSON reads a stage written by MarshalJSON.
func (s *Stage) UnmarshalJSON(b []byte) error {
	var name string
	if err := json.Unmarshal(b, &name); err != nil {
		return err
	}
	for k, v := range stageNames {
		if v == name {
			*s = k
			return nil
		}
	}
	return fmt.Errorf("unknown stage %q", name)
}

// builtin is the backend name of phases RaC runs itself.
const builtin = "rac"

// StageOf places a resource kind in its stage.
func StageOf(k model.Kind) Stage {
	switch k {
	case model.KindServer, model.KindDomain:
		return StageInfrastructure
	case model.KindProxy, model.KindRuntime, model.KindDatastore:
		return StageHostStack
	case model.KindTLS:
		return StageTLS // needs the DNS record and the proxy
	case model.KindApp, model.KindProcess, model.KindSchedule:
		return StageApplication // needs every output above, and secrets
	}
	return StageApplication
}

// Phase is one batch of work for one backend.
type Phase struct {
	Number  int    `json:"number"`
	Stage   Stage  `json:"stage"`
	Name    string `json:"name"`
	Backend string `json:"backend"`
	// Changes are the IDs of the changes in this phase, in plan order.
	Changes []string `json:"changes,omitempty"`
}

// phases orders changes into phases. Destroyed resources run in the stage of
// their kind, like the rest. Waiting for the host and evaluating always run
// when the deployment has a server.
func phases(changes []Change) []Phase {
	byStage := map[Stage]*Phase{}
	hasServer := false
	for _, c := range changes {
		if c.Kind == model.KindServer && c.Action != ActionDestroy {
			hasServer = true
		}
		s := StageOf(c.Kind)
		p, ok := byStage[s]
		if !ok {
			p = &Phase{Stage: s, Name: s.String(), Backend: c.Backend}
			byStage[s] = p
		}
		p.Changes = append(p.Changes, c.ID)
	}
	if hasServer {
		byStage[StageWaitForHost] = &Phase{Stage: StageWaitForHost, Name: StageWaitForHost.String(), Backend: builtin}
		byStage[StageEvaluate] = &Phase{Stage: StageEvaluate, Name: StageEvaluate.String(), Backend: builtin}
	}

	var out []Phase
	for s := StageInfrastructure; s <= StageEvaluate; s++ {
		if p, ok := byStage[s]; ok {
			p.Number = len(out) + 1
			out = append(out, *p)
		}
	}
	return out
}

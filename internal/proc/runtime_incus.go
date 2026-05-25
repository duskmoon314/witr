package proc

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/pranshuparmar/witr/pkg/model"
)

func init() { registerRuntime(incusRuntime{}) }

type incusRuntime struct{}

func (incusRuntime) Name() string    { return "incus" }
func (incusRuntime) Available() bool { return binAvailable("incus") }

// incusCache holds the result of `incus list --format json` so that List() and
// HostPID() share a single CLI call per invocation.
var (
	incusCache     []incusInstance
	incusCacheOnce sync.Once
)

func incusList() []incusInstance {
	incusCacheOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), runtimeQueryTimeout)
		defer cancel()

		out, err := exec.CommandContext(ctx, "incus", "list", "--format", "json").Output()
		if err != nil {
			return
		}
		json.Unmarshal(out, &incusCache)
	})
	return incusCache
}

func (incusRuntime) List() []*model.ContainerMatch {
	var matches []*model.ContainerMatch
	for _, inst := range incusList() {
		state := strings.ToLower(inst.Status)
		matches = append(matches, &model.ContainerMatch{
			Runtime:   "incus",
			ID:        inst.Name,
			Name:      inst.Name,
			Image:     incusImageLabel(inst.Config),
			State:     state,
			Status:    inst.Status,
			CreatedAt: inst.CreatedAt,
			StartedAt: inst.State.StartedAt,
		})
	}
	return matches
}

func (incusRuntime) HostPID(id string) int {
	for _, inst := range incusList() {
		if inst.Name == id {
			return inst.State.PID
		}
	}
	return 0
}

// incusInstance represents one entry from `incus list --format json`.
type incusInstance struct {
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Status    string            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	Config    map[string]string `json:"config"`
	State     incusState        `json:"state"`
}

type incusState struct {
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
}

func incusImageLabel(cfg map[string]string) string {
	name := cfg["image.name"]
	desc := cfg["image.description"]
	if name != "" && desc != "" {
		return name + " (" + desc + ")"
	}
	if desc != "" {
		return desc
	}
	if name != "" {
		return name
	}
	return cfg["image.os"] + " " + cfg["image.release"]
}

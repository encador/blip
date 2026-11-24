package state

import "time"

// Instance is the on-disk record written by `blip instance up`
// ($XDG_STATE_HOME/blip/instance.json).
type Instance struct {
	URL         string    `json:"url"`
	ContainerID string    `json:"container_id"`
	Backend     string    `json:"backend"`
	Version     string    `json:"version"`
	StartedAt   time.Time `json:"started_at"`
}

// Load reads the instance record from path. Any unreadable, malformed or
// incomplete file is an error; callers decide what to do with it.
//
// Stub: compile-time interface only; the task implementation replaces this.
func Load(path string) (Instance, error) {
	panic("state: not implemented")
}

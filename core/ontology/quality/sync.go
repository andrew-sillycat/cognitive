package quality

import "fmt"

var syncTransitions = []Transition{
	{From: "pending", To: "synced", Trigger: "sync_complete"},
	{From: "synced", To: "stale", Trigger: "expire"},
	{From: "stale", To: "pending", Trigger: "refresh"},
	{From: "stale", To: "synced", Trigger: "sync_complete"},
}

func CanSyncTransition(from, to string) bool {
	for _, t := range syncTransitions {
		if t.From == from && t.To == to {
			return true
		}
	}
	return false
}

func TransitionSync(current, target string) error {
	if !CanSyncTransition(current, target) {
		return fmt.Errorf("invalid sync transition: %s -> %s", current, target)
	}
	return nil
}

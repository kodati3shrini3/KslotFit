// slots.go remembers which slice a model was given when its load was started, so that the slice does not change while the model loads or runs
package main

import (
	"sync" // sync protects the pins
	"time" // time ages the pins
)

// pinGrace is how long a pin of a model that shows as stopped is kept: the load was just started and the scale is not applied yet
const pinGrace = 2 * time.Minute

// slotPin is what is remembered about one model
type slotPin struct {
	box   int       // the position of its slice (typed sizes in order, the rest last); 0 when none was chosen
	room  float64   // the room (free memory plus what the running workloads hold) when the load was started
	since time.Time // when the load was started
}

// slotPins holds the pins by model name
var slotPins = struct {
	mu sync.Mutex         // guards the map
	m  map[string]slotPin // model name to pin
}{m: map[string]slotPin{}}

// pinSlot remembers the slice and the room for a model whose load starts now
func pinSlot(model string, box int, room float64) {
	// Lock
	slotPins.mu.Lock()
	// Unlock at the end
	defer slotPins.mu.Unlock()
	// Remember
	slotPins.m[model] = slotPin{box: box, room: room, since: time.Now()}
}

// resetSlotPins forgets every pin (used by the tests)
func resetSlotPins() {
	// Lock
	slotPins.mu.Lock()
	// Unlock at the end
	defer slotPins.mu.Unlock()
	// Forget
	slotPins.m = map[string]slotPin{}
}

// applySlotPins puts the fixed room into the plan input while a model loads, and returns the slice position of every pinned model that is on; pins of models that are stopped for good are dropped
func applySlotPins(in *BudgetInput, ms []Model) map[string]int {
	// Lock
	slotPins.mu.Lock()
	// Unlock at the end
	defer slotPins.mu.Unlock()
	// The state of every model
	state := map[string]string{}
	// Collect them
	for _, m := range ms {
		// By name
		state[m.Name] = m.State
	}
	// The slice of every pinned model that is on
	boxes := map[string]int{}
	// The newest pin of a model that is loading decides the fixed room
	var newest time.Time
	// Look at every pin
	for name, p := range slotPins.m {
		// An old pin
		stale := time.Since(p.since) > pinGrace
		// The state (unknown when the model list could not be read)
		st, known := state[name]
		// A model that is gone or stopped: keep the pin only just after the click
		if !known || st == "stopped" {
			// Old: forget it
			if stale {
				// Drop
				delete(slotPins.m, name)
				// Next pin
				continue
			}
		}
		// The slice of the model
		if p.box > 0 {
			// Keep it
			boxes[name] = p.box
		}
		// The room stays fixed while the model loads (and just after the click)
		if (st == "starting" || !known || st == "stopped") && p.room > 0 && p.since.After(newest) {
			// Fix it
			in.RoomGiB, newest = p.room, p.since
		}
	}
	// Hand the slices back
	return boxes
}

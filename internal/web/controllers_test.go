package web

import (
	"testing"
	"time"

	"github.com/Spont-427/touchbridge-controller/internal/input"
)

func TestControllerTrackingAndEvents(t *testing.T) {
	server := &Server{}
	var events []ServerEvent
	server.OnEvent = func(event ServerEvent) { events = append(events, event) }

	start := time.Now()
	server.registerController(2, "192.168.1.20:50001", start)
	server.registerController(0, "192.168.1.21:50002", start.Add(time.Second))

	controllers := server.Controllers()
	if len(controllers) != 2 {
		t.Fatalf("Controllers() returned %d entries, want 2", len(controllers))
	}
	if controllers[0].Player != 1 || controllers[1].Player != 3 {
		t.Fatalf("controllers are not ordered by player: %+v", controllers)
	}
	if controllers[1].Remote != "192.168.1.20:50001" || !controllers[1].Since.Equal(start) {
		t.Fatalf("controller details were not preserved: %+v", controllers[1])
	}

	server.unregisterController(2)
	server.unregisterController(2) // A repeated release must be harmless.
	controllers = server.Controllers()
	if len(controllers) != 1 || controllers[0].Player != 1 {
		t.Fatalf("unexpected controllers after release: %+v", controllers)
	}

	if len(events) != 3 {
		t.Fatalf("emitted %d events, want 3: %+v", len(events), events)
	}
	if events[0].Kind != "connected" || events[0].Player != 3 {
		t.Fatalf("unexpected first event: %+v", events[0])
	}
	if events[2].Kind != "disconnected" || events[2].Player != 3 || events[2].Remote != "192.168.1.20:50001" {
		t.Fatalf("unexpected disconnect event: %+v", events[2])
	}
}

func TestControllerLimitUsesBackendSlots(t *testing.T) {
	if got := (&Server{}).ControllerLimit(); got != 1 {
		t.Fatalf("nil backend limit = %d, want 1", got)
	}
	if got := (&Server{Input: &input.Mock{}}).ControllerLimit(); got != input.MaxGamepadSlots {
		t.Fatalf("mock backend limit = %d, want %d", got, input.MaxGamepadSlots)
	}
}

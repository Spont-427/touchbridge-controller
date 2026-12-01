package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Spont-427/touchbridge-controller/internal/input"
	"github.com/Spont-427/touchbridge-controller/internal/web"
)

// The local console redraws a small dashboard in place instead of scrolling
// log lines. Non-terminal output (CI, pipes, service managers) keeps the plain
// line-oriented report in main.go.
const (
	ansiReset         = "\x1b[0m"
	ansiBold          = "\x1b[1m"
	ansiDim           = "\x1b[2m"
	ansiGreen         = "\x1b[32m"
	ansiYellow        = "\x1b[33m"
	ansiAltScreen     = "\x1b[?1049h"
	ansiExitAltScreen = "\x1b[?1049l"
	ansiHideCursor    = "\x1b[?25l"
	ansiShowCursor    = "\x1b[?25h"
	ansiHome          = "\x1b[H"
	ansiClearBelow    = "\x1b[0J"
	dashboardWidth    = 72
)

type consoleEvent struct {
	At   time.Time
	Text string
}

type dashboard struct {
	app           *web.Server
	backend       input.Backend
	version       string
	scheme        string
	port          int
	discoveryPort int
	dryRun        bool
	started       time.Time
	out           *os.File
	mu            sync.Mutex
	events        []consoleEvent
}

func newDashboard(app *web.Server, backend input.Backend, version, scheme string, port, discoveryPort int, dryRun bool) *dashboard {
	return &dashboard{
		app: app, backend: backend, version: version, scheme: scheme,
		port: port, discoveryPort: discoveryPort, dryRun: dryRun,
		started: time.Now(), out: os.Stdout,
	}
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// Active reports whether the dashboard should be drawn and logs suppressed.
func (d *dashboard) Active() bool {
	if !isTerminal(d.out) {
		return false
	}
	term := strings.ToLower(os.Getenv("TERM"))
	return term != "dumb"
}

func (d *dashboard) useColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return d.Active()
}

// recordEvent keeps a short activity feed for the dashboard.
func (d *dashboard) recordEvent(event web.ServerEvent) {
	text := event.Text
	if event.Player > 0 {
		text = fmt.Sprintf("P%d %s", event.Player, text)
	}
	if event.Remote != "" {
		text += " · " + event.Remote
	}
	d.mu.Lock()
	d.events = append(d.events, consoleEvent{At: event.Time, Text: text})
	if len(d.events) > 5 {
		d.events = d.events[len(d.events)-5:]
	}
	d.mu.Unlock()
}

// Run draws the dashboard until ctx is cancelled. It restores the terminal
// before returning so the caller can print a final message.
func (d *dashboard) Run(ctx context.Context) {
	fmt.Fprint(d.out, ansiAltScreen+ansiHideCursor)
	defer fmt.Fprint(d.out, ansiShowCursor+ansiExitAltScreen)
	d.draw()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.draw()
		}
	}
}

func (d *dashboard) draw() {
	fmt.Fprint(d.out, ansiHome+renderDashboard(d.snapshot(), d.useColor())+ansiClearBelow)
}

type dashboardState struct {
	Version          string
	Scheme           string
	Port             int
	DiscoveryPort    int
	DryRun           bool
	Now              time.Time
	Started          time.Time
	PIN              string
	PINExpiry        time.Time
	PINError         bool
	Controllers      []web.ControllerInfo
	Limit            int
	GamepadAvailable bool
	GamepadStatus    string
	Events           []consoleEvent
}

func (d *dashboard) snapshot() dashboardState {
	now := time.Now()
	pin, expiry, err := d.app.CurrentPairing(now)
	limit := d.app.ControllerLimit()
	gamepadStatus := "Virtual gamepad unavailable"
	gamepadAvailable := false
	if gamepad, ok := d.backend.(input.GamepadBackend); ok {
		gamepadAvailable = gamepad.GamepadAvailable()
	}
	if provider, ok := d.backend.(input.GamepadStatusProvider); ok {
		if status := strings.TrimSpace(provider.GamepadStatus()); status != "" {
			gamepadStatus = status
		}
	}
	d.mu.Lock()
	events := append([]consoleEvent(nil), d.events...)
	d.mu.Unlock()
	return dashboardState{
		Version: d.version, Scheme: d.scheme, Port: d.port,
		DiscoveryPort: d.discoveryPort, DryRun: d.dryRun,
		Now: now, Started: d.started, PIN: pin, PINExpiry: expiry, PINError: err != nil,
		Controllers: d.app.Controllers(), Limit: limit,
		GamepadAvailable: gamepadAvailable, GamepadStatus: gamepadStatus,
		Events: events,
	}
}

func paint(color bool, code, text string) string {
	if !color {
		return text
	}
	return code + text + ansiReset
}

func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	if limit <= 1 {
		return string(runes[:limit])
	}
	return string(runes[:limit-1]) + "…"
}

func formatDuration(value time.Duration) string {
	if value < 0 {
		value = 0
	}
	value = value.Round(time.Second)
	hours := int(value / time.Hour)
	minutes := int(value/time.Minute) % 60
	seconds := int(value/time.Second) % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// renderDashboard builds one full frame. It intentionally avoids a live
// terminal size query so it works in every terminal and in piped test runs;
// lines stay within dashboardWidth columns.
func renderDashboard(state dashboardState, color bool) string {
	var lines []string
	title := fmt.Sprintf("TouchBridge %s", state.Version)
	if state.PINError {
		title += "  " + paint(color, ansiYellow, "pairing unavailable")
	} else {
		title += "  " + paint(color, ansiGreen, "● ready")
	}
	lines = append(lines, paint(color, ansiBold, title))
	lines = append(lines, paint(color, ansiDim, strings.Repeat("─", dashboardWidth)))

	// Pad the plain label before adding colour so the escape sequences do not
	// consume the alignment width.
	field := func(label, value string) string {
		return paint(color, ansiDim, fmt.Sprintf("%-17s", label)) + " " + value
	}

	url := fmt.Sprintf("%s://<computer-ip>:%d", state.Scheme, state.Port)
	lines = append(lines, field("Controller URL", url))

	switch {
	case state.PINError:
		lines = append(lines, field("Pairing PIN", "unavailable"))
	default:
		remaining := state.PINExpiry.Sub(state.Now)
		expiry := "renews in " + formatDuration(remaining)
		if remaining <= 0 {
			expiry = "renewing…"
		}
		lines = append(lines, field("Pairing PIN",
			paint(color, ansiBold, state.PIN)+"   "+paint(color, ansiDim, "("+expiry+")")))
	}

	mode := "Live desktop input"
	if state.DryRun {
		mode = "Dry run — no desktop input"
	}
	lines = append(lines, field("Input", mode))

	gamepad := state.GamepadStatus
	if !state.GamepadAvailable && gamepad != "" {
		gamepad = "disabled — " + gamepad
	}
	lines = append(lines, field("Gamepad", clip(gamepad, dashboardWidth-18)))

	discovery := "disabled"
	if state.DiscoveryPort > 0 {
		discovery = fmt.Sprintf("UDP %d", state.DiscoveryPort)
	}
	lines = append(lines, field("Discovery", discovery))

	security := "HTTP — trusted private network only"
	if state.Scheme == "https" {
		security = "HTTPS/WSS enabled"
	}
	lines = append(lines, field("Security", security))
	lines = append(lines, "")

	lines = append(lines, paint(color, ansiBold, fmt.Sprintf("Controllers  %d / %d",
		len(state.Controllers), state.Limit)))
	if len(state.Controllers) == 0 {
		lines = append(lines, paint(color, ansiDim, "  Waiting for a phone to pair…"))
	} else {
		for _, controller := range state.Controllers {
			lines = append(lines, fmt.Sprintf("  %s  %-26s %s",
				paint(color, ansiGreen, fmt.Sprintf("P%d", controller.Player)),
				clip(controller.Remote, 26),
				paint(color, ansiDim, "connected "+formatDuration(state.Now.Sub(controller.Since)))))
		}
	}
	lines = append(lines, "")

	lines = append(lines, paint(color, ansiBold, "Activity"))
	if len(state.Events) == 0 {
		lines = append(lines, paint(color, ansiDim, "  No connections yet"))
	} else {
		for _, event := range state.Events {
			lines = append(lines, fmt.Sprintf("  %s  %s",
				paint(color, ansiDim, event.At.Format("15:04:05")),
				clip(event.Text, dashboardWidth-11)))
		}
	}
	lines = append(lines, "")
	lines = append(lines, paint(color, ansiDim, "Ctrl+C stops TouchBridge"))
	return strings.Join(lines, "\n") + "\n"
}

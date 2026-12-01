package main

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Spont-427/touchbridge-controller/internal/web"
)

func dashboardFixture(now time.Time) dashboardState {
	return dashboardState{
		Version: "9.9.9", Scheme: "http", Port: 8765, DiscoveryPort: 8766,
		Now: now, Started: now.Add(-5 * time.Minute),
		PIN: "012345", PINExpiry: now.Add(9*time.Minute + 41*time.Second),
		Limit: 4, GamepadAvailable: true,
		GamepadStatus: "Linux uinput virtual gamepad ready (up to 4 players)",
		Controllers: []web.ControllerInfo{
			{Player: 1, Remote: "192.168.1.5:50001", Since: now.Add(-2 * time.Minute)},
		},
		Events: []consoleEvent{
			{At: now.Add(-2 * time.Minute), Text: "P1 controller connected · 192.168.1.5:50001"},
		},
	}
}

func TestRenderDashboardShowsLiveState(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 30, 0, 0, time.UTC)
	frame := renderDashboard(dashboardFixture(now), false)
	for _, want := range []string{
		"TouchBridge 9.9.9", "ready", "012345", "09:41",
		"Controllers  1 / 4", "P1", "192.168.1.5:50001", "02:00",
		"P1 controller connected", "UDP 8766", "trusted private network",
		"Ctrl+C stops TouchBridge",
	} {
		if !strings.Contains(frame, want) {
			t.Errorf("dashboard frame missing %q:\n%s", want, frame)
		}
	}
	if strings.Contains(frame, "\x1b") {
		t.Fatal("plain dashboard frame must not contain ANSI escapes")
	}
	if !strings.Contains(frame, "Controller URL    http") || !strings.Contains(frame, "Discovery         UDP") {
		t.Fatalf("dashboard fields are not aligned:\n%s", frame)
	}
	for _, line := range strings.Split(frame, "\n") {
		if width := utf8.RuneCountInString(line); width > dashboardWidth+8 {
			t.Errorf("dashboard line is %d columns wide: %q", width, line)
		}
	}
}

func TestRenderDashboardEmptyAndErrorStates(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 30, 0, 0, time.UTC)
	state := dashboardState{
		Version: "1.0.0", Scheme: "https", Port: 443, DiscoveryPort: 0,
		Now: now, Started: now, PINError: true, Limit: 1,
		GamepadStatus: "Virtual gamepad unavailable",
	}
	frame := renderDashboard(state, false)
	for _, want := range []string{"pairing unavailable", "HTTPS/WSS enabled", "Discovery", "disabled", "Controllers  0 / 1", "Waiting for a phone"} {
		if !strings.Contains(frame, want) {
			t.Errorf("dashboard frame missing %q:\n%s", want, frame)
		}
	}
	if strings.Contains(frame, "012345") {
		t.Fatal("frame leaked a PIN while pairing was unavailable")
	}
}

func TestRenderDashboardColorAndClip(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 30, 0, 0, time.UTC)
	frame := renderDashboard(dashboardFixture(now), true)
	if !strings.Contains(frame, "\x1b[") {
		t.Fatal("color frame should contain ANSI escapes")
	}
	if got := clip("abcdefghij", 5); got != "abcd…" {
		t.Fatalf("clip = %q", got)
	}
	if got := clip("abc", 5); got != "abc" {
		t.Fatalf("clip short = %q", got)
	}
	if got := formatDuration(3725 * time.Second); got != "1:02:05" {
		t.Fatalf("formatDuration = %q", got)
	}
}

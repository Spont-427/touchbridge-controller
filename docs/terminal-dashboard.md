# Desktop terminal dashboard

When TouchBridge starts with standard output connected to an interactive terminal, it uses an alternate-screen dashboard that redraws once per second.

The dashboard displays:

- Desktop server version and readiness.
- Controller URL and the current six-digit pairing PIN with its renewal countdown.
- Input mode, virtual-gamepad status, LAN discovery status and transport security mode.
- Connected controller count, player slot, remote address and connection duration.
- A rolling activity feed for controller connection, disconnection and rejected/busy attempts.

The pairing PIN is visible in the local terminal because it is needed to pair a phone. Treat terminal access and captured terminal recordings as sensitive while TouchBridge is running. The dashboard does not include device bearer tokens.

## Terminal behaviour

- Press **Ctrl+C** to stop the server. The dashboard restores the cursor and previous terminal screen before the shutdown message is printed.
- Set `NO_COLOR` to keep the dashboard while disabling ANSI colours.
- Set `TERM=dumb` to disable the dashboard and use the plain startup report.
- When stdout is redirected or piped, TouchBridge keeps its line-oriented startup report so service managers, scripts and CI are not affected by terminal control sequences.

The dashboard is a local status view. It does not change the pairing protocol or expose the PIN through the LAN status endpoint; that endpoint remains loopback-only.

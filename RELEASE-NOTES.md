# TouchBridge 0.10.0

TouchBridge 0.10.0 improves trigger defaults and connection handling, and adds a live terminal dashboard to the desktop server.

## Highlights

- Use digital LT/RT buttons by default for new users while preserving explicitly saved analog preferences.
- Redesign the Computers screen around a single Find your computer card, conditional Saved/Nearby sections and collapsible manual pairing.
- Add a Connect/Disconnect action to the Layouts header.
- Release held input and close the controller WebSocket when the Android app leaves the foreground or closes.
- Show server readiness, the pairing PIN and renewal countdown, input/gamepad/discovery/security status, connected players and recent activity in an interactive terminal dashboard.
- Preserve the existing plain startup report for pipes and service managers; honour `NO_COLOR` and `TERM=dumb`.

## Android and desktop versions

- Android `versionName`: `0.10.0`
- Android `versionCode`: `17`
- Desktop server version: `0.10.0`
- Service-worker shell cache: `touchbridge-shell-v16`

## Release assets

- **Android stable:** `TouchBridge-0.10.0.apk` — sign with the same private release key and alias used for v0.9.1.
- **Android debug:** `TouchBridge-0.10.0-debug.apk` — debug-signed and attached by GitHub Actions for testing.
- **Desktop:** Windows x64, Linux x86_64 and Linux ARM64 packages are attached by the release workflow.

The stable APK must use the existing release signing certificate so v0.9.1 installations can update in place. The debug APK is for testing only and must not be published as the stable Android download.

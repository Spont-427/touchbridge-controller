# Validation record — 0.10.0

Date: 2026-12-01. Android target: `versionCode` 17, `versionName` 0.10.0. Desktop server version: 0.10.0. Service-worker shell cache: v16.

## Automated source checks

`FUZZ_TIME=1x ./scripts/check.sh` completed all nine available local stages successfully.

- `gofmt -l .` — clean.
- `go test -race ./...` — passed for all Go packages, including the new terminal dashboard and controller-tracking tests.
- `go vet ./...` — passed.
- JavaScript syntax checks for `app.js`, `theme.js` and `gamepad-core.js` — passed.
- `node --test internal/web/web/gamepad-core.test.cjs` — 19/19 tests passed.
- `bash -n Install-TouchBridge-Linux.sh scripts/*.sh` — passed.
- Web DOM binding audit — 116 direct references, no missing element IDs.
- Protocol and WebSocket parser fuzz smoke tests — one iteration each, passed.
- Shared Android/web UI — all eight required controller assets are byte-for-byte identical.
- Cross-compilation — Linux amd64, Linux arm64 and Windows amd64 passed.
- `govulncheck` — not installed locally; the repository CI workflow runs the vulnerability scan.

This workspace has no Android SDK configured, so the Android Gradle build and APK signature verification were not independently reproduced. GitHub Actions must pass the Android debug build, desktop build, CodeQL and vulnerability scan before merge.

## Feature validation checklist

- [ ] New install selects digital LT/RT; a device with a saved analog preference retains it.
- [ ] Computers scan, Saved/Nearby visibility, manual setup disclosure and PIN/trust-token retry behave as described.
- [ ] Layouts header Connect opens Computers and scans; Disconnect releases held input and closes the session.
- [ ] Android background/stop and close release held input and cause the server to free the player slot.
- [ ] Interactive terminal dashboard shows readiness, URL, PIN renewal countdown, input/gamepad/discovery/security, players and activity.
- [ ] `NO_COLOR` removes color escapes while retaining the dashboard; `TERM=dumb` and redirected stdout use plain output.
- [ ] Ctrl+C restores the terminal screen/cursor and prints the shutdown message.
- [ ] Verify the dashboard and server lifecycle with one and multiple Android controllers on supported desktop platforms.

## Android release artifacts

No stable APK is part of the PR source archive. After the PR is merged:

1. Confirm GitHub Actions passes, including the Android debug build.
2. Publish GitHub Release tag `v0.10.0`; the release workflow attaches the debug APK and Windows/Linux packages.
3. Build `TouchBridge-0.10.0.apk` with `scripts/build-android-release.sh` on the release machine.
4. Sign it with the exact same private release keystore and alias that signed v0.9.1, then upload the stable APK to that release.
5. Test the signed v0.9.1 → v0.10.0 in-place update on a device before announcing the stable release.

Do not create a new signing key or publish the debug APK as the stable Android download. Keep the keystore, passwords and signed APK outside the source repository.

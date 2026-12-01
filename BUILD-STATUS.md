# Build status — 0.10.0

Date: 2026-12-01. Android `versionCode` 17, `versionName` 0.10.0. Desktop server version: 0.10.0. Service-worker shell cache: v16.

## Changes included

- Make digital LT/RT triggers the default for new installs; preserve an explicitly saved analog preference.
- Redesign the Computers screen around a primary Find your computer card, conditional Saved/Nearby sections and collapsible Manual setup.
- Add a context-aware Connect/Disconnect action to the Layouts header.
- Call the page's `hostDisconnect()` on Android activity stop/destruction to release held input and close the WebSocket.
- Add a live alternate-screen terminal dashboard for interactive stdout with PIN renewal, server/input/security/gamepad/discovery status, connected players and activity feed.
- Track connected controllers and emit connection lifecycle events from the web server.
- Preserve plain startup output when stdout is not a terminal or `TERM=dumb`; honour `NO_COLOR` for dashboard colour.
- Bump Android and desktop versions to `0.10.0` (`versionCode` 17) and service-worker cache to v16.

## Automated validation

`FUZZ_TIME=1x ./scripts/check.sh` — passed all nine available local stages:

- `gofmt -l .` — clean.
- `go test -race ./...` — passed for all Go packages, including the terminal dashboard and controller lifecycle tests.
- `go vet ./...` — passed.
- Node syntax checks for `app.js`, `theme.js` and `gamepad-core.js` — passed.
- `node --test internal/web/web/gamepad-core.test.cjs` — 19/19 passed.
- `bash -n Install-TouchBridge-Linux.sh scripts/*.sh` — passed.
- Web DOM binding audit — 116 direct references, no missing IDs.
- Protocol and WebSocket-parser fuzz smoke tests — one iteration each, passed.
- Android/web shared UI parity — all eight required assets byte-for-byte identical.
- Desktop cross-compilation — Linux amd64, Linux arm64 and Windows amd64 passed.

`govulncheck` is not installed in this workspace; GitHub Actions runs the vulnerability scan. This environment has no Android SDK configured, so the Android Gradle build and APK signature verification were not run here. GitHub Actions must pass the Android debug build, CodeQL and vulnerability scan before merge.

The Android stable APK is not included in the PR source archive. Build and sign `TouchBridge-0.10.0.apk` on the release machine with the same private release keystore and alias used for v0.9.1. Upload that signed stable APK manually to the GitHub `v0.10.0` release; the release workflow attaches the debug APK and desktop packages.

## Release steps

1. Merge the PR and confirm all GitHub Actions checks pass.
2. Publish GitHub Release tag `v0.10.0` from the merged commit. The release workflow attaches the debug APK and Windows/Linux packages.
3. On the release machine, configure the Android SDK, JDK 17 and existing `TOUCHBRIDGE_RELEASE_*` environment variables.
4. Run `./scripts/build-android-release.sh`, verify the certificate and SHA-256 output, then upload `dist/TouchBridge-0.10.0.apk` to the same release.
5. Test an in-place v0.9.1 → v0.10.0 update on a device before announcing the stable release.

Never generate a replacement signing key for this update. Keep the keystore, passwords and signed APK outside the PR source ZIP.

## Release checklist

- [ ] PR CI passes, including Android Gradle build and vulnerability scan.
- [ ] Verify digital trigger default and existing saved analog preference.
- [ ] Test Computers scan, saved/nearby sections, manual setup auto-open and active-row Open action.
- [ ] Test header Connect/Disconnect and input release.
- [ ] Background and close the Android app; verify the PC player slot is freed.
- [ ] Verify terminal dashboard in TTY, `NO_COLOR`, `TERM=dumb` and piped-output modes.
- [ ] Verify dashboard updates on connect/disconnect and Ctrl+C restores terminal state.
- [ ] Build stable APK with the v0.9.1 signing key and test an in-place update.

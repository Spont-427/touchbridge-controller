# Validation record — 0.11.0

Date: 2026-12-30. Android target: `versionCode` 18, `versionName` 0.11.0. Desktop server version: 0.11.0. Service-worker shell cache: v17.

## Automated checks

The following local checks passed against this source tree:

- `gofmt -l .` — clean.
- `go test -race ./...` — passed for all Go packages.
- `go vet ./...` — passed.
- `node --check` for `app.js`, `theme.js` and `gamepad-core.js` — passed.
- `node --test internal/web/web/gamepad-core.test.cjs` — 19/19 tests passed.
- `bash -n Install-TouchBridge-Linux.sh scripts/*.sh` — passed.
- Web DOM binding audit — 138 direct references; no missing element IDs.
- Protocol and WebSocket-parser fuzz smoke tests — one iteration each, passed.
- Shared Android/web UI — all eight required controller assets are byte-for-byte identical.
- Desktop cross-compilation — Linux amd64, Linux arm64 and Windows amd64 passed.
- `git diff --check` — clean.

`govulncheck` is not installed in the local workspace; the GitHub Actions vulnerability-scan job runs it.

The Android Gradle build could not be reproduced in this environment. `./scripts/build-android-debug.sh` attempted to download Gradle 9.9.3 but the environment could not resolve `services.gradle.org` (DNS/network unavailable). The pre-existing APK in the supplied working archive was built before the 0.11.0 version bump, so it is deliberately not included as a 0.11.0 release artifact. GitHub Actions must pass the Android debug build before merge/release.

## Feature validation checklist

- [ ] Complete the four-step welcome flow, swipe between steps, skip it and confirm it is not shown again after completion.
- [ ] Choose System, Dark, Light and AMOLED themes during onboarding and confirm the setting persists.
- [ ] Grant and deny Do Not Disturb access; verify the status and shortcut update when returning from Android settings.
- [ ] With popup suppression enabled, enter landscape gameplay and verify Android silences notifications; leave gameplay, background the app and verify the previous interruption filter is restored.
- [ ] Verify the controller fills the display in landscape, including devices with display cutouts; system bars reappear when returning to portrait screens.
- [ ] Test wheel steering, analog pedal touch-level pressure, gyro neutral calibration, orientation changes, inversion and the in-game Tilt on/off control.
- [ ] Verify custom wheel layouts and the updated Forza preset survive save, restart, import and export.
- [ ] Connect and disconnect a player on Linux; verify their uinput gamepad disappears and the slot can be reused.
- [ ] Connect and disconnect a player on Windows with ViGEmBus installed; verify the Xbox 360 target unplugs and a later player can create a new target.
- [ ] Verify mouse/keyboard input continues to work if virtual-gamepad support is unavailable.
- [ ] Test multiple players and confirm disconnecting one player does not release another player's held keyboard or mouse inputs.

## Android release artifacts

The PR source archive does not contain a stable signed APK or signing material. After merging:

1. Confirm all GitHub Actions checks pass.
2. Publish GitHub Release tag `v0.11.0`; the release workflow attaches the debug APK and Windows/Linux packages.
3. Run `./scripts/build-android-release.sh` with the existing private release keystore and alias to build `TouchBridge-0.11.0.apk`.
4. Verify the signing certificate matches the v0.10.0 stable APK and upload the stable APK to the same GitHub release.
5. Test an in-place v0.10.0 → v0.11.0 update on a device.

Do not create a new signing key or publish the debug APK as the stable Android download. Keep the keystore, passwords and signed APK outside the source repository.

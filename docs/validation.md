# Validation record — 0.9.1

Date: 2026-11-28. Android target: `versionCode` 16, `versionName` 0.9.1. Desktop server version: 0.9.1.

## Automated source checks

`FUZZ_TIME=1x ./scripts/check.sh` completed successfully through all nine stages.

- `gofmt -l .` — clean.
- `go test -race ./...` — passed for all Go packages.
- `go vet ./...` — passed.
- JavaScript syntax checks for `app.js`, `theme.js` and `gamepad-core.js` — passed.
- `node --test internal/web/web/gamepad-core.test.cjs` — 19/19 tests passed, including exact Xbox-style geometry and unchanged game-specific preset regression tests.
- `bash -n Install-TouchBridge-Linux.sh scripts/*.sh` — passed.
- Web DOM binding audit — 110 direct references, no missing element IDs.
- Protocol and WebSocket fuzz smoke tests — one iteration each, passed.
- Shared Android/web UI — all eight controller assets are byte-for-byte identical.
- `govulncheck` — not installed locally; the repository CI workflow runs the vulnerability scan.

The nine-stage script reports all available local checks passed. The Android Gradle build is handled by GitHub Actions; this workspace has no Android SDK or Build Tools configured, so an APK build was not independently reproduced here.

## Layout verification

The imported 18-control Xbox-style layout passes `validateLayout`. The regression test checks the IDs, control kinds, button mappings, labels, positions, sizes, hint and opacity values. GTA V, Red Dead Redemption 2 and Forza presets remain on their previous 16-control starter geometry.

Valid layouts already saved on a device are preserved; the new built-in geometry is used when no saved Xbox-style layout exists, and when a user resets that preset. New custom layouts use the updated Xbox-style preset as their starting point.

## Android release artifacts

No APK was produced in this workspace because the Android SDK / Build Tools and private signing keystore are unavailable. After the PR is merged:

1. Confirm GitHub Actions passes, including the Android debug build.
2. Publish the GitHub Release tag `v0.9.1`; the release workflow attaches the debug APK and Windows/Linux packages.
3. Build `TouchBridge-0.9.1.apk` with `scripts/build-android-release.sh` on the release machine.
4. Sign it with the exact same private release keystore and alias that signed v0.9.0, then upload the stable APK to that release.
5. Test the signed v0.9.0 → v0.9.1 in-place update on a device before announcing the stable release.

Do not create a new signing key or publish the debug APK as the stable Android download. Keep the keystore, passwords and signed APK outside the source repository.

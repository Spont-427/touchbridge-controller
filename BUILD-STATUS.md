# Build status — 0.11.0

Date: 2026-12-30. Android `versionCode` 18, `versionName` 0.11.0. Desktop server version: 0.11.0. Service-worker shell cache: v17.

## Changes included

- Add the four-step first-run welcome flow, onboarding theme selection and optional Do Not Disturb permission guidance.
- Add optional Android notification suppression during immersive landscape gameplay and restore the previous interruption filter when gameplay ends.
- Improve full-screen landscape behaviour, including display-cutout handling.
- Add racing wheel/pedal refinements and gyro neutral calibration cues, orientation-specific neutral values and an in-game tilt toggle.
- Make virtual gamepad devices session-scoped. Linux destroys the player's uinput device and Windows neutralises/unplugs the player's ViGEm target on disconnect.
- Probe Linux uinput gamepad support without leaving a controller device attached at server startup.
- Bump Android and desktop versions to `0.11.0` (`versionCode` 18) and service-worker cache to v17.

## Automated validation

The Go race-enabled test suite, `go vet`, JavaScript syntax checks, all 19 controller-core tests, shell syntax, the 138-reference DOM audit, both short fuzz targets, Android/web asset parity and Linux amd64/Linux arm64/Windows amd64 cross-builds passed locally. See [docs/validation.md](docs/validation.md) for detail.

The Android Gradle build could not run locally because Gradle 9.9.3 could not be downloaded (`services.gradle.org` DNS resolution failed). The uploaded debug APK predates the version bump and is not a valid 0.11.0 artifact. GitHub Actions must pass the Android debug build, CodeQL and vulnerability scan before release.

## Release sequence

1. Review and merge the PR after all GitHub Actions checks pass.
2. Publish GitHub Release tag `v0.11.0` from the merged commit. The release workflow attaches the debug APK and Windows/Linux packages.
3. On the release machine, configure Android SDK Platform 35, Build Tools 36.0.0, JDK 17 and the existing `TOUCHBRIDGE_RELEASE_*` environment variables.
4. Run `./scripts/build-android-release.sh`, verify the signature and SHA-256 output, then upload `dist/TouchBridge-0.11.0.apk` to the same release.
5. Test an in-place v0.10.0 → v0.11.0 update before announcing the release.

Never generate a replacement signing key for this update. Keep the keystore, passwords and signed stable APK outside the PR source ZIP and Git repository.

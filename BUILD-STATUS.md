# Build status — 0.9.1

Date: 2026-11-28. Android `versionCode` 16, `versionName` 0.9.1. Desktop server version: 0.9.1. Service-worker shell cache: v15.

## Changes included

- Use the uploaded 18-control layout as the Xbox-style default preset.
- Keep GTA V, Red Dead Redemption 2 and Forza starter layouts on their existing geometry.
- Make new custom layouts inherit the new Xbox-style starter arrangement.
- Preserve valid layouts already stored by users; no existing custom arrangement is overwritten.
- Add regression tests for the exact Xbox-style control positions, sizes, mappings and unchanged game-specific presets.
- Bump the Android and desktop versions to 0.9.1 (`versionCode` 16) and invalidate the service-worker shell cache.

## Validation

`FUZZ_TIME=1x ./scripts/check.sh` passed all nine available local stages: Go race tests, `go vet`, JavaScript syntax and 19/19 controller tests, shell syntax, the 110-reference DOM audit, protocol/WebSocket fuzz smoke tests, and Android/web asset parity. `govulncheck` is not installed locally; CI runs it. See `docs/validation.md`.

This workspace does not have an Android SDK, Android Build Tools or the private release keystore configured. An APK has therefore not been built or signed here. GitHub Actions builds the debug APK when the `v0.9.1` release is published; the stable APK must be built and signed on the release machine with the same private signing key used for v0.9.0.

## Stable release steps

1. Merge the PR and confirm the CI and Android build jobs pass.
2. Create and publish GitHub Release tag `v0.9.1` from the merged commit. The release workflow attaches the debug APK and desktop packages.
3. On the release machine, set the existing `TOUCHBRIDGE_RELEASE_*` environment variables and run `./scripts/build-android-release.sh`.
4. Verify the APK signature and SHA-256 output, then upload `dist/TouchBridge-0.9.1.apk` to the same GitHub release.
5. Test an in-place v0.9.0 → v0.9.1 update on a device before announcing the stable release.

Never generate a replacement signing key for this update. Keep the keystore, passwords and signed APK outside the PR source ZIP.

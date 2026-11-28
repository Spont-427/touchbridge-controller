# TouchBridge 0.9.1

TouchBridge 0.9.1 updates the default Xbox-style touchscreen controller arrangement using the supplied 18-control layout. The preset now has smaller, lower-positioned dual sticks, a centered D-pad, larger face and shoulder controls, Back/Start buttons, and explicit LS/RS stick-click buttons.

## Highlights

- Replace the Xbox-style default arrangement with the supplied 18-control layout, preserving its control mappings, positions, sizes, labels, hint and opacity values.
- Keep the GTA V, Red Dead Redemption 2 and Forza starter layouts on their previous geometry.
- Use the updated Xbox-style arrangement as the starting point for newly created custom layouts.
- Preserve valid layouts already saved on users' devices instead of silently overwriting customizations.
- Add regression tests for the exact new Xbox-style layout and the unchanged game-specific presets.

## Android and desktop versions

- Android `versionName`: `0.9.1`
- Android `versionCode`: `16`
- Desktop server version: `0.9.1`
- Service-worker shell cache: `touchbridge-shell-v15`

## Release assets

- **Android stable:** `TouchBridge-0.9.1.apk` — must be signed with the same private release key used for v0.9.0.
- **Android debug:** `TouchBridge-0.9.1-debug.apk` — debug-signed and attached by GitHub Actions for testing.
- **Desktop:** Windows x64, Linux x86_64 and Linux ARM64 packages are attached by the release workflow.

The stable APK must use the existing release signing certificate so v0.9.0 installations can update in place. The debug APK is for testing only and must not be published as the stable Android download.

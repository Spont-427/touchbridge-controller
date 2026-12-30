# TouchBridge 0.11.0

TouchBridge 0.11.0 adds a first-run welcome experience, improved racing controls and cleaner virtual-gamepad disconnect handling.

## Highlights

- Guide new users through a four-step welcome flow, including theme selection and optional Android Do Not Disturb access.
- Optionally silence popup notifications while playing in landscape, restoring the previous Android interruption setting when gameplay ends.
- Use an immersive, edge-to-edge landscape controller with display-cutout support.
- Drive with an updated steering wheel and analog pedals, or enable gyro steering with a live level cue, automatic neutral calibration and an in-game Tilt on/off control.
- Keep virtual gamepads session-scoped: Linux removes the player's uinput device and Windows unplugs its ViGEm Xbox 360 target when that player disconnects.
- Avoid leaving a phantom Linux gamepad connected before a controller session starts.

## Version information

- Android `versionName`: `0.11.0`
- Android `versionCode`: `18`
- Desktop server version: `0.11.0`
- Service-worker shell cache: `touchbridge-shell-v17`

## Release assets

- **Android stable:** `TouchBridge-0.11.0.apk` — build with the same private release key and alias used for the previous stable release.
- **Android debug:** `TouchBridge-0.11.0-debug.apk` — debug-signed tester build attached by GitHub Actions.
- **Desktop:** Windows x64, Linux x86_64 and Linux ARM64 packages attached by the release workflow.

The stable APK must use the existing release signing certificate so current stable installations can update in place. Do not publish the debug APK as the stable Android download.

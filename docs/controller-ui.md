# Controller UI and profiles (0.11.0)

The Android application bundles the shared controller UI locally under `app/src/main/assets/controller/`. The library, profiles, layout editor, stick settings and controller preview work without a desktop server. A server is needed only to transmit controller, keyboard or mouse state to a PC.

The same UI is served by the desktop server for browser preview, with Android-specific bridges for orientation, haptics, native file dialogs and secure token storage.

The portrait library, connection flow, settings, layout manager and utility screens use the shared Material 3-inspired design system documented in `design-system/touchbridge/MASTER.md`. It uses tonal purple surfaces, consistent spacing, aligned inline SVG icons and 48 dp touch targets. The landscape controller and layout editor remain outside that styling scope.

## Screens and navigation

- **Home / Layouts:** portrait library of installed layouts with **Play** and **Edit** actions, plus a context-aware **Connect** / **Disconnect** pill and bottom navigation to **Computers** and **Settings**.
- **Controller:** dedicated landscape, immersive-fullscreen play surface. The connection HUD identifies the assigned player slot (`P1`–`P4`).
- **Layout Studio:** separate landscape, immersive-fullscreen editor. **Done** returns to the screen that opened it (Home or Manage layouts).
- **Computers:** a primary **Find your computer** card, network scanning, conditional Saved/Nearby lists and a collapsible **Manual setup** disclosure for address/PIN pairing.
- **Settings:** separate Appearance, Buttons & feedback, Stick response and About screens.
- **Layouts manager:** portrait list of every installed layout with management actions.
- **Tools:** optional mouse and keyboard screen, secondary to the gamepad flow.

Android system Back is handled inside the UI:

- Editor → previous screen (Home or Manage layouts).
- Controller → Home.
- Manage layouts → Settings.
- Computers / Tools / Settings → Home.
- Home → exits the app.

The controller keeps the Android display awake by default while this screen is open. The setting can be disabled under **Settings → Buttons & feedback**; it is cleared when leaving the controller, when the page is hidden and when the activity is destroyed.

The controller no longer has an on-screen back chip. The system Back gesture is the supported way to leave the play surface, which keeps the controller free of chrome that can overlap controls.

## Library

The home library is rendered from the installed layout registry instead of a fixed card list:

- Presets: **Xbox-style**, **GTA V**, **Red Dead Redemption 2** and **Forza Horizon**.
- Custom layouts, appended in creation order.
- The library uses clearer layout cards with a controller preview, a visible `In use` marker for the active layout, and explicit **Play** and **Edit** actions. Presets keep their named artwork while custom layouts use a consistent controller preview. The header count reads `4 presets` when no custom layouts exist, or `4 presets · 2 custom` otherwise. Renaming or deleting a layout updates the library immediately.

## Computers and pairing

The Computers screen leads with a **Find your computer** card and live connection status. **Scan network** starts discovery. Saved computers are shown only when saved entries exist; Nearby appears while scanning or when discoveries are available. Manual address and PIN entry live in the collapsible **Manual setup** disclosure, which opens automatically when a PIN is needed or a saved trust token is rejected. The active saved-computer row reads **Open**; other saved entries remain available and can be forgotten.

## Settings and appearance

The Layouts header pill shows **Connect** while offline; tapping it opens Computers and starts a scan. While connected it shows **Disconnect**, which releases held input and closes the current controller session. The tagline is hidden on narrow phones to keep the header on one line.

The Settings screen groups destinations into **Controller** and **Tools & support**. Each destination uses a labelled icon, title and short description. Appearance offers System, Light, Dark and AMOLED black themes. The library, pairing and settings surfaces use the shared Material 3-inspired tonal palette; touch targets, focus outlines and safe-area spacing are designed for accessibility.

## Layout management

Open **Settings → Manage layouts**. This screen is available offline and stores everything in local WebView storage.

### Create

- **New layout** reveals a name field. The name is trimmed, repeated whitespace is collapsed, and the result is limited to 30 characters.
- Names must be non-empty and unique across presets and custom layouts, ignoring case.
- A new layout is saved as a fresh copy of the Xbox-style base layout, not as an empty canvas.
- The layout appears on the home screen and in the controller's profile selector immediately. New custom layouts use the updated Xbox-style starter controls.

### Duplicate

- Available for presets and custom layouts.
- Copies the source layout's current controls rather than resetting to the preset base.
- The generated name starts at `Name copy`, then `Name copy 2`, `Name copy 3`, and so on, truncated to 30 characters.

### Rename

- Custom layouts only. The row switches to an inline text field; **Save** validates the same rules as creation, **Cancel** leaves the name unchanged.
- Renaming the active layout updates the controller and editor titles and the profile selector.

### Delete

- Custom layouts only, and only after a second inline confirmation: **Delete “Name”?** with **Cancel** and **Delete** actions.
- Deleting removes both the registry entry and the stored controls for that layout. There is no undo.
- Deleting the active layout selects Xbox-style, updates the last-used layout and re-renders the controller.
- Preset rows render only **Edit** and **Duplicate**. The delete handler independently rejects preset IDs, so protection does not depend on the UI alone.

Rows display the layout name, `Preset` or `Custom`, the current number of controls, and `Active` for the selected layout. The header reports the total installed layout count.

## Layout Studio

The editor runs independently of a server and saves each layout separately.

- **Canvas:** controls are positioned as percentages, so a layout scales to the controller surface. Drag a control to reposition it.
- **Selection:** tap a control or an entry in the selectable control list. Tapping empty canvas clears the selection and hides the compact property panel.
- **Properties:** label, gamepad action, size in pixels and opacity. Sticks cannot be deleted; all other controls can.
- **Grid and snap:** optional grid overlay and 2% snap-to-grid, persisted locally.
- **Smart placement:** new controls are placed in the clearest available region. Placement accounts for the new control size and stage bounds to reduce overlap and off-screen clipping. Button sets reserve space for every member.
- **Reset:** restores the selected starter profile.
- **Import/export:** JSON layout files through the browser picker/download flow, or Android's system document picker and save dialog.
- **Limit:** the editor supports up to 40 controls per layout.

### Add menu

The add-control dropdown is grouped into two optgroups:

**Single buttons** — every supported gamepad action as an individual button.

**Button sets** — one menu choice adds multiple positioned controls:

| Set | Controls |
| --- | --- |
| D-pad (4 buttons) | `DPAD_UP`, `DPAD_DOWN`, `DPAD_LEFT`, `DPAD_RIGHT` arranged as a cross |
| Face buttons (4) | `A`, `B`, `X`, `Y` arranged as a diamond |
| Bumpers (LB / RB) | `LB` and `RB` |
| Triggers (LT / RT) | `LT` and `RT` |
| Pedals | Accelerator (`RT`) and brake (`LT`) with analog pressure that matches the touched level (top is full pressure) |
| Steering wheel | A single draggable wheel mapped to `left_x`; returns to centre on release |

Sets are placed as a unit around the next free position and can be moved afterward; there is no group-drag behavior after placement. Any set that would exceed the 40-control cap is rejected as a whole.

### Import validation

The importer accepts either a TouchBridge layout v1 document or a raw control array. It rejects files over 64 KiB and validates:

- Control count and unique IDs.
- Supported actions and control kinds.
- Finite, in-range positions, sizes and opacity.
- Exactly one left stick and one right stick.

Invalid imports leave the existing layout untouched. Android's document picker accepts a broad MIME range because some providers mislabel `.json` files; the UI validates the file content before import. The reader uses `Blob.text()` when available and falls back to `FileReader`.

## Navigation and motion

Opening a new screen starts at its top rather than inheriting the previous screen's scroll offset. Returning from a settings detail screen restores the Settings list position. Portrait-screen transitions use a short fade-and-rise animation; the animation and related transitions are disabled when `prefers-reduced-motion: reduce` is active. The immersive landscape controller and Layout Studio retain their existing visual treatment.

## Play screen

The controller fills the viewport in landscape. A compact player badge, connection pill and latency indicator sit in the top HUD so they do not cover the corner triggers. When connected to a multiplayer server, the badge displays `P1` through `P4`, and the connection status reports the assigned player number. The latency indicator displays rolling median RTT in milliseconds; its details show p95 and jitter. RTT is round-trip time, not one-way input-to-display latency. Browser chrome, the app's bottom navigation and the editor tools are hidden.

- Controls remain tactile in offline preview mode: sticks move and buttons highlight locally.
- Network state is sent only when the connection is authenticated and the selected server advertises a gamepad backend.
- The system Back gesture returns to the library and restores portrait mode.
- Pointer capture keeps a button held while the finger moves slightly outside it; release, cancellation and focus loss clear the state.
- Sticks return to neutral on release, pointer cancellation, focus loss and connection loss.
- Digital LT/RT send both the trigger button and full axis pressure; this keeps button and axis-based backends in sync.
- Analog accelerator and brake pedals map to RT/LT and reach full pressure at the top of the pedal. The fill rises from the bottom to the touched level.
- The steering wheel maps pointer rotation to the left stick horizontal axis and self-centres on release.
- Optional gyro steering is only active on layouts that contain a wheel. It uses a calibrated neutral position, low-pass filtering, a 1.5-degree deadzone and optional direction inversion. Wheel layouts show a small Tilt on/off button in the play HUD, and a level cue asks the player to hold the phone steady while the neutral position is captured.
- The gyro settings screen shows a live level meter. Calibrate level position clears the saved neutral so the controller captures a new level position on the next entry.

## Haptics

- Feedback fires on **button pointer-down**, not on release and not when dragging sticks.
- The Android bridge uses `VibrationEffect.createPredefined(EFFECT_CLICK)` on Android 10+ with touch usage on Android 13+, a 22 ms one-shot on Android 8–9, and a legacy 22 ms vibration below that.
- The short 9 ms vibration used in earlier builds was below the perceptible threshold on many phone motors, which made it appear that haptics only arrived after WebView's long-press feedback.
- **Settings → Buttons & feedback → Button haptics** is checked at press time. When it is off, no vibration request reaches Android.
- Long-press context menus on the controller surface are suppressed so a held control does not add delayed native feedback.
- Haptics are optional and failures in the bridge never block input.

## Sticks

Both sticks support:

- **Adaptive centre:** the first touch on the stick becomes its centre, and the whole stick face (centre dot, activation ring and knob) shifts to that point for the rest of the gesture. The centre does not follow the finger afterwards; only the knob moves, clamped to the throw radius.
- **Fixed centre:** the stick stays at its layout position and the origin remains the visual centre.
- **Radial deadzone:** 0–25%.
- **Response curves:** linear, precision and responsive.

Sticks return to their layout position and the knob resets on release, pointer cancellation, window focus loss and connection loss.

## Settings

- **Appearance:** `System`, `Dark`, `AMOLED black` or `Light`, persisted on the device. System follows the OS colour scheme. The Material 3-inspired browse/settings palette uses a `#141218` dark background, pure black for AMOLED, and `#f7f5fa` for Light. Native system-bar colors follow the selected theme.
- **Buttons & feedback:** button vibration, keep screen on, LT / RT behaviour, gyro steering enable/invert and neutral calibration. LT/RT defaults to **Digital buttons** for new users; a previously saved `analog` preference is respected. Choose **Analog triggers** explicitly for progressive pressure in racing layouts. Keep screen on is enabled by default only while the controller screen is open. Gyro steering requires a steering wheel in the active layout.
- **Stick response:** centre mode, radial deadzone and response curve.
- **About:** app and connected server versions, connection state, gamepad backend availability, a link to the project repository and an App updates section. The Android app checks the latest stable GitHub release, downloads the matching APK, verifies its package/version/version code/signing certificate, then opens Android's installer for user confirmation.

## Storage

Layout data is local to the app's WebView origin. The keys used by 0.11.0 are:

| Key | Purpose |
| --- | --- |
| `touchbridge.profiles` | Custom layout registry: JSON array of `{ id, name }`, IDs matching `custom-[a-z0-9-]{1,56}`. |
| `touchbridge.layout.<id>` | Stored controls for a preset or custom layout. |
| `touchbridge.lastProfile` | Last selected layout ID. |
| `touchbridge.theme` | `system`, `dark`, `amoled` or `light`. |
| `touchbridge.haptics` | Button haptics on/off. |
| `touchbridge.keepScreenOn` | Whether to keep the display awake while the controller screen is open; defaults to enabled. |
| `touchbridge.triggerMode` | `analog` or `digital`. Pedals remain analog. |
| `touchbridge.gyro.enabled` | Whether gyro steering is enabled. |
| `touchbridge.gyro.invert` | Whether gyro steering direction is inverted. |
| `touchbridge.stick.centerMode` | `adaptive` or `fixed`. |
| `touchbridge.stick.deadzone` | Radial deadzone percentage. |
| `touchbridge.stick.curve` | `linear`, `precision` or `responsive`. |
| `touchbridge.editor.grid` | Grid visibility in the editor. |
| `touchbridge.editor.snap` | 2% snap-to-grid setting. |
| `touchbridge.mouse.sensitivity` | Mouse tool sensitivity. |
| `touchbridge.savedServers` | Paired-server metadata. Device tokens are stored through the native secure store, not in this key. |

Clearing Android app storage removes layouts, preferences, remembered servers and trusted tokens. Presets return the next time the app starts.

## Starter profiles

The Xbox-style preset is the default and contains 18 controls: two analog sticks, four D-pad directions, A/B/X/Y face buttons, LB/RB bumpers, LT/RT triggers, Back, Start, and LS/RS stick-click buttons. It uses the supplied tuned positions and sizes. Newly created custom layouts are copied from Xbox-style. GTA V, Red Dead Redemption 2 and Forza Horizon retain their existing game-specific starter geometry and adjust placement and size to broadly suit each game's interaction style. They are **not** guaranteed copies of official in-game button maps: controls vary by platform, game version and user configuration.

## Device pairing

When the Android activity leaves the foreground or is destroyed, the native host calls `hostDisconnect()`: held input is released and the WebSocket is closed so the PC frees the player slot. The Android UI may need to reconnect when it returns to the foreground.

The Android app remembers paired servers. The first connection uses a six-digit PIN and requests a device token. The desktop stores only a hash; Android stores the token encrypted with Android Keystore AES-GCM. Subsequent connections send the token without asking for the PIN. The user can forget a saved server from the device list. Resetting the server's trust database revokes all previously issued tokens.

## Known UI limitations

- The starter layouts are editable starting points, not game macros or game-detection integrations.
- Layouts are stored per install; there is no cloud sync or cross-device transfer beyond JSON export/import.
- Linux gamepad creation requires `/dev/uinput` and permission. The exposed device is a generic evdev gamepad.
- Windows virtual gamepad output requires ViGEmBus; without it, mouse and keyboard remain available.
- RTT measures network round trip, not one-way input-to-photon latency. p95 and jitter are diagnostic summaries, not guarantees of frame delivery.
- The app targets API 35. Android 17's `ACCESS_LOCAL_NETWORK` runtime permission is not implemented yet.

## Android local-network permission note

The app targets API 35. Android documents `ACCESS_LOCAL_NETWORK` as a runtime permission for apps targeting API 37 or later; this release does not target API 37, so it retains the current `INTERNET`-permission LAN behaviour. Before raising the target SDK, implement and test the permission request and denial/recovery flow. See the [Android local network permission guide](https://developer.android.com/privacy-and-security/local-network-permission).

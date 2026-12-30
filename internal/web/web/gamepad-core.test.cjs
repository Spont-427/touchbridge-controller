const test = require('node:test');
const assert = require('node:assert/strict');
const core = require('./gamepad-core.js');

test('radial deadzone zeros small inputs and preserves a full axis', () => {
  assert.deepEqual(core.normalizeStick(0.02, 0.02, 0.1, 'linear'), { x: 0, y: 0, magnitude: 0 });
  const full = core.normalizeStick(1, 0, 0.1, 'linear');
  assert.equal(full.x, 1);
  assert.equal(full.y, 0);
});

test('radial normalization caps diagonal magnitude and supports curves', () => {
  const diagonal = core.normalizeStick(1, 1, 0, 'linear');
  assert.ok(diagonal.x <= 1 && diagonal.y <= 1);
  assert.ok(Math.hypot(diagonal.x, diagonal.y) <= 1.000001);
  const precision = core.normalizeStick(0.5, 0, 0.05, 'precision');
  const responsive = core.normalizeStick(0.5, 0, 0.05, 'responsive');
  assert.ok(precision.x < responsive.x);
});

test('stick math rejects non-finite coordinates safely', () => {
  assert.deepEqual(core.normalizeStick(Number.NaN, Number.POSITIVE_INFINITY), { x: 0, y: 0, magnitude: 0 });
});

test('stick-click buttons are valid layout controls', () => {
  const layout = core.createProfile('generic');
  layout.push({ id: 'left-stick-click', kind: 'button', button: 'LS', label: 'L3 click', x: 20, y: 20, size: 46 });
  layout.push({ id: 'right-stick-click', kind: 'button', button: 'RS', label: 'R3 click', x: 80, y: 20, size: 46 });
  assert.equal(core.validateLayout(layout), true);
});

test('built-in profile layouts are valid and provide steering plus camera stick', () => {
  for (const id of Object.keys(core.PROFILE_META)) {
    const layout = core.createProfile(id);
    assert.ok(core.validateLayout(layout), `invalid layout: ${id}`);
    const hasLeft = layout.some(c => c.kind === 'stick' && c.side === 'left') || layout.some(c => c.kind === 'wheel');
    const hasRight = layout.some(c => c.kind === 'stick' && c.side === 'right');
    assert.ok(hasLeft && hasRight, `missing steering/camera control: ${id}`);
  }
});


test('analog trigger pressure maps the top to full and bottom to released', () => {
  assert.equal(core.triggerPressure(100, 100, 50), 1);
  assert.equal(core.triggerPressure(125, 100, 50), 0.5);
  assert.equal(core.triggerPressure(150, 100, 50), 0);
  assert.equal(core.triggerPressure(999, 100, 50), 0);
});

test('Xbox-style starter layout matches the supplied default geometry', () => {
  const layout = core.createProfile('generic');
  const geometry = layout.map(item => [
    item.id, item.kind, item.side || null, item.button || null, item.label,
    item.x, item.y, item.size, item.opacity ?? null, item.hint ?? null
  ]);
  assert.deepEqual(geometry, [
    ['left-stick', 'stick', 'left', null, 'L', 16, 78, 100, null, null],
    ['right-stick', 'stick', 'right', null, 'R', 66, 74, 102, null, null],
    ['dpad-up', 'button', null, 'DPAD_UP', '▲', 34, 44, 43, null, null],
    ['dpad-left', 'button', null, 'DPAD_LEFT', '◀', 28, 56, 43, null, null],
    ['dpad-right', 'button', null, 'DPAD_RIGHT', '▶', 40, 56, 43, null, null],
    ['dpad-down', 'button', null, 'DPAD_DOWN', '▼', 34, 68, 43, null, null],
    ['face-y', 'button', null, 'Y', 'Y', 84, 40, 72, null, 'Top face button'],
    ['face-x', 'button', null, 'X', 'X', 78, 56, 70, null, null],
    ['face-b', 'button', null, 'B', 'B', 90, 58, 74, null, null],
    ['face-a', 'button', null, 'A', 'A', 84, 72, 64, null, null],
    ['left-bumper', 'button', null, 'LB', 'LB', 22, 12, 100, null, null],
    ['left-trigger', 'button', null, 'LT', 'LT', 6, 10, 118, null, null],
    ['right-bumper', 'button', null, 'RB', 'RB', 78, 10, 98, null, null],
    ['right-trigger', 'button', null, 'RT', 'RT', 92, 10, 90, null, null],
    ['back', 'button', null, 'BACK', 'BACK', 46, 24, 48, null, null],
    ['start', 'button', null, 'START', 'START', 56, 24, 48, null, null],
    ['custom-1795548043891-1', 'button', null, 'LS', 'L3 click', 30, 88, 62, 0.92, null],
    ['custom-1795548060890-2', 'button', null, 'RS', 'R3 click', 76, 90, 60, 0.92, null]
  ]);
  assert.equal(core.validateLayout(layout), true);
});

test('legacy game presets retain geometry and Forza Horizon uses wheel plus pedals', () => {
  for (const profile of ['gta', 'rdr2']) {
    const layout = core.createProfile(profile);
    assert.equal(core.validateLayout(layout), true, `${profile} layout should remain valid`);
    assert.equal(layout.length, 16, `${profile} should keep its existing 16 controls`);
  }
  const forza = core.createProfile('forza');
  assert.equal(core.validateLayout(forza), true, 'forza layout should be valid');
  assert.equal(forza.filter(item => item.kind === 'wheel').length, 1);
  assert.equal(forza.filter(item => item.pedal === true).length, 2);
  assert.ok(forza.some(item => item.button === 'RT' && item.pedal));
  assert.ok(forza.some(item => item.button === 'LT' && item.pedal));
  const gta = core.createProfile('gta');
  assert.deepEqual(
    [gta.find(item => item.id === 'left-stick').x, gta.find(item => item.id === 'left-stick').y, gta.find(item => item.id === 'left-stick').size],
    [22, 73, 142]
  );
  assert.deepEqual(
    [gta.find(item => item.id === 'dpad-up').x, gta.find(item => item.id === 'dpad-up').y],
    [19, 26]
  );
});

test('layout validation requires one left and one right stick', () => {
  const valid = core.createProfile('generic');
  assert.equal(core.validateLayout(valid), true);
  assert.equal(core.validateLayout(valid.filter(item => item.side !== 'left')), false);
  const duplicate = valid.map(item => ({ ...item }));
  duplicate.find(item => item.id === 'right-stick').side = 'left';
  assert.equal(core.validateLayout(duplicate), false);
});

test('layout validation rejects unsafe identifiers and unsupported actions', () => {
  const unsafeId = core.createProfile('generic');
  unsafeId[0].id = '<script>';
  assert.equal(core.validateLayout(unsafeId), false);
  const badAction = core.createProfile('generic');
  badAction.find(item => item.kind === 'button').button = 'RUN_CODE';
  assert.equal(core.validateLayout(badAction), false);
});


test('keyboard forwarding leaves native interactive controls alone', () => {
  const selector = 'input, select, textarea, button, a, [contenteditable="true"], [role="button"]';
  assert.equal(core.isInteractiveTarget({ closest: value => value === selector ? { tagName: 'BUTTON' } : null }), true);
  assert.equal(core.isInteractiveTarget({ closest: value => value === selector ? null : null }), false);
  assert.equal(core.isInteractiveTarget(null), false);
});


test('layout opacity is optional for old profiles and bounded for edited layouts', () => {
  const legacy = core.createProfile('generic');
  assert.equal(core.validateLayout(legacy), true);
  const edited = legacy.map(item => ({ ...item, opacity: 0.6 }));
  assert.equal(core.validateLayout(edited), true);
  edited[0].opacity = 0.1;
  assert.equal(core.validateLayout(edited), false);
  edited[0].opacity = 1.2;
  assert.equal(core.validateLayout(edited), false);
});


test('new controls are placed away from the existing layout where practical', () => {
  const existing = core.createProfile('generic');
  const position = core.findOpenPosition(existing);
  assert.ok(position.x >= 3 && position.x <= 97);
  assert.ok(position.y >= 3 && position.y <= 97);
  assert.equal(existing.some(item => item.x === position.x && item.y === position.y), false);
  assert.deepEqual(core.findOpenPosition(existing), position);
});


test('pedal pressure matches the touched level with full pressure at the top', () => {
  assert.equal(core.pedalPressure(100, 100, 100), 1);
  assert.equal(core.pedalPressure(150, 100, 100), 0.5);
  assert.equal(core.pedalPressure(200, 100, 100), 0);
  assert.equal(core.pedalPressure(300, 100, 100), 0);
});


test('large controls avoid overlapping existing controls', () => {
  const existing = [{ id: 'pedal', kind: 'button', button: 'RT', x: 50, y: 73, size: 88 }];
  const position = core.findOpenPosition(existing, 88, 914, 411);
  const halfH = (88 / 2 / 411) * 100;
  assert.ok(Math.abs(position.y - 73) > halfH * 2);
});


test('wheel rotation maps onto the left stick range', () => {
  assert.equal(core.wheelAxis(0), 0);
  assert.equal(core.wheelAxis(Math.PI * 0.75), 1);
  assert.equal(core.wheelAxis(-Math.PI * 0.75), -1);
  assert.equal(core.wheelAxis(Math.PI * 4), 1);
});

test('gyro steering applies a deadzone, direction and full-lock clamp', () => {
  assert.equal(core.steeringFromTilt(1, 0, 28, 2), 0);
  assert.ok(core.steeringFromTilt(10, 0, 28, 2) > 0);
  assert.ok(core.steeringFromTilt(-10, 0, 28, 2) < 0);
  assert.equal(core.steeringFromTilt(60, 0, 28, 2), 1);
  assert.equal(core.steeringFromTilt(10, 10, 28, 2), 0);
});

test('steering wheel and pedal controls are valid layout entries', () => {
  const layout = core.createProfile('generic');
  layout.push({ id: 'wheel', kind: 'wheel', label: 'WHEEL', x: 50, y: 50, size: 150 });
  layout.push({ id: 'accelerator', kind: 'button', button: 'RT', pedal: true, label: 'ACCEL', x: 80, y: 20, size: 88 });
  assert.equal(core.validateLayout(layout), true);
  layout.push({ id: 'wheel-2', kind: 'wheel', label: 'WHEEL', x: 30, y: 50, size: 150 });
  assert.equal(core.validateLayout(layout), false);
});

test('editor snap-to-grid is optional and clamps controls inside the canvas', () => {
  assert.equal(core.snapPercent(13.2, true, 2), 14);
  assert.equal(core.snapPercent(13.2, false, 2), 13.2);
  assert.equal(core.snapPercent(-30, true, 2), 4);
  assert.equal(core.snapPercent(120, true, 2), 96);
});

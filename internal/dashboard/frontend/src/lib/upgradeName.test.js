import test from 'node:test';
import assert from 'node:assert/strict';
import { shortUpgradeName } from './upgradeName.js';

test('shortUpgradeName says what an upgrade does, and the level of those that have levels', () => {
  const up = (name, level = 1) => ({ name, kind: 'upgrade', level });
  assert.equal(shortUpgradeName(up('Singularity Charge (Dragoon Range)')), 'Dragoon Range');
  assert.equal(shortUpgradeName(up('Pneumatized Carapace (Overlord Speed)')), 'Overlord Speed');
  assert.equal(shortUpgradeName(up('Protoss Ground Weapons', 2)), '+2 Protoss Ground Weapons');
  assert.equal(shortUpgradeName(up('Protoss Ground Weapons', 0)), 'Protoss Ground Weapons');
  assert.equal(shortUpgradeName(up('Ion Thrusters (Vulture Speed)'), '이온 추진기 (벌처 속업)'), '벌처 속업');
  assert.equal(shortUpgradeName({ name: 'Stim Packs', kind: 'research', level: 1 }), 'Stim Packs');
});

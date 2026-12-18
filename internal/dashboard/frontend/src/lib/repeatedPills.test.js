import test from 'node:test';
import assert from 'node:assert/strict';
import { repeatsBuildName } from './repeatedPills.js';

test('a pill is dropped only when the build name already says it', () => {
  const spire = [{ event_type: 'bo_9_overpool', payload: { label: 'Overpool into 3 Hatch Spire' } }];
  assert.equal(repeatsBuildName('nhatch_hydra', spire), true);
  assert.equal(repeatsBuildName('nhatch_hydra', [{ event_type: 'bo_9_overpool' }]), false);
  assert.equal(repeatsBuildName('hydra_bust', spire), false);
  assert.equal(repeatsBuildName('cannon_rush', [{ event_type: 'bo_p_cannon_rush_expand' }]), true);
  assert.equal(repeatsBuildName('cannon_rush', [{ event_type: 'bo_forge_cannon_nexus' }]), false);
  assert.equal(repeatsBuildName('first_reaver', [{ event_type: 'bo_p_1gate_reaver' }]), true);
});

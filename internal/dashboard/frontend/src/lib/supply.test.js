import test from 'node:test';
import assert from 'node:assert/strict';
import { supplyClass } from './supply.js';

test('supply is red only when over the maximum, as in StarCraft', () => {
  assert.equal(supplyClass({ supply_used: 14, supply_max: 16 }), '');
  assert.equal(supplyClass({ supply_used: 16, supply_max: 16, blocked: true }), ' moment-supply--full');
  assert.equal(supplyClass({ supply_used: 18, supply_max: 16, blocked: true }), ' moment-supply--over');
  assert.equal(supplyClass({ supply_used: 400, supply_max: 400 }), '');
});

test('a half supply that the numbers do not show is not over', () => {
  assert.equal(supplyClass({ supply_used: 17, supply_max: 16, blocked: true }), ' moment-supply--full');
});

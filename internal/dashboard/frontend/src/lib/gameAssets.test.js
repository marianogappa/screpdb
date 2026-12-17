import test from 'node:test';
import assert from 'node:assert/strict';
import { getResourceIcon } from './gameAssets.js';

const nameOf = (url) => new URL(url, 'http://localhost').searchParams.get('name');

test('gas is drawn the way the race draws it', () => {
  assert.equal(nameOf(getResourceIcon('gas', 'Zerg')), 'gas_zerg');
  assert.equal(nameOf(getResourceIcon('gas', 'protoss')), 'gas_protoss');
  assert.equal(nameOf(getResourceIcon('gas', undefined)), 'gas_terran');
});

test('minerals look the same for every race', () => {
  assert.equal(nameOf(getResourceIcon('minerals', 'Zerg')), 'minerals');
});

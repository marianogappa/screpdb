import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const names = JSON.parse(readFileSync(path.join(HERE, 'proNamesKo.json'), 'utf8'));
const pack = JSON.parse(readFileSync(path.join(HERE, '../../../../propack/data/pros.json'), 'utf8'));

// Korean pros the pack links to Liquipedia whose page gives no usable Hangul name.
const NO_KOREAN_NAME = new Set(['sky']);

test('every Korean name is keyed by a lowercase pro id or label and is plain Hangul', () => {
  for (const [key, name] of Object.entries(names)) {
    assert.equal(key, key.trim().toLowerCase(), `key "${key}" must be lowercase`);
    assert.match(name, /^[가-힣]{2,5}$/, `"${key}" has a name that is not plain Hangul: ${name}`);
  }
});

test('every Korean pro in the pack with a Liquipedia page has a Korean name', () => {
  const missing = pack.pros
    .filter((pro) => pro.country === 'KR' && pro.liquipedia && !NO_KOREAN_NAME.has(pro.id))
    .filter((pro) => !names[pro.id])
    .map((pro) => pro.id);
  assert.deepEqual(missing, []);
});

import test from 'node:test';
import assert from 'node:assert/strict';
import { budgetReel, clipWeights, reelLimit } from './reelBudget.js';

const start = { event: { type: 'player_start' }, seconds: 4, full: 4 };
const end = { event: { type: 'leave_game' }, seconds: 8, full: 8 };
const expansion = (player_id) => ({ event: { type: 'expansion', actor: { player_id } }, seconds: 4, full: 4 });
const fight = (killed, extra = {}, type = 'attack', seconds = 10, full = 40) => ({ event: { type, outcome: { killed, lost: 0, ...extra } }, seconds, full });
const length = (clips, plan, overlap = 0) => plan.reduce((s, p) => s + (p.skip ? 0 : p.seconds - overlap), overlap);

test('a reel is as long as its game asks for, up to 2:30', () => {
  assert.equal(reelLimit(5 * 60), 50);
  assert.equal(reelLimit(10 * 60), 100);
  assert.equal(reelLimit(763), 120);
  assert.equal(reelLimit(22.5 * 60), 120);
  assert.equal(reelLimit(30 * 60), 150);
  assert.equal(reelLimit(90 * 60), 150);
  assert.equal(reelLimit(60), 45);
});

test('repeats and expansions go before a base falling, the starts, the turning point and the ending', () => {
  const clips = [start, start, expansion(1), expansion(2), expansion(1), fight(1000), fight(200), fight(100), fight(300, { town_hall: true }), { ...fight(50), event: { type: 'attack', why: true, outcome: { killed: 50 } } }, end];
  const plan = budgetReel(clips, 48, 0);
  assert.deepEqual(plan.map((p) => p.skip), [false, false, true, true, true, false, true, true, false, false, false]);
  assert.ok(length(clips, plan) <= 48 + 1e-9);
});

test('the most decisive of a family stays over its repeats', () => {
  const [big, small, smaller] = clipWeights([fight(1000, {}, 'drop').event, fight(900, {}, 'dt_drop').event, fight(800, {}, 'reaver_drop').event]);
  assert.ok(big > small && small > smaller);
  const lone = clipWeights([fight(1000, {}, 'drop').event, fight(900, {}, 'attack').event])[1];
  assert.ok(lone > small);
});

test('spare room makes the most important plays longer, never past their whole length or the limit', () => {
  const clips = [start, fight(1000), fight(500, {}, 'drop', 10, 14), end];
  const plan = budgetReel(clips, 50, 0);
  assert.equal(plan[1].seconds, 28);
  assert.equal(plan[2].seconds, 10);
  assert.equal(length(clips, plan), 50);
  const roomy = budgetReel(clips, 120, 0);
  assert.deepEqual(roomy.map((p) => p.seconds), [4, 40, 14, 8]);
});

test('clips run 15 seconds at most in a full reel, and shorten before a base falling is left out', () => {
  const clips = [start, fight(900, { town_hall: true }, 'attack', 23, 60), fight(800, { town_hall: true }, 'attack', 12, 60), end];
  assert.ok(budgetReel(clips, 40, 0)[1].seconds <= 16);
  const tight = budgetReel(clips, 28, 0);
  assert.ok(tight.every((p) => !p.skip));
  assert.ok(Math.abs(length(clips, tight) - 28) < 1e-9);
});

test('the fight that broke a ZvZ gets the length it needs, others give way, and the reel keeps its limit', () => {
  const broke = (needs) => ({ event: { type: 'attack', why: true, why_breaks: 'target', outcome: { killed: 900 } }, seconds: 15, full: needs + 3, needs });
  const clips = [start, start, expansion(1), fight(1000), fight(800, {}, 'drop'), fight(700, {}, 'nuke'), broke(27), end];
  const plan = budgetReel(clips, 60, 0);
  assert.ok(plan[6].seconds >= 27);
  assert.ok(length(clips, plan) <= 60 + 1e-9);
  assert.ok(plan.some((p) => p.skip) && !plan[0].skip && !plan[7].skip);
  const short = budgetReel([start, start, broke(40), end], 45, 0);
  assert.equal(short[2].seconds >= 22.5 && length([1, 2, 3, 4], short) <= 45 + 1e-9, true);
  assert.ok(budgetReel([start, start, broke(59), fight(1000), end], 100, 0)[2].seconds <= 45);
});

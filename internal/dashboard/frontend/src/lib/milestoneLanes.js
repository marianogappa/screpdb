import { slugKey } from './i18n.js';

export const milestoneVerdict = (second, range) => {
  if (!range) return 'unjudged';
  if (second < range.low) return 'earlier';
  if (second > range.high) return 'later';
  return 'onPace';
};

// Ranges are of order times; marks sit where the thing finished, so a range moves by its build time.
export const finishedRange = (range, build) => (range
  ? { low: range.low + build, mid: range.mid + build, high: range.high + build }
  : null);

export const milestoneDomain = (rows, rangeOf) => {
  const seconds = [];
  rows.forEach((row) => {
    const build = Number(row.build_seconds) || 0;
    if (row.reached) seconds.push(row.second, row.second + build);
    const opp = row.opponent;
    if (opp?.reached) seconds.push(opp.second, opp.second + (Number(opp.build_seconds) || 0));
    const range = finishedRange(rangeOf(row), build);
    if (range) seconds.push(range.low, range.high);
  });
  if (seconds.length === 0) return [0, 60];
  const lo = Math.max(0, Math.floor((Math.min(...seconds) - 20) / 60) * 60);
  const hi = Math.ceil((Math.max(...seconds) + 20) / 60) * 60;
  return [lo, Math.max(hi, lo + 60)];
};

export const milestoneTicks = (lo, hi) => {
  const ticks = [];
  for (let s = lo; s <= hi; s += 60) ticks.push(s);
  return ticks;
};

export const upgradeShortName = (name) => {
  const effect = /\(([^)]+)\)\s*$/.exec(name || '');
  return effect ? effect[1] : name;
};

export const unitShortName = (name) => String(name || '').replace(/\s*\([^)]*\)\s*$/, '');

const ordinalSuffix = (n) => ({ 1: 'st', 2: 'nd', 3: 'rd' }[n % 100 > 10 && n % 100 < 14 ? 0 : n % 10] || 'th');

export const milestoneName = (t, key, kind, subject) => {
  if (key === 'natural') return t('events.base.natural');
  if (key === 'third') return t('chart.milestones.third');
  if (key === 'fourth') return t('chart.milestones.fourth');
  const unit = t.server(`server.name.${slugKey(subject)}`, subject);
  const nth = Number(String(key).match(/^hatchery:(\d+)$/)?.[1]);
  if (nth) return t('chart.ordinal.unit', { n: nth, suffix: t(`chart.ordinal.${ordinalSuffix(nth)}`), unit: unitShortName(unit) });
  if (kind === 'research') return upgradeShortName(unit);
  if (kind !== 'unit') return unit;
  return t('chart.ordinal.unit', { n: 1, suffix: t('chart.ordinal.st'), unit: unitShortName(unit) });
};

// reasonUnits groups a reason's events by unit, and by whether it was killed or the opponent's, most
// frequent first.
export const reasonUnits = (events) => {
  const units = new Map();
  (events || []).forEach(({ unit, second, killed = false, opponent = false }) => {
    const key = `${unit}|${killed}|${opponent}`;
    const entry = units.get(key) || { unit, killed, opponent, count: 0, seconds: [] };
    entry.count += 1;
    entry.seconds.push(second);
    units.set(key, entry);
  });
  return [...units.values()].sort((a, b) => b.count - a.count);
};

// reasonStart is the earliest second a reason shows something, so the chart can widen to include it.
export const reasonStart = (reason) => Math.min(
  ...(reason.events || []).map((e) => e.second),
  ...(reason.spans || []).map((s) => s[0]),
  ...(reason.series || []).map((p) => p[0]),
);

// SHOWN_REASONS is how many reasons the chart explains a late timing with: more reads as noise.
export const SHOWN_REASONS = 3;

// armyClusters groups each unit type's production into bursts, so a lane shows one picture per burst.
export const armyClusters = (units, gap = 12) => units.flatMap((u) => {
  const out = [];
  [...u.seconds].sort((a, b) => a - b).forEach((sec) => {
    const last = out[out.length - 1];
    if (last && sec - last.end <= gap) {
      last.end = sec;
      last.count += 1;
    } else {
      out.push({ unit: u.unit, killed: u.killed, opponent: u.opponent, start: sec, end: sec, count: 1 });
    }
  });
  return out;
});

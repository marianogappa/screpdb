import React from 'react';
import { getUnitIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';

// Medians from 303 ladder TvP Carrier switches: the Terran first saw the Fleet Beacon or a Carrier 168 seconds
// after the Fleet Beacon was started, and moved on the Protoss 134 seconds after that.
const LADDER_UNSEEN = 168;
const LADDER_ATTACK = 134;
const SEEN_AT_ONCE = 20;

const W = 980;
const LEFT = 16;
const RIGHT = 16;
const TOP = 56;
const BOTTOM = 42;
const CAPTION = 20;
const BEACON_ROW = 28;
const LANE = 24;
const GOLIATH_LANE = 20;
const STRIP = 30;
const GOLIATH = 16;
const CARRIER = 20;
const BADGE_ICON = 15;
const NEUTRAL = 'rgba(255,255,255,0.4)';
const GOOD = '#86efac';
const BAD = '#e0796e';
const SUBTLE = 'rgba(255,255,255,0.55)';

const clock = (v) => {
  const r = Math.max(0, Math.round(v));
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

const textWidth = (text, size, bold = false) => String(text).length * size * (bold ? 0.6 : 0.55);

// lanes puts each [from, to] span in the first lane where it does not touch the one before it.
const lanes = (spans) => {
  const ends = [];
  return spans.map(([from, to]) => {
    let lane = ends.findIndex((end) => end <= from);
    if (lane < 0) lane = ends.length;
    ends[lane] = to;
    return lane;
  });
};

const Eyes = ({ x, y }) => (
  <g transform={`translate(${x - 11} ${y - 8})`}>
    {[0, 11].map((dx) => (
      <g key={dx} transform={`translate(${dx} 0)`}>
        <ellipse cx="5.5" cy="8" rx="5" ry="7.5" fill="#fafafa" stroke="#3f3f46" strokeWidth="0.8" />
        <ellipse cx="3.6" cy="8.6" rx="2.6" ry="3.2" fill="#18181b" />
        <circle cx="2.8" cy="7.4" r="0.8" fill="#fafafa" />
      </g>
    ))}
  </g>
);

const VLine = ({ x, y1, y2, color, width = 1 }) => (
  <line x1={x} y1={y1} x2={x} y2={y2} stroke={color} strokeWidth={width} strokeDasharray="3 4" />
);

// Build is one unit's row entry: a ring when it was ordered, a dotted line, its picture when it came out.
const Build = ({ from, to, y, icon, size, ring, done, title }) => (
  <g>
    <title>{title}</title>
    {ring ? <circle cx={from} cy={y} r="3" fill="none" stroke="rgba(255,255,255,0.55)" strokeWidth="1" /> : null}
    <line x1={from + 3.5} y1={y} x2={to - size / 2} y2={y} stroke="rgba(255,255,255,0.32)" strokeWidth="1" strokeDasharray="2 3" />
    {done ? <image href={icon} x={to - size / 2} y={y - size / 2} width={size} height={size} /> : null}
  </g>
);

// badges places each count badge centred on its line, nudged right when it would overlap the one before.
const badges = (items, xAt) => {
  let prevEnd = -Infinity;
  return items.map((b) => {
    const parts = b.units.map((u) => ({ ...u, w: BADGE_ICON + 2 + textWidth(`×${u.count}`, 11) }));
    const w = parts.reduce((sum, p) => sum + p.w, 0) + (parts.length - 1) * 8 + 12;
    const x = Math.min(W - RIGHT - w, Math.max(xAt(b.second) - w / 2, prevEnd + 4, LEFT));
    prevEnd = x + w;
    return { ...b, x, w, parts };
  });
};

// A Carrier switch on one timeline: the Fleet Beacon and every Carrier from the moment it was ordered to the
// moment it came out, the Terran's Goliaths the same way, how long the switch went unseen, when the Terran
// attacked, and how many Carriers and Goliaths faced each other at each of those moments.
export default function CarrierTimings({ event }) {
  const t = useT();
  const r = event?.carrier_reaction;
  if (!r) return <div className="workflow-card"><div className="chart-empty">{t('timings.carrier.none')}</div></div>;
  const beacon = r.beacon_second;
  const beaconDone = r.beacon_done_second >= 0 ? r.beacon_done_second : beacon;
  const seen = r.seen_second >= 0 ? r.seen_second : null;
  const charge = seen != null && r.charge_second >= 0 ? r.charge_second : null;
  const lastCarrier = Math.max(beaconDone, ...(r.carriers || []).map((c) => c.done_second));
  const start = Math.max(0, beacon - 45);
  const end = Math.max(beaconDone, seen ?? 0, charge ?? 0, seen == null || charge == null ? Math.min(r.end_second, lastCarrier + 60) : 0) + 50;
  const plotW = W - LEFT - RIGHT;
  const xAt = (sec) => LEFT + ((Math.max(start, sec) - start) / (end - start)) * plotW;

  const carriers = (r.carriers || []).filter((c) => c.start_second < end);
  const carrierLanes = lanes(carriers.map((c) => [xAt(c.start_second) - 6, xAt(c.done_second) + CARRIER / 2 + 4]));
  const carrierRows = Math.max(1, ...carrierLanes.map((l) => l + 1));
  const goliaths = (r.goliaths_made || []).filter((g) => g.start_second < end);
  const goliathLanes = lanes(goliaths.map((g) => [xAt(g.start_second) - 5, xAt(g.done_second) + GOLIATH / 2 + 2]));
  const goliathRows = Math.max(1, ...goliathLanes.map((l) => l + 1));

  const protossTop = TOP;
  const beaconTop = protossTop + CAPTION;
  const carriersTop = beaconTop + BEACON_ROW;
  const terranTop = carriersTop + carrierRows * LANE + 6;
  const goliathsTop = terranTop + CAPTION;
  const stripTop = goliathsTop + goliathRows * GOLIATH_LANE + 8;
  const plotBottom = stripTop + STRIP;
  const H = plotBottom + BOTTOM;

  const unseen = seen != null ? seen - beacon : null;
  const atOnce = unseen != null && unseen <= SEEN_AT_ONCE;
  const unseenGood = unseen != null && unseen <= LADDER_UNSEEN;
  const unseenColor = unseenGood ? GOOD : BAD;
  const bandEnd = seen ?? end;
  const attackGood = charge != null && charge - seen <= LADDER_ATTACK;

  const unseenLabel = seen == null ? t('timings.carrier.neverSpotted') : atOnce ? t('timings.carrier.spottedAtOnce') : `${t('timings.carrier.bandUnseen')} ${clock(unseen)}`;
  const unseenSub = seen != null && !atOnce ? t(unseenGood ? 'timings.carrier.earlier' : 'timings.carrier.later') : '';
  const unseenW = Math.max(textWidth(unseenLabel, 11, true), textWidth(unseenSub, 10));
  const bandLeft = xAt(beacon);
  const bandRight = seen != null ? xAt(seen) - 14 : xAt(end);
  let unseenAt;
  if (atOnce) unseenAt = { x: xAt(seen) + 16, anchor: 'start' };
  else if (bandRight - bandLeft >= unseenW + 12) unseenAt = { x: (bandLeft + bandRight) / 2, anchor: 'middle' };
  else if (bandLeft - LEFT >= unseenW + 8) unseenAt = { x: bandLeft - 6, anchor: 'end' };
  else unseenAt = { x: xAt(bandEnd) + 16, anchor: 'start' };

  const step = end - start > 900 ? 120 : 60;
  const ticks = [];
  for (let s = Math.ceil(start / step) * step; s <= end; s += step) ticks.push(s);
  const carrierIcon = getUnitIcon('Carrier');
  const goliathIcon = getUnitIcon('Goliath');
  const beaconIcon = getUnitIcon('Fleet Beacon');
  const army = (a) => [
    { key: 'carrier', icon: carrierIcon, count: Number(a?.carriers) || 0 },
    { key: 'goliath', icon: goliathIcon, count: Number(a?.goliaths) || 0 },
  ];
  const faceoffs = badges([
    ...(atOnce ? [] : [{ key: 'beacon', second: beacon, units: [{ key: 'goliath', icon: goliathIcon, count: Number(r.at_beacon?.goliaths) || 0 }] }]),
    ...(seen != null ? [{ key: 'seen', second: seen, units: army(r.at_seen) }] : []),
    ...(charge != null ? [{ key: 'charge', second: charge, units: army(r.at_charge) }] : []),
  ], xAt);

  return (
    <div className="workflow-card timing-chart-card">
      {r.decided ? <div className="workflow-timing-notice">{t('timings.carrier.decided')}</div> : null}
      <div className="workflow-timing-chart-wrap">
        <svg className="workflow-timing-scatter" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMinYMin meet">
          <defs>
            <clipPath id="carrier-plot">
              <rect x={0} y={0} width={W - RIGHT + 2} height={H} />
            </clipPath>
          </defs>
          <g clipPath="url(#carrier-plot)">

          <rect x={bandLeft} y={TOP - 4} width={Math.max(0, xAt(bandEnd) - bandLeft)} height={plotBottom - TOP + 4}
            fill={unseenColor} fillOpacity={unseenGood ? 0.06 : 0.11} />
          <g>
            <title>{t('timings.carrier.unseenTip', { median: clock(LADDER_UNSEEN) })}</title>
            <text x={unseenAt.x} y={TOP - 30} textAnchor={unseenAt.anchor} fill={unseenColor} fontSize="11" fontWeight="600">{unseenLabel}</text>
            {unseenSub ? <text x={unseenAt.x} y={TOP - 16} textAnchor={unseenAt.anchor} fill={SUBTLE} fontSize="10">{unseenSub}</text> : null}
          </g>

          {ticks.map((s) => (
            <g key={`tick-${s}`}>
              <line x1={xAt(s)} y1={TOP - 4} x2={xAt(s)} y2={plotBottom} stroke="rgba(255,255,255,0.07)" strokeWidth="1" />
              <text x={xAt(s)} y={plotBottom + 18} textAnchor="middle" fill="rgba(255,255,255,0.75)" fontSize="11">
                {t('chart.scatter.minuteTick', { minute: Math.floor(s / 60) })}
              </text>
            </g>
          ))}

          <text x={LEFT} y={protossTop + 13} fill="rgba(255,255,255,0.8)" fontSize="11">{event.actor?.name}</text>
          <line x1={LEFT} y1={terranTop - 3} x2={W - RIGHT} y2={terranTop - 3} stroke="rgba(255,255,255,0.1)" strokeWidth="1" />
          <text x={LEFT} y={terranTop + 13} fill="rgba(255,255,255,0.8)" fontSize="11">{event.target?.name}</text>
          <line x1={LEFT} y1={stripTop} x2={W - RIGHT} y2={stripTop} stroke="rgba(255,255,255,0.1)" strokeWidth="1" />

          <Build from={xAt(beacon)} to={xAt(beaconDone)} y={beaconTop + BEACON_ROW / 2} icon={beaconIcon} size={22}
            ring={beaconDone > beacon} done title={`${t('timings.carrier.beacon')} ${clock(beacon)} → ${clock(beaconDone)}`} />

          {carriers.map((c, i) => (
            <Build key={`c${i}`} from={xAt(c.start_second)} to={xAt(c.done_second)} y={carriersTop + carrierLanes[i] * LANE + LANE / 2}
              icon={carrierIcon} size={CARRIER} ring done={c.done_second < end}
              title={`${t('timings.carrier.carrier')} ${clock(c.start_second)} → ${clock(c.done_second)}`} />
          ))}

          {goliaths.map((g, i) => (
            <Build key={`g${i}`} from={xAt(g.start_second)} to={xAt(g.done_second)} y={goliathsTop + goliathLanes[i] * GOLIATH_LANE + GOLIATH_LANE / 2}
              icon={goliathIcon} size={GOLIATH} ring={g.start_second >= start} done={g.done_second < end}
              title={`${t('timings.carrier.goliath')} ${clock(g.start_second)} → ${clock(g.done_second)}`} />
          ))}

          <VLine x={xAt(beacon)} y1={TOP - 4} y2={plotBottom} color={NEUTRAL} />
          {seen != null ? (
            <g>
              <title>{`${t('timings.carrier.spotted')} ${clock(seen)}`}</title>
              <VLine x={xAt(seen)} y1={TOP - 4} y2={plotBottom} color={NEUTRAL} />
              <Eyes x={xAt(seen)} y={TOP - 26} />
            </g>
          ) : null}
          {charge != null ? (
            <g>
              <title>{t('timings.carrier.attackTip', { after: clock(charge - seen), median: clock(LADDER_ATTACK) })}</title>
              <VLine x={xAt(charge)} y1={TOP - 4} y2={plotBottom} color={attackGood ? GOOD : BAD} width={1.5} />
              <text x={xAt(charge) + 5} y={TOP - 30} fill={attackGood ? GOOD : BAD} fontSize="11" fontWeight="600">{t('timings.carrier.attack', { name: event.target?.name })}</text>
              <text x={xAt(charge) + 5} y={TOP - 16} fill={SUBTLE} fontSize="10">{t(attackGood ? 'timings.carrier.earlier' : 'timings.carrier.later')}</text>
            </g>
          ) : null}

          {faceoffs.map((b) => {
            let cx = b.x + 6;
            return (
              <g key={`f-${b.key}`}>
                <rect x={b.x} y={stripTop + 5} width={b.w} height={STRIP - 10} rx="4" fill="#111114" stroke="rgba(255,255,255,0.18)" strokeWidth="1" />
                {b.parts.map((p) => {
                  const x = cx;
                  cx += p.w + 8;
                  return (
                    <g key={p.key}>
                      <image href={p.icon} x={x} y={stripTop + STRIP / 2 - BADGE_ICON / 2} width={BADGE_ICON} height={BADGE_ICON} />
                      <text x={x + BADGE_ICON + 2} y={stripTop + STRIP / 2 + 4} fill="rgba(255,255,255,0.9)" fontSize="11">{`×${p.count}`}</text>
                    </g>
                  );
                })}
              </g>
            );
          })}

          </g>
          <text x={LEFT + plotW / 2} y={H - 6} textAnchor="middle" fill="rgba(255,255,255,0.8)" fontSize="12">{t('chart.scatter.gameTime')}</text>
        </svg>
      </div>
    </div>
  );
}

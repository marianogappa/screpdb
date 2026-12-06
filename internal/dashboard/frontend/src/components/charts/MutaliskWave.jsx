import React from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { getUnitIcon } from '../../lib/gameAssets';
import { slugKey } from '../../lib/i18n';
import { useT } from '../../lib/i18nContext';

const W = 980;
const LEFT = 16;
const RIGHT = 16;
const TOP = 56;
const BOTTOM = 26;
const CAPTION = 20;
const STRIP = 30;
const BADGE_ICON = 15;
const NEUTRAL = 'rgba(255,255,255,0.4)';
const ARRIVAL = 'rgba(167, 139, 250, 0.95)';
const SUBTLE = 'rgba(255,255,255,0.55)';

const ZERG_ROWS = [
  { unit: 'Spire', size: 22, lane: 28 },
  { unit: 'Mutalisk', size: 20, lane: 24 },
];
const TERRAN_ROWS = [
  { unit: 'Engineering Bay', size: 20, lane: 26 },
  { unit: 'Missile Turret', size: 18, lane: 22 },
  { unit: 'Goliath', size: 16, lane: 20 },
  { unit: 'Valkyrie', size: 18, lane: 22 },
];

const clock = (v) => {
  const r = Math.max(0, Math.round(v));
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

const textWidth = (text, size, bold = false) => String(text).length * size * (bold ? 0.6 : 0.55);

const lanes = (spans) => {
  const ends = [];
  return spans.map(([from, to]) => {
    let lane = ends.findIndex((end) => end <= from);
    if (lane < 0) lane = ends.length;
    ends[lane] = to;
    return lane;
  });
};

const VLine = ({ x, y1, y2, color, width = 1 }) => (
  <line x1={x} y1={y1} x2={x} y2={y2} stroke={color} strokeWidth={width} strokeDasharray="3 4" />
);

const Build = ({ from, to, y, icon, size, ring, done, title }) => (
  <g>
    <title>{title}</title>
    {ring ? <circle cx={from} cy={y} r="3" fill="none" stroke="rgba(255,255,255,0.55)" strokeWidth="1" /> : null}
    <line x1={from + 3.5} y1={y} x2={to - (done ? size / 2 : 0)} y2={y} stroke="rgba(255,255,255,0.32)" strokeWidth="1" strokeDasharray="2 3" />
    {done ? <image href={icon} x={to - size / 2} y={y - size / 2} width={size} height={size} /> : null}
  </g>
);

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

// A Mutalisk harass on one timeline, drawn like the Carrier switch: the Spire and every Mutalisk from the
// moment it was ordered to the moment it came out, the Terran's Engineering Bay, Turrets, Goliaths and
// Valkyries the same way, and what faced each other when the Spire started and when the Mutalisks arrived.
export default function MutaliskWave({ wave, zergName, terranName }) {
  const [tickRef, tickFont] = useTickFont(W);
  const t = useT();
  const nameOf = (name) => t.server(`server.name.${slugKey(name)}`, name);
  const builds = (wave?.builds || []).filter((b) => b.start_second >= 0);
  const of = (unit) => builds.filter((b) => b.unit === unit).sort((a, b) => a.start_second - b.start_second);
  const arrival = wave?.arrived ? wave.arrival_second : null;
  const spire = of('Spire')[0];
  const anchors = [spire?.start_second, ...of('Engineering Bay').map((b) => b.start_second), ...of('Missile Turret').map((b) => b.start_second)]
    .filter(Number.isFinite);
  const start = Math.max(0, Math.min(...(anchors.length ? anchors : [wave?.first_hatch_second || 0])) - 20);
  const lastDone = Math.max(0, ...builds.map((b) => (b.done_second >= 0 ? b.done_second : b.start_second)));
  const end = (arrival != null ? Math.max(arrival + 50, Math.min(lastDone, arrival + 60) + 15) : lastDone + 40);
  const plotW = W - LEFT - RIGHT;
  const xAt = (sec) => LEFT + ((Math.min(end, Math.max(start, sec)) - start) / (end - start)) * plotW;
  const doneAt = (b) => (b.done_second >= 0 ? b.done_second : end);

  let y = TOP;
  const section = (rows) => {
    const top = y;
    y += CAPTION;
    const laid = rows.map((row) => {
      const list = of(row.unit).filter((b) => b.start_second < end);
      if (!list.length) return null;
      const laneOf = lanes(list.map((b) => [xAt(b.start_second) - 6, xAt(doneAt(b)) + row.size / 2 + 3]));
      const rowsN = Math.max(1, ...laneOf.map((l) => l + 1));
      const rowTop = y;
      y += rowsN * row.lane;
      return { ...row, list, laneOf, rowTop, icon: getUnitIcon(row.unit) };
    }).filter(Boolean);
    y += 6;
    return { top, laid };
  };
  const zerg = section(ZERG_ROWS);
  const terran = section(TERRAN_ROWS);
  const stripTop = y + 2;
  const plotBottom = stripTop + STRIP;
  const H = plotBottom + BOTTOM;

  const step = end - start > 900 ? 120 : 60;
  const ticks = [];
  for (let s = Math.ceil(start / step) * step; s <= end; s += step) ticks.push(s);

  const doneBy = (unit, sec) => of(unit).filter((b) => b.done_second >= 0 && b.done_second <= sec).length;
  const icon = (unit) => getUnitIcon(unit);
  const optional = (unit, count) => (count > 0 ? [{ key: unit, icon: icon(unit), count }] : []);
  const [low, , high] = wave?.pro_turrets_at_arrival || [3, 5, 8];
  const turretsUp = Number(wave?.turrets_up) || 0;
  const turretsBuilding = Number(wave?.turrets_building) || 0;
  const faceoffs = badges([
    ...(spire ? [{
      key: 'spire',
      second: spire.start_second,
      units: [
        { key: 'turret', icon: icon('Missile Turret'), count: doneBy('Missile Turret', spire.start_second) },
        ...optional('Goliath', doneBy('Goliath', spire.start_second)),
        ...optional('Valkyrie', doneBy('Valkyrie', spire.start_second)),
      ],
    }] : []),
    ...(arrival != null ? [{
      key: 'arrival',
      second: arrival,
      units: [
        { key: 'muta', icon: icon('Mutalisk'), count: Number(wave.mutas_at_arrival) || 0 },
        { key: 'turret', icon: icon('Missile Turret'), count: turretsUp },
        ...(turretsBuilding > 0 ? [{ key: 'building', icon: icon('Missile Turret'), count: turretsBuilding, dim: true, title: t('timings.muta.building', { count: turretsBuilding }) }] : []),
        ...optional('Goliath', Number(wave.goliaths_at_arrival) || 0),
        ...optional('Valkyrie', Number(wave.valkyries_at_arrival) || 0),
      ],
    }] : []),
  ], xAt);

  const arriveLabel = arrival != null ? t('timings.muta.arrive', { time: clock(arrival) }) : t('timings.muta.noArrival');
  const arriveSub = arrival == null ? '' : turretsUp < low ? t('timings.muta.fewerTurrets') : turretsUp > high ? t('timings.muta.moreTurrets') : '';
  const labelX = arrival != null ? xAt(arrival) : xAt(end) - 4;
  const labelW = Math.max(textWidth(arriveLabel, 11, true), textWidth(arriveSub, 10));
  const labelLeft = arrival == null || labelX + 5 + labelW > W - RIGHT;

  const renderSection = (s, name) => (
    <g>
      <text x={LEFT} y={s.top + 13} fill="rgba(255,255,255,0.8)" fontSize="11">{name}</text>
      {s.laid.map((row) => row.list.map((b, i) => (
        <Build key={`${row.unit}-${i}`} from={xAt(b.start_second)} to={xAt(doneAt(b))} y={row.rowTop + row.laneOf[i] * row.lane + row.lane / 2}
          icon={row.icon} size={row.size} ring={b.start_second >= start} done={b.done_second >= 0 && b.done_second <= end}
          title={`${nameOf(row.unit)} ${clock(b.start_second)} → ${b.done_second >= 0 ? clock(b.done_second) : '…'}`} />
      )))}
    </g>
  );

  return (
    <div className="workflow-card timing-chart-card">
      <div className="workflow-timing-chart-wrap">
        <svg ref={tickRef} className="workflow-timing-scatter" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMinYMin meet">
          {ticks.map((s) => (
            <g key={`tick-${s}`}>
              <line x1={xAt(s)} y1={TOP - 4} x2={xAt(s)} y2={plotBottom} stroke="rgba(255,255,255,0.07)" strokeWidth="1" />
              <text x={xAt(s)} y={plotBottom + 16} textAnchor="middle" fill="rgba(255,255,255,0.6)" fontSize={tickFont}>{clock(s)}</text>
            </g>
          ))}

          {renderSection(zerg, zergName)}
          <line x1={LEFT} y1={terran.top - 3} x2={W - RIGHT} y2={terran.top - 3} stroke="rgba(255,255,255,0.1)" strokeWidth="1" />
          {renderSection(terran, terranName)}
          <line x1={LEFT} y1={stripTop} x2={W - RIGHT} y2={stripTop} stroke="rgba(255,255,255,0.1)" strokeWidth="1" />

          {spire ? (
            <g>
              <title>{`${nameOf('Spire')} ${clock(spire.start_second)}`}</title>
              <VLine x={xAt(spire.start_second)} y1={TOP - 4} y2={plotBottom} color={NEUTRAL} />
            </g>
          ) : null}
          {arrival != null ? (
            <g>
              <title>{t('timings.muta.arriveTip', { low, high })}</title>
              <VLine x={xAt(arrival)} y1={TOP - 4} y2={plotBottom} color={ARRIVAL} width={1.5} />
            </g>
          ) : null}
          <text x={labelLeft ? labelX - 5 : labelX + 5} y={TOP - 30} textAnchor={labelLeft ? 'end' : 'start'} fill={ARRIVAL} fontSize="11" fontWeight="600">{arriveLabel}</text>
          {arriveSub ? <text x={labelLeft ? labelX - 5 : labelX + 5} y={TOP - 16} textAnchor={labelLeft ? 'end' : 'start'} fill={SUBTLE} fontSize="10">{arriveSub}</text> : null}

          {faceoffs.map((b) => {
            let cx = b.x + 6;
            return (
              <g key={`f-${b.key}`}>
                <rect x={b.x} y={stripTop + 5} width={b.w} height={STRIP - 10} rx="4" fill="#111114" stroke="rgba(255,255,255,0.18)" strokeWidth="1" />
                {b.parts.map((p) => {
                  const x = cx;
                  cx += p.w + 8;
                  return (
                    <g key={p.key} opacity={p.dim ? 0.45 : 1}>
                      {p.title ? <title>{p.title}</title> : null}
                      <image href={p.icon} x={x} y={stripTop + STRIP / 2 - BADGE_ICON / 2} width={BADGE_ICON} height={BADGE_ICON} />
                      <text x={x + BADGE_ICON + 2} y={stripTop + STRIP / 2 + 4} fill="rgba(255,255,255,0.9)" fontSize="11">{`×${p.count}`}</text>
                    </g>
                  );
                })}
              </g>
            );
          })}
        </svg>
      </div>
    </div>
  );
}

import React from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { getUnitIcon, getWorkerIconForRace } from '../../lib/gameAssets';
import { slugKey } from '../../lib/i18n';
import { useT } from '../../lib/i18nContext';
import {
  W, LEFT, RIGHT, TOP, BOTTOM, CAPTION, NEUTRAL, SUBTLE,
  clock, textWidth, lanes, VLine, Build, timeTicks, TickGrid, badges, FaceoffStrip, FACE_ROWS, Tips,
} from './timelineParts';

const ARRIVAL = 'rgba(167, 139, 250, 0.95)';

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

// A Mutalisk harass on one timeline, drawn like the Carrier switch: the Spire and every Mutalisk from the
// moment it was ordered to the moment it came out, the Terran's Engineering Bay, Turrets, Goliaths and
// Valkyries the same way, and what faced each other when the Spire started and when the Mutalisks arrived.
export default function MutaliskWave({ wave, zergName, terranName, eventLink }) {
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
  const stripTop = y;
  y += FACE_ROWS + 2;
  const terran = section(TERRAN_ROWS);
  const plotBottom = y;
  const H = plotBottom + BOTTOM;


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
      open: eventLink?.('muta_arrival') || null,
      legend: t('timings.faceoff'),
      sides: [[{ key: 'muta', icon: icon('Mutalisk'), count: Number(wave.mutas_at_arrival) || 0 }], [
        { key: 'turret', icon: icon('Missile Turret'), count: turretsUp },
        ...(turretsBuilding > 0 ? [{ key: 'building', icon: icon('Missile Turret'), count: turretsBuilding, dim: true, title: t('timings.muta.building', { count: turretsBuilding }) }] : []),
        ...optional('Goliath', Number(wave.goliaths_at_arrival) || 0),
        ...optional('Valkyrie', Number(wave.valkyries_at_arrival) || 0),
      ]],
    }] : []),
  ], xAt);

  const arriveLabel = arrival != null ? t('timings.muta.arrive', { time: clock(arrival) }) : t('timings.muta.noArrival');
  const goliaths = Number(wave?.goliaths_at_arrival) || 0;
  const [airLow, , airHigh] = wave?.pro_anti_air_with_goliaths || [7, 9, 13];
  const antiAir = turretsUp + goliaths + (Number(wave?.valkyries_at_arrival) || 0);
  const arriveSub = arrival == null ? ''
    : goliaths > 0 ? (antiAir < airLow ? t('timings.muta.lessAntiAir') : antiAir > airHigh ? t('timings.muta.moreAntiAir') : '')
      : turretsUp < low ? t('timings.muta.fewerTurrets') : turretsUp > high ? t('timings.muta.moreTurrets') : '';
  const arriveTip = goliaths > 0 ? t('timings.muta.arriveTipGoliaths', { low: airLow, high: airHigh }) : t('timings.muta.arriveTip', { low, high });
  const labelX = arrival != null ? xAt(arrival) : xAt(end) - 4;
  const labelW = Math.max(textWidth(arriveLabel, 11, true), textWidth(arriveSub, 10));
  const labelLeft = arrival == null || labelX + 5 + labelW > W - RIGHT;

  const renderSection = (s, name, race) => (
    <g>
      <image href={getWorkerIconForRace(race)} x={LEFT} y={s.top + 3} width="15" height="15" />
      <text x={LEFT + 20} y={s.top + 15} fill="rgba(255,255,255,0.92)" fontSize="12" fontWeight="600">{name}</text>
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
          <Tips>
          <TickGrid ticks={timeTicks(start, end)} xAt={xAt} bottom={plotBottom} font={tickFont} />

          {renderSection(zerg, zergName, 'Zerg')}
          <line x1={LEFT} y1={stripTop + FACE_ROWS / 2} x2={W - RIGHT} y2={stripTop + FACE_ROWS / 2} stroke="rgba(255,255,255,0.12)" strokeWidth="1" />
          {renderSection(terran, terranName, 'Terran')}

          {spire ? (
            <g>
              <title>{`${nameOf('Spire')} ${clock(spire.start_second)}`}</title>
              <VLine x={xAt(spire.start_second)} y1={TOP - 4} y2={plotBottom} color={NEUTRAL} />
            </g>
          ) : null}
          {arrival != null ? (
            <g>
              <title>{arriveTip}</title>
              <VLine x={xAt(arrival)} y1={TOP - 4} y2={plotBottom} color={ARRIVAL} width={1.5} />
            </g>
          ) : null}
          <text x={labelLeft ? labelX - 5 : labelX + 5} y={TOP - 30} textAnchor={labelLeft ? 'end' : 'start'} fill={ARRIVAL} fontSize="11" fontWeight="600">{arriveLabel}</text>
          {arriveSub ? <text x={labelLeft ? labelX - 5 : labelX + 5} y={TOP - 16} textAnchor={labelLeft ? 'end' : 'start'} fill={SUBTLE} fontSize="10">{arriveSub}</text> : null}

          <FaceoffStrip faceoffs={faceoffs} top={stripTop} height={FACE_ROWS} linkTitle={t('timings.openEvent')} vs={t('timings.vs')} />
          </Tips>
        </svg>
      </div>
    </div>
  );
}

import React from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { getUnitIcon, getUpgradeIcon, getWorkerIconForRace } from '../../lib/gameAssets';
import { slugKey } from '../../lib/i18n';
import { useT } from '../../lib/i18nContext';
import {
  W, LEFT, RIGHT, NEUTRAL, GOOD, BAD, SUBTLE, BADGE_ICON,
  clock, textWidth, countWidth, lanes, VLine, Build, batches, timeTicks, TickGrid, badges, FaceoffStrip, FACE_ROWS,
  fold, useFitHeight, Tips, Clickable,
} from './timelineParts';

const ZERG_ROWS = [
  { unit: 'Hydralisk Den', size: 22, lane: 28 },
  { unit: 'Hydralisk', size: 18, lane: 22 },
  { unit: 'Zergling', size: 16, lane: 20 },
  { unit: 'Lurker', size: 18, lane: 22 },
  { unit: 'Mutalisk', size: 18, lane: 22 },
  { upgrades: ['Grooved Spines (Hydralisk Range)', 'Muscular Augments (Hydralisk Speed)'], size: 18, lane: 24 },
];
const PROTOSS_ROWS = [
  { unit: 'Forge', size: 20, lane: 26 },
  { unit: 'Photon Cannon', size: 18, lane: 22 },
  { unit: 'Zealot', size: 16, lane: 20 },
  { unit: 'Dragoon', size: 18, lane: 22 },
  { unit: 'High Templar', size: 18, lane: 22 },
  { unit: 'Archon', size: 20, lane: 24 },
  { unit: 'Dark Templar', size: 18, lane: 22 },
  { unit: 'Reaver', size: 18, lane: 22 },
  { upgrades: ['Singularity Charge (Dragoon Range)', 'Leg Enhancement (Zealot Speed)', 'Protoss Ground Weapons'], size: 18, lane: 24 },
];
const ZERG_WON = new Set(['busted', 'traded_well']);
const RESULTS = new Set(['busted', 'held', 'traded_well', 'traded_poorly']);

const HEAD_TOP = 4;
const CARD_PAD = 10;
const CARD_HEAD = 16;
const CARD_ROW = 20;
const CARD_MAX = 6;
const CAPTION = 24;
const AXIS = 26;
const SCALES = [1, 0.9, 0.8, 0.72, 0.65, 0.6];

// A Hydra bust on one timeline, drawn like the Carrier switch: from the Hydralisk Den on, every Hydralisk, the
// rest of the Zerg army and the Hydralisk upgrades above, the Forge, the Cannons, the Protoss army and its
// upgrades below, and between them what stood at the Protoss front when the Den started and when the
// Hydralisks arrived. The fight runs from the arrival to its last loss, with how it went and what it cost each
// side on a card above it. Rows tighten and pictures shrink until the chart fits the window, down to a floor.
// The card and the faceoffs open the bust in Game Events.
export default function HydraBustTimings({ event, eventLink }) {
  const [tickRef, tickFont] = useTickFont(W);
  const [fitRef, fit] = useFitHeight(W);
  const t = useT();
  const h = event?.hydra_timings;
  if (!h) return <div className="workflow-card"><div className="chart-empty">{t('timings.hydra.none')}</div></div>;
  const nameOf = (name) => t.server(`server.name.${slugKey(name)}`, name);
  const builds = (h.builds || []).filter((b) => b.start_second >= 0);
  const forgeKills = h.forge_kills || [];
  const upgrades = (h.upgrades || []).filter((b) => b.start_second >= 0).map((b) => {
    const kill = forgeKills.find((k) => k.upgrade === b.unit && k.start_second === b.start_second);
    return kill ? { ...b, stopped_second: kill.second, level: kill.level } : b;
  });
  const of = (row) => (row.upgrades ? upgrades.filter((b) => row.upgrades.includes(b.unit)) : builds.filter((b) => b.unit === row.unit))
    .sort((a, b) => a.start_second - b.start_second);
  const arrival = h.arrival_second;
  const fightEnd = Math.max(arrival, h.end_second);
  const den = of(ZERG_ROWS[0])[0];
  const peak = Math.min(fightEnd, Math.max(arrival, Number(h.peak_second ?? arrival)));
  const peakApart = peak - arrival >= 10;
  const start = Math.max(0, (den && den.start_second < arrival ? den.start_second : arrival - 120) - 15);
  const end = fightEnd + 40;
  const plotW = W - LEFT - RIGHT;
  const xAt = (sec) => LEFT + ((Math.min(end, Math.max(start, sec)) - start) / (end - start)) * plotW;
  const doneAt = (b) => (b.stopped_second != null ? b.stopped_second : b.done_second >= 0 ? b.done_second : end);
  const openEvent = eventLink?.('hydra_bust') || null;
  const linkTitle = t('timings.openEvent');

  const result = RESULTS.has(event.result) ? event.result : 'traded_poorly';
  const color = ZERG_WON.has(result) ? GOOD : BAD;
  const label = t(`timings.hydra.result.${result}`, { name: event.actor?.name });
  const counted = (list) => (list || []).map((u) => ({
    key: u.unit_type, icon: getUnitIcon(u.unit_type), count: Number(u.count) || 0, title: `${u.count} × ${nameOf(u.unit_type)}`,
  }));
  const outOf = (lost, committed) => {
    const there = new Map((committed || []).map((u) => [u.unit_type, Number(u.count) || 0]));
    return counted(lost).map((it) => {
      if (!there.has(it.key)) return it;
      const of = Math.max(it.count, there.get(it.key));
      return { ...it, of, title: t('timings.lostOf', { lost: it.count, of, name: nameOf(it.key) }) };
    });
  };
  const lossLines = [
    { key: 'zerg', label: t('timings.lost', { name: event.actor?.name }), items: fold(outOf(h.lost, h.committed?.zerg), CARD_MAX) },
    { key: 'protoss', label: t('timings.lost', { name: event.target?.name }), items: fold(outOf(h.killed, h.committed?.protoss), CARD_MAX) },
  ].filter((l) => l.items.length);
  const ofText = (it) => (it.of ? `/${it.of}` : '');
  const attacks = h.attacks || [];
  const range = `${attacks.length > 1 ? `${t('timings.hydra.attacks', { count: attacks.length })} · ` : ''}${clock(arrival)} → ${clock(fightEnd)}`;
  const labelW = Math.max(0, ...lossLines.map((l) => textWidth(l.label, 11)));
  const itemW = (it) => (it.more ? 0 : BADGE_ICON + 3) + textWidth(it.more ? `+${it.count}` : `×${it.count}`, 11) + textWidth(ofText(it), 10) + 10;
  const itemsW = Math.max(0, ...lossLines.map((l) => l.items.reduce((sum, it) => sum + itemW(it), -10)));
  const headTextW = textWidth(label, 12, true) + 16 + textWidth(range, 10);
  const cardW = Math.max(headTextW, labelW + 12 + itemsW) + 2 * CARD_PAD;
  const cardH = CARD_PAD + CARD_HEAD + lossLines.length * CARD_ROW + CARD_PAD - 2;
  const cardX = Math.max(LEFT, Math.min(W - RIGHT - cardW, xAt(arrival) + 8));
  const top = HEAD_TOP + cardH + 12;

  const layout = (k) => {
    let y = top;
    const caption = Math.round(CAPTION * Math.max(0.85, k));
    const section = (rows) => {
      const sectionTop = y;
      y += caption;
      const laid = rows.map((r) => {
        const row = { ...r, size: Math.round(r.size * k), lane: Math.round(r.lane * k) };
        const list = batches(of(row).filter((b) => b.start_second < end && (b.done_second < 0 || b.done_second >= start)));
        if (!list.length) return null;
        const laneOf = lanes(list.map((b) => [xAt(b.start_second) - 6, xAt(doneAt(b)) + row.size / 2 + countWidth(b.count) + 3]));
        const rowTop = y;
        y += Math.max(1, ...laneOf.map((l) => l + 1)) * row.lane;
        return { ...row, list, laneOf, rowTop };
      }).filter(Boolean);
      y += Math.round(4 * k);
      return { top: sectionTop, laid };
    };
    const zerg = section(ZERG_ROWS);
    const stripTop = y;
    y += FACE_ROWS + 2;
    const protoss = section(PROTOSS_ROWS);
    return { zerg, protoss, stripTop, plotBottom: y, H: y + AXIS };
  };
  const laid = SCALES.map(layout).find((l) => l.H <= fit) || layout(SCALES[SCALES.length - 1]);
  const { zerg, protoss, stripTop, plotBottom, H } = laid;

  const iconOf = (row, b) => (row.upgrades ? getUpgradeIcon(b.unit) : getUnitIcon(row.unit));
  const sides = (a) => [counted(a?.zerg), counted(a?.protoss)];
  const atDen = sides(h.at_den);
  const faceoffs = badges([
    ...(den && den.start_second < arrival && (atDen[0].length || atDen[1].length) ? [{ key: 'den', second: den.start_second, sides: atDen }] : []),
    { key: 'peak', second: peak, sides: sides(h.at_peak), open: openEvent, legend: t('timings.faceoff') },
  ], xAt);
  const peakTitle = `${t('timings.faceoff')} ${clock(peak)}`;
  const marks = [
    ...(den ? [{ key: 'den', second: den.start_second, color: 'rgba(255,255,255,0.7)', title: `${nameOf('Hydralisk Den')} ${clock(den.start_second)}` }] : []),
    { key: 'arrival', second: arrival, color, title: t('timings.hydra.arrive', { time: clock(arrival) }) },
    ...(peakApart ? [{ key: 'peak', second: peak, color: SUBTLE, title: peakTitle }] : []),
  ];

  const renderSection = (s, name, race) => (
    <g>
      <image href={getWorkerIconForRace(race)} x={LEFT} y={s.top + 3} width="15" height="15" />
      <text x={LEFT + 20} y={s.top + 15} fill="rgba(255,255,255,0.92)" fontSize="12" fontWeight="600">{name}</text>
      {s.laid.map((row) => row.list.map((b, i) => (
        <Build key={`${row.unit || 'up'}-${i}`} from={xAt(b.start_second)} to={xAt(doneAt(b))} y={row.rowTop + row.laneOf[i] * row.lane + row.lane / 2}
          icon={iconOf(row, b)} size={row.size} ring={b.start_second >= start} done={b.done_second >= 0 && b.done_second <= end} count={b.count}
          stopped={b.stopped_second != null ? `+${b.level}` : null}
          title={b.stopped_second != null
            ? t('timings.hydra.forgeStopped', { upgrade: nameOf(b.unit), name: event.actor?.name, time: clock(b.stopped_second), level: b.level })
            : `${b.count > 1 ? `${b.count} × ` : ''}${nameOf(b.unit)} ${clock(b.start_second)} → ${b.done_second >= 0 ? clock(b.done_second) : '…'}`} />
      )))}
    </g>
  );

  return (
    <div className="workflow-card timing-chart-card" ref={fitRef}>
      <div className="workflow-timing-chart-wrap">
        <svg ref={tickRef} className="workflow-timing-scatter" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMinYMin meet">
          <Tips>
            <rect x={xAt(arrival)} y={top - 4} width={Math.max(2, xAt(fightEnd) - xAt(arrival))} height={plotBottom - top + 4}
              fill={color} fillOpacity={0.09} />

            <TickGrid ticks={timeTicks(start, end)} xAt={xAt} bottom={plotBottom} font={tickFont} top={top} marks={marks} />

            {renderSection(zerg, event.actor?.name, 'Zerg')}
            <line x1={LEFT} y1={stripTop + FACE_ROWS / 2} x2={W - RIGHT} y2={stripTop + FACE_ROWS / 2} stroke="rgba(255,255,255,0.16)" strokeWidth="1" />
            {renderSection(protoss, event.target?.name, 'Protoss')}

            {den ? <VLine x={xAt(den.start_second)} y1={top - 4} y2={plotBottom + 4} color={NEUTRAL} title={marks[0].title} /> : null}
            <VLine x={xAt(arrival)} y1={HEAD_TOP + cardH} y2={plotBottom + 4} color={color} width={1.5} title={marks.find((m) => m.key === 'arrival').title} />
            {attacks.length > 1 ? attacks.map((a, i) => (
              <g key={`attack-${a}`}>
                <title>{t('timings.hydra.attackAt', { n: i + 1, time: clock(a) })}</title>
                <path d={`M ${xAt(a) - 4} ${top - 4} L ${xAt(a) + 4} ${top - 4} L ${xAt(a)} ${top + 3} Z`} fill={BAD} />
              </g>
            )) : null}
            {peakApart ? <VLine x={xAt(peak)} y1={top - 4} y2={plotBottom + 4} color={SUBTLE} title={peakTitle} /> : null}

            <Clickable open={openEvent} title={linkTitle} tipAt={{ x: cardX + cardW / 2, y: HEAD_TOP + cardH + 4 }}>
              <g>
                <rect className="timeline-badge" x={cardX} y={HEAD_TOP} width={cardW} height={cardH} rx="6"
                  fill="#111114" stroke="rgba(255,255,255,0.18)" strokeWidth="1" />
                <text x={cardX + CARD_PAD} y={HEAD_TOP + CARD_PAD + 11} fill={color} fontSize="12" fontWeight="600">{label}</text>
                <text x={cardX + cardW - CARD_PAD} y={HEAD_TOP + CARD_PAD + 11} textAnchor="end" fill={SUBTLE} fontSize="10">{range}</text>
                {lossLines.map((l, i) => {
                  const y = HEAD_TOP + CARD_PAD + CARD_HEAD + i * CARD_ROW + CARD_ROW / 2;
                  let cx = cardX + CARD_PAD + labelW + 12;
                  return (
                    <g key={l.key}>
                      <text x={cardX + CARD_PAD} y={y + 4} fill={SUBTLE} fontSize="11">{l.label}</text>
                      {l.items.map((it) => {
                        const ix = cx;
                        cx += itemW(it);
                        return (
                          <g key={it.key}>
                            <title>{it.title}</title>
                            {it.more ? null : <image href={it.icon} x={ix} y={y - BADGE_ICON / 2} width={BADGE_ICON} height={BADGE_ICON} />}
                            <text x={it.more ? ix : ix + BADGE_ICON + 3} y={y + 4} fill={it.more ? SUBTLE : 'rgba(255,255,255,0.9)'} fontSize="11">
                              {it.more ? `+${it.count}` : `×${it.count}`}
                              {it.of ? <tspan fill={SUBTLE} fontSize="10">{ofText(it)}</tspan> : null}
                            </text>
                          </g>
                        );
                      })}
                    </g>
                  );
                })}
              </g>
            </Clickable>

            <FaceoffStrip faceoffs={faceoffs} top={stripTop} height={FACE_ROWS} linkTitle={linkTitle} vs={t('timings.vs')} />
          </Tips>
        </svg>
      </div>
    </div>
  );
}

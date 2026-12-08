import React, { useEffect, useMemo, useRef, useState } from 'react';
import { getUnitIcon } from '../../lib/gameAssets';
import { t as tStatic, useT } from '../../lib/i18nContext';
import { slugKey } from '../../lib/i18n';
import { budgetColumns, buildOrderColumns, columnVerdict, frameCrop, referenceBand, snapToEngine } from '../../lib/buildOrderColumns';
import EngineSnapshotMap from '../EngineSnapshotMap';

// One player's opening as columns, one per building placed and per step, with time running down the page:
// each step's reference band and the player's actual timing sit in its column, and the map beside it shows
// where each numbered building went.

const ORDINAL_SUBJECT = /^(\d+)(st|nd|rd|th) (.+)$/;
const AXIS_W = 46;
const HEAD_H = 118;
const ICON = 24;
const PLOT_H = 520;
const PAD_BOTTOM = 18;
const PAD_TOP = 22;
const PAD_RIGHT = 24;
const HEIGHT_CSS = 'min(72vh, 640px)';
export const MIN_PLAYER_GAMES = 3;
const TOWN_HALL = { protoss: 'Nexus', terran: 'Command Center', zerg: 'Hatchery' };

const subjectName = (t, label) => {
  const text = String(label || '');
  const match = ORDINAL_SUBJECT.exec(text);
  if (!match) return t.server(`server.name.${slugKey(text)}`, text);
  return t('chart.ordinal.unit', {
    n: match[1],
    suffix: t(`chart.ordinal.${match[2]}`),
    unit: t.server(`server.name.${slugKey(match[3])}`, match[3]),
  });
};

export const buildOrderLabel = (group) => {
  const label = String(group?.build_order || '');
  if (!group?.feature_key) return tStatic.buildLabel(label);
  return tStatic.buildLabel(tStatic.serverExact(`server.marker.${group.feature_key}.name`, label));
};

const formatTime = (seconds) => {
  const value = Math.max(0, Math.floor(Number(seconds) || 0));
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`;
};

const VERDICT_COLORS = {
  onPace: 'rgba(34, 197, 94, 0.95)',
  earlier: 'rgba(239, 68, 68, 0.95)',
  later: 'rgba(239, 68, 68, 0.95)',
  unjudged: 'rgba(148, 197, 230, 0.95)',
  extra: 'rgba(203, 213, 225, 0.85)',
  missing: 'rgba(148, 163, 184, 0.6)',
};

const REFERENCE_COLORS = {
  pro: { band: 'rgba(251, 191, 36, 0.35)', tick: 'rgba(251, 191, 36, 1)' },
  player: { band: 'rgba(56, 189, 248, 0.32)', tick: 'rgba(56, 189, 248, 1)' },
};

const stepBuild = (e) => Number(e?.build_time_seconds) || 0;

// Every mark sits where the building finished, so a band moves with its step by the step's build time.
const finishedBand = (e, reference) => {
  const band = referenceBand(e, reference);
  if (!band) return null;
  const build = stepBuild(e);
  return { lo: band.lo + build, hi: band.hi + build, mid: band.mid + build };
};

const bounds = (columns, reference) => {
  let lo = Infinity;
  let hi = -Infinity;
  const take = (second) => {
    lo = Math.min(lo, second);
    hi = Math.max(hi, second);
  };
  columns.forEach((c) => {
    c.buildings.forEach((b) => take(b.second + (Number(b.build_seconds) || 0)));
    const e = c.step;
    if (!e) return;
    if (e.found) {
      take(Number(e.actual_second) || 0);
      take((Number(e.actual_second) || 0) + stepBuild(e));
    }
    const band = finishedBand(e, reference);
    if (band) {
      take(band.lo);
      take(band.hi);
    }
  });
  if (!Number.isFinite(lo)) lo = 0;
  if (!Number.isFinite(hi)) hi = lo + 60;
  const pad = Math.max(5, Math.round((hi - lo) * 0.05));
  return { lo: Math.max(0, lo - pad), hi: hi + pad };
};

const tickStep = (span) => [10, 15, 20, 30, 60, 120].find((s) => span / s <= 10) || 180;

function MapBuilding({ building, number, color, active, scale, onEnter, onLeave }) {
  const { x, y, w, h } = building.footprint;
  const badge = 30 * scale;
  return (
    <g className={`bo-map-building${active ? ' is-active' : ''}`} onMouseEnter={onEnter} onMouseLeave={onLeave}>
      <rect className="bo-map-footprint" x={x + 1} y={y + 1} width={w - 2} height={h - 2} rx="3" vectorEffect="non-scaling-stroke" style={{ stroke: color }} />
      <g transform={`translate(${x + w / 2 - badge / 2} ${y - badge / 2})`}>
        <rect className="bo-map-badge" width={badge} height={badge} rx={badge / 2} vectorEffect="non-scaling-stroke" style={{ stroke: color }} />
        <text x={badge / 2} y={badge / 2} dominantBaseline="central" textAnchor="middle" fontSize={17 * scale}>{number}</text>
      </g>
    </g>
  );
}

// A building's mark: a dot when it was ordered, a dotted line while it builds, and its picture once done.
function BuildMark({ x, y, start, done, color, icon, onHover, onLeave }) {
  const ys = y(start);
  const yd = y(done);
  return (
    <g onMouseEnter={onHover} onMouseMove={onHover} onMouseLeave={onLeave}>
      {done > start ? (
        <>
          <line x1={x} x2={x} y1={ys} y2={yd - ICON / 2 - 2} stroke={color} strokeWidth="2" strokeDasharray="2,3" opacity="0.85" />
          <circle cx={x} cy={ys} r="3.5" fill={color} />
        </>
      ) : null}
      <circle cx={x} cy={yd} r={ICON / 2 + 2} fill="rgba(9,10,16,0.92)" stroke={color} strokeWidth="1.75" />
      {icon ? <image href={icon} x={x - ICON / 2} y={yd - ICON / 2} width={ICON} height={ICON} /> : <circle cx={x} cy={yd} r="5" fill={color} />}
      <text x={x} y={yd + ICON / 2 + 14} textAnchor="middle" className="bo-time" fill={color}>{formatTime(done)}</text>
    </g>
  );
}

const mapDataURL = (replayId, playerId, until) =>
  `/api/custom/build-order/map-data?replay_id=${encodeURIComponent(replayId)}&player_id=${encodeURIComponent(playerId)}&until=${encodeURIComponent(until)}`;

function useBuildOrderMap(replayId, playerId, until, gameMode) {
  const [state, setState] = useState({ key: '', data: null });
  const key = `${replayId}:${playerId}:${until}:${gameMode}`;
  useEffect(() => {
    if (!replayId || !playerId) return undefined;
    let cancelled = false;
    fetch(mapDataURL(replayId, playerId, until))
      .then((res) => (res.ok ? res.json() : Promise.reject(new Error(String(res.status)))))
      .then((body) => { if (!cancelled) setState({ key, data: body }); })
      .catch(() => { if (!cancelled) setState({ key, data: null }); });
    return () => { cancelled = true; };
  }, [key]);
  return state.key === key ? state.data : null;
}

export const hasPlayerReference = (group) => (group?.events || []).some((e) => e.usual_second);

// BuildOrderReferenceSwitch picks what each step is judged against: the usual progamer window, or the
// player's own usual timings from their other games with this opener.
export function BuildOrderReferenceSwitch({ reference, onChange, playerLabel, playerUnavailable }) {
  const t = useT();
  return (
    <div className={`bo-ref-switch is-${reference}`} role="radiogroup">
      <button type="button" role="radio" aria-checked={reference === 'pro'} className={reference === 'pro' ? 'is-on' : ''} onClick={() => onChange('pro')}>
        {t('chart.bo.ref.pro')}
      </button>
      <button
        type="button"
        role="radio"
        aria-checked={reference === 'player'}
        aria-disabled={playerUnavailable ? true : undefined}
        className={reference === 'player' ? 'is-on' : ''}
        onClick={() => !playerUnavailable && onChange('player')}
        data-tip={playerUnavailable || undefined}
      >
        {playerLabel}
      </button>
    </div>
  );
}

export default function BuildOrderColumns({ group, reference = 'pro', replayId, gameMode, mapUrl, mapWidth, mapHeight, colorByPlayerId, nameByPlayerId, mapAlt }) {
  const t = useT();
  const wrapRef = useRef(null);
  const [hover, setHover] = useState(null);
  const [active, setActive] = useState(-1);
  const events = useMemo(() => (Array.isArray(group?.events) ? group.events : []), [group]);
  const lastFound = Math.max(0, ...events.filter((e) => e.found).map((e) => Number(e.actual_second) || 0));
  const lastTarget = Math.max(0, ...events.map((e) => Number(e.target_second) || 0));
  const until = Math.min(20 * 60, Math.ceil(Math.max(lastFound, lastTarget) + 30));
  const map = useBuildOrderMap(replayId, group?.player_id, until, gameMode);
  const buildings = useMemo(() => map?.buildings || [], [map]);
  const exact = map?.source === 'engine';
  const [expanded, setExpanded] = useState(false);
  const allColumns = useMemo(() => buildOrderColumns(events, buildings, exact), [events, buildings, exact]);
  const { shown, folded } = useMemo(() => budgetColumns(allColumns), [allColumns]);
  const columns = expanded ? allColumns : shown;
  const { lo, hi } = useMemo(() => bounds(columns, reference), [columns, reference]);
  const crop = useMemo(
    () => (map ? frameCrop(map.start, columns.flatMap((c) => c.buildings), Number(mapWidth) || 0, Number(mapHeight) || 0) : null),
    [map, columns, mapWidth, mapHeight],
  );
  const [engineSnapshot, setEngineSnapshot] = useState(null);
  const shownBuildings = useMemo(() => columns.flatMap((c) => c.buildings), [columns]);
  // Even exact placements snap: a Terran building lifted off and landed elsewhere stands where the map shows it.
  const snapped = useMemo(() => snapToEngine(shownBuildings, engineSnapshot, group?.player_id), [shownBuildings, engineSnapshot, group?.player_id]);
  const footprintOf = new Map(shownBuildings.map((b, i) => [b, snapped[i].footprint]));
  // Badges keep a readable on-screen size however much map the crop takes in.
  const badgeScale = crop ? Math.max(1, Math.max(crop.w, crop.h) / 1400) : 1;
  const snapshotSecond = Math.ceil(Math.max(lastFound, ...columns.flatMap((c) => [c.second, ...c.buildings.map((b) => b.second)]))) + 5;
  const snapshotEvent = useMemo(() => (crop ? { second: snapshotSecond, engine: { snapshot_second: snapshotSecond, region: crop } } : null), [crop, snapshotSecond]);
  const snapshotSeconds = useMemo(() => [snapshotSecond], [snapshotSecond]);
  const fallbackSnapshot = useMemo(() => {
    if (!map) return null;
    const toBuilding = (unitType, f) => ({ unit_type: unitType, player_id: group?.player_id, x: f.x + f.w / 2, y: f.y + f.h / 2, w: f.w, h: f.h });
    const hall = TOWN_HALL[String(group?.race || '').toLowerCase()];
    return {
      buildings: [
        ...(map.start && hall ? [toBuilding(hall, map.start)] : []),
        ...allColumns.flatMap((c) => c.buildings).map((b) => toBuilding(b.building, b.footprint)),
      ],
      units: [],
      bases: [],
    };
  }, [map, allColumns, group?.player_id, group?.race]);

  if (events.length === 0) return null;

  const toggleColumns = folded.length > 0 ? 1 : 0;
  const colW = Math.max(36, Math.min(52, Math.floor(640 / Math.max(1, columns.length + toggleColumns))));
  const width = AXIS_W + (columns.length + toggleColumns) * colW + PAD_RIGHT;
  const height = HEAD_H + PAD_TOP + PLOT_H + PAD_BOTTOM;
  const yAt = (second) => {
    const bounded = Math.max(lo, Math.min(hi, Number(second) || lo));
    return HEAD_H + PAD_TOP + ((bounded - lo) / Math.max(1, hi - lo)) * PLOT_H;
  };
  const xAt = (idx) => AXIS_W + idx * colW + colW / 2;
  const step = tickStep(hi - lo);
  const ticks = [];
  for (let s = Math.ceil(lo / step) * step; s <= hi; s += step) ticks.push(s);
  const refColors = REFERENCE_COLORS[reference];
  const verdictText = (verdict) => {
    if (!['onPace', 'earlier', 'later'].includes(verdict)) return null;
    return reference === 'player' ? t(`chart.bo.verdict.player.${verdict}`) : t(`chart.bo.verdict.${verdict}`);
  };

  const showHover = (event, payload, idx) => {
    setActive(idx);
    if (!wrapRef.current) return;
    const rect = wrapRef.current.getBoundingClientRect();
    setHover({ x: event.clientX - rect.left + 14, y: event.clientY - rect.top + 10, ...payload });
  };
  const clearHover = () => { setHover(null); setActive(-1); };
  const numberOf = new Map();
  columns.forEach((c, idx) => { if (c.buildings.length) numberOf.set(idx, numberOf.size + 1); });
  const toggleX = xAt(columns.length);
  const foldedBuildings = folded.flatMap((c) => c.buildings);

  return (
    <div className="bo-columns">
        <div ref={wrapRef} className="bo-columns-chart">
          <svg viewBox={`0 0 ${width} ${height}`} style={{ height: HEIGHT_CSS, width: `calc(${HEIGHT_CSS} * ${(width / height).toFixed(4)})` }} className="bo-columns-svg">
            {ticks.map((s) => (
              <g key={`tick-${s}`}>
                <line x1={AXIS_W - 4} x2={width - 4} y1={yAt(s)} y2={yAt(s)} stroke="rgba(255,255,255,0.08)" />
                <text x={AXIS_W - 8} y={yAt(s) + 4} textAnchor="end" fill="rgba(255,255,255,0.55)" fontSize="11">{formatTime(s)}</text>
              </g>
            ))}
            {columns.map((c, idx) => {
              const x = xAt(idx);
              const e = c.step;
              const verdict = columnVerdict(c, reference);
              const color = VERDICT_COLORS[verdict];
              const name = e ? e.key : c.building.building;
              const label = c.buildings.length > 1 && !e ? `${subjectName(t, name)} ×${c.buildings.length}` : subjectName(t, name);
              const icon = getUnitIcon(e?.subject || c.building?.building || name);
              const found = e ? e.found : true;
              const actual = e ? Number(e.actual_second) || 0 : c.building.second;
              const build = stepBuild(e);
              const actualDone = actual + build;
              const band = e ? finishedBand(e, reference) : null;
              const isActive = active === idx;
              const number = numberOf.get(idx);
              const bandHover = band ? {
                title: label,
                kind: reference === 'player' ? t('chart.bo.playerUsual') : t('chart.bo.usualTiming'),
                time: band.mid,
                detail: reference === 'player'
                  ? `${t('chart.bo.playerRange', { from: formatTime(band.lo), to: formatTime(band.hi) })} · ${t('chart.bo.playerUsualDetail', { games: e.usual_games })}`
                  : t('chart.bo.usualRange', { from: formatTime(band.lo), to: formatTime(band.hi) }),
              } : null;
              const actualHover = {
                title: label,
                kind: t('chart.bo.thisPlayer'),
                time: actual,
                detail: e ? (build > 0 ? t('chart.bo.buildDetail', { seconds: build, time: formatTime(actualDone) }) : null) : t('chart.bo.extra'),
                verdict: verdictText(verdict),
              };
              return (
                <g key={`col-${idx}`} className={`bo-col${isActive ? ' is-active' : ''}${e ? '' : ' is-extra'}`}>
                  <rect
                    x={x - colW / 2 + 1}
                    y={HEAD_H - 34}
                    width={colW - 2}
                    height={PAD_TOP + PLOT_H + 34}
                    rx="4"
                    className="bo-col-bg"
                    onMouseEnter={() => setActive(idx)}
                    onMouseLeave={clearHover}
                  />
                  <text
                    transform={`translate(${x + 4} ${HEAD_H - 40}) rotate(-55)`}
                    fill={isActive ? '#fff' : e ? 'rgba(255,255,255,0.78)' : 'rgba(255,255,255,0.5)'}
                    fontSize="11"
                  >
                    {label}
                  </text>
                  {icon ? <image href={icon} x={x - ICON / 2} y={HEAD_H - 32} width={ICON} height={ICON} opacity={e ? 1 : 0.7} /> : null}
                  {number ? (
                    <text x={x + ICON / 2 + 2} y={HEAD_H - 26} fontSize="10" fontWeight="700" fill={color}>{number}</text>
                  ) : null}
                  <line x1={x} x2={x} y1={HEAD_H} y2={HEAD_H + PAD_TOP + PLOT_H} stroke="rgba(255,255,255,0.08)" />
                  {band ? (
                    <g onMouseEnter={(ev) => showHover(ev, bandHover, idx)} onMouseMove={(ev) => showHover(ev, bandHover, idx)} onMouseLeave={clearHover}>
                      <line x1={x} x2={x} y1={yAt(band.lo)} y2={yAt(band.hi)} stroke={refColors.band} strokeWidth="14" strokeLinecap="round" />
                      <line x1={x - 20} x2={x + 20} y1={yAt(band.mid)} y2={yAt(band.mid)} stroke={refColors.tick} strokeWidth="2" />
                    </g>
                  ) : null}
                  {!e ? c.buildings.map((b, k) => {
                    const bBuild = Number(b.build_seconds) || 0;
                    const dotHover = {
                      ...actualHover,
                      time: b.second,
                      detail: bBuild > 0 ? t('chart.bo.buildDetail', { seconds: bBuild, time: formatTime(b.second + bBuild) }) : null,
                    };
                    return (
                      <BuildMark
                        key={`b-${k}`}
                        x={x}
                        y={yAt}
                        start={b.second}
                        done={b.second + bBuild}
                        color={color}
                        icon={icon}
                        onHover={(ev) => showHover(ev, dotHover, idx)}
                        onLeave={clearHover}
                      />
                    );
                  }) : found ? (
                    <BuildMark
                      x={x}
                      y={yAt}
                      start={actual}
                      done={actualDone}
                      color={color}
                      icon={icon}
                      onHover={(ev) => showHover(ev, actualHover, idx)}
                      onLeave={clearHover}
                    />
                  ) : (
                    <text x={x} y={yAt(band ? band.mid : actual) + 4} textAnchor="middle" fill={color} fontSize="12">–</text>
                  )}
                </g>
              );
            })}
            {toggleColumns ? (
              <g className="bo-col bo-col-toggle" role="button" aria-expanded={expanded} onClick={() => setExpanded((v) => !v)}>
                <rect x={toggleX - colW / 2 + 1} y={HEAD_H - 34} width={colW - 2} height={PAD_TOP + PLOT_H + 34} rx="4" className="bo-col-bg" />
                <text x={toggleX} y={HEAD_H - 16} textAnchor="middle" className="bo-col-toggle-label">{expanded ? '−' : `+${folded.length}`}</text>
                <line x1={toggleX} x2={toggleX} y1={HEAD_H} y2={HEAD_H + PAD_TOP + PLOT_H} stroke="rgba(255,255,255,0.08)" />
                {expanded ? null : foldedBuildings.map((b, k) => (
                  <circle key={`f-${k}`} cx={toggleX} cy={yAt(b.second + (Number(b.build_seconds) || 0))} r="4" fill={VERDICT_COLORS.missing} />
                ))}
              </g>
            ) : null}
          </svg>
          {hover ? (
            <div className="workflow-timing-tooltip" style={{ left: `${hover.x}px`, top: `${hover.y}px` }}>
              <div><strong>{hover.title}</strong></div>
              <div>{hover.kind} · {formatTime(hover.time)}</div>
              {hover.detail ? <div style={{ opacity: 0.7 }}>{hover.detail}</div> : null}
              {hover.verdict ? <div style={{ marginTop: 2 }}>{hover.verdict}</div> : null}
            </div>
          ) : null}
        </div>
        {mapUrl && crop?.w ? (
          <div className="bo-columns-map">
            <EngineSnapshotMap
              frameClassName="bo-map"
              replayId={replayId}
              event={snapshotEvent}
              eventSeconds={snapshotSeconds}
              mapUrl={mapUrl}
              mapWidth={mapWidth}
              mapHeight={mapHeight}
              maxHeight={HEIGHT_CSS}
              colorByPlayerId={colorByPlayerId}
              nameByPlayerId={nameByPlayerId}
              mapAlt={mapAlt}
              fallbackSnapshot={fallbackSnapshot}
              onSnapshot={setEngineSnapshot}
              overlay={columns.flatMap((c, idx) => c.buildings.map((b, k) => (
                <MapBuilding
                  key={`col-${idx}-${k}`}
                  building={{ ...b, footprint: footprintOf.get(b) }}
                  number={numberOf.get(idx)}
                  scale={badgeScale}
                  color={VERDICT_COLORS[columnVerdict(c, reference)]}
                  active={active === idx}
                  onEnter={() => setActive(idx)}
                  onLeave={clearHover}
                />
              )))}
            />
          </div>
        ) : null}
    </div>
  );
}

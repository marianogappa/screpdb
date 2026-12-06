import React, { useMemo, useState } from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { normalizeUnitName } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { slugKey } from '../../lib/i18n';

// SupplyTimeline overlays each player's cumulative supply provided over the game
// as a thin step line with a dot at every supply addition. It is a descriptive
// view of supply pace — not a skill score (gap size is heavily confounded by map
// economy). Lines stop where a player left / stopped playing (left_second), not
// at game end. Built frontend-only from production_timeline.
//
// Values use the build/morph COMMAND second (commit time, not completion), and
// Overlord/Pylon counts can't be de-duped, so Protoss/Zerg lines may over-count.

// Displayed supply each provider adds. Townhalls (Command Center/Nexus/Hatchery)
// provide supply too and are included. Lair/Hive are morphs of an
// already-counted Hatchery, so they add nothing here.
const SUPPLY_PROVIDERS = {
  supplydepot: 8,
  pylon: 8,
  overlord: 8,
  commandcenter: 10,
  nexus: 9,
  hatchery: 1,
};

// Supply each race starts with (starting base + initial Overlord) — these have
// no Build/morph command, so they're seeded at t=0.
const RACE_START_SUPPLY = { Terran: 10, Protoss: 9, Zerg: 9 };

const FALLBACK_COLORS = ['#60a5fa', '#f87171', '#34d399', '#fbbf24', '#a78bfa', '#f472b6', '#22d3ee', '#fb923c'];

const W = 1000;
const H = 420;
const LABEL_GUTTER = 140;
const M = { left: 44, top: 14, bottom: 32 };
const PLOT_W = W - M.left - LABEL_GUTTER;
const PLOT_H = H - M.top - M.bottom;
const PLOT_RIGHT = M.left + PLOT_W;
const LABEL_LINE_H = 15;

// Non-linear scale params: over-represent the early/low-supply region where
// lines bunch up.
const X_EARLY_SECONDS = 600; // first 10 min...
const X_EARLY_FRAC = 0.6; // ...gets 60% of the plot width
const MIN_X_TICK_PX = 52;
const Y_MIN = 4; // y-axis baseline (just below the starting-supply seed)
const Y_LOW_SUPPLY = 100; // the 4-100 supply band...
const Y_LOW_FRAC = 0.55; // ...gets 55% of the plot height
const DODGE_PX = 2; // per-line vertical separation for overlapping lines
// Engine lines are thin and start on the same supply, so they get pushed further apart, within a total
// spread that stays small next to the plot.
const ENGINE_DODGE_PX = 5;
const ENGINE_DODGE_SPREAD_PX = 14;
const STRIP_H = 6;
const STRIP_GAP = 6;
const STRIP_TOP = 8;

const formatTime = (seconds) => {
  const value = Math.max(0, Math.floor(Number(seconds) || 0));
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`;
};

const num = (v) => Number(v) || 0;

const niceCeil = (v) => {
  if (v <= 20) return 20;
  return Math.ceil(v / 20) * 20;
};

const truncateName = (name, max = 16) => {
  const s = String(name || '');
  return s.length > max ? `${s.slice(0, max - 1)}…` : s;
};

// buildSeries folds a player's supply-provider events into cumulative points
// (seeded at t=0 by race), keeping only additions up to endSec (the player's
// departure or game end). Each point carries what was built and how much it
// added so a dot can be hovered for detail.
const buildSeries = (events, race, endSec) => {
  const adds = [{ sec: 0, delta: RACE_START_SUPPLY[race] || 0, built: 'Starting supply', count: 0 }];
  for (const ev of events || []) {
    const key = normalizeUnitName(ev?.unit_type);
    const value = SUPPLY_PROVIDERS[key];
    if (!value) continue;
    const sec = num(ev?.sec ?? ev?.second);
    if (sec > endSec) continue;
    const count = num(ev?.count) || 1;
    adds.push({ sec, delta: value * count, built: String(ev?.unit_type || ''), count });
  }
  adds.sort((a, b) => a.sec - b.sec);
  let cum = 0;
  const points = adds.map((a) => {
    cum += a.delta;
    return { sec: a.sec, cum, delta: a.delta, built: a.built, count: a.count };
  });
  return { points, total: cum };
};

// buildEngineSeries reads the engine's real supply. The line is supply used; the cap stays in the data
// for hover, and blocks are the stretches where used reached a cap below 200.
const buildEngineSeries = (curve, endSec) => {
  const points = [];
  const used = [];
  const blocks = [];
  let prevCap = null;
  let block = null;
  for (const c of curve) {
    const sec = num(c?.second);
    if (sec > endSec) break;
    const cap = num(c?.cap);
    const u = num(c?.used);
    // A player who leaves loses every unit and building at once: that drop to 0/0 is not their supply.
    if (cap === 0 && u === 0 && used.length) break;
    used.push({ sec, cum: u });
    if (cap !== prevCap) {
      points.push({ sec, cum: cap, delta: prevCap == null ? cap : cap - prevCap, built: '', count: prevCap == null ? 0 : -1 });
      prevCap = cap;
    }
    const blocked = cap > 0 && cap < 200 && u >= cap;
    if (blocked && !block) block = { start: sec, end: sec, used: u, cap };
    if (blocked) block.end = sec;
    if (!blocked && block) {
      block.end = sec;
      blocks.push(block);
      block = null;
    }
  }
  if (block) blocks.push(block);
  return { points, used, blocks, total: prevCap || 0, last: used.length ? used[used.length - 1].cum : 0 };
};

function SupplyTimeline({ players, timeline, durationSeconds, playerColor, title }) {
  const [tickRef, tickFont] = useTickFont(W);
  const t = useT();
  const duration = Math.max(1, Math.floor(Number(durationSeconds) || 0));
  const [hoveredId, setHoveredId] = useState(null);
  const [tip, setTip] = useState(null);
  const [hoveredBlock, setHoveredBlock] = useState(null);

  const eventsByPlayer = useMemo(() => {
    const map = new Map();
    (timeline || []).forEach((entry) => map.set(entry.player_id, entry.events || []));
    return map;
  }, [timeline]);

  const allSeries = useMemo(() => (
    (players || []).map((player, idx) => {
      const color = playerColor ? playerColor(player.color) : (player.color || FALLBACK_COLORS[idx % FALLBACK_COLORS.length]);
      const left = player.left_second != null ? Math.floor(Number(player.left_second)) : null;
      const endSec = left != null && left > 0 ? Math.min(left, duration) : duration;
      return {
        player,
        color,
        dodgeIdx: idx,
        endSec,
        ...(Array.isArray(player.supply_curve) && player.supply_curve.length > 0
          ? buildEngineSeries(player.supply_curve, endSec)
          : buildSeries(eventsByPlayer.get(player.player_id), player.race, endSec)),
      };
    })
  ), [players, eventsByPlayer, playerColor, duration]);

  if (!players || players.length === 0) return null;

  const series = allSeries;
  const nSeries = series.length;
  const fromEngine = series.every((s) => Array.isArray(s.used));

  const maxSupply = niceCeil(Math.max(20, ...series.map((s) => s.total)));

  // Non-linear scales that over-represent the dense early game (lines bunch up
  // in the first ~10 min and the 4-100 supply band). The early time window and
  // the low-supply band each get a larger share of the plot, so overlapping
  // lines spread out where it matters.
  const xBreak = Math.min(X_EARLY_SECONDS, duration);
  const xAt = (sec) => {
    const s = Math.max(0, Math.min(duration, sec));
    if (duration <= xBreak || s <= xBreak) {
      const denom = duration <= xBreak ? duration : xBreak;
      return M.left + (s / denom) * (duration <= xBreak ? 1 : X_EARLY_FRAC) * PLOT_W;
    }
    return M.left + (X_EARLY_FRAC + ((s - xBreak) / (duration - xBreak)) * (1 - X_EARLY_FRAC)) * PLOT_W;
  };

  const yMax = maxSupply;
  const yBreak = Math.min(Y_LOW_SUPPLY, yMax);
  const yFrac = (supply) => {
    const v = Math.max(Y_MIN, Math.min(yMax, supply));
    if (yMax <= yBreak || v <= yBreak) {
      const denom = yMax <= yBreak ? (yMax - Y_MIN) || 1 : (yBreak - Y_MIN) || 1;
      return ((v - Y_MIN) / denom) * (yMax <= yBreak ? 1 : Y_LOW_FRAC);
    }
    return Y_LOW_FRAC + ((v - yBreak) / ((yMax - yBreak) || 1)) * (1 - Y_LOW_FRAC);
  };
  const yAt = (supply) => M.top + PLOT_H - yFrac(supply) * PLOT_H;
  // Small deterministic vertical dodge so perfectly-overlapping lines stay
  // distinguishable (tooltip/labels still report true values).
  const dodgePx = fromEngine ? Math.min(ENGINE_DODGE_PX, ENGINE_DODGE_SPREAD_PX / Math.max(1, nSeries - 1)) : DODGE_PX;
  const yDodge = (s) => (nSeries > 1 ? (s.dodgeIdx - (nSeries - 1) / 2) * dodgePx : 0);

  const xStep = duration <= 600 ? 60 : 120;
  // The late game is squeezed, so ticks keep a minimum spacing instead of a fixed step.
  const xTicks = [];
  for (let t = 0; t <= duration; t += xStep) {
    if (!xTicks.length || xAt(t) - xAt(xTicks[xTicks.length - 1]) >= MIN_X_TICK_PX) xTicks.push(t);
  }
  const yTicks = [Y_MIN, 50, 100, 150, 200, 250, 300].filter((v, i) => i === 0 || v <= yMax);

  const stepPath = (points, endSec, dodge = 0) => {
    if (!points.length) return '';
    const y = (cum) => yAt(cum) + dodge;
    let d = `M ${xAt(points[0].sec)} ${y(points[0].cum)}`;
    for (let i = 1; i < points.length; i += 1) {
      d += ` L ${xAt(points[i].sec)} ${y(points[i - 1].cum)}`;
      d += ` L ${xAt(points[i].sec)} ${y(points[i].cum)}`;
    }
    d += ` L ${xAt(endSec)} ${y(points[points.length - 1].cum)}`;
    return d;
  };

  // End-of-line labels live in the right gutter, vertically de-cluttered and
  // connected back to each line's endpoint so optics stay clean with overlap.
  const labels = series
    .map((s) => ({
      id: s.player.player_id,
      name: s.player.name,
      teamWon: s.player.team_won,
      color: s.color,
      endX: xAt(s.endSec),
      endY: yAt(s.used ? s.last : s.total) + yDodge(s),
      capY: s.used ? yAt(s.total) + yDodge(s) : null,
    }))
    .sort((a, b) => a.endY - b.endY);
  let lastY = -Infinity;
  labels.forEach((l) => {
    l.labelY = Math.max(l.endY, lastY + LABEL_LINE_H);
    lastY = l.labelY;
  });
  // If labels overflow the bottom, push the whole stack up.
  const overflow = labels.length ? labels[labels.length - 1].labelY - (M.top + PLOT_H) : 0;
  if (overflow > 0) labels.forEach((l) => { l.labelY -= overflow; });

  const dim = (id) => hoveredId != null && hoveredId !== id;

  const supplyAdditionLine = (p) => {
    if (p.count === 0) return t('chart.supply.startingSupply');
    if (p.count === -1) return t('chart.supply.capChange', { delta: p.delta > 0 ? `+${p.delta}` : String(p.delta) });
    const built = t.server(`server.name.${slugKey(p.built)}`, p.built);
    if (p.count > 1) return t('chart.supply.additionMulti', { built, count: p.count, delta: p.delta });
    return t('chart.supply.addition', { built, delta: p.delta });
  };

  // Engine lines: supply used, one fine line per player. Hovering a player adds the cap as a quieter line;
  // the gutter names both, so the chart needs no legend. Supply blocks live in the strips under the axis.
  const engineLines = (s, isHover, dodge) => (
    <>
      <path d={stepPath(s.used, s.endSec, dodge)} fill="none" stroke="transparent" strokeWidth="14" />
      {isHover ? (
        <path d={stepPath(s.points, s.endSec, dodge)} fill="none" stroke={s.color} strokeWidth="0.8" opacity="0.5" strokeLinejoin="round" />
      ) : null}
      <path d={stepPath(s.used, s.endSec, dodge)} fill="none" stroke={s.color} strokeWidth={isHover ? 1.6 : 1} strokeLinejoin="round" />
    </>
  );

  const stripsH = fromEngine ? STRIP_TOP + nSeries * (STRIP_H + STRIP_GAP) : 0;
  const stripY = (i) => H + STRIP_TOP + i * (STRIP_H + STRIP_GAP) - 4;
  const blockStrips = () => series.map((s, i) => {
    const y = stripY(i);
    return (
      <g
        key={`strip-${s.player.player_id}`}
        opacity={dim(s.player.player_id) ? 0.12 : 1}
        onMouseEnter={() => setHoveredId(s.player.player_id)}
        onMouseLeave={() => { setHoveredId(null); setHoveredBlock(null); }}
      >
        <rect x={M.left} y={y - 3} width={PLOT_W} height={STRIP_H + 6} fill="transparent" />
        <rect x={M.left} y={y} width={xAt(s.endSec) - M.left} height={STRIP_H} rx="2" fill="rgba(255,255,255,0.06)" />
        {s.blocks.map((b, j) => {
          const x0 = xAt(b.start);
          const w = Math.max(2, xAt(b.end) - x0);
          return (
            <rect
              key={`b-${j}`}
              x={x0}
              y={y}
              width={w}
              height={STRIP_H}
              rx="1.5"
              fill={s.color}
              onMouseEnter={() => {
                setHoveredBlock({ start: b.start, end: b.end, color: s.color });
                setTip({
                  x: x0 + w / 2,
                  y,
                  color: s.color,
                  lines: [
                    t('chart.supply.blockedFor', { duration: formatTime(b.end - b.start) }),
                    t('chart.supply.usedOfCap', { used: b.used, cap: b.cap }),
                    formatTime(b.start),
                  ],
                });
              }}
              onMouseLeave={() => { setHoveredBlock(null); setTip(null); }}
            />
          );
        })}
        <text x={PLOT_RIGHT + 8} y={y + STRIP_H} fill={s.color} fontSize="10" opacity="0.8">{truncateName(s.player.name, 14)}</text>
      </g>
    );
  });

  return (
    <div className="workflow-card workflow-card-chat-summary">
      {title ? <div className="workflow-card-title">{title}</div> : null}
      {fromEngine ? null : (
        <div className="workflow-section-warning">
          {t('chart.supply.warning')}
        </div>
      )}

      <svg
        ref={tickRef}
        width="100%"
        viewBox={`0 0 ${W} ${H + stripsH}`}
        preserveAspectRatio="xMidYMid meet"
        style={{ display: 'block' }}
      >
        {yTicks.map((v) => (
          <g key={`y-${v}`}>
            <line x1={M.left} y1={yAt(v)} x2={PLOT_RIGHT} y2={yAt(v)} stroke="rgba(255,255,255,0.10)" strokeWidth="1" />
            <text x={M.left - 6} y={yAt(v) + 3} textAnchor="end" fill="rgba(255,255,255,0.55)" fontSize={tickFont}>{v}</text>
          </g>
        ))}
        {xTicks.map((t) => (
          <g key={`x-${t}`}>
            <line x1={xAt(t)} y1={M.top} x2={xAt(t)} y2={M.top + PLOT_H} stroke="rgba(255,255,255,0.06)" strokeWidth="1" />
            <text x={xAt(t)} y={H - 12} textAnchor="middle" fill="rgba(255,255,255,0.55)" fontSize={tickFont}>{formatTime(t)}</text>
          </g>
        ))}

        {hoveredBlock ? (
          <rect
            x={xAt(hoveredBlock.start)}
            y={M.top}
            width={Math.max(2, xAt(hoveredBlock.end) - xAt(hoveredBlock.start))}
            height={PLOT_H}
            fill={hoveredBlock.color}
            opacity="0.14"
            pointerEvents="none"
          />
        ) : null}

        {series.map((s) => {
          const dimmed = dim(s.player.player_id);
          const isHover = hoveredId === s.player.player_id;
          const dodge = yDodge(s);
          return (
            <g
              key={`line-${s.player.player_id}`}
              opacity={dimmed ? 0.12 : 1}
              onMouseEnter={() => setHoveredId(s.player.player_id)}
              onMouseLeave={() => setHoveredId(null)}
              style={{ cursor: 'pointer' }}
            >
              {s.used ? engineLines(s, isHover, dodge) : (
                <>
                  {/* invisible wide hit area so the thin line is easy to hover */}
                  <path d={stepPath(s.points, s.endSec, dodge)} fill="none" stroke="transparent" strokeWidth="14" />
                  <path d={stepPath(s.points, s.endSec, dodge)} fill="none" stroke={s.color} strokeWidth={isHover ? 2.5 : 1.5} strokeLinejoin="round" />
                  {s.points.map((p, i) => (
                    <circle
                      key={`dot-${i}`}
                      cx={xAt(p.sec)}
                      cy={yAt(p.cum) + dodge}
                      r={isHover ? 3 : 2.3}
                      fill={s.color}
                      onMouseEnter={() => setTip({
                        x: xAt(p.sec),
                        y: yAt(p.cum) + dodge,
                        color: s.color,
                        lines: [
                          supplyAdditionLine(p),
                          t('chart.supply.total', { total: p.cum }),
                          formatTime(p.sec),
                        ],
                      })}
                      onMouseLeave={() => setTip(null)}
                    />
                  ))}
                </>
              )}
            </g>
          );
        })}

        {labels.map((l) => {
          const dimmed = dim(l.id);
          const isHover = hoveredId === l.id;
          return (
            <g
              key={`label-${l.id}`}
              opacity={dimmed ? 0.12 : 1}
              onMouseEnter={() => setHoveredId(l.id)}
              onMouseLeave={() => setHoveredId(null)}
              style={{ cursor: 'pointer' }}
            >
              <path
                d={`M ${l.endX} ${l.endY} L ${PLOT_RIGHT + 4} ${l.labelY}`}
                fill="none"
                stroke={l.color}
                strokeWidth="1"
                opacity="0.4"
              />
              <text
                x={PLOT_RIGHT + 8}
                y={l.labelY + 3}
                fill={l.color}
                fontSize="11"
                fontWeight={isHover ? 700 : 500}
              >
                {l.teamWon ? '👑 ' : ''}{truncateName(l.name)}
              </text>
              {isHover && l.capY != null ? (
                <>
                  <text x={PLOT_RIGHT + 8} y={l.labelY + 3 + LABEL_LINE_H} fill={l.color} fontSize="11" opacity="0.8">
                    {t('chart.supply.lineUsed')}
                  </text>
                  <text x={PLOT_RIGHT + 8} y={Math.min(l.capY, l.labelY - LABEL_LINE_H) + 3} fill={l.color} fontSize="11" opacity="0.6">
                    {t('chart.supply.lineCap')}
                  </text>
                </>
              ) : null}
            </g>
          );
        })}

        {fromEngine ? blockStrips() : null}

        {tip ? (() => {
          const w = Math.max(...tip.lines.map((ln) => ln.length)) * 6.1 + 16;
          const h = tip.lines.length * 14 + 8;
          let bx = tip.x + 10;
          let by = tip.y - h - 8;
          if (bx + w > W) bx = tip.x - w - 10;
          if (by < M.top) by = tip.y + 10;
          return (
            <g pointerEvents="none">
              <rect x={bx} y={by} width={w} height={h} rx={4} fill="rgba(12,15,24,0.96)" stroke={tip.color} strokeWidth="1" />
              {tip.lines.map((ln, i) => (
                <text
                  key={i}
                  x={bx + 8}
                  y={by + 16 + i * 14}
                  fill={i === 0 ? tip.color : 'rgba(255,255,255,0.9)'}
                  fontSize="11"
                  fontWeight={i === 0 ? 700 : 400}
                >
                  {ln}
                </text>
              ))}
            </g>
          );
        })() : null}
      </svg>
    </div>
  );
}

export default SupplyTimeline;

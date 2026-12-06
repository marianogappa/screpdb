import React, { useMemo, useState } from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { useT } from '../../lib/i18nContext';
import SupplyTimeline from './SupplyTimeline';
import BANDS from '../../lib/spikeBands.json';

const W = 1000;
const H = 300;
const LABEL_GUTTER = 140;
const M = { left: 44, top: 14, bottom: 32 };
const PLOT_W = W - M.left - LABEL_GUTTER;
const PLOT_H = H - M.top - M.bottom;
const PLOT_RIGHT = M.left + PLOT_W;
const LABEL_LINE_H = 15;
// Early income is a trickle, so a few minerals read as minutes of income: the idle line starts once
// the economy is running.
const IDLE_FROM_SECOND = 120;
const IDLE_SMOOTH_SECONDS = 30;
const IDLE_MAX_SECONDS = 300;

const formatTime = (seconds) => {
  const value = Math.max(0, Math.floor(Number(seconds) || 0));
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`;
};

const truncateName = (name, max = 16) => {
  const s = String(name || '');
  return s.length > max ? `${s.slice(0, max - 1)}…` : s;
};

const niceStep = (max) => {
  const raw = max / 5;
  const mag = 10 ** Math.floor(Math.log10(Math.max(1, raw)));
  return [1, 2, 5, 10].map((m) => m * mag).find((s) => s >= raw) || raw;
};

// endOf is where a player's line stops: when they left, or the game end.
const endOf = (player, duration) => {
  const left = player.left_second != null ? Math.floor(Number(player.left_second)) : null;
  return left != null && left > 0 ? Math.min(left, duration) : duration;
};

// A player who leaves loses everything at once: that drop to nothing is not their economy.
const playedPoints = (curve, endSec) => {
  const out = [];
  for (const p of curve || []) {
    if (p.second > endSec) break;
    if (out.length && p.workers === 0 && p.bank === 0 && p.income_per_minute === 0) break;
    out.push(p);
  }
  return out;
};

const idleSeries = (curve, endSec) => {
  const points = playedPoints(curve, endSec);
  const out = [];
  for (const p of points) {
    if (p.second < IDLE_FROM_SECOND) continue;
    const window = points.filter((q) => q.second > p.second - IDLE_SMOOTH_SECONDS && q.second <= p.second && q.income_per_minute > 0);
    if (!window.length) continue;
    const seconds = window.reduce((sum, q) => sum + (q.bank / q.income_per_minute) * 60, 0) / window.length;
    out.push({ sec: p.second, value: seconds, bank: p.bank, income: p.income_per_minute });
  }
  return out;
};

const PRODUCTION_STEP_SECONDS = 15;
const PRODUCTION_WINDOW_SECONDS = 60;
const productionSeries = (curve, endSec) => {
  const points = playedPoints(curve, endSec).filter((p) => p.production_idle >= 0);
  const out = [];
  if (!points.length) return out;
  for (let sec = IDLE_FROM_SECOND; sec <= points[points.length - 1].second; sec += PRODUCTION_STEP_SECONDS) {
    const window = points.filter((q) => q.second > sec - PRODUCTION_WINDOW_SECONDS && q.second <= sec);
    if (window.length) out.push({ sec, value: window.reduce((a, q) => a + q.production_idle, 0) / window.length });
  }
  return out;
};

const RACE_KEY = { terran: 'T', protoss: 'P', zerg: 'Z' };
const sublevelOf = (position) => Math.floor(Math.min(3.999, Math.max(0, position)) * 3);

// bandFor picks the ideal range for a player: their game style when known, else their matchup, else their race,
// at the coarse skill level of their game.
const gameFormatOf = (players) => {
  const sizes = {};
  players.forEach((p) => { sizes[p.team] = (sizes[p.team] || 0) + 1; });
  return Object.values(sizes).sort().join('v');
};

const bandFor = (metric, player, players, fileName, mapKind) => {
  const race = RACE_KEY[String(player?.race || '').toLowerCase()];
  const pos = player?.skill?.combined?.position;
  if (!race || !Number.isFinite(pos)) return null;
  const format = `${gameFormatOf(players)}${String(mapKind).toLowerCase() === 'money' ? '-money' : ''}`;
  const cuts = BANDS.level_cuts?.[format];
  const level = cuts ? cuts.filter((c) => pos >= c).length : Math.floor(sublevelOf(pos) / 3);
  let keys;
  if (format === '1v1') {
    const opp = players.find((p) => p.player_id !== player?.player_id && RACE_KEY[String(p.race || '').toLowerCase()]);
    const name = String(player.name || '').replace(YOU_MARKER, '').trim().toLowerCase();
    const segment = BANDS.segments?.[String(fileName || '').replace(/\.rep$/i, '')]?.[name];
    keys = [segment, opp ? `${race}v${RACE_KEY[String(opp.race).toLowerCase()]}` : null, race];
  } else {
    keys = [`${race}@${format}`];
  }
  for (const key of keys) {
    const band = key && BANDS[metric]?.[`${key}|${level}`];
    if (band) return band;
  }
  return null;
};

const workerSeries = (curve, endSec) => playedPoints(curve, endSec).map((p) => ({ sec: p.second, value: p.workers }));

function EconomyLineChart({ series, duration, yMax, formatTip, yUnit = '', tipOnly = null, mark = null, gradient = null, smooth = false, band = null, dotted = null }) {
  const [tickRef, tickFont] = useTickFont(W);
  const [hoveredId, setHoveredId] = useState(null);
  const [cursor, setCursor] = useState(null);
  const step = niceStep(yMax);
  const top = Math.ceil(yMax / step) * step;
  const xAt = (sec) => M.left + (Math.max(0, Math.min(duration, sec)) / duration) * PLOT_W;
  const yAt = (v) => M.top + PLOT_H - (Math.max(0, Math.min(top, v)) / top) * PLOT_H;
  const xStep = duration <= 600 ? 60 : duration <= 1800 ? 120 : 300;
  const xTicks = [];
  for (let s = 0; s <= duration; s += xStep) xTicks.push(s);
  const yTicks = [];
  for (let v = 0; v <= top; v += step) yTicks.push(v);
  const linePath = (pts) => pts.map((p, i) => `${i ? 'L' : 'M'} ${xAt(p.sec)} ${yAt(p.value)}`).join(' ');
  const smoothPath = (pts) => {
    if (pts.length < 3) return linePath(pts);
    const xy = pts.map((p) => [xAt(p.sec), yAt(p.value)]);
    let d = `M ${xy[0][0]} ${xy[0][1]}`;
    for (let i = 0; i < xy.length - 1; i += 1) {
      const p0 = xy[Math.max(0, i - 1)];
      const p1 = xy[i];
      const p2 = xy[i + 1];
      const p3 = xy[Math.min(xy.length - 1, i + 2)];
      const c1y = Math.max(M.top, Math.min(M.top + PLOT_H, p1[1] + (p2[1] - p0[1]) / 6));
      const c2y = Math.max(M.top, Math.min(M.top + PLOT_H, p2[1] - (p3[1] - p1[1]) / 6));
      d += ` C ${p1[0] + (p2[0] - p0[0]) / 6} ${c1y}, ${p2[0] - (p3[0] - p1[0]) / 6} ${c2y}, ${p2[0]} ${p2[1]}`;
    }
    return d;
  };
  const path = smooth ? smoothPath : linePath;
  const dim = (id) => hoveredId != null && hoveredId !== id;

  const labels = series
    .filter((s) => s.points.length)
    .map((s) => {
      const last = s.points[s.points.length - 1];
      return { id: s.id, name: s.name, teamWon: s.teamWon, color: s.color, endX: xAt(last.sec), endY: yAt(last.value) };
    })
    .sort((a, b) => a.endY - b.endY);
  let lastY = -Infinity;
  labels.forEach((l) => {
    l.labelY = Math.max(l.endY, lastY + LABEL_LINE_H);
    lastY = l.labelY;
  });
  const overflow = labels.length ? labels[labels.length - 1].labelY - (M.top + PLOT_H) : 0;
  if (overflow > 0) labels.forEach((l) => { l.labelY -= overflow; });

  const onMove = (e) => {
    const svg = e.currentTarget;
    const pt = svg.createSVGPoint();
    pt.x = e.clientX;
    pt.y = e.clientY;
    const local = pt.matrixTransform(svg.getScreenCTM().inverse());
    if (local.x < M.left || local.x > PLOT_RIGHT) {
      setCursor(null);
      return;
    }
    setCursor(((local.x - M.left) / PLOT_W) * duration);
  };

  const at = (pts, sec) => {
    let best = null;
    for (const p of pts) {
      if (p.sec > sec + 5) break;
      best = p;
    }
    return best && sec - best.sec <= 10 ? best : null;
  };
  const tipRows = cursor == null ? [] : series
    .map((s) => ({ s, p: at(s.points, cursor) }))
    .filter((r) => r.p && !dim(r.s.id) && (tipOnly == null || r.s.id === tipOnly))
    .sort((a, b) => b.p.value - a.p.value);

  return (
    <svg
      ref={tickRef}
      width="100%"
      viewBox={`0 0 ${W} ${H}`}
      preserveAspectRatio="xMidYMid meet"
      style={{ display: 'block' }}
      onMouseMove={onMove}
      onMouseLeave={() => { setCursor(null); setHoveredId(null); }}
    >
      {yTicks.map((v) => (
        <g key={`y-${v}`}>
          <line x1={M.left} y1={yAt(v)} x2={PLOT_RIGHT} y2={yAt(v)} stroke="rgba(255,255,255,0.10)" strokeWidth="1" />
          <text x={M.left - 6} y={yAt(v) + 3} textAnchor="end" fill="rgba(255,255,255,0.55)" fontSize={tickFont}>{v}{yUnit}</text>
        </g>
      ))}
      {xTicks.map((s) => (
        <g key={`x-${s}`}>
          <line x1={xAt(s)} y1={M.top} x2={xAt(s)} y2={M.top + PLOT_H} stroke="rgba(255,255,255,0.06)" strokeWidth="1" />
          <text x={xAt(s)} y={H - 12} textAnchor="middle" fill="rgba(255,255,255,0.55)" fontSize={tickFont}>{formatTime(s)}</text>
        </g>
      ))}
      {band ? band.minutes.map((b) => {
        const from = Math.max(0, b.from);
        const to = Math.min(duration, b.to);
        if (to <= from) return null;
        const x = xAt(from);
        const w = xAt(to) - x;
        const good = band.higherIsBetter ? [b.p50, b.p90] : [0, b.p50];
        const bad = band.higherIsBetter ? [0, b.p25] : [b.p75, top];
        return (
          <g key={`band-${b.from}`}>
            <rect x={x} width={w} y={yAt(good[1])} height={Math.max(0, yAt(good[0]) - yAt(good[1]))} fill="#22c55e" opacity="0.10" />
            <rect x={x} width={w} y={yAt(bad[1])} height={Math.max(0, yAt(bad[0]) - yAt(bad[1]))} fill="#ef4444" opacity="0.10" />
          </g>
        );
      }) : null}
      {gradient ? (
        <g>
          <defs>
            <linearGradient id="economy-idle-gradient" x1="0" y1="1" x2="0" y2="0">
              {gradient.stops.map((st) => (
                <stop key={st.v} offset={`${Math.min(100, (st.v / top) * 100)}%`} stopColor={st.color} />
              ))}
            </linearGradient>
          </defs>
          <rect x={M.left - 3} y={M.top} width="6" height={PLOT_H} rx="3" fill="url(#economy-idle-gradient)" opacity="0.85" />
          <text x={M.left + 8} y={M.top + PLOT_H - 6} fill="rgba(134,239,172,0.9)" fontSize="11" className="economy-gradient-label">{gradient.better}</text>
          <text x={M.left + 8} y={M.top + 12} fill="rgba(248,113,113,0.9)" fontSize="11" className="economy-gradient-label">{gradient.worse}</text>
        </g>
      ) : null}
      {mark?.aim != null ? (
        <g>
          <line x1={M.left} y1={yAt(Math.min(yMax, mark.aim))} x2={PLOT_RIGHT} y2={yAt(Math.min(yMax, mark.aim))} stroke="rgba(134,239,172,0.8)" strokeWidth="1.5" strokeDasharray="6 4" />
          <text x={PLOT_RIGHT - 4} y={yAt(Math.min(yMax, mark.aim)) - 5} textAnchor="end" fill="rgba(134,239,172,0.95)" fontSize="11">{mark.aimLabel}</text>
        </g>
      ) : null}
      {dotted != null ? (
        <line x1={xAt(dotted)} y1={M.top} x2={xAt(dotted)} y2={M.top + PLOT_H} stroke="rgba(226,232,240,0.75)" strokeWidth="1.5" strokeDasharray="2 4" />
      ) : null}
      {mark?.at != null ? (
        <line x1={xAt(mark.at)} y1={M.top} x2={xAt(mark.at)} y2={M.top + PLOT_H} stroke="rgba(251,191,36,0.7)" strokeWidth="1.5" />
      ) : null}
      {series.map((s) => (
        <g
          key={`line-${s.id}`}
          opacity={dim(s.id) ? 0.12 : 1}
          onMouseEnter={() => setHoveredId(s.id)}
          onMouseLeave={() => setHoveredId(null)}
          style={{ cursor: 'pointer' }}
        >
          <path d={path(s.points)} fill="none" stroke="transparent" strokeWidth="14" />
          <path d={path(s.points)} fill="none" stroke={s.color} strokeWidth={hoveredId === s.id ? 1.8 : 1.2} strokeLinejoin="round" />
        </g>
      ))}
      {labels.map((l) => (
        <g
          key={`label-${l.id}`}
          opacity={dim(l.id) ? 0.12 : 1}
          onMouseEnter={() => setHoveredId(l.id)}
          onMouseLeave={() => setHoveredId(null)}
          style={{ cursor: 'pointer' }}
        >
          <path d={`M ${l.endX} ${l.endY} L ${PLOT_RIGHT + 4} ${l.labelY}`} fill="none" stroke={l.color} strokeWidth="1" opacity="0.4" />
          <text x={PLOT_RIGHT + 8} y={l.labelY + 3} fill={l.color} fontSize="11" fontWeight={hoveredId === l.id ? 700 : 500}>
            {l.teamWon ? '👑 ' : ''}{truncateName(l.name)}
          </text>
        </g>
      ))}
      {cursor != null && tipRows.length ? (() => {
        const x = xAt(cursor);
        const lines = tipRows.map((r) => ({ color: r.s.color, text: `${truncateName(r.s.name, 12)}  ${formatTip(r.p)}` }));
        const w = Math.max(...lines.map((ln) => ln.text.length)) * 6.1 + 16;
        const h = (lines.length + 1) * 14 + 8;
        const bx = x + 10 + w > W ? x - w - 10 : x + 10;
        return (
          <g pointerEvents="none">
            <line x1={x} y1={M.top} x2={x} y2={M.top + PLOT_H} stroke="rgba(255,255,255,0.35)" strokeWidth="1" />
            {tipRows.map((r) => <circle key={`dot-${r.s.id}`} cx={xAt(r.p.sec)} cy={yAt(r.p.value)} r="3" fill={r.s.color} />)}
            <rect x={bx} y={M.top} width={w} height={h} rx={4} fill="rgba(12,15,24,0.96)" stroke="rgba(255,255,255,0.25)" strokeWidth="1" />
            <text x={bx + 8} y={M.top + 16} fill="rgba(255,255,255,0.7)" fontSize="11">{formatTime(cursor)}</text>
            {lines.map((ln, i) => (
              <text key={i} x={bx + 8} y={M.top + 30 + i * 14} fill={ln.color} fontSize="11">{ln.text}</text>
            ))}
          </g>
        );
      })() : null}
    </svg>
  );
}

const YOU_MARKER = '🫵';
const UNFOCUSED_COLOR = 'rgba(148,163,184,0.2)';
// Past two players the lines bunch up, so the charts open on the viewer's own line with the rest greyed out.
const FOCUS_FROM_PLAYERS = 3;
const SUBTABS = [
  { id: 'supply', labelKey: 'game.tabs.supply' },
  { id: 'idle', labelKey: 'chart.economy.idle.title' },
  { id: 'workers', labelKey: 'chart.economy.workers.title' },
  { id: 'production', labelKey: 'chart.economy.production.title' },
];

function EconomyTab({ players, timeline, durationSeconds, playerColor, chartFocus = null, fileName = '', markSecond = null, mapKind = '' }) {
  const t = useT();
  const duration = Math.max(1, Math.floor(Number(durationSeconds) || 0));
  const all = players || [];
  const canFocus = all.length >= FOCUS_FROM_PLAYERS;
  const you = all.find((p) => String(p?.name || '').trim().endsWith(YOU_MARKER));
  const [subtab, setSubtab] = useState(chartFocus?.target || 'supply');
  const [overlay, setOverlay] = useState(['idle', 'workers', 'production'].includes(chartFocus?.target));
  const [focusId, setFocusId] = useState(canFocus && you ? you.player_id : null);
  const focus = canFocus ? focusId : null;
  const colorOf = (player) => (playerColor ? playerColor(player.color) : player.color);

  const ordered = useMemo(() => (
    focus == null ? all : [...all.filter((p) => p.player_id !== focus), ...all.filter((p) => p.player_id === focus)]
  ), [all, focus]);
  const focusedColor = (cssColor) => {
    const focused = all.find((p) => p.player_id === focus);
    return focused && colorOf(focused) === cssColor ? cssColor : UNFOCUSED_COLOR;
  };
  const supplyColor = focus == null ? playerColor : (c) => focusedColor(playerColor ? playerColor(c) : c);

  const base = useMemo(() => ordered.map((player) => ({
    id: player.player_id,
    name: player.name,
    teamWon: player.team_won,
    color: focus == null || player.player_id === focus ? colorOf(player) : UNFOCUSED_COLOR,
    endSec: endOf(player, duration),
    curve: player.economy_curve || [],
  })), [ordered, focus, playerColor, duration]);
  const idle = useMemo(() => base.map((b) => ({ ...b, points: idleSeries(b.curve, b.endSec) })), [base]);
  const workers = useMemo(() => base.map((b) => ({ ...b, points: workerSeries(b.curve, b.endSec) })), [base]);
  const production = useMemo(() => base.map((b) => ({ ...b, points: productionSeries(b.curve, b.endSec) })), [base]);

  const idleMax = Math.min(IDLE_MAX_SECONDS, Math.max(30, ...idle.flatMap((s) => s.points.map((p) => p.value))));
  const workersMax = Math.max(10, ...workers.flatMap((s) => s.points.map((p) => p.value)));
  const hasEconomy = base.some((b) => b.curve.length);
  const tabs = hasEconomy ? SUBTABS : SUBTABS.slice(0, 1);
  const shown = tabs.some((tab) => tab.id === subtab) ? subtab : 'supply';
  const bandPlayer = all.find((p) => p.player_id === focus) || you || all[0];
  const bandOf = (metric, scale, higherIsBetter, offset) => {
    const raw = overlay ? bandFor(metric, bandPlayer, all, fileName, mapKind) : null;
    return raw ? {
      higherIsBetter,
      minutes: raw.map((b, m) => b && { from: m * 60 + offset, to: (m + 1) * 60 + offset, p25: b[1] * scale, p50: b[2] * scale, p75: b[3] * scale, p90: b[4] * scale }).filter(Boolean),
    } : null;
  };
  const overlayToggle = hasEconomy && ['idle', 'workers', 'production'].includes(shown) ? (
    <div className="chart-focus-row">
      <label className="chart-overlay-toggle">
        <input type="checkbox" checked={overlay} onChange={(e) => setOverlay(e.target.checked)} />
        {t('chart.economy.overlay')}
      </label>
    </div>
  ) : null;

  return (
    <div className="workflow-economy-tab">
      <div className="workflow-section-top-row">
        <div className="workflow-production-tabs workflow-timing-tabs" role="tablist">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={shown === tab.id}
              className={`workflow-production-tab ${shown === tab.id ? 'workflow-production-tab-active' : ''}`}
              onClick={() => setSubtab(tab.id)}
            >
              {t(tab.labelKey)}
            </button>
          ))}
        </div>
      </div>
      {canFocus ? (
        <div className="workflow-economy-focus">
          <button
            type="button"
            className={`workflow-economy-focus-chip ${focus == null ? 'workflow-economy-focus-chip-active' : ''}`}
            onClick={() => setFocusId(null)}
          >
            {t('common.all')}
          </button>
          {all.map((p) => (
            <button
              key={p.player_id}
              type="button"
              className={`workflow-economy-focus-chip ${focus === p.player_id ? 'workflow-economy-focus-chip-active' : ''}`}
              onClick={() => setFocusId(p.player_id)}
            >
              <span className="workflow-economy-focus-dot" style={{ background: colorOf(p) }} />
              {p.name}
            </button>
          ))}
        </div>
      ) : null}
      {shown === 'supply' ? (
        <SupplyTimeline players={ordered} timeline={timeline} durationSeconds={durationSeconds} playerColor={supplyColor} />
      ) : null}
      {shown === 'idle' ? (
        <div className="workflow-card">
          {overlayToggle}
          <div className="workflow-muted workflow-economy-explain">{t('chart.economy.idle.explain')}</div>
          <EconomyLineChart
            dotted={markSecond}
            band={bandOf('idle', 1, false, 30)}
            series={idle}
            duration={duration}
            yMax={idleMax}
            yUnit="s"
            tipOnly={focus}
            formatTip={(p) => t('chart.economy.idle.value', { seconds: Math.round(p.value), bank: p.bank, income: p.income })}
          />
        </div>
      ) : null}
      {shown === 'production' ? (
        <div className="workflow-card">
          {overlayToggle}
          <EconomyLineChart
            smooth
            dotted={markSecond}
            band={bandOf('production_idle', 100, false, 0)}
            series={production}
            duration={duration}
            yMax={100}
            yUnit="%"
            tipOnly={focus}
            formatTip={(p) => t('chart.economy.production.value', { percent: Math.round(p.value) })}
          />
        </div>
      ) : null}
      {shown === 'workers' ? (
        <div className="workflow-card">
          {overlayToggle}
          <EconomyLineChart
            dotted={markSecond}
            band={bandOf('workers', 1, true, 30)}
            series={workers}
            duration={duration}
            yMax={workersMax}
            tipOnly={focus}
            formatTip={(p) => t('chart.economy.workers.value', { count: p.value })}
          />
        </div>
      ) : null}
    </div>
  );
}

export default EconomyTab;

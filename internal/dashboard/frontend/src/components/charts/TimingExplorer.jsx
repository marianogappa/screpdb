import React, { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { getUnitIcon, getUpgradeIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { slugKey } from '../../lib/i18n';
import { formatPhaseLabel } from '../../lib/compositionPill';
import { fitLanes, foldMarks, hatchTogether, inPhase, phaseWindows, ticksBetween } from '../../lib/timingRows';
import { Axis, HoverLines, hoverTimes } from './TimeAxis';
import { DEFAULT_TIMING_TOKENS, focusTokens, isLeveled, searchTokens, timingCatalog, tokenMatches } from '../../lib/timingCatalog';

const YOU_MARKER = '🫵';
const MIN_W = 480;
const SIDE = 22;
const HEAD = 18;
const CAPTION = 26;
const LANE_GAP = 4;
const BLOCK_GAP = 14;
const ICON = 26;
const UNIT_ICON = 20;
const COUNT_W = 20;
const FOLD_W = 34;
const MIN_ROOM = 110;
const MIN_LEAD = 9;
const FIRST_ROW = 16;
const MAX_FIRST_ITEMS = 4;
// The axis above the plot: its height and margin in buildStory.css.
const AXIS_H = 28;

// What the Timings tab shows around the players once scrolled past its sub-tabs: filter, suggestions and axes.
const AROUND = 190;
const PLAYER_PICKER = 34;

const RACE_ICONS = {
  expansion: { terran: 'Command Center', zerg: 'Hatchery', protoss: 'Nexus' },
  gas: { terran: 'Refinery', zerg: 'Extractor', protoss: 'Assimilator' },
};

const pictureOf = (kind, name, race) => {
  if (RACE_ICONS[kind]) return getUnitIcon(RACE_ICONS[kind][String(race || '').toLowerCase()] || RACE_ICONS[kind].zerg);
  if (kind === 'upgrade' || kind === 'tech') return getUpgradeIcon(name);
  return getUnitIcon(name);
};

// In team games a player comes looking for their own timings; in 1v1 both sides matter.
const defaultPlayers = (players) => {
  const you = players.filter((p) => String(p.name || '').trim().endsWith(YOU_MARKER));
  if (players.length <= 2 || !you.length) return new Set(players.map((p) => p.player_id));
  return new Set(you.map((p) => p.player_id));
};

// stackLabels gives each label the first row where it clears the labels before it.
const stackLabels = (labels, width) => {
  const ends = [];
  return [...labels].sort((a, b) => a.x - b.x).map((l) => {
    let row = ends.findIndex((end) => end <= l.x - width / 2);
    if (row < 0) row = ends.length;
    ends[row] = l.x + width / 2 + 4;
    return { ...l, row };
  });
};

function useWidth() {
  const ref = useRef(null);
  const [width, setWidth] = useState(0);
  useLayoutEffect(() => {
    if (!ref.current) return undefined;
    const measure = (w) => setWidth(Math.max(MIN_W, Math.floor(w)));
    measure(ref.current.clientWidth);
    const ro = new ResizeObserver(([e]) => measure(e.contentRect.width));
    ro.observe(ref.current);
    return () => ro.disconnect();
  }, []);
  return [ref, width];
}

const useWindowHeight = () => {
  const [height, setHeight] = useState(() => window.innerHeight);
  useEffect(() => {
    const update = () => setHeight(window.innerHeight);
    window.addEventListener('resize', update);
    return () => window.removeEventListener('resize', update);
  }, []);
  return height;
};

const Zoom = () => (
  <svg className="timing-zoom" viewBox="0 0 16 16" aria-hidden="true">
    <circle cx="6.8" cy="6.8" r="4.6" />
    <path d="M10.3 10.3L14 14" />
  </svg>
);

// TimingExplorer is the Timings tab every game has: pick what to compare, as suggested groups or anything
// typed, and see when each player got it.
// onMoment, when the game can be replayed, opens where a player made something: { playerId, subject, second }.
export default function TimingExplorer({ game, players, playerColor, focus, mark, show, phase, onPhase, onMoment }) {
  const [plotRef, W] = useWidth();
  const windowHeight = useWindowHeight();
  const [expanded, setExpanded] = useState(() => new Set());
  const t = useT();
  const catalog = useMemo(() => timingCatalog(game), [game]);
  const [tokens, setTokens] = useState(() => {
    if (show && catalog.groups.some((g) => g.id === show)) return [`g:${show}`];
    const asked = focusTokens(focus, catalog.items);
    return asked.length ? asked : DEFAULT_TIMING_TOKENS.filter((tk) => catalog.groups.some((g) => `g:${g.id}` === tk));
  });
  const [shown, setShown] = useState(() => (show ? new Set((players || []).map((p) => p.player_id)) : defaultPlayers(players || [])));
  const [query, setQuery] = useState('');
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const [hover, setHover] = useState(null);
  const inputRef = useRef(null);

  const raceOf = (pid) => (players || []).find((p) => p.player_id === pid)?.race;
  const colorOf = (pid) => {
    const p = (players || []).find((g) => g.player_id === pid);
    return p && playerColor ? playerColor(p.color) : 'rgba(226,232,240,0.8)';
  };
  const nameOf = (name) => t.server(`server.name.${slugKey(name)}`, name);
  const labelOf = (token) => {
    if (token.startsWith('g:')) {
      const g = catalog.groups.find((x) => `g:${x.id}` === token);
      return g ? t(g.labelKey) : token;
    }
    const item = catalog.items.get(token.slice(2));
    return item ? nameOf(item.name) : token;
  };
  const tokenIcon = (token) => {
    const race = raceOf((players || []).find((p) => shown.has(p.player_id))?.player_id);
    const item = token.startsWith('g:')
      ? [...catalog.items.values()].filter((i) => tokenMatches(token, i)).sort((a, b) => a.first - b.first)[0]
      : catalog.items.get(token.slice(2));
    return item ? pictureOf(item.kind, item.name, race) : null;
  };
  const kindLabel = (token) => {
    if (token.startsWith('g:')) return t('timings.kind.group');
    return t(`timings.kind.${catalog.items.get(token.slice(2))?.kind || 'unit'}`);
  };

  const matches = useMemo(() => searchTokens(query, catalog, labelOf, tokens), [query, catalog, tokens]); // eslint-disable-line react-hooks/exhaustive-deps
  const add = (token) => {
    if (!tokens.includes(token)) setTokens([...tokens, token]);
    setQuery('');
    setActive(0);
    inputRef.current?.focus();
  };
  const remove = (token) => setTokens(tokens.filter((x) => x !== token));
  const onKeyDown = (e) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setOpen(true);
      setActive((a) => Math.min(a + 1, Math.max(0, matches.length - 1)));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActive((a) => Math.max(0, a - 1));
    } else if (e.key === 'Enter') {
      if (matches[active]) {
        e.preventDefault();
        add(matches[active].token);
      }
    } else if (e.key === 'Escape') {
      setQuery('');
      setOpen(false);
    } else if (e.key === 'Backspace' && !query && tokens.length) {
      remove(tokens[tokens.length - 1]);
    }
  };

  const timeline = (game?.production_timeline || []).map((p) => p.player_id);
  const order = [...new Set([...(players || []).map((p) => p.player_id), ...timeline])].filter((pid) => shown.has(pid));
  const windows = phaseWindows(game);
  const zoom = windows.length > 1 ? windows.find((w) => w.phase === phase) : null;
  const picked = catalog.points.filter((p) => tokens.some((tk) => tokenMatches(tk, catalog.items.get(p.key)))).filter(inPhase(game, zoom?.phase));
  const aim = focus?.aim != null && Number.isFinite(Number(focus.aim)) ? Number(focus.aim) : null;
  const last = Math.max(0, aim ?? 0, mark ?? 0, ...picked.filter((p) => shown.has(p.playerId)).map((p) => p.done));
  const duration = Number(game?.duration_seconds) || 0;
  const start = zoom ? zoom.from : 0;
  // A phase keeps the units started in it, so its end stretches to where the last of them finished.
  const end = zoom ? Math.max(start + 30, last, Number.isFinite(zoom.to) ? zoom.to : 0) : Math.max(180, Math.min(duration || Infinity, last * 1.06 + 30));
  const plotW = Math.max(1, W - SIDE * 2);
  const xAt = (sec) => SIDE + ((Math.min(end, Math.max(start, sec)) - start) / (end - start)) * plotW;
  const iconOf = (p, scale) => Math.round((p.kind === 'unit' ? UNIT_ICON : ICON) * scale);
  // Short builds would hide their start under the icon, so the lead keeps a minimum length to read as started.
  const startX = (p, scale) => (p.done > p.second ? Math.min(xAt(p.second), xAt(p.done) - iconOf(p, scale) / 2 - MIN_LEAD) : null);
  const spanOf = (p, scale) => {
    const half = iconOf(p, scale) / 2;
    return [p.done > p.second ? startX(p, scale) - 4 : xAt(p.done) - half, xAt(p.done) + half + (p.count > 1 && p.kind === 'unit' ? COUNT_W : 0)];
  };
  const isZerg = (pid) => String(raceOf(pid) || '').toLowerCase() === 'zerg';

  const firstItems = tokens.filter((tk) => tk.startsWith('i:')).slice(0, MAX_FIRST_ITEMS);
  const firsts = stackLabels(firstItems.flatMap((tk) => order.map((pid) => {
    const p = picked.filter((q) => q.playerId === pid && `i:${q.key}` === tk).sort((a, b) => a.done - b.done)[0];
    return p ? { p, x: xAt(p.done) } : null;
  }).filter(Boolean)), 42);
  const firstRows = firsts.length ? Math.max(...firsts.map((f) => f.row)) + 1 : 0;
  const top = HEAD + firstRows * FIRST_ROW;

  // Two players fit the window together, so their timings compare without scrolling.
  const around = AROUND + firstRows * FIRST_ROW + ((players || []).length > 2 ? PLAYER_PICKER : 0);
  const room = Math.max(MIN_ROOM, (windowHeight - around) / Math.min(2, order.length) - CAPTION - BLOCK_GAP);
  let y = top;
  const blocks = order.map((pid) => {
    const mine = picked.filter((p) => p.playerId === pid);
    const all = [...mine.filter((p) => p.kind !== 'unit'), ...hatchTogether(mine.filter((p) => p.kind === 'unit'), isZerg)];
    const laneHeight = (scale) => Math.max(0, ...all.map((p) => iconOf(p, scale))) + LANE_GAP;
    const fit = fitLanes(all, { spanOf, laneHeight, room });
    const squeezed = fit.scale < 1;
    const { scale, placed, lanes, leftover } = squeezed && expanded.has(pid) ? fitLanes(all, { spanOf, laneHeight, room: Infinity }) : fit;
    const lane = laneHeight(scale);
    const top = y;
    const yAt = (n) => top + CAPTION + n * lane + lane / 2;
    y = top + CAPTION + Math.max(1, lanes) * lane + BLOCK_GAP;
    return {
      pid, top, scale, squeezed,
      marks: placed.map((m) => ({ p: m.p, cy: yAt(m.lane) })),
      folds: foldMarks(leftover, xAt, FOLD_W).map((f) => ({ ...f, cy: yAt(lanes - 1) })),
    };
  });
  const toggleExpanded = (pid) => {
    const next = new Set(expanded);
    if (!next.delete(pid)) next.add(pid);
    setHover(null);
    setExpanded(next);
  };
  const H = Math.max(y - BLOCK_GAP, top + 40) + 6;
  const ticks = ticksBetween(start, end, plotW);
  const times = hoverTimes(hover?.p, xAt);
  const suggestions = catalog.groups.map((g) => `g:${g.id}`).filter((tk) => !tokens.includes(tk));
  const pointName = (p) => (p.kind === 'expansion' ? t('timings.expansionNumber', { n: p.order })
    : p.kind === 'gas' ? t('timings.gasNumber', { n: p.order })
      : p.kind === 'upgrade' && isLeveled(p.name) ? `${nameOf(p.name)} +${p.order}`
        : nameOf(p.name));
  const foldName = (f) => {
    const made = new Map();
    for (const p of f.points) made.set(pointName(p), (made.get(pointName(p)) || 0) + (p.count || 1));
    return [...made].map(([name, n]) => (n > 1 ? `${name} ×${n}` : name)).join(', ');
  };
  return (
    <div className="workflow-card timing-explorer">
      <div className="timing-explorer-bar">
        <div className="timing-filter" onClick={() => inputRef.current?.focus()} role="group" aria-label={t('timings.filter.aria')}>
          {tokens.map((tk) => {
            const icon = tokenIcon(tk);
            return (
              <span key={tk} className={`timing-token ${tk.startsWith('g:') ? 'timing-token-group' : ''}`}>
                {icon ? <img src={icon} alt="" /> : null}
                <span>{labelOf(tk)}</span>
                <button type="button" aria-label={t('timings.filter.remove', { name: labelOf(tk) })} onClick={(e) => { e.stopPropagation(); remove(tk); }}>×</button>
              </span>
            );
          })}
          <span className="timing-filter-input-wrap">
            <input
              ref={inputRef}
              value={query}
              placeholder={tokens.length ? t('timings.filter.more') : t('timings.filter.placeholder')}
              className={tokens.length ? 'is-hint' : ''}
              onChange={(e) => { setQuery(e.target.value); setOpen(true); setActive(0); }}
              onFocus={() => setOpen(true)}
              onBlur={() => setTimeout(() => setOpen(false), 120)}
              onKeyDown={onKeyDown}
              role="combobox"
              aria-expanded={open && matches.length > 0}
              aria-autocomplete="list"
            />
            {open && query.trim() ? (
              <ul className="timing-filter-menu" role="listbox">
                {matches.length ? matches.map((m, i) => {
                  const icon = tokenIcon(m.token);
                  return (
                    <li key={m.token} role="option" aria-selected={i === active} className={i === active ? 'is-active' : ''}
                      onMouseDown={(e) => { e.preventDefault(); add(m.token); }} onMouseEnter={() => setActive(i)}>
                      <span className="timing-filter-menu-icon">{icon ? <img src={icon} alt="" /> : null}</span>
                      <span className="timing-filter-menu-label">{m.label}</span>
                      <span className="timing-filter-menu-kind">{kindLabel(m.token)}</span>
                    </li>
                  );
                }) : <li className="timing-filter-menu-empty">{t('timings.filter.noMatch')}</li>}
              </ul>
            ) : null}
          </span>
        </div>
        <div className="timing-toolbar">
          <div className="timing-suggestions">
            {suggestions.map((tk) => {
              const icon = tokenIcon(tk);
              return (
                <button key={tk} type="button" className="timing-suggestion" onClick={() => add(tk)}>
                  <span className="timing-suggestion-plus">+</span>
                  {icon ? <img src={icon} alt="" /> : null}
                  {labelOf(tk)}
                </button>
              );
            })}
          </div>
          {windows.length > 1 ? (
            <div className="timing-phases" role="group">
              <span className="timing-zoom-label"><Zoom />{t('timings.zoom')}</span>
              {[null, ...windows].map((w) => {
                const active = (zoom || null) === w;
                return (
                  <button key={w?.phase || 'all'} type="button" className={`timing-phase ${active ? 'is-active' : ''}`} aria-pressed={active}
                    onClick={() => { setHover(null); onPhase?.(active || !w ? '' : w.phase); }}>
                    {w ? formatPhaseLabel(t, w.phase) : t('common.all')}
                  </button>
                );
              })}
            </div>
          ) : null}
        </div>
        {(players || []).length > 2 ? (
          <div className="timing-explorer-players">
            {(players || []).map((p) => (
              <label key={p.player_id} className="chart-overlay-toggle">
                <input type="checkbox" checked={shown.has(p.player_id)} onChange={() => {
                  const next = new Set(shown);
                  if (next.has(p.player_id)) next.delete(p.player_id);
                  else next.add(p.player_id);
                  setShown(next);
                }} />
                <span className="workflow-economy-focus-dot" style={{ background: colorOf(p.player_id) }} />
                {p.name}
              </label>
            ))}
          </div>
        ) : null}
      </div>

      {!tokens.length ? (
        <div className="chart-empty">{t('timings.filter.empty')}</div>
      ) : null}
      <div className="timing-explorer-plot" ref={plotRef}>
        {tokens.length && W ? (
          <>
            <div className="bst-gridlines">{ticks.map((s) => <i key={s} style={{ left: xAt(s) }} />)}<HoverLines times={times} /></div>
            <Axis className="is-top" ticks={ticks} x={xAt} times={times} />
            <svg className="timing-plot" width={W} height={H}>
              {windows.slice(1).filter((w) => w.from > start && w.from < end).map((w) => (
                <g key={`phase-${w.phase}`} pointerEvents="none">
                  <line x1={xAt(w.from)} y1={0} x2={xAt(w.from)} y2={H} stroke="rgba(255,255,255,0.28)" strokeWidth="1" />
                  <text x={xAt(w.from) + 6} y={11} className="timing-phase-label">{formatPhaseLabel(t, w.phase)}</text>
                </g>
              ))}
              {blocks.map((b, bi) => (
                <g key={`p-${b.pid}`}>
                  {bi > 0 ? <line x1={0} y1={b.top - BLOCK_GAP / 2} x2={W} y2={b.top - BLOCK_GAP / 2} stroke="rgba(255,255,255,0.1)" strokeWidth="1" /> : null}
                  {!b.marks.length ? (
                    <text x={18} y={b.top + CAPTION + 12} fill="rgba(255,255,255,0.35)" fontSize="12">{t('timings.filter.noneForPlayer')}</text>
                  ) : null}
                  {b.marks.map(({ p, cy }, i) => {
                    const sx = startX(p, b.scale);
                    const cx = xAt(p.done);
                    const size = iconOf(p, b.scale);
                    const half = size / 2;
                    const icon = pictureOf(p.kind, p.name, raceOf(b.pid));
                    const hovered = hover?.cx === cx && hover?.cy === cy;
                    const line = hovered ? colorOf(b.pid) : 'rgba(255,255,255,0.45)';
                    const [from, to] = spanOf(p, b.scale);
                    return (
                      <g key={`${p.key}-${i}`} className={`timing-point${onMoment ? ' is-openable' : ''}`} onMouseEnter={() => setHover({ p, name: pointName(p), cx, cy, half })} onMouseLeave={() => setHover(null)}
                        onClick={onMoment ? () => onMoment({ playerId: b.pid, subject: RACE_ICONS[p.kind]?.[String(raceOf(b.pid) || '').toLowerCase()] || p.name, second: p.done }) : undefined}>
                        <rect x={from} y={cy - half} width={to - from} height={size} fill="transparent" />
                        {sx != null ? (
                          <g>
                            <circle cx={sx} cy={cy} r="2.5" fill={line} />
                            <line x1={sx + 4} y1={cy} x2={cx - half} y2={cy} stroke={line} strokeWidth="1.5" strokeDasharray="1.5 3" />
                          </g>
                        ) : null}
                        {icon ? <image href={icon} x={cx - half} y={cy - half} width={size} height={size} />
                          : <circle cx={cx} cy={cy} r="5" fill="none" stroke={colorOf(b.pid)} strokeWidth="1.5" />}
                        {p.kind === 'unit' && p.count > 1 ? <text x={cx + half + 1} y={cy + 4} className="timing-count">{`×${p.count}`}</text> : null}
                        {p.kind === 'upgrade' && isLeveled(p.name) ? (
                          <g>
                            <rect x={cx + half - 9} y={cy + half - 10} width="17" height="12" rx="3" fill="#111114" stroke="rgba(255,255,255,0.35)" strokeWidth="0.8" />
                            <text x={cx + half - 0.5} y={cy + half - 0.8} textAnchor="middle" fill="#fff" fontSize="9.5" fontWeight="700">{`+${p.order}`}</text>
                          </g>
                        ) : null}
                      </g>
                    );
                  })}
                  {b.folds.map((f) => (
                    <g key={`fold-${f.x}`} className="timing-fold" onClick={() => toggleExpanded(b.pid)}
                      onMouseEnter={() => setHover({ p: f, name: foldName(f), cx: f.x, cy: f.cy, half: 8 })} onMouseLeave={() => setHover(null)}>
                      <rect x={f.x - 14} y={f.cy - 7.5} width={28} height={15} rx={7.5} />
                      <text x={f.x} y={f.cy + 3.8} textAnchor="middle">{`+${f.count}`}</text>
                    </g>
                  ))}
                </g>
              ))}
              {firsts.map((f) => (
                <g key={`first-${f.p.key}-${f.p.playerId}`} pointerEvents="none">
                  <line x1={f.x} y1={HEAD + f.row * FIRST_ROW + 12} x2={f.x} y2={H} stroke={colorOf(f.p.playerId)} strokeOpacity="0.55" strokeWidth="1" strokeDasharray="1 3" />
                  <circle cx={f.x - 16} cy={HEAD + f.row * FIRST_ROW + 4.5} r="3" fill={colorOf(f.p.playerId)} />
                  <text x={f.x - 10} y={HEAD + f.row * FIRST_ROW + 9} className="timing-first">{clock(f.p.done)}</text>
                </g>
              ))}
              {aim != null ? (
                <g>
                  <line x1={xAt(aim)} y1={0} x2={xAt(aim)} y2={H} stroke="var(--e-accent)" strokeWidth="1.5" strokeDasharray="3 4" />
                  <text x={xAt(aim) + 5} y={11} fill="var(--e-accent)" fontSize="12" fontWeight="600">{t('timings.aim', { time: clock(aim) })}</text>
                </g>
              ) : null}
              {mark != null ? (
                <g>
                  <line x1={xAt(mark)} y1={0} x2={xAt(mark)} y2={H} stroke="rgba(255,255,255,0.55)" strokeWidth="1" strokeDasharray="3 4" />
                  <text x={xAt(mark) + 5} y={11} fill="rgba(255,255,255,0.7)" fontSize="12">{clock(mark)}</text>
                </g>
              ) : null}
            </svg>
            {blocks.map((b) => (
              <div key={b.pid} className="timing-player" style={{ top: AXIS_H + b.top }}>
                <i style={{ background: colorOf(b.pid) }} />
                {(players || []).find((p) => p.player_id === b.pid)?.name}
                {b.squeezed ? (
                  <button type="button" aria-expanded={expanded.has(b.pid)} onClick={() => toggleExpanded(b.pid)}>
                    {t(expanded.has(b.pid) ? 'timings.collapse' : 'timings.expand')}
                    <svg viewBox="0 0 10 10" aria-hidden="true"><path d={expanded.has(b.pid) ? 'M2 6.5l3-3 3 3' : 'M2 3.5l3 3 3-3'} /></svg>
                  </button>
                ) : null}
              </div>
            ))}
            <Axis className="is-bottom" ticks={ticks} x={xAt} times={times} />
            {hover ? (
              <span className="timing-name" style={{ left: hover.cx, top: AXIS_H + hover.cy - hover.half - 4 }}>
                {onMoment && hover.p?.playerId != null ? <svg className="timing-open" viewBox="0 0 10 10" aria-hidden="true"><path d="M3 2l5 3-5 3z" /></svg> : null}
                {hover.name}
              </span>
            ) : null}
          </>
        ) : null}
      </div>
    </div>
  );
}

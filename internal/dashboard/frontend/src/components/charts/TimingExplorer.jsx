import React, { useMemo, useRef, useState } from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { getUnitIcon, getUpgradeIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { slugKey } from '../../lib/i18n';
import { DEFAULT_TIMING_TOKENS, focusTokens, isLeveled, searchTokens, timingCatalog, tokenMatches } from '../../lib/timingCatalog';

const YOU_MARKER = '🫵';
const W = 980;
const LEFT = 16;
const RIGHT = 16;
const TOP = 26;
const CAPTION = 22;
const LANE = 26;
const BLOCK_GAP = 10;
const ICON = 20;
const MIN_LEAD = 9;
const MAX_LANES = 10;
const FIRST_ROW = 14;
const MAX_FIRST_ITEMS = 4;
const AXIS = 26;

const clock = (v) => {
  const r = Math.max(0, Math.round(v));
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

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

// packLanes puts each [from, to] span in the first lane where it does not touch the one before it, up to
// MAX_LANES.
const packLanes = (spans) => {
  const ends = [];
  return spans.map(([from, to]) => {
    let lane = ends.findIndex((end) => end <= from);
    if (lane < 0) lane = ends.length < MAX_LANES ? ends.length : ends.indexOf(Math.min(...ends));
    ends[lane] = to + 2;
    return lane;
  });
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

// TimingExplorer is the Timings tab every game has: pick what to compare, as suggested groups or anything
// typed, and see when each player got it.
export default function TimingExplorer({ game, players, playerColor, focus, mark }) {
  const [tickRef, tickFont] = useTickFont(W);
  const t = useT();
  const catalog = useMemo(() => timingCatalog(game), [game]);
  const [tokens, setTokens] = useState(() => {
    const asked = focusTokens(focus, catalog.items);
    return asked.length ? asked : DEFAULT_TIMING_TOKENS.filter((tk) => catalog.groups.some((g) => `g:${g.id}` === tk));
  });
  const [shown, setShown] = useState(() => defaultPlayers(players || []));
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
  const picked = catalog.points.filter((p) => tokens.some((tk) => tokenMatches(tk, catalog.items.get(p.key))));
  const aim = focus?.aim != null && Number.isFinite(Number(focus.aim)) ? Number(focus.aim) : null;
  const last = Math.max(0, aim ?? 0, mark ?? 0, ...picked.filter((p) => shown.has(p.playerId)).map((p) => p.done));
  const duration = Number(game?.duration_seconds) || 0;
  const end = Math.max(180, Math.min(duration || Infinity, last * 1.06 + 30));
  const plotW = W - LEFT - RIGHT;
  const xAt = (sec) => LEFT + (Math.min(end, Math.max(0, sec)) / end) * plotW;
  // Short builds would hide their start under the icon, so the lead keeps a minimum length to read as started.
  const startX = (p) => (p.done > p.second ? Math.min(xAt(p.second), xAt(p.done) - ICON / 2 - MIN_LEAD) : null);

  const firstItems = tokens.filter((tk) => tk.startsWith('i:')).slice(0, MAX_FIRST_ITEMS);
  const firsts = stackLabels(firstItems.flatMap((tk) => order.map((pid) => {
    const p = picked.filter((q) => q.playerId === pid && `i:${q.key}` === tk).sort((a, b) => a.done - b.done)[0];
    return p ? { p, x: xAt(p.done) } : null;
  }).filter(Boolean)), 30);
  const firstRows = firsts.length ? Math.max(...firsts.map((f) => f.row)) + 1 : 0;
  const top = TOP + firstRows * FIRST_ROW;

  let y = top;
  const blocks = order.map((pid) => {
    const pts = picked.filter((p) => p.playerId === pid).sort((a, b) => a.done - b.done);
    const laneOf = packLanes(pts.map((p) => [p.done > p.second ? startX(p) - 4 : xAt(p.done) - ICON / 2, xAt(p.done) + ICON / 2]));
    const rows = Math.max(1, ...laneOf.map((l) => l + 1));
    const top = y;
    y += CAPTION + rows * LANE + BLOCK_GAP;
    return { pid, pts, laneOf, top, rows };
  });
  const plotBottom = Math.max(y - BLOCK_GAP, top + 40);
  const H = plotBottom + AXIS;
  const step = end > 900 ? 60 : 30;
  const ticks = [];
  for (let s = 0; s <= end; s += step) ticks.push(s);
  const suggestions = catalog.groups.map((g) => `g:${g.id}`).filter((tk) => !tokens.includes(tk));
  const nthOf = (p) => (p.kind === 'expansion' || p.kind === 'gas' || p.kind === 'upgrade' ? p.order
    : picked.filter((q) => q.playerId === p.playerId && q.key === p.key && q.second <= p.second).length);
  const pointName = (p) => (p.kind === 'expansion' ? t('timings.expansionNumber', { n: p.order })
    : p.kind === 'gas' ? t('timings.gasNumber', { n: p.order })
      : p.kind === 'upgrade' && isLeveled(p.name) ? `${nameOf(p.name)} +${p.order}`
        : nameOf(p.name));
  const playerName = (pid) => String((players || []).find((pl) => pl.player_id === pid)?.name || '').replace(YOU_MARKER, '').trim();
  const versus = (p) => order.filter((pid) => pid !== p.playerId).map((pid) => {
    const nth = nthOf(p);
    const same = picked.filter((q) => q.playerId === pid && q.key === p.key).sort((a, b) => a.second - b.second)
      .find((q, i) => (p.kind === 'expansion' || p.kind === 'gas' || p.kind === 'upgrade' ? q.order === p.order : i + 1 === nth));
    if (!same) return { pid, key: 'timings.tip.none', params: { name: playerName(pid) }, tone: 'first' };
    const d = p.done - same.done;
    if (Math.abs(d) < 3) return { pid, key: 'timings.tip.same', params: { name: playerName(pid) }, tone: 'same' };
    return { pid, key: d < 0 ? 'timings.tip.earlier' : 'timings.tip.later', params: { name: playerName(pid), time: clock(Math.abs(d)) }, tone: d < 0 ? 'first' : 'second' };
  });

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
        {suggestions.length ? (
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
        ) : null}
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
      ) : (
        <div className="workflow-timing-chart-wrap timing-explorer-plot">
          <svg ref={tickRef} className="workflow-timing-scatter" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMinYMin meet">
            {ticks.map((s) => (
              <g key={`tick-${s}`}>
                <line x1={xAt(s)} y1={top - 4} x2={xAt(s)} y2={plotBottom} stroke={s % (step * 2) ? 'rgba(255,255,255,0.035)' : 'rgba(255,255,255,0.07)'} strokeWidth="1" />
                <text x={xAt(s)} y={plotBottom + 16} textAnchor="middle" fill={s % (step * 2) ? 'rgba(255,255,255,0.4)' : 'rgba(255,255,255,0.6)'} fontSize={tickFont}>
                  {clock(s)}
                </text>
              </g>
            ))}

            {blocks.map((b, bi) => (
              <g key={`p-${b.pid}`}>
                {bi > 0 ? <line x1={LEFT} y1={b.top - BLOCK_GAP / 2} x2={W - RIGHT} y2={b.top - BLOCK_GAP / 2} stroke="rgba(255,255,255,0.1)" strokeWidth="1" /> : null}
                <circle cx={LEFT + 4} cy={b.top + 9} r="4" fill={colorOf(b.pid)} />
                <text x={LEFT + 14} y={b.top + 13} fill="rgba(255,255,255,0.85)" fontSize="11">
                  {(players || []).find((p) => p.player_id === b.pid)?.name}
                </text>
                {!b.pts.length ? (
                  <text x={LEFT + 14} y={b.top + CAPTION + LANE / 2 + 4} fill="rgba(255,255,255,0.35)" fontSize="11">{t('timings.filter.noneForPlayer')}</text>
                ) : null}
                {b.pts.map((p, i) => {
                  const sx = startX(p);
                  const cx = xAt(p.done);
                  const cy = b.top + CAPTION + b.laneOf[i] * LANE + LANE / 2;
                  const icon = pictureOf(p.kind, p.name, raceOf(b.pid));
                  const hovered = hover?.p === p;
                  return (
                    <g key={`${p.key}-${i}`} className="timing-point" onMouseEnter={() => setHover({ p, cx, cy })} onMouseLeave={() => setHover(null)}>
                      {sx != null ? (
                        <g>
                          <rect x={sx - 4} y={cy - ICON / 2} width={cx - sx + 4} height={ICON} fill="transparent" />
                          <circle cx={sx} cy={cy} r="3" fill="none" stroke={hovered ? colorOf(b.pid) : 'rgba(255,255,255,0.55)'} strokeWidth="1" />
                          <line x1={sx + 3.5} y1={cy} x2={cx - ICON / 2} y2={cy} stroke={hovered ? colorOf(b.pid) : 'rgba(255,255,255,0.32)'} strokeWidth="1" strokeDasharray="2 3" />
                        </g>
                      ) : null}
                      <circle cx={cx} cy={cy} r={ICON / 2 + 3} fill="transparent" />
                      {hovered ? <circle cx={cx} cy={cy} r={ICON / 2 + 4} fill="none" stroke={colorOf(b.pid)} strokeWidth="1.5" /> : null}
                      {icon ? <image href={icon} x={cx - ICON / 2} y={cy - ICON / 2} width={ICON} height={ICON} />
                        : <circle cx={cx} cy={cy} r="5" fill="none" stroke={colorOf(b.pid)} strokeWidth="1.5" />}
                      {p.kind === 'upgrade' && isLeveled(p.name) ? (
                        <g>
                          <rect x={cx + ICON / 2 - 9} y={cy + ICON / 2 - 8} width="15" height="11" rx="3" fill="#111114" stroke="rgba(255,255,255,0.35)" strokeWidth="0.8" />
                          <text x={cx + ICON / 2 - 1.5} y={cy + ICON / 2 + 0.5} textAnchor="middle" fill="#fff" fontSize="8.5" fontWeight="700">{`+${p.order}`}</text>
                        </g>
                      ) : null}
                    </g>
                  );
                })}
              </g>
            ))}

            {firsts.map((f) => (
              <g key={`first-${f.p.key}-${f.p.playerId}`} pointerEvents="none">
                <line x1={f.x} y1={TOP - 6 + (f.row + 1) * FIRST_ROW} x2={f.x} y2={plotBottom} stroke={colorOf(f.p.playerId)} strokeOpacity="0.55" strokeWidth="1" strokeDasharray="1 3" />
                <circle cx={f.x - 14} cy={TOP - 13.5 + (f.row + 1) * FIRST_ROW} r="2.5" fill={colorOf(f.p.playerId)} />
                <text x={f.x - 9} y={TOP - 10 + (f.row + 1) * FIRST_ROW} fill="rgba(255,255,255,0.85)" fontSize={tickFont} fontWeight="600">{clock(f.p.done)}</text>
              </g>
            ))}
            {aim != null ? (
              <g>
                <line x1={xAt(aim)} y1={TOP - 8} x2={xAt(aim)} y2={plotBottom} stroke="var(--e-accent)" strokeWidth="1.5" strokeDasharray="3 4" />
                <text x={xAt(aim) + 5} y={TOP - 10} fill="var(--e-accent)" fontSize="11" fontWeight="600">{t('timings.aim', { time: clock(aim) })}</text>
              </g>
            ) : null}
            {mark != null ? (
              <g>
                <line x1={xAt(mark)} y1={TOP - 8} x2={xAt(mark)} y2={plotBottom} stroke="rgba(255,255,255,0.55)" strokeWidth="1" strokeDasharray="3 4" />
                <text x={xAt(mark) + 5} y={TOP - 10} fill="rgba(255,255,255,0.7)" fontSize="11">{clock(mark)}</text>
              </g>
            ) : null}
            {hover ? <line x1={hover.cx} y1={TOP - 4} x2={hover.cx} y2={plotBottom} stroke={colorOf(hover.p.playerId)} strokeOpacity="0.45" strokeWidth="1" strokeDasharray="2 3" pointerEvents="none" /> : null}
          </svg>
          {hover ? (
            <div className={`timing-tip ${hover.cx > W * 0.7 ? 'is-left' : ''}`} style={{ left: `${(hover.cx / W) * 100}%`, top: `${(hover.cy / H) * 100}%` }}>
              <div className="timing-tip-head">
                {pictureOf(hover.p.kind, hover.p.name, raceOf(hover.p.playerId)) ? <img src={pictureOf(hover.p.kind, hover.p.name, raceOf(hover.p.playerId))} alt="" /> : null}
                <span className="timing-tip-name">{pointName(hover.p)}</span>
                {hover.p.kind === 'building' || hover.p.kind === 'unit' ? <span className="timing-tip-nth">#{nthOf(hover.p)}</span> : null}
              </div>
              <div className="timing-tip-time">{clock(hover.p.done)}</div>
              {hover.p.done > hover.p.second ? <div className="timing-tip-started">{t('timings.tip.started', { time: clock(hover.p.second) })}</div> : null}
              <div className="timing-tip-who"><span className="timing-tip-dot" style={{ background: colorOf(hover.p.playerId) }} />{playerName(hover.p.playerId)}</div>
              {versus(hover.p).map((v) => (
                <div key={v.pid} className={`timing-tip-vs is-${v.tone}`}>{t(v.key, v.params)}</div>
              ))}
            </div>
          ) : null}
        </div>
      )}
    </div>
  );
}

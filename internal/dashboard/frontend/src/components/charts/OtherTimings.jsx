import React, { useMemo, useState } from 'react';
import { getUnitIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';

const YOU_MARKER = '🫵';
const LANE_H = 46;
const fmt = (v) => {
  const r = Math.round(v);
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

const defaultPlayers = (players) => {
  const you = players.filter((p) => String(p.name || '').trim().endsWith(YOU_MARKER));
  if (players.length <= 2 || !you.length) return new Set(players.map((p) => p.player_id));
  return new Set(you.map((p) => p.player_id));
};

export default function OtherTimings({ timeline, durationSeconds, playerColor, gamePlayers, focus }) {
  const t = useT();
  const players = timeline || [];
  const [shown, setShown] = useState(() => defaultPlayers(players));
  const [picked, setPicked] = useState(() => new Set(String(focus?.units || '').split(',').map((s) => s.trim()).filter(Boolean)));
  const colorOf = (p) => {
    const gp = (gamePlayers || []).find((g) => g.player_id === p.player_id);
    return gp && playerColor ? playerColor(gp.color) : 'rgba(226,232,240,0.8)';
  };

  const types = useMemo(() => {
    const first = new Map();
    for (const p of players) {
      if (!shown.has(p.player_id)) continue;
      for (const e of p.events || []) {
        if (e.is_building && (!first.has(e.unit_type) || e.second < first.get(e.unit_type))) first.set(e.unit_type, e.second);
      }
    }
    return [...first].sort((a, b) => a[1] - b[1]).map(([name]) => name);
  }, [players, shown]);

  const lanes = players.filter((p) => shown.has(p.player_id)).map((p) => ({
    player: p,
    events: (p.events || []).filter((e) => e.is_building && picked.has(e.unit_type)),
  }));
  const aim = focus?.aim != null && Number.isFinite(Number(focus.aim)) ? Number(focus.aim) : null;
  const last = Math.max(aim || 0, ...lanes.flatMap((l) => l.events.map((e) => e.second)));
  const end = Math.min(Math.max(60, durationSeconds || 0), Math.max(120, last * 1.15));
  const pct = (sec) => `${(Math.min(end, sec) / end) * 100}%`;
  const ticks = [];
  const step = end > 900 ? 120 : 60;
  for (let s = 0; s <= end; s += step) ticks.push(s);
  const toggle = (set, setter, key) => {
    const next = new Set(set);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    setter(next);
  };

  return (
    <div className="workflow-card other-timings">
      <div className="other-timings-bar">
        <div className="other-timings-chips">
          {types.map((name) => (
            <button key={name} type="button" className={`other-timings-chip ${picked.has(name) ? 'is-active' : ''}`} onClick={() => toggle(picked, setPicked, name)}>
              <img src={getUnitIcon(name)} alt="" />
              {t.server(`server.name.${name.toLowerCase().replace(/[^a-z0-9]+/g, '_')}`, name)}
            </button>
          ))}
        </div>
        <div className="other-timings-players">
          {players.map((p) => (
            <label key={p.player_id} className="chart-overlay-toggle">
              <input type="checkbox" checked={shown.has(p.player_id)} onChange={() => toggle(shown, setShown, p.player_id)} />
              <span className="workflow-economy-focus-dot" style={{ background: colorOf(p) }} />
              {p.name}
            </label>
          ))}
        </div>
      </div>
      <div className="other-timings-plot">
        {aim != null && picked.size ? (
          <div className="other-timings-overlay">
            <div className="other-timings-aim" style={{ left: pct(aim) }}>
              <span>Aim {fmt(aim)}</span>
            </div>
          </div>
        ) : null}
        {lanes.map(({ player, events }) => (
          <div key={player.player_id} className="other-timings-lane" style={{ height: LANE_H }}>
            <span className="other-timings-name" style={{ color: colorOf(player) }}>{player.name}</span>
            <div className="other-timings-track">
              {events.map((e, i) => (
                <img
                  key={i}
                  src={getUnitIcon(e.unit_type)}
                  alt={e.unit_type}
                  title={`${e.unit_type} ${fmt(e.second)}`}
                  className="other-timings-icon"
                  style={{ left: pct(e.second), borderColor: colorOf(player) }}
                />
              ))}
            </div>
          </div>
        ))}
        <div className="other-timings-axis">
          {ticks.map((s) => <span key={s} style={{ left: pct(s) }}>{fmt(s)}</span>)}
        </div>
      </div>
    </div>
  );
}

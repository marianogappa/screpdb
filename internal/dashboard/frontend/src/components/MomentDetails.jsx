import React, { useEffect, useMemo, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { slugKey } from '../lib/i18n';
import { getResourceIcon, getUnitIcon } from '../lib/gameAssets';
import { momentQuery, momentSecondOf } from '../lib/momentQuery';
import { isFightEvent } from '../lib/hdClip';
import { teamsAt } from '../lib/teamsAt';

const SUPPLY_UNIT = { terran: 'Supply Depot', protoss: 'Pylon', zerg: 'Overlord' };
const RACE_WORKER = { terran: 'SCV', protoss: 'Probe', zerg: 'Drone' };
// Before this second a win chance mostly restates the openers, so it waits for a first fight.
const EARLY_SECOND = 600;
const CLOSE_CALL = 0.1;
// A lone big bank fills its side of the bar up to here, short of the middle, as there is nothing to compare.
const LONE_BANK_SHARE = 45;

const raceKey = (race) => String(race || '').toLowerCase();
const inside = (box, p) => Boolean(box) && p.x >= box.x && p.x <= box.x + box.w && p.y >= box.y && p.y <= box.y + box.h;

function Supply({ used, max, race, blocked, tip }) {
  const icon = getUnitIcon(SUPPLY_UNIT[raceKey(race)] || 'Supply Depot');
  return (
    <span className={`moment-supply${blocked ? ' moment-supply--blocked' : ''}`} data-tip={tip}>
      {icon ? <img src={icon} alt="" /> : null}
      <span>{Math.floor(used / 2)}/{Math.floor(max / 2)}</span>
    </span>
  );
}

function Units({ units }) {
  return (
    <>
      {units.map((u) => {
        const icon = getUnitIcon(u.unit);
        return (
          <span key={u.unit} className="moment-unit" data-tip={u.label}>
            {icon ? <img src={icon} alt={u.label} /> : u.label}
            {u.count > 1 ? <span className="moment-unit-count">×{u.count}</span> : null}
          </span>
        );
      })}
    </>
  );
}

// SplitBar shares one bar between the players by value, so the bigger share reads as the one ahead.
function SplitBar({ parts }) {
  const total = parts.reduce((sum, p) => sum + Math.max(0, p.value), 0);
  return (
    <span className="moment-split">
      {parts.map((p) => (
        <span
          key={p.id}
          className="moment-split-part"
          style={{ flexGrow: total > 0 ? Math.max(0, p.value) / total : 1, background: p.color }}
        />
      ))}
    </span>
  );
}

// ArmyBar shares one bar between the players by the value of their units, each share holding the units.
function ArmyBar({ parts }) {
  const total = parts.reduce((sum, p) => sum + Math.max(0, p.value), 0);
  return (
    <div className="moment-army">
      {parts.map((p) => (
        <div
          key={p.id}
          className="moment-army-part"
          style={{ '--player': p.color, flexGrow: total > 0 ? Math.max(0, p.value) / total : 1 }}
        >
          <Units units={p.units} />
        </div>
      ))}
    </div>
  );
}

// PlayersTable is the details of a game of more than two: each player's bank, workers and supply, a row
// each, the teams in force at the moment set apart.
function PlayersTable({ teams, byPlayer, byId, t }) {
  return (
    <div className="moment-table">
      {teams.map((team) => (
        <div key={team.join('-')} className="moment-table-team">
          {team.filter((id) => byPlayer.has(id)).map((id) => {
            const p = byPlayer.get(id);
            const race = raceKey(byId.get(id).race);
            const num = (value, digits) => <span className="moment-table-num" style={{ minWidth: `${digits}ch` }}>{value}</span>;
            const cell = (icon, value, extra = '', tip = '') => (
              <span className={`moment-table-cell${extra}`} data-tip={tip || undefined}>
                {icon ? <img src={icon} alt="" /> : null}
                {value}
              </span>
            );
            return (
              <div key={id} className="moment-table-row">
                <span className="moment-table-name" style={{ color: byId.get(id).css }}>{byId.get(id).name}</span>
                {cell(getResourceIcon('minerals', race), num(p.minerals, 5))}
                {cell(getResourceIcon('gas', race), num(p.gas, 5))}
                {cell(getUnitIcon(RACE_WORKER[race] || 'SCV'), num(p.workers ?? 0, 3))}
                {cell(getUnitIcon(SUPPLY_UNIT[race] || 'Supply Depot'), <>{num(Math.floor(p.supply_used / 2), 3)}/{num(Math.floor(p.supply_max / 2), 3)}</>, p.blocked ? ' moment-supply--blocked' : '', p.blocked ? t('details.blocked') : '')}
              </div>
            );
          })}
        </div>
      ))}
    </div>
  );
}

// BankBar is one resource's bar: each player whose bank of it is too big gets a share showing the amount,
// grown against the other's when both are, reaching toward the middle when only one is.
function BankBar({ resource, rows }) {
  const amount = (p) => (resource === 'gas' ? p.gas : p.minerals);
  const over = (p) => p[`${resource}_over`];
  const both = rows.filter(over).length > 1;
  return (
    <div className={`moment-bank moment-bank--${resource} moment-bank--duel`}>
      {rows.map((p) => {
        if (!over(p)) return <span key={p.player_id} className="moment-bank-gap" />;
        const style = both ? { flexGrow: amount(p) } : { flexBasis: `${LONE_BANK_SHARE}%` };
        return (
          <span key={p.player_id} className="moment-bank-part" style={style}>
            <img src={getResourceIcon(resource, p.race)} alt="" />
            {amount(p)}
          </span>
        );
      })}
    </div>
  );
}

// MomentDetails is what the players have while the screen plays: supply, the chance to win a 1v1 once it
// says something, the armies, banks grown too big, and what each side has lost in the fight so far. It
// follows second, the second the loop is at, or shows the event's own moment while there is no loop.
export default function MomentDetails({ replayId, event, events, second, cameras, span, players, alliances, mapWidth, mapHeight }) {
  const t = useT();
  let query = event ? momentQuery(event, Number(mapWidth) || 0, Number(mapHeight) || 0) : '';
  if (span) query = new URLSearchParams({ from: String(span.from), to: String(span.to) }).toString();
  const [data, setData] = useState(null);
  useEffect(() => {
    if (!query) return undefined;
    let cancelled = false;
    fetch(`/api/custom/games/${encodeURIComponent(replayId)}/moment?${query}`)
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => { if (!cancelled) setData(d ? { query, ...d } : null); })
      .catch(() => {});
    return () => { cancelled = true; };
  }, [replayId, query]);
  // While free play moves on to the next stretch, the stretch before still answers until the next one arrives.
  const stillCovers = span && Number.isFinite(second) && (data?.seconds || []).some((s) => s.second === second);
  const current = data?.query === query || stillCovers ? data : null;
  const seconds = current?.seconds || [];
  const first = seconds[0]?.second ?? 0;
  const last = seconds[seconds.length - 1]?.second ?? 0;
  const at = Number.isFinite(second) && second >= first && second <= last ? second : (span ? span.from : momentSecondOf(event));
  const now = seconds.find((s) => s.second === Math.min(last, Math.max(first, at)));
  const byId = useMemo(() => new Map((players || []).map((p) => [p.player_id, p])), [players]);
  const losses = useMemo(() => {
    const out = new Map();
    for (const d of current?.deaths || []) {
      if (d.second > at || !byId.has(d.player_id) || !inside(cameras?.get(d.second) || (cameras ? null : event?.engine?.region), d)) continue;
      const l = out.get(d.player_id) || { value: 0, units: new Map() };
      l.value += d.value;
      l.units.set(d.unit, (l.units.get(d.unit) || 0) + 1);
      out.set(d.player_id, l);
    }
    return out;
  }, [current, at, byId, cameras, event]);
  const rows = (now?.players || [])
    .filter((p) => byId.has(p.player_id))
    .map((p) => ({ ...p, race: byId.get(p.player_id).race }));
  if (!rows.length) return null;
  const duel = rows.length === 2;
  if (!duel) {
    const byPlayer = new Map(rows.map((p) => [p.player_id, p]));
    return <PlayersTable teams={teamsAt(alliances, at, players)} byPlayer={byPlayer} byId={byId} t={t} />;
  }
  const color = (id) => byId.get(id).css;
  const named = (units) => (units || []).map((u) => ({ ...u, label: t.server(`server.name.${slugKey(u.unit)}`, u.unit) }));
  const lossUnits = (id) => named([...(losses.get(id)?.units || [])]
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .map(([unit, count]) => ({ unit, count })));
  const lost = rows.filter((p) => losses.get(p.player_id)?.value > 0);
  const fought = (events || []).some((e) => isFightEvent(e) && Number(e.second) <= at);
  const showWin = now?.win != null && Math.abs(now.win - 0.5) >= CLOSE_CALL && (at >= EARLY_SECOND || fought);
  const banks = ['minerals', 'gas'].filter((r) => rows.some((p) => p[`${r}_over`]));
  return (
    <div className="moment moment--duel">
      <div className="moment-players">
        {rows.map((p) => {
          const worker = getUnitIcon(RACE_WORKER[raceKey(p.race)] || '');
          return (
            <div key={p.player_id} className="moment-player">
              <span className="moment-player-name" style={{ color: color(p.player_id) }}>
                {worker ? <img className="moment-race" src={worker} alt="" /> : null}
                <span className="moment-player-label">{byId.get(p.player_id).name}</span>
              </span>
              <Supply
                used={p.supply_used}
                max={p.supply_max}
                race={p.race}
                blocked={p.blocked}
                tip={`${t('details.supply')} ${Math.floor(p.supply_used / 2)}/${Math.floor(p.supply_max / 2)}${p.blocked ? ` · ${t('details.blocked')}` : ''}`}
              />
            </div>
          );
        })}
      </div>
      {showWin ? (
        <section className="moment-section">
          <h4 className="moment-heading">{t('details.winChance')}</h4>
          <SplitBar parts={[{ id: rows[0].player_id, value: now.win, color: color(rows[0].player_id) }, { id: rows[1].player_id, value: 1 - now.win, color: color(rows[1].player_id) }]} />
        </section>
      ) : null}
      {!lost.length && rows.some((p) => p.army?.length) ? (
        <section className="moment-section">
          <h4 className="moment-heading">{t('details.army')}</h4>
          <ArmyBar parts={rows.map((p) => ({ id: p.player_id, value: p.army_value, color: color(p.player_id), units: named(p.army) }))} />
        </section>
      ) : null}
      {banks.length ? (
        <section className="moment-section">
          <h4 className="moment-heading">{t('details.unspent')}</h4>
          {banks.map((r) => <BankBar key={r} resource={r} rows={rows} />)}
        </section>
      ) : null}
      {lost.length ? (
        <section className="moment-section">
          <h4 className="moment-heading">{t('details.lost')}</h4>
          <ArmyBar parts={rows.map((p) => ({ id: p.player_id, value: losses.get(p.player_id)?.value || 0, color: color(p.player_id), units: lossUnits(p.player_id) }))} />
        </section>
      ) : null}
    </div>
  );
}

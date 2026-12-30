import React, { useEffect, useMemo, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { slugKey } from '../lib/i18n';
import { getResourceIcon, getUnitIcon } from '../lib/gameAssets';
import { momentQuery, momentSecondOf } from '../lib/momentQuery';
import { teamsAt } from '../lib/teamsAt';
import { supplyClass } from '../lib/supply';

const SUPPLY_UNIT = { terran: 'Supply Depot', protoss: 'Pylon', zerg: 'Overlord' };
const RACE_WORKER = { terran: 'SCV', protoss: 'Probe', zerg: 'Drone' };
// Before this second a win chance mostly restates the openers, so it waits for a first fight.
// A lone big bank fills its side of the bar up to here, short of the middle, as there is nothing to compare.
const LONE_BANK_SHARE = 45;

const raceKey = (race) => String(race || '').toLowerCase();
const inside = (box, p) => Boolean(box) && p.x >= box.x && p.x <= box.x + box.w && p.y >= box.y && p.y <= box.y + box.h;

const ApmLabel = () => (
  <svg className="moment-apm-label" viewBox="0 0 28 12" role="img" aria-label="APM">
    <path d="M1.5 11L5 1.5 8.5 11M2.8 7.6h4.4M11.5 11V1.5H15a2.8 2.8 0 0 1 0 5.6h-3.5M20 11V1.5l3.3 5.7 3.3-5.7V11" />
  </svg>
);

// Stock is what the game's top bar shows a player has: minerals, gas and supply, then workers and APM, on a
// line of their own when the panel is narrow. The numbers have fixed widths so they do not shift as they count.
function Stock({ p, tip }) {
  const race = raceKey(p.race);
  const supply = getUnitIcon(SUPPLY_UNIT[race] || 'Supply Depot');
  const num = (value, digits) => <span className="moment-stock-num" style={{ minWidth: `${digits}ch` }}>{value}</span>;
  return (
    <span className="moment-stock">
      <span className="moment-stock-line">
        <span className="moment-stock-item"><img src={getResourceIcon('minerals', race)} alt="" />{num(p.minerals ?? 0, 4)}</span>
        <span className="moment-stock-item"><img src={getResourceIcon('gas', race)} alt="" />{num(p.gas ?? 0, 4)}</span>
        <span className={`moment-stock-item moment-supply${supplyClass(p)}`} data-tip={tip}>
          {supply ? <img src={supply} alt="" /> : null}
          {num(`${Math.floor(p.supply_used / 2)}/${Math.floor(p.supply_max / 2)}`, 7)}
        </span>
      </span>
      <span className="moment-stock-line">
        <span className="moment-stock-item"><img src={getUnitIcon(RACE_WORKER[race] || 'SCV')} alt="" />{num(p.workers ?? 0, 2)}</span>
        {p.apm == null ? null : <span className="moment-stock-item"><ApmLabel />{num(p.apm, 3)}</span>}
      </span>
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
                {cell(getUnitIcon(SUPPLY_UNIT[race] || 'Supply Depot'), <>{num(Math.floor(p.supply_used / 2), 3)}/{num(Math.floor(p.supply_max / 2), 3)}</>, supplyClass(p), p.blocked ? t('details.blocked') : '')}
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
// With onFog, each name toggles that player's fog of war in the viewer; fogIds are the players whose fog shows.
export default function MomentDetails({ replayId, event, second, cameras, span, players, alliances, mapWidth, mapHeight, fogIds = null, onFog = null }) {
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
  const banks = ['minerals', 'gas'].filter((r) => rows.some((p) => p[`${r}_over`]));
  return (
    <div className="moment moment--duel">
      <div className="moment-players">
        {rows.map((p) => {
          const worker = getUnitIcon(RACE_WORKER[raceKey(p.race)] || '');
          return (
            <div key={p.player_id} className="moment-player">
              {onFog ? (
                <button
                  type="button"
                  className="moment-player-name moment-player-fog"
                  style={{ color: color(p.player_id) }}
                  aria-pressed={Boolean(fogIds?.includes(p.player_id))}
                  data-tip={t('viewer.fogTip')}
                  onClick={() => onFog(p.player_id)}
                >
                  {worker ? <img className="moment-race" src={worker} alt="" /> : null}
                  <span className="moment-player-label">{byId.get(p.player_id).name}</span>
                </button>
              ) : (
                <span className="moment-player-name" style={{ color: color(p.player_id) }}>
                  {worker ? <img className="moment-race" src={worker} alt="" /> : null}
                  <span className="moment-player-label">{byId.get(p.player_id).name}</span>
                </span>
              )}
              <Stock p={p} tip={`${t('details.supply')} ${Math.floor(p.supply_used / 2)}/${Math.floor(p.supply_max / 2)}${p.blocked ? ` · ${t('details.blocked')}` : ''}`} />
            </div>
          );
        })}
      </div>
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

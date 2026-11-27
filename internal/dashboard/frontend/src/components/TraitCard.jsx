import React from 'react';
import { useT } from '../lib/i18nContext';

const TIERS = ['beginner', 'intermediate', 'advanced', 'pro'];
const LEARN_HOTKEYS = 'https://classic.battle.net/scc/GS/control.shtml#control';
const HOTKEY_CARDS = new Set(['hotkeys', 'army_hotkeys', 'production_hotkeys']);
const EMOJI = {
  idle6: '💰', idle10: '💰', bank8: '💰',
  hotkeys: '⌨️', army_hotkeys: '⌨️', production_hotkeys: '⌨️', production_idle: '🏭', unused_production_keys: '💤',
};
const HABITS = { army_hotkeys: ['none', 'few_groups', 'low'], production_hotkeys: ['none', 'low'] };
const NO_LADDER = new Set(['unused_production_keys']);

const habitOf = (c) => (HABITS[c.key]?.includes(c.habit) ? c.habit : 'low');

const copyKey = (c, part) => {
  const base = `insights.trait.${c.key}.${part}`;
  if (!HABITS[c.key]) return base;
  if (c.fundamental && c.habit === 'none') {
    return part === 'body' && c.key === 'production_hotkeys' && c.race === 'Z' ? `${base}.fundamental_zerg` : `${base}.fundamental`;
  }
  const habit = habitOf(c);
  if (part === 'body' && c.key === 'production_hotkeys' && habit === 'none' && c.race === 'Z') return `${base}.none_zerg`;
  return `${base}.${habit}`;
};

export const traitValue = (value, unit, t) => {
  const n = Number(value);
  if (value == null || !Number.isFinite(n)) return '?';
  if (unit === '%') return `${Math.round(n * 100)}%`;
  if (unit === 's') return t('insights.trait.unit.income', { count: Math.round(n) });
  if (unit === '/min') return t('insights.trait.unit.perMinute', { value: n.toFixed(1) });
  return `${Math.round(n)}`;
};

const pctOf = (lvl, lo = 0) => ((Math.max(lo, Math.min(11, lvl)) - lo + 0.5) / (12 - lo)) * 100;

function Marker({ pct, side, label }) {
  const anchor = pct <= 50 ? { left: `calc(${pct}% - 6px)` } : { right: `calc(${100 - pct}% - 6px)` };
  return (
    <div className={`spike-marker spike-marker--${side}`}>
      <span className="spike-marker-arrow" style={{ left: `${pct}%` }} />
      <span className={`spike-marker-label ${pct <= 50 ? '' : 'spike-marker-label--end'}`} style={anchor}>{label}</span>
    </div>
  );
}

function Ladder({ c }) {
  const t = useT();
  const lo = Math.max(-3, Math.min(0, Math.floor(Number(c.you_level) || 0)));
  const skill = pctOf(c.level, lo);
  const tier = TIERS[Math.min(3, Math.floor(Math.max(0, c.level) / 3))];
  return (
    <div className="spike-ladder">
      <Marker pct={pctOf(c.you_level, lo)} side="top" label={t('insights.trait.currently', { value: traitValue(c.you, c.unit, t) })} />
      <div className="spike-ladder-track" style={lo < 0 ? { gridTemplateColumns: `${-lo / 3}fr repeat(4, 1fr)` } : undefined}>
        {lo < 0 && <div className="spike-ladder-cell spike-ladder-cell--below" />}
        <div className="spike-ladder-fill" style={{ width: `${skill}%` }}>
          <span className="spike-ladder-you" title={t('insights.trait.yourSkill', { level: t(`skill.tier.${tier}`) })}>🫵</span>
        </div>
        {TIERS.map((level) => (
          <div key={level} className="spike-ladder-cell">{t(`skill.tier.${level}`)}</div>
        ))}
      </div>
      <Marker pct={skill} side="bottom" label={t('insights.trait.aim', { value: traitValue(c.aim, c.unit, t) })} />
    </div>
  );
}

const DAY = 24 * 60 * 60 * 1000;

export const exampleHref = (ex) => {
  const tab = String(ex.tab || '').split('|')[0];
  const at = String(ex.tab || '').split('|').find((kv) => kv.startsWith('at='))?.slice(3);
  return `/?view=game&replay=${encodeURIComponent(ex.replay_id)}&gameTab=${encodeURIComponent(tab)}&focus=${encodeURIComponent(ex.tab)}${at ? `&mark=${at}` : ''}`;
};

export default function TraitCard({ insight }) {
  const t = useT();
  const c = insight.params || {};
  const examples = Array.isArray(insight.examples) ? insight.examples : [];
  const params = { buildings: t(`insights.trait.buildings.${c.race}`), count: c.count, games: c.games };
  const weeks = Math.max(1, Math.round((Date.parse(c.last_date) - Date.parse(c.first_date)) / (7 * DAY)));
  return (
    <div className="insight-card insight-card--bank spike-card">
      <span className="insight-card-emoji" aria-hidden="true">{EMOJI[c.key] || '💡'}</span>
      <div className="insight-card-main">
        <div className="insight-card-title">{t(copyKey(c, 'title'), params)}</div>
        <div className="insight-card-body">
          {c.format && c.format !== '1v1' ? `${t('insights.trait.inFormat', { format: t(`insights.trait.format.${c.format}`) })} ` : ''}
          {t(copyKey(c, 'body'), params)}
          {HOTKEY_CARDS.has(c.key) ? <>{' '}<a className="insight-learn" href={LEARN_HOTKEYS} target="_blank" rel="noreferrer">{t('insights.learn.battlenet')} <span aria-hidden="true">↗</span></a></> : null}
        </div>
        {!c.fundamental && c.habit !== 'none' && !NO_LADDER.has(c.key) && <Ladder c={c} />}
        {examples.length > 0 ? (
          <div className="insight-card-examples">
            <span className="insight-card-examples-label">{t('insights.examples')}</span>
            {examples.map((ex) => (
              <a key={ex.replay_id} className="insight-example" href={exampleHref(ex)} target="_blank" rel="noreferrer">
                <span>{ex.won ? '✅' : '❌'}</span>
                <span className="insight-example-opp">{ex.opponent}</span>
                <span className="insight-example-map">{ex.map}</span>
                <span className="insight-example-out" aria-hidden="true">↗</span>
              </a>
            ))}
          </div>
        ) : null}
        {c.first_date ? (
          <div className="insight-card-foot">{t.plural('insights.trait.basedOn', c.games, { span: t.plural('insights.span.weeks', weeks) })}</div>
        ) : null}
      </div>
    </div>
  );
}

import React, { useEffect, useMemo, useRef, useState } from 'react';
import { getResourceIcon, getUnitIcon, getUpgradeIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { FOE, NAMED_MISS_SECONDS, VERDICT, YOU, buildSteps, clump, elasticScale, foeTimings, packRows, unitName, variation } from '../../lib/boStory';
import Eyes from '../charts/Eyes';
import { Axis, HoverLines, hoverTimes } from '../charts/TimeAxis';
import BuildMap from './BuildMap';

const LAST_SECOND = 600;

const iconOf = (item, color) => (item.kind === 'research' ? getUpgradeIcon(item.subject) : getUnitIcon(item.subject || item.name, { color }));
const unitIcon = (name, color) => getUnitIcon(name, { color });
const signed = (n) => `${n > 0 ? '+' : '−'}${Math.abs(Math.round(n))}s`;

const BADGES = {
  lost: <path className="is-red" d="M3 3l8 8M11 3l-8 8" />,
  supply: <><circle className="is-red" cx="7" cy="7" r="4.6" /><path className="is-red" d="M3.8 3.8l6.4 6.4" /></>,
  workers: <path className="is-red" d="M7 2.5v9M3.5 8L7 11.5 10.5 8" />,
  mined: <path className="is-red" d="M7 2.5v9M3.5 8L7 11.5 10.5 8" />,
  steal: <path className="is-red" d="M3 3l8 8M11 3l-8 8" />,
  attacked: <path className="is-red" d="M3 3l8 8M11 3l-8 8" />,
  extra: <path className="is-light" d="M7 2.5v9M2.5 7h9" />,
  building: <><circle className="is-light" cx="7" cy="7" r="4.6" /><path className="is-light" d="M7 4v3l2 1.5" /></>,
  busy: <><circle className="is-light" cx="7" cy="7" r="4.6" /><path className="is-light" d="M7 4v3l2 1.5" /></>,
  saw: <Eyes x={7} y={7} />,
};
const WORKER_OF = { terran: 'SCV', protoss: 'Probe', zerg: 'Drone' };
const GAS_OF = { terran: 'Refinery', protoss: 'Assimilator', zerg: 'Extractor' };
const HALL_OF = { terran: 'Command Center', protoss: 'Nexus', zerg: 'Hatchery' };

function Pic({ name, src, color, research, badge }) {
  return (
    <span className="bst-unit">
      <img src={src || (research ? getUpgradeIcon(name) : unitIcon(name, color))} alt={name} />
      {badge ? <svg className={`bst-badge${badge === 'saw' ? ' is-eyes' : ''}`} viewBox={badge === 'saw' ? '-4 -1 22 16' : '0 0 14 14'} aria-hidden="true">{BADGES[badge]}</svg> : null}
    </span>
  );
}

function ReasonPic({ kind, name, race }) {
  if (kind === 'minerals') return <Pic name="" src={getResourceIcon('minerals')} />;
  if (kind === 'gasShort') return <Pic name="" src={getResourceIcon('gas', race)} badge="supply" />;
  const key = String(race || '').toLowerCase();
  const subject = { workers: WORKER_OF[key], mined: WORKER_OF[key], steal: GAS_OF[key], attacked: HALL_OF[key] }[kind] || name;
  return <Pic name={subject} color={{ saw: undefined, rush: FOE }[kind] ?? YOU} badge={kind} />;
}

const RUSH_LABEL = {
  zergling_rush: 'events.zerglingRush', bunker_rush: 'events.bunkerRush', cannon_rush: 'events.cannonRush',
  proxy_gate: 'events.proxyGateway', proxy_rax: 'events.proxyBarracks', proxy_factory: 'events.proxyFactory', proxy_starport: 'events.proxyStarport',
};
const reasonWord = (t, e) => (e.kind === 'rush' ? t(RUSH_LABEL[e.word] || 'events.rush') : t(`chart.bo.why.${e.word || e.kind}`));

const tens = (n) => Math.round(n / 10) * 10;
const SPAN_TEXT = {
  minerals: (t, n) => t(n.gas ? 'chart.bo.why.unspentBoth' : 'chart.bo.why.unspent', { minerals: tens(n.size), gas: tens(n.gas) }),
  workers: (t, n) => t('chart.bo.why.workers', { n: Math.round(n.size) }),
  mined: (t) => t('chart.bo.why.mined'),
  gasShort: (t, n) => t('chart.bo.why.gasShort', { seconds: Math.round(n.size) }),
  steal: (t) => t('chart.bo.why.steal'),
  attacked: (t) => t('chart.bo.why.attacked'),
  building: (t, n) => t('chart.bo.why.building', { name: unitName(t, n.name) }),
  busy: (t, n) => t('chart.bo.why.busy', { name: unitName(t, n.name) }),
};

function useWidth() {
  const ref = useRef(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const ro = new ResizeObserver(([e]) => setWidth(Math.floor(e.contentRect.width)));
    ro.observe(ref.current);
    return () => ro.disconnect();
  }, []);
  return [ref, width];
}

function Variation({ variation: v }) {
  const t = useT();
  if (!v?.extras.length) return null;
  return (
    <p className="bst-sub">
      <em>{t('chart.bo.variation')}</em>
      {v.extras.map((e) => <span key={e.name}><b>{e.count > 0 ? '+' : '−'}{Math.abs(e.count)}</b><img src={unitIcon(e.name, YOU)} alt={unitName(t, e.name)} title={unitName(t, e.name)} /></span>)}
      {t('chart.bo.variation.before')} <img src={iconOf(v.before, YOU)} alt={v.before.name} title={v.before.name} />
    </p>
  );
}

const DISC_HALF = 16;
const STEP_H = 46;
const EXTRA_H = 25;
const REASON_H = 36;
const LABEL_ROOM = 225;

const Count = ({ n }) => (n > 1 ? <b className="bst-count">×{n}</b> : null);

const OpenGlyph = () => <svg className="bst-open" viewBox="0 0 10 10" aria-hidden="true"><path d="M3 2l5 3-5 3z" /></svg>;

function Made({ x, item, tip, onHover, onOpen, children }) {
  const from = x(item.second);
  const to = x(item.done);
  const show = () => onHover(item);
  const hide = () => onHover(null);
  const open = onOpen ? () => onOpen(item) : undefined;
  return (
    <>
      {to > from + 2 ? <><span className="bst-start" style={{ left: from }} /><span className="bst-build" style={{ left: from, width: to - from }} /></> : null}
      <span className={`bst-mark${open ? ' is-openable' : ''}`} style={{ left: to }} tabIndex={0} role={open ? 'link' : undefined} onClick={open}
        onKeyDown={open ? (e) => { if (e.key === 'Enter') open(); } : undefined} onMouseEnter={show} onMouseLeave={hide} onFocus={show} onBlur={hide}>
        {open ? <OpenGlyph /> : null}
        {children}
        {tip ? <span className="bst-tip">{tip}</span> : null}
      </span>
    </>
  );
}

function Why({ step, race, open, onToggle }) {
  const { why, off } = step;
  if (!why) return <span className="bst-why"><b>{signed(off)}</b></span>;
  return (
    <button type="button" className={`bst-why${open ? ' is-open' : ''}`} aria-expanded={open} aria-label={`Why ${step.name} is ${signed(off)}`} onClick={onToggle}>
      <ReasonPic kind={why.kind} name={why.unit} race={race} />
      <b>{signed(off)}</b>
      <svg className="bst-chevron" viewBox="0 0 10 10" aria-hidden="true"><path d="M2 3.5l3 3 3-3" /></svg>
    </button>
  );
}

const reasonSpan = (x) => (e) => {
  if (!e.units) return [x(e.second), x(e.end) + 190];
  const text = e.units.reduce((w, u) => w + (u.count > 1 ? 50 : 30), 0) + 34;
  return [Math.min(x(e.second), x(e.done) - 13), x(e.done) - 13 + text];
};

function Reasons({ events, x, top, race, onHover }) {
  const t = useT();
  return events.map((e, i) => {
    const style = { top: top + e.row * REASON_H };
    if (!e.units) {
      const right = Math.max(x(e.end), x(e.second) + 6);
      return (
        <div key={i} className="bst-line is-reason" style={style}>
          <span className="bst-span" style={{ left: x(e.second), width: right - x(e.second) }} onMouseEnter={() => onHover({ second: e.second, done: e.end })} onMouseLeave={() => onHover(null)} />
          <span className="bst-span-text" style={{ left: right + 8 }}><ReasonPic kind={e.kind} name={e.name} race={race} />{SPAN_TEXT[e.kind](t, e)}</span>
        </div>
      );
    }
    return (
      <div key={i} className="bst-line is-reason" style={style}>
        <Made x={x} item={e} tip={e.units.map((u) => unitName(t, u.name)).join(', ')} onHover={onHover}>
          {e.units.map((u) => <React.Fragment key={u.name}><ReasonPic kind={e.kind} name={u.name} /><Count n={u.count} /></React.Fragment>)}
          <span className="bst-word">{reasonWord(t, e)}</span>
        </Made>
      </div>
    );
  });
}

function Step({ step, race, x, top, linked, open, onToggle, onHover, onOpen }) {
  const { band } = step;
  const at = x(step.done);
  const lo = band && x(band.lo + step.build);
  const hi = band && x(band.hi + step.build);
  return (
    <div className={`bst-line bst-step${linked ? ' is-linked' : ''}`} style={{ top, '--c': VERDICT[step.verdict] }}>
      {band ? (
        <>
          <span className="bst-range" style={{ left: lo, width: Math.max(6, hi - lo) }} />
          <span className="bst-median" style={{ left: x(band.mid + step.build) }} />
        </>
      ) : null}
      <span className="bst-pin" style={{ left: at }} />
      <Made x={x} item={step} onHover={onHover} onOpen={onOpen}>
        <span className="bst-disc"><img src={iconOf(step, YOU)} alt={step.name} /></span>
      </Made>
      <span className="bst-label" style={{ left: at + DISC_HALF + 8 }}>
        <span className="bst-name">{step.name}</span>
        {Math.abs(step.off) >= NAMED_MISS_SECONDS ? <Why step={step} race={race} open={open} onToggle={onToggle} /> : null}
      </span>
    </div>
  );
}

const rowsOf = (items) => Math.max(0, ...items.map((m) => m.row + 1));

function Timeline({ you, foe, minor, name, race, foeName, onOpenYou, onOpenFoe }) {
  const t = useT();
  const [ref, width] = useWidth();
  const [open, setOpen] = useState(() => new Set());
  const [hover, setHover] = useState(null);
  const toggle = (id) => setOpen((was) => {
    const next = new Set(was);
    if (!next.delete(id)) next.add(id);
    return next;
  });
  const withDone = (s) => ({ ...s, done: s.second + s.build });
  const mine = you.filter((s) => s.second <= LAST_SECOND).map(withDone).sort((a, b) => a.second - b.second);
  const theirs = foe.filter((s) => mine.some((m) => m.id === s.answers)).map(withDone);
  const end = Math.max(300, ...mine.flatMap((s) => [s.done, s.band ? s.band.hi + s.build : 0]), ...theirs.map((s) => s.done)) + 5;
  const ticks = [];
  for (let s = 60; s < end; s += 60) ticks.push(s);
  const x = useMemo(() => elasticScale([
    { seconds: mine.map((s) => s.done), gap: 30 },
  ], end, Math.max(200, width - LABEL_ROOM), ticks), [width, you, foe]);

  const extras = clump(minor
    .filter((m) => m.second < end && !mine.some((s) => s.subject === m.name && Math.abs(s.second - m.second) < 12))
    .map((m) => ({ ...m, key: m.name })), 12).filter((m) => m.done <= end).sort((a, b) => a.done - b.done);

  let y = 0;
  const placedSteps = mine.map((step) => {
    const top = y;
    const events = step.why && open.has(step.id) ? packRows(step.why.events, reasonSpan(x)) : null;
    y += STEP_H + (events ? rowsOf(events) * REASON_H + 8 : 0);
    return { step, top, events };
  });
  y += 8;
  const placedExtras = packRows(extras, (m) => [x(m.second) - 6, x(m.done) + (m.count > 1 ? 36 : 16)]).map((m) => ({ ...m, top: y + m.row * EXTRA_H }));
  y += rowsOf(placedExtras) * EXTRA_H;
  const foeRows = packRows(theirs, (m) => [x(m.second) - 6, x(m.done) + 22]);
  const times = hoverTimes(hover, x);
  const answering = theirs.find((s) => s.answers === hover?.id);
  return (
    <div className={`bst-timeline${hover?.answers ? ' has-link' : ''}`}>
      <div className="bst-track-probe" ref={ref} />
      {width ? (
        <>
          <div className="bst-gridlines">{ticks.map((s) => <i key={s} style={{ left: x(s) }} />)}<HoverLines times={times} /></div>
          <Axis className="is-top" ticks={ticks} x={x} times={times} />
          <h4>{name}</h4>
          <div className="bst-track" style={{ height: y }}>
            {placedExtras.map((m, i) => (
              <div key={i} className="bst-line bst-extra" style={{ top: m.top }}>
                <Made x={x} item={m} tip={unitName(t, m.name)} onHover={setHover} onOpen={onOpenYou}><Pic name={m.name} color={YOU} /><Count n={m.count} /></Made>
              </div>
            ))}
            {placedSteps.map(({ step, top, events }) => (
              <React.Fragment key={step.id}>
                {events ? <div className="bst-reasons" style={{ top: top + STEP_H - 2, height: rowsOf(events) * REASON_H + 4 }} /> : null}
                {events ? <Reasons events={events} x={x} top={top + STEP_H} race={race} onHover={setHover} /> : null}
                <Step step={step} race={race} x={x} top={top} linked={hover?.answers === step.id} open={open.has(step.id)} onToggle={() => toggle(step.id)} onHover={setHover} onOpen={onOpenYou} />
              </React.Fragment>
            ))}
          </div>
          <section className="bst-foe">
            <HoverLines times={times} />
            {theirs.length ? (
              <>
                <h4>{foeName}</h4>
                <div className="bst-track" style={{ height: rowsOf(foeRows) * REASON_H }}>
                  {foeRows.map((s) => (
                    <div key={s.id} className={`bst-line is-foe${answering?.id === s.id || hover?.id === s.id ? ' is-linked' : ''}`} style={{ top: s.row * REASON_H }}>
                      <Made x={x} item={s} tip={s.name} onHover={setHover} onOpen={onOpenFoe}><Pic name={s.subject} research={s.kind === 'research'} /></Made>
                    </div>
                  ))}
                </div>
              </>
            ) : null}
            <Axis className="is-bottom" ticks={ticks} x={x} times={times} />
          </section>
        </>
      ) : null}
    </div>
  );
}

// onMoment, when the game can be replayed, opens where a player made something: { playerId, subject, second }.
export default function BuildStory({ title, variants, group, milestones, foe, foeGroup, foeMilestones, reference, switcher, map, onMoment }) {
  const t = useT();
  const you = useMemo(() => buildSteps(t, group, milestones, reference), [t, group, milestones, reference]);
  const foeSteps = useMemo(() => foeTimings(t, you, buildSteps(t, foeGroup, foeMilestones, 'pro'), milestones), [t, you, foeGroup, foeMilestones, milestones]);
  const minor = useMemo(() => (group.made || []).map((m) => ({ second: m.second, name: m.subject, done: m.done })), [group]);
  return (
    <div className={`bst is-${reference}`}>
      <div className="bst-head">
        <div>
          <div className="bst-titles"><h3 className="bst-title">{title}</h3>{variants}</div>
          <Variation variation={variation(you)} />
        </div>
        {switcher}
      </div>
      <Timeline key={group.player_id} you={you} foe={foeSteps} minor={minor} name={group.name} race={group.race} foeName={foe?.name || ''}
        onOpenYou={onMoment ? (item) => onMoment({ playerId: group.player_id, subject: item.subject || item.name, second: item.done }) : undefined}
        onOpenFoe={onMoment && foe ? (item) => onMoment({ playerId: foe.player_id, subject: item.subject || item.name, second: item.done }) : undefined} />
      <BuildMap {...map} group={group} foe={foe} steps={you} />
    </div>
  );
}

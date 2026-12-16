import React, { useEffect, useMemo, useRef, useState } from 'react';
import { getUnitIcon, getUpgradeIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { NAMED_MISS_SECONDS, VERDICT, YOU, buildSteps, clump, elasticScale, explainSteps, foeTimings, mmss, packRows, shortName, storyOf, variation } from '../../lib/boStory';
import Eyes from '../charts/Eyes';
import BuildMap from './BuildMap';

// Example games live outside the repository: without them there are no extras or reasons to show.
const devData = import.meta.glob('../../dev/*.json', { eager: true, import: 'default' });
const stories = devData['../../dev/boStory.json'] || {};
const examples = devData['../../dev/boExamples.json'] || [];

const LAST_SECOND = 600;

const iconOf = (item, color) => (item.kind === 'research' ? getUpgradeIcon(item.subject) : getUnitIcon(item.subject || item.name, { color }));
const unitIcon = (name, color) => getUnitIcon(name, { color });
const signed = (n) => `${n > 0 ? '+' : '−'}${Math.abs(Math.round(n))}s`;

const BADGES = {
  lost: <path className="is-red" d="M3 3l8 8M11 3l-8 8" />,
  supply: <><circle className="is-red" cx="7" cy="7" r="4.6" /><path className="is-red" d="M3.8 3.8l6.4 6.4" /></>,
  workers: <path className="is-red" d="M7 2.5v9M3.5 8L7 11.5 10.5 8" />,
  extra: <path className="is-light" d="M7 2.5v9M2.5 7h9" />,
  saw: <Eyes x={7} y={7} />,
};
const RESOURCES = {
  minerals: <path d="M9 2l4 6-3 13H6L4 9zM16 8l4 4-2 9h-5z" fill="#5cc8f5" stroke="#d6f3ff" strokeWidth="1" strokeLinejoin="round" />,
  gas: <path d="M12 2c4 5 7 9 7 13a7 7 0 0 1-14 0c0-4 3-8 7-13Z" fill="#3fcf6b" stroke="#c9f7d6" strokeWidth="1" />,
};
const SUPPLY_OF = { terran: 'Supply Depot', protoss: 'Pylon', zerg: 'Overlord' };
const WORKER_OF = { terran: 'SCV', protoss: 'Probe', zerg: 'Drone' };
const REASON_WORD = { lost: 'lost', extra: 'extra', saw: 'seen' };

function Pic({ name, color, research, badge }) {
  return (
    <span className="bst-unit">
      {RESOURCES[name]
        ? <svg className="bst-resource" viewBox="0 0 24 24" aria-hidden="true">{RESOURCES[name]}</svg>
        : <img src={research ? getUpgradeIcon(name) : unitIcon(name, color)} alt={name} />}
      {badge ? <svg className={`bst-badge${badge === 'saw' ? ' is-eyes' : ''}`} viewBox={badge === 'saw' ? '-4 -1 22 16' : '0 0 14 14'} aria-hidden="true">{BADGES[badge]}</svg> : null}
    </span>
  );
}

function ReasonPic({ kind, name, race }) {
  if (RESOURCES[kind]) return <Pic name={kind} />;
  const key = String(race || '').toLowerCase();
  const subject = { supply: SUPPLY_OF[key], workers: WORKER_OF[key] }[kind] || name;
  return <Pic name={subject} color={kind === 'saw' ? undefined : YOU} badge={kind} />;
}

const SLACK_TEXT = {
  supply: (n) => `Supply blocked for ${Math.round(n.size)}s`,
  minerals: (n) => `${Math.round(n.size / 10) * 10} minerals unspent`,
  gas: (n) => `${Math.round(n.size / 10) * 10} gas unspent`,
  workers: (n) => `${Math.round(n.size)} fewer workers`,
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
  if (!v?.extras.length) return null;
  return (
    <p className="bst-sub">
      <em>Variation:</em>
      {v.extras.map((e) => <span key={e.name}><b>+{e.count}</b><img src={unitIcon(e.name, YOU)} alt={e.name} title={e.name} /></span>)}
      before <img src={iconOf(v.before, YOU)} alt={v.before.name} title={v.before.name} />
    </p>
  );
}

const DISC_HALF = 16;
const STEP_H = 46;
const EXTRA_H = 25;
const REASON_H = 36;
const LABEL_ROOM = 225;
const AXIS_LABEL = 38;

const Count = ({ n }) => (n > 1 ? <b className="bst-count">×{n}</b> : null);

function Made({ x, item, tip, onHover, children }) {
  const from = x(item.second);
  const to = x(item.done);
  const show = () => onHover(item);
  const hide = () => onHover(null);
  return (
    <>
      {to > from + 2 ? <><span className="bst-start" style={{ left: from }} /><span className="bst-build" style={{ left: from, width: to - from }} /></> : null}
      <span className="bst-mark" style={{ left: to }} tabIndex={0} onMouseEnter={show} onMouseLeave={hide} onFocus={show} onBlur={hide}>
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
  return events.map((e, i) => {
    const style = { top: top + e.row * REASON_H };
    if (!e.units) {
      const right = Math.max(x(e.end), x(e.second) + 6);
      return (
        <div key={i} className="bst-line is-reason" style={style}>
          <span className="bst-span" style={{ left: x(e.second), width: right - x(e.second) }} onMouseEnter={() => onHover({ second: e.second, done: e.end })} onMouseLeave={() => onHover(null)} />
          <span className="bst-span-text" style={{ left: right + 8 }}><ReasonPic kind={e.kind} race={race} />{SLACK_TEXT[e.kind](e)}</span>
        </div>
      );
    }
    return (
      <div key={i} className="bst-line is-reason" style={style}>
        <Made x={x} item={e} tip={e.units.map((u) => shortName(u.name)).join(', ')} onHover={onHover}>
          {e.units.map((u) => <React.Fragment key={u.name}><ReasonPic kind={e.kind} name={u.name} /><Count n={u.count} /></React.Fragment>)}
          <span className="bst-word">{REASON_WORD[e.kind]}</span>
        </Made>
      </div>
    );
  });
}

function Step({ step, race, x, top, linked, open, onToggle, onHover }) {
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
      <Made x={x} item={step} onHover={onHover}>
        <span className="bst-disc"><img src={iconOf(step, YOU)} alt={step.name} /></span>
      </Made>
      <span className="bst-label" style={{ left: at + DISC_HALF + 8 }}>
        <span className="bst-name">{step.name}</span>
        {Math.abs(step.off) >= NAMED_MISS_SECONDS ? <Why step={step} race={race} open={open} onToggle={onToggle} /> : null}
      </span>
    </div>
  );
}

const hoverTimes = (hover, x) => {
  if (!hover) return [];
  const end = { second: hover.done, at: x(hover.done), label: x(hover.done) };
  if (hover.done - hover.second < 1) return [end];
  const start = { second: hover.second, at: x(hover.second), label: x(hover.second) };
  const short = Math.max(0, AXIS_LABEL - (end.at - start.at)) / 2;
  return [{ ...start, label: start.label - short }, { ...end, label: end.label + short }];
};

// The hovered thing's start and finish take over the axis, covering any minute label in their way.
const Axis = ({ ticks, x, times, className }) => (
  <div className={`bst-axis ${className}`}>
    {ticks.filter((s) => times.every((h) => Math.abs(h.label - x(s)) > AXIS_LABEL)).map((s) => <em key={s} style={{ left: x(s) }}>{mmss(s)}</em>)}
    {times.map((h, i) => <b key={i} style={{ left: h.label }}>{mmss(h.second)}</b>)}
  </div>
);
const HoverLines = ({ times }) => times.map((h, i) => <i key={i} className="bst-hoverline" style={{ left: h.at }} />);

const rowsOf = (items) => Math.max(0, ...items.map((m) => m.row + 1));

function Timeline({ you, foe, minor, name, race, foeName }) {
  const [ref, width] = useWidth();
  const [open, setOpen] = useState(() => new Set());
  const [hover, setHover] = useState(null);
  const toggle = (id) => setOpen((was) => {
    const next = new Set(was);
    if (!next.delete(id)) next.add(id);
    return next;
  });
  const withDone = (s) => ({ ...s, done: s.second + s.build });
  const mine = you.filter((s) => s.second <= LAST_SECOND).map(withDone).sort((a, b) => a.done - b.done);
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
                <Made x={x} item={m} tip={shortName(m.name)} onHover={setHover}><Pic name={m.name} color={YOU} /><Count n={m.count} /></Made>
              </div>
            ))}
            {placedSteps.map(({ step, top, events }) => (
              <React.Fragment key={step.id}>
                {events ? <div className="bst-reasons" style={{ top: top + STEP_H - 2, height: rowsOf(events) * REASON_H + 4 }} /> : null}
                {events ? <Reasons events={events} x={x} top={top + STEP_H} race={race} onHover={setHover} /> : null}
                <Step step={step} race={race} x={x} top={top} linked={hover?.answers === step.id} open={open.has(step.id)} onToggle={() => toggle(step.id)} onHover={setHover} />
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
                      <Made x={x} item={s} tip={s.name} onHover={setHover}><Pic name={s.subject} research={s.kind === 'research'} /></Made>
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

const DESIGNS = [['new', 'New'], ['now', 'Current']];
const DESIGN_KEY = 'bo-design-prototype-4';
const known = (d) => (DESIGNS.some(([key]) => key === d) ? d : null);

export function useBoDesign() {
  const [design, setDesign] = useState(() => known(new URLSearchParams(window.location.search).get('design')) || known(window.localStorage.getItem(DESIGN_KEY)) || 'new');
  return [design, (d) => { window.localStorage.setItem(DESIGN_KEY, d); setDesign(d); }];
}

const EXAMPLE_PARAMS = (e) => `?view=game&gameTab=build-orders&design=new&replay=${e.replay}&bo=${encodeURIComponent(e.bo)}`;

export function BoDesignPicker({ design, onChange }) {
  const here = new URLSearchParams(window.location.search);
  const at = examples.findIndex((e) => e.replay === here.get('replay') && e.bo === here.get('bo'));
  const go = (i) => window.location.assign(EXAMPLE_PARAMS(examples[(i + examples.length) % examples.length]));
  return (
    <div className="bst-picker">
      {examples.length ? (
        <>
          <button type="button" onClick={() => go(at < 0 ? 0 : at - 1)} aria-label="Previous example">‹</button>
          <select value={at} onChange={(e) => go(Number(e.target.value))} aria-label="Example games">
            {at < 0 ? <option value={-1}>Example games</option> : null}
            {examples.map((e, i) => <option key={e.replay + e.bo} value={i}>{i + 1}. {e.label}</option>)}
          </select>
          <button type="button" onClick={() => go(at + 1)} aria-label="Next example">›</button>
        </>
      ) : null}
      {DESIGNS.map(([key, label]) => <button key={key} type="button" aria-pressed={design === key} className={design === key ? 'is-on' : ''} onClick={() => onChange(key)}>{label}</button>)}
    </div>
  );
}

export default function BuildStory({ title, group, milestones, foe, foeGroup, foeMilestones, reference, switcher, fileName, map }) {
  const t = useT();
  const raw = stories[String(fileName || '').replace(/\.rep$/, '')]?.[group.player_id];
  const { you, summary } = useMemo(() => {
    const steps = buildSteps(t, group, milestones, reference);
    const story = storyOf(raw, steps);
    return { you: explainSteps(steps, story), summary: variation(steps, story) };
  }, [raw, group, milestones, reference]);
  const foeSteps = useMemo(() => foeTimings(you, buildSteps(t, foeGroup, foeMilestones, 'pro'), milestones), [you, foeGroup, foeMilestones, milestones]);
  const minor = useMemo(() => (raw?.minor || []).map(([second, name, done]) => ({ second, name, done })), [raw]);
  return (
    <div className={`bst is-${reference}`}>
      <div className="bst-head">
        <div>
          <h3 className="bst-title">{title}</h3>
          <Variation variation={summary} />
        </div>
        {switcher}
      </div>
      <Timeline key={group.player_id} you={you} foe={foeSteps} minor={minor} name={group.name} race={group.race} foeName={foe?.name || ''} />
      <BuildMap {...map} group={group} foe={foe} steps={you} />
    </div>
  );
}

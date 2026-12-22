import React, { createContext, useContext, useLayoutEffect, useState } from 'react';

// The event timing charts (Carrier switch, Mutalisk arrival, Hydra bust) share one look: every unit from the
// moment it was ordered to the moment it came out, and a strip of what faced each other at key moments.

export const W = 980;
export const LEFT = 16;
export const RIGHT = 16;
export const TOP = 56;
export const BOTTOM = 26;
export const CAPTION = 20;
export const STRIP = 30;
export const BADGE_ICON = 15;
export const NEUTRAL = 'rgba(255,255,255,0.4)';
export const GOOD = '#86efac';
export const BAD = '#e0796e';
export const SUBTLE = 'rgba(255,255,255,0.55)';

export const clock = (v) => {
  const r = Math.max(0, Math.round(v));
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

let measureCtx;
// textWidth measures text in the page's font, so labels and the pictures after them line up; outside a browser
// it guesses from the length.
export const textWidth = (text, size, bold = false) => {
  if (measureCtx === undefined && typeof document !== 'undefined') {
    try {
      measureCtx = document.createElement('canvas').getContext('2d') || null;
    } catch {
      measureCtx = null;
    }
  }
  if (!measureCtx) return String(text).length * size * (bold ? 0.6 : 0.55);
  measureCtx.font = `${bold ? 600 : 400} ${size}px ${getComputedStyle(document.body).fontFamily}`;
  return measureCtx.measureText(String(text)).width;
};

// fold keeps the first max kinds of a list of counted units and folds the rest into one "+N" entry.
export const fold = (units, max) => {
  if (units.length <= max) return units;
  const rest = units.slice(max - 1);
  return [...units.slice(0, max - 1), {
    key: 'more', more: true, count: rest.reduce((sum, u) => sum + u.count, 0), title: rest.map((u) => u.title).filter(Boolean).join(', '),
  }];
};

// lanes puts each [from, to] span in the first lane where it does not touch the one before it.
export const lanes = (spans) => {
  const ends = [];
  return spans.map(([from, to]) => {
    let lane = ends.findIndex((end) => end <= from);
    if (lane < 0) lane = ends.length;
    ends[lane] = to;
    return lane;
  });
};

export const VLine = ({ x, y1, y2, color, width = 1, title }) => (
  <g>
    {title ? <title>{title}</title> : null}
    <line x1={x} y1={y1} x2={x} y2={y2} stroke={color} strokeWidth={width} strokeDasharray="3 4" />
    {title ? <line x1={x} y1={y1} x2={x} y2={y2} stroke="transparent" strokeWidth="10" /> : null}
  </g>
);

// Build is one unit's row entry: a ring when it was ordered, a dotted line, its picture when it came out, and
// how many came out together when more than one did.
export const Build = ({ from, to, y, icon, size, ring, done, title, count = 1, stopped = null }) => (
  <g>
    <title>{title}</title>
    {ring ? <circle cx={from} cy={y} r="3" fill="none" stroke="rgba(255,255,255,0.55)" strokeWidth="1" /> : null}
    <line x1={from + 3.5} y1={y} x2={to - (done || stopped ? size / 2 : 0)} y2={y} stroke="rgba(255,255,255,0.32)" strokeWidth="1" strokeDasharray="2 3" />
    {stopped ? (
      <g>
        <image href={icon} x={to - size / 2} y={y - size / 2} width={size} height={size} />
        <circle cx={to + size / 2 - 1} cy={y + size / 2 - 1} r="4.5" fill="#0b0b0f" stroke={BAD} strokeWidth="1.2" />
        <path d={`M ${to + size / 2 - 3.2} ${y + size / 2 - 3.2} L ${to + size / 2 + 1.2} ${y + size / 2 + 1.2} M ${to + size / 2 + 1.2} ${y + size / 2 - 3.2} L ${to + size / 2 - 3.2} ${y + size / 2 + 1.2}`}
          stroke={BAD} strokeWidth="1.4" strokeLinecap="round" />
        <text x={to + size / 2 + 5} y={y + 4} fill={BAD} fontSize="10" fontWeight="600" textDecoration="line-through">{stopped}</text>
      </g>
    ) : null}
    {done ? <image href={icon} x={to - size / 2} y={y - size / 2} width={size} height={size} /> : null}
    {done && count > 1 ? <text x={to + size / 2 + 1} y={y + 4} fill="rgba(255,255,255,0.85)" fontSize="10">{`×${count}`}</text> : null}
  </g>
);

export const countWidth = (count) => (count > 1 ? textWidth(`×${count}`, 10) + 2 : 0);

// batches folds builds of one kind started and finished within a few seconds of each other, the way larvae or
// gateways make them, into one entry with a count. Builds must be sorted by start.
export const batches = (builds, within = 3) => builds.reduce((out, b) => {
  const last = out[out.length - 1];
  if (last && last.unit === b.unit && b.start_second - last.start_second <= within && Math.abs(b.done_second - last.done_second) <= within) {
    last.count += 1;
    return out;
  }
  out.push({ ...b, count: 1 });
  return out;
}, []);

export const timeTicks = (start, end) => {
  const step = end - start > 900 ? 120 : 60;
  const ticks = [];
  for (let s = Math.ceil(start / step) * step; s <= end; s += step) ticks.push(s);
  return ticks;
};

const MARK_FONT = 10;

// TickGrid draws the time grid; marks are the chart's own moments, labelled on the axis in their colour, and
// tick labels too close to one give way.
export const TickGrid = ({ ticks, xAt, bottom, font, top = TOP, marks = [] }) => (
  <g>
    {ticks.map((s) => {
      const hidden = marks.some((m) => Math.abs(xAt(m.second) - xAt(s)) < 34);
      return (
        <g key={`tick-${s}`}>
          <line x1={xAt(s)} y1={top - 4} x2={xAt(s)} y2={bottom} stroke="rgba(255,255,255,0.07)" strokeWidth="1" />
          {hidden ? null : <text x={xAt(s)} y={bottom + 16} textAnchor="middle" fill="rgba(255,255,255,0.6)" fontSize={font}>{clock(s)}</text>}
        </g>
      );
    })}
    {marks.map((m) => {
      const text = clock(m.second);
      const w = textWidth(text, MARK_FONT, true) + 10;
      const x = Math.max(LEFT, Math.min(W - RIGHT - w, xAt(m.second) - w / 2));
      return (
        <g key={`mark-${m.key}`}>
          {m.title ? <title>{m.title}</title> : null}
          <rect x={x} y={bottom + 4} width={w} height={MARK_FONT + 6} rx="3" fill="#111114" stroke={m.color} strokeWidth="1" />
          <text x={x + w / 2} y={bottom + 4 + MARK_FONT + 1} textAnchor="middle" fill={m.color} fontSize={MARK_FONT} fontWeight="600">{text}</text>
        </g>
      );
    })}
  </g>
);

export const FACE_ROWS = 52;
const FACE_GAP = 8;
const FACE_MAX = 4;

const partsOf = (units) => fold(units, FACE_MAX).map((u) => ({ ...u, w: (u.more ? 0 : BADGE_ICON + 2) + textWidth(u.more ? `+${u.count}` : `×${u.count}`, 11) }));
const rowWidth = (parts) => parts.reduce((sum, p) => sum + p.w, 0) + Math.max(0, parts.length - 1) * FACE_GAP;

// badges places each count badge centred on its line, nudged right when it would overlap the one before. A
// badge has units, one row, or sides, two rows facing each other: the upper side's above, the lower's below.
export const badges = (items, xAt) => {
  let prevEnd = -Infinity;
  return items.map((b) => {
    const rows = (b.sides || [b.units]).map(partsOf);
    const side = b.sides ? rows.findIndex((r) => r.length) : -1;
    const lone = b.sides && rows.filter((r) => r.length).length === 1;
    const w = Math.max(28, ...rows.map(rowWidth)) + 14;
    const x = Math.min(W - RIGHT - w, Math.max(xAt(b.second) - w / 2, prevEnd + 6, LEFT));
    prevEnd = x + w;
    return { ...b, x, w, rows: lone ? [rows[side]] : rows, below: lone && side === 1, above: lone && side === 0 };
  });
};

const BadgeRow = ({ parts, x, w, y }) => {
  let cx = x + (w - rowWidth(parts)) / 2;
  return parts.map((p) => {
    const px = cx;
    cx += p.w + FACE_GAP;
    return (
      <g key={p.key} opacity={p.dim ? 0.45 : 1}>
        {p.title ? <title>{p.title}</title> : null}
        {p.more ? null : <image href={p.icon} x={px} y={y - BADGE_ICON / 2} width={BADGE_ICON} height={BADGE_ICON} />}
        <text x={p.more ? px : px + BADGE_ICON + 2} y={y + 4} fill={p.more ? SUBTLE : 'rgba(255,255,255,0.9)'} fontSize="11">{p.more ? `+${p.count}` : `×${p.count}`}</text>
      </g>
    );
  });
};

const TipContext = createContext(null);
const TIP_FONT = 11;

// Tips shows, on top of the whole chart, the hint of whatever link the pointer or focus is on, at once rather
// than after the browser's title delay.
export const Tips = ({ children }) => {
  const [tip, setTip] = useState(null);
  const glyph = tip?.opens ? TIP_FONT : 0;
  const w = tip ? textWidth(tip.text, TIP_FONT) + 16 + glyph : 0;
  const x = tip ? Math.max(LEFT, Math.min(W - RIGHT - w, tip.x - w / 2)) : 0;
  return (
    <TipContext.Provider value={setTip}>
      {children}
      {tip ? (
        <g pointerEvents="none">
          <rect x={x} y={tip.y} width={w} height={TIP_FONT + 10} rx="4" fill="#26262c" stroke="rgba(255,255,255,0.25)" strokeWidth="1" />
          {glyph ? <path d={`M${x + 8} ${tip.y + 5}l${glyph * 0.62} ${glyph * 0.4}l${-glyph * 0.62} ${glyph * 0.4}z`} fill="var(--e-accent)" /> : null}
          <text x={x + (w + glyph) / 2} y={tip.y + TIP_FONT + 3} textAnchor="middle" fill="rgba(255,255,255,0.92)" fontSize={TIP_FONT}>{tip.text}</text>
        </g>
      ) : null}
    </TipContext.Provider>
  );
};

// Clickable wraps a chart element that opens something else when open is given; its title shows under tipAt.
export const Clickable = ({ open, title, tipAt, children }) => {
  const setTip = useContext(TipContext);
  if (!open) return children;
  const show = () => (setTip && title && tipAt ? setTip({ text: title, x: tipAt.x, y: tipAt.y, opens: true }) : null);
  const hide = () => setTip?.(null);
  return (
    <g className="timeline-link" role="link" tabIndex={0} aria-label={title} onClick={() => { hide(); open(); }}
      onKeyDown={(e) => { if (e.key === 'Enter') open(); }} onMouseEnter={show} onMouseLeave={hide} onFocus={show} onBlur={hide}>
      {setTip ? null : title ? <title>{title}</title> : null}
      {children}
    </g>
  );
};

// FaceoffStrip draws the count badges in a strip whose middle is the line between the two players; a badge with
// open is a link, to the game event it shows. Two sided badges put "vs" on that line.
export const FaceoffStrip = ({ faceoffs, top, height = STRIP, linkTitle, vs = 'vs' }) => faceoffs.map((b) => {
  const two = b.rows.length > 1;
  const h = two ? height - 4 : STRIP - 10;
  const mid = top + height / 2;
  let y = top + (height - h) / 2;
  if (b.above) y = mid - h - 2;
  if (b.below) y = mid + 2;
  return (
    <Clickable key={`f-${b.key}`} open={b.open} title={linkTitle} tipAt={{ x: b.x + b.w / 2, y: y + h + 4 }}>
      <g>
        <rect className="timeline-badge" x={b.x} y={y} width={b.w} height={h} rx="5" fill="#111114" stroke="rgba(255,255,255,0.18)" strokeWidth="1" />
        {b.legend ? <BadgeLegend text={b.legend} x={b.x + b.w / 2} y={y} /> : null}
        {two ? (
          <g>
            <line x1={b.x + 6} y1={mid} x2={b.x + b.w - 6} y2={mid} stroke="rgba(255,255,255,0.1)" strokeWidth="1" />
            <rect x={b.x + b.w / 2 - 9} y={mid - 5} width="18" height="10" fill="#111114" />
            <text x={b.x + b.w / 2} y={mid + 3} textAnchor="middle" fill={SUBTLE} fontSize="8" fontWeight="600">{vs}</text>
            <BadgeRow parts={b.rows[0]} x={b.x} w={b.w} y={mid - 12} />
            <BadgeRow parts={b.rows[1]} x={b.x} w={b.w} y={mid + 12} />
          </g>
        ) : <BadgeRow parts={b.rows[0]} x={b.x} w={b.w} y={y + h / 2} />}
      </g>
    </Clickable>
  );
});

// useFitHeight is how tall, in the chart's own units, the chart can be and still fit the window under where it
// starts, never less than the floor. Charts past the fold lose their point: the faceoff and the rows above it
// should be seen together.
export const useFitHeight = (viewBoxWidth, floor = 360) => {
  const [el, setEl] = useState(null);
  const [fit, setFit] = useState(Infinity);
  useLayoutEffect(() => {
    if (!el || typeof window === 'undefined') return undefined;
    const update = () => {
      const rect = el.getBoundingClientRect();
      if (!rect.width) return;
      const top = Math.min(rect.top + window.scrollY, window.innerHeight * 0.4);
      setFit(Math.max(floor, window.innerHeight - top - 24) * (viewBoxWidth / rect.width));
    };
    update();
    const ro = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(update);
    ro?.observe(el);
    window.addEventListener('resize', update);
    return () => { ro?.disconnect(); window.removeEventListener('resize', update); };
  }, [el, viewBoxWidth, floor]);
  return [setEl, fit];
};

export const LEGEND_FONT = 8;

// BadgeLegend is a small title on a badge's top border, the way summary pills carry theirs.
export const BadgeLegend = ({ text, x, y }) => {
  const w = textWidth(text, LEGEND_FONT, true) + 0.1 * LEGEND_FONT * text.length + 8;
  return (
    <g pointerEvents="none">
      <rect x={x - w / 2} y={y - LEGEND_FONT / 2 - 1} width={w} height={LEGEND_FONT + 2} fill="#111114" />
      <text x={x} y={y + LEGEND_FONT / 2 - 1} textAnchor="middle" fill="rgba(125, 211, 192, 0.95)" fontSize={LEGEND_FONT}
        fontWeight="700" letterSpacing="0.1em">{text.toUpperCase()}</text>
    </g>
  );
};

import React, { useEffect, useRef, useState } from 'react';
import { iconTicks } from '../lib/eventTimeline';

const ICON_PX = 24;

// Glyphs are drawn here rather than taken from an emoji font, so they look the same on every system.
const GLYPHS = {
  flag: <path d="M4 14V2.5M4 3h7.5l-1.8 2.8L11.5 8.5H4" />,
  plug: <path d="M6 2v3M10 2v3M4.5 5h7v2.5a3.5 3.5 0 0 1-7 0V5zM8 11v3" />,
  sleep: <path d="M3 4h4L3 9h4M9 7h3.5L9 12h3.5" />,
  alliance: <path d="M2 8.5l3-3 3 2 3-2 3 3M5 5.5l3 6 3-6" />,
  fight: <path d="M3 3l10 10M13 3L3 13M2.5 10.5l3 3M13.5 10.5l-3 3" />,
};

export function TimelineGlyph({ name }) {
  return (
    <svg className="event-tick-glyph" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
      {GLYPHS[name] || GLYPHS.fight}
    </svg>
  );
}

// EventTimeline puts every stop of the game's events on a track that lines up with the progress bar above it.
// Stops too close to have an icon each keep a tick; the more important one gets the icon.
export default function EventTimeline({ stops, duration, selectedKey, onSelect }) {
  const trackRef = useRef(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const el = trackRef.current;
    if (!el) return undefined;
    const ro = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  const shown = iconTicks(stops, duration, width, ICON_PX, selectedKey);
  const left = (second) => `${(Math.min(duration, Math.max(0, second)) / duration) * 100}%`;
  // An icon at the very start or end of the game slides inward, so the strip's edge never cuts it.
  const nudge = (second) => {
    if (!width) return 0;
    const at = (Math.min(duration, Math.max(0, second)) / duration) * width;
    return Math.min(Math.max(at - ICON_PX / 2, 0), width - ICON_PX) - (at - ICON_PX / 2);
  };
  // A label at either end opens inwards, where there is room for it.
  const edge = (second) => (second < duration * 0.15 ? ' event-tick--start' : second > duration * 0.85 ? ' event-tick--end' : '');
  return (
    <div className="event-timeline" ref={trackRef}>
      {duration > 0 ? stops.map((stop) => {
        const selected = stop.key === selectedKey;
        const withIcon = shown.has(stop.key);
        return (
          <button
            key={stop.key}
            type="button"
            className={`event-tick${withIcon ? ' event-tick--icon' : ''}${selected ? ' event-tick--selected' : ''}${stop.why ? ' event-tick--why' : ''}${edge(stop.second)}`}
            style={{ left: left(stop.second), zIndex: selected ? 3 : withIcon ? 2 : 1, '--tick-color': stop.color || 'transparent' }}
            data-tip={stop.label}
            aria-label={stop.label}
            aria-current={selected ? 'true' : undefined}
            onClick={() => onSelect(stop.key)}
          >
            {withIcon ? (
              <span className="event-tick-icon" style={{ transform: `translateX(${nudge(stop.second)}px)` }}>
                {stop.icon?.src ? <img src={stop.icon.src} alt="" /> : <TimelineGlyph name={stop.icon?.glyph} />}
              </span>
            ) : null}
          </button>
        );
      }) : null}
    </div>
  );
}

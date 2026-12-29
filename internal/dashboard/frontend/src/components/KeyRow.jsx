import React from 'react';
import { useT } from '../lib/i18nContext';
import { TIME_KEY } from '../lib/viewerKeys';

const ARROWS = {
  left: 'M13 8H3M7 4L3 8l4 4',
  right: 'M3 8h10M9 4l4 4-4 4',
  up: 'M8 13V3M4 7l4-4 4 4',
  down: 'M8 3v10M4 9l4 4 4-4',
};

const Face = ({ children }) => (
  <svg viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
    {children}
  </svg>
);

const FACES = {
  time: TIME_KEY,
  rightButton: (
    <Face>
      <rect x="3.5" y="1.5" width="9" height="13" rx="4.5" />
      <path d="M8 1.5v5h4.5V6A4.5 4.5 0 0 0 8 1.5z" fill="currentColor" />
    </Face>
  ),
  ...Object.fromEntries(Object.entries(ARROWS).map(([k, d]) => [k, <Face key={k}><path d={d} /></Face>])),
};

export const MAP_KEYS = { keys: ['left', 'up', 'down', 'right'], label: 'viewer.keyScroll' };
export const TIME_KEYS = {
  events: { keys: ['left', 'right'], label: 'viewer.keyStep' },
  auto: { keys: ['left', 'right'], label: 'viewer.keySkip' },
  manual: { keys: ['time', 'left', 'right'], label: 'viewer.keySkip' },
};

// KeyRow is a set of keys, drawn as keys, and what they do.
export default function KeyRow({ keys, label }) {
  const t = useT();
  return (
    <span className="viewer-tip-row">
      <span className="viewer-tip-keys">{keys.map((k) => <span key={k} className="viewer-key">{FACES[k] || k}</span>)}</span>
      <span>{t(label)}</span>
    </span>
  );
}

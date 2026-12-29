import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { OBSERVER } from '../lib/autoCam';
import { knowsViewerTimeKeys } from '../lib/dashboardStorage';
import KeyRow, { MAP_KEYS, TIME_KEYS } from './KeyRow';

const MODE_MS = 1300;
const HINT_MS = 2200;
const KEYS_MS = 3200;

// ViewModeFlash says for a moment, over the map, which view the Replay Viewer changed to; and, each time hint grows,
// that scrolling again would leave the view for the reader's own camera. Entering Manual, it says
// how the arrows work there until the reader knows; and each time timeHint grows, which keys move time. Opening a game (gameKey) says nothing.
export default function ViewModeFlash({ gameKey, mode, pov, povs, hint, timeHint }) {
  const t = useT();
  const [shown, setShown] = useState(null);
  const now = `${mode}:${mode === 'auto' ? pov : ''}`;
  const was = useRef({ gameKey, now, hint, timeHint });
  useEffect(() => {
    const before = was.current;
    was.current = { gameKey, now, hint, timeHint };
    const show = (next) => setShown((s) => ({ id: (s?.id || 0) + 1, rows: [], ...next }));
    if (before.gameKey !== gameKey) {
      setShown(null);
      return;
    }
    if (before.now !== now) {
      const text = mode === 'events' ? t('viewer.modeSummary')
        : mode === 'manual' ? t('viewer.modeManual')
          : pov === OBSERVER ? t('viewer.modeObserver')
            : t('viewer.modeFirstPerson', { name: povs.find((p) => p.id === pov)?.name || '' });
      const teach = mode === 'manual' && !knowsViewerTimeKeys();
      show({ text, ms: teach ? KEYS_MS : MODE_MS, rows: teach ? [MAP_KEYS, TIME_KEYS.manual] : [] });
    } else if (before.hint !== hint) {
      show({ text: t('viewer.scrollAgain'), ms: HINT_MS });
    } else if (before.timeHint !== timeHint) {
      show({ ms: KEYS_MS, rows: [TIME_KEYS[mode]] });
    }
  }, [gameKey, now, hint, timeHint]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!shown) return undefined;
    const timer = setTimeout(() => setShown(null), shown.ms);
    return () => clearTimeout(timer);
  }, [shown]);
  if (!shown) return null;
  return (
    <div key={shown.id} className={`view-mode-flash${shown.rows.length ? ' view-mode-flash--keys' : ''}`} role="status" style={{ '--flash-ms': `${shown.ms}ms` }}>
      {shown.text}
      {shown.rows.map((row) => <KeyRow key={row.label} {...row} />)}
    </div>
  );
}

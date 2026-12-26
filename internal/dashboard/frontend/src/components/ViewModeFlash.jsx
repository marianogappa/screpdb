import React, { useEffect, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { OBSERVER } from '../lib/autoCam';

const MODE_MS = 1300;
const HINT_MS = 2200;

// ViewModeFlash says for a moment, over the map, which view the Replay Viewer changed to; and, each time hint grows,
// that scrolling again would leave the view for the reader's own camera. Opening a game (gameKey) says nothing.
export default function ViewModeFlash({ gameKey, mode, pov, povs, hint }) {
  const t = useT();
  const [shown, setShown] = useState(null);
  const now = `${mode}:${mode === 'auto' ? pov : ''}`;
  const was = useRef({ gameKey, now, hint });
  useEffect(() => {
    const before = was.current;
    was.current = { gameKey, now, hint };
    if (before.gameKey !== gameKey) {
      setShown(null);
      return;
    }
    if (before.now !== now) {
      const text = mode === 'events' ? t('viewer.modeSummary')
        : mode === 'manual' ? t('viewer.modeManual')
          : pov === OBSERVER ? t('viewer.modeObserver')
            : t('viewer.modeFirstPerson', { name: povs.find((p) => p.id === pov)?.name || '' });
      setShown((s) => ({ id: (s?.id || 0) + 1, text, ms: MODE_MS }));
    } else if (before.hint !== hint) {
      setShown((s) => ({ id: (s?.id || 0) + 1, text: t('viewer.scrollAgain'), ms: HINT_MS }));
    }
  }, [gameKey, now, hint]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!shown) return undefined;
    const timer = setTimeout(() => setShown(null), shown.ms);
    return () => clearTimeout(timer);
  }, [shown]);
  if (!shown) return null;
  return <div key={shown.id} className="view-mode-flash" role="status" style={{ '--flash-ms': `${shown.ms}ms` }}>{shown.text}</div>;
}

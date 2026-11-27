import { useSyncExternalStore } from 'react';

const read = () => {
  try {
    const params = new URLSearchParams(window.location.search);
    return { replay: params.get('replay') || '', spec: params.get('focus') || '', mark: params.get('mark') || '', enabled: true };
  } catch {
    return { replay: '', spec: '', mark: '', enabled: true };
  }
};

let state = read();
const listeners = new Set();
const emit = () => listeners.forEach((l) => l());

export const parseChartFocus = (spec) => {
  if (!spec) return null;
  const [tab, target, ...rest] = String(spec).split('|');
  const out = { tab, target };
  for (const kv of rest) {
    const i = kv.indexOf('=');
    if (i > 0) out[kv.slice(0, i)] = kv.slice(i + 1);
  }
  return out;
};

export const setChartFocus = (replay, spec) => {
  state = { replay: String(replay ?? ''), spec: spec || '', enabled: true };
  emit();
};

export const setChartFocusEnabled = (enabled) => {
  state = { ...state, enabled };
  emit();
};

// chartMarkSecond is the instant a link asked charts to mark with a dotted line, from the URL's mark parameter.
export const chartMarkSecond = (replay) => {
  const n = Number(state.mark);
  return state.mark !== '' && state.replay === String(replay ?? '') && Number.isFinite(n) ? n : null;
};

export const chartFocusSpec = (replay) => (state.spec && state.replay === String(replay ?? '') ? state.spec : '');

const subscribe = (l) => {
  listeners.add(l);
  return () => listeners.delete(l);
};

const snapshot = () => state;

export const useChartFocus = (replay) => {
  const s = useSyncExternalStore(subscribe, snapshot);
  const focus = s.spec && s.replay === String(replay ?? '') ? parseChartFocus(s.spec) : null;
  return focus ? { ...focus, enabled: s.enabled } : null;
};

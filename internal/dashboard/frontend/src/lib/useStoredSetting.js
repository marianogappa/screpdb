import { useCallback, useSyncExternalStore } from 'react';

const listeners = new Set();

const subscribe = (listener) => {
  listeners.add(listener);
  window.addEventListener('storage', listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener('storage', listener);
  };
};

// useStoredSetting reads one browser-wide setting and keeps every component showing it in step: a change in
// one chart is the change everywhere, in this tab and in others.
export const useStoredSetting = (read, save) => {
  const value = useSyncExternalStore(subscribe, read);
  const set = useCallback((next) => {
    save(next);
    listeners.forEach((listener) => listener());
  }, [save]);
  return [value, set];
};

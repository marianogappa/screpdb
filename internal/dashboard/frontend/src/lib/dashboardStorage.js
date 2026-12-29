// Whether the skill-proxy distributions overlay the built-in progamer
// profiles. A view preference, not data: it lives in this browser only.
const SHOW_FEATURED_PROS_KEY = 'dashboard_show_featured_pros';

export const getStoredShowFeaturedPros = () => {
  try {
    const stored = localStorage.getItem(SHOW_FEATURED_PROS_KEY);
    return stored === null ? true : stored === '1';
  } catch (e) {
    return true;
  }
};

export const saveShowFeaturedPros = (enabled) => {
  try {
    localStorage.setItem(SHOW_FEATURED_PROS_KEY, enabled ? '1' : '0');
  } catch (e) {
    console.error('Failed to save featured pros preference to localStorage:', e);
  }
};

// Hotkey chart view options, shared by every replay in this browser.
const HOTKEY_VIEW_KEY = 'dashboard_hotkey_view';
let hotkeyViewCache = { raw: null, view: { fit: false, noImages: false } };

export const getStoredHotkeyView = () => {
  try {
    const raw = localStorage.getItem(HOTKEY_VIEW_KEY) || '{}';
    // The same object back while nothing changed, so a subscribed component does not re-render forever.
    if (raw !== hotkeyViewCache.raw) {
      const stored = JSON.parse(raw);
      hotkeyViewCache = { raw, view: { fit: stored.fit === true, noImages: stored.noImages === true } };
    }
    return hotkeyViewCache.view;
  } catch (e) {
    return hotkeyViewCache.view;
  }
};

export const saveHotkeyView = (view) => {
  try {
    localStorage.setItem(HOTKEY_VIEW_KEY, JSON.stringify({ fit: !!view.fit, noImages: !!view.noImages }));
  } catch (e) {
    console.error('Failed to save hotkey view preference to localStorage:', e);
  }
};

// Which usual timings the build order chart compares against, shared by every replay in this browser.
const BUILD_ORDER_REFERENCE_KEY = 'dashboard_build_order_reference';

export const getStoredBuildOrderReference = () => {
  try {
    return localStorage.getItem(BUILD_ORDER_REFERENCE_KEY) === 'player' ? 'player' : 'pro';
  } catch (e) {
    return 'pro';
  }
};

export const saveBuildOrderReference = (reference) => {
  try {
    localStorage.setItem(BUILD_ORDER_REFERENCE_KEY, reference === 'player' ? 'player' : 'pro');
  } catch (e) {
    console.error('Failed to save build order reference to localStorage:', e);
  }
};

const DISMISSED_UPDATE_KEY = 'dashboard_dismissed_update';

export const getDismissedUpdate = () => {
  try {
    return localStorage.getItem(DISMISSED_UPDATE_KEY) || '';
  } catch (e) {
    return '';
  }
};

export const saveDismissedUpdate = (version) => {
  try {
    localStorage.setItem(DISMISSED_UPDATE_KEY, version);
  } catch (e) {
    console.error('Failed to save the dismissed update to localStorage:', e);
  }
};

// The viewer points out how arrows move through time in Manual until the reader has done it a few times.
const VIEWER_TIME_KEYS_KEY = 'dashboard_viewer_time_keys_used';
const TIME_KEYS_LEARNED = 3;
const timeKeysUsed = () => {
  try {
    return Number(localStorage.getItem(VIEWER_TIME_KEYS_KEY)) || 0;
  } catch (e) {
    return 0;
  }
};

export const knowsViewerTimeKeys = () => timeKeysUsed() >= TIME_KEYS_LEARNED;

export const countViewerTimeKeys = () => {
  if (knowsViewerTimeKeys()) return;
  try {
    localStorage.setItem(VIEWER_TIME_KEYS_KEY, String(timeKeysUsed() + 1));
  } catch (e) {
    console.error('Failed to save viewer key use to localStorage:', e);
  }
};

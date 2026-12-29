// The Replay Viewer's keys. As in StarCraft, the arrows move the map while the camera is the reader's own (Manual);
// with Command (Ctrl on Windows and Linux) they move through time, which they do alone in the other views.

export const isMac = (nav = globalThis.navigator) => /mac/i.test(nav?.platform || '');

// Ctrl and an arrow switches desktops on a Mac, and Alt and an arrow leaves the page on Windows.
export const holdsTimeKey = (e, mac = isMac()) => !e.altKey && (mac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey);
export const TIME_KEY = isMac() ? '⌘' : 'Ctrl';

const plain = (e) => !e.metaKey && !e.ctrlKey && !e.altKey;

// isLetterKey is whether e types letter alone, or sits where it does when the keyboard types another script.
export function isLetterKey(e, letter) {
  if (!plain(e)) return false;
  const typed = String(e.key || '').toUpperCase();
  return /^[A-Z]$/.test(typed) ? typed === letter : e.code === `Key${letter}`;
}

// timeStep is which way through the game an arrow goes, 0 when it does not.
export function timeStep(e, manual, mac = isMac()) {
  const dir = { ArrowLeft: -1, ArrowRight: 1 }[e.key] || 0;
  return dir && (holdsTimeKey(e, mac) || (!manual && plain(e))) ? dir : 0;
}

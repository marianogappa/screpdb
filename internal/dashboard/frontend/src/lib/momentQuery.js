import { captureView, clipWindow, secondAt } from './hdClip.js';

const CAPTURE = 3;

// momentSecondOf is the second an event's still shows.
export const momentSecondOf = (event) => Math.max(0, Math.round(Number(event?.engine?.snapshot_second ?? event?.second) || 0));

// momentQuery asks for what the players had through the event's loop, every second of it, and what died in
// the area the loop can film; for an event without a loop, its one second.
export function momentQuery(event, mapWidth, mapHeight) {
  const second = momentSecondOf(event);
  const span = clipWindow(event);
  if (!span || !mapWidth || !mapHeight) return new URLSearchParams({ from: String(second), to: String(second) }).toString();
  const area = captureView(event.engine.region, mapWidth, mapHeight, CAPTURE);
  const params = new URLSearchParams({
    from: String(Math.floor(secondAt(span.from))),
    to: String(Math.ceil(secondAt(span.to))),
  });
  ['x', 'y', 'w', 'h'].forEach((k) => params.set(k, String(Math.round(area[k]))));
  return params.toString();
}

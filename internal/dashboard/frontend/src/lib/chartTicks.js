import { useLayoutEffect, useState } from 'react';

export const TICK_PX = 10.5;

// SVG charts scale with their card, so a fixed font size grows on wide screens. useTickFont is the font size, in
// the chart's own units, that keeps axis labels at the hotkey chart's TICK_PX on screen.
export const useTickFont = (viewBoxWidth) => {
  const [el, setEl] = useState(null);
  const [scale, setScale] = useState(1);
  useLayoutEffect(() => {
    if (!el || typeof ResizeObserver === 'undefined') return undefined;
    const update = () => setScale(el.getBoundingClientRect().width / viewBoxWidth || 1);
    update();
    const ro = new ResizeObserver(update);
    ro.observe(el);
    return () => ro.disconnect();
  }, [el, viewBoxWidth]);
  return [setEl, TICK_PX / scale];
};

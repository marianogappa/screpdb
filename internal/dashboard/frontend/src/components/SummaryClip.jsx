import React, { useEffect, useMemo, useState } from 'react';
import HdClipPlayer from './HdClipPlayer';
import { clampRegion, terrainCrop } from './EngineSnapshotMap';
import { captureView, clipWindow, clipFraming, fightFocus, clipSubject } from '../lib/hdClip';
import { useT } from '../lib/i18nContext';
import { formatDuration } from '../lib/formatters';

const ASPECT = 4 / 3;
const ZOOM = 1.35;

// shapedView is the region grown by ZOOM and widened or heightened to ASPECT, kept inside the map.
const shapedView = (region, width, height) => {
  let w = region.w * ZOOM;
  let h = region.h * ZOOM;
  if (w / h < ASPECT) w = h * ASPECT; else h = w / ASPECT;
  w = Math.min(w, width, height * ASPECT);
  h = w / ASPECT;
  return {
    x: Math.max(0, Math.min(width - w, region.x + region.w / 2 - w / 2)),
    y: Math.max(0, Math.min(height - h, region.y + region.h / 2 - h / 2)),
    w,
    h,
  };
};

// SummaryClip loops the turning point beside the Summary map, as tall as anchor (the map) and right
// aligned, and opens the event on a click. It shows nothing until the loop can play, and stays away when it
// cannot.
export default function SummaryClip({ replayId, event, mapWidth, mapHeight, anchor, onOpen }) {
  const t = useT();
  const [state, setState] = useState('loading');
  const [height, setHeight] = useState(0);
  const width = Number(mapWidth) || 0;
  const mapH = Number(mapHeight) || 0;
  const span = useMemo(() => clipWindow(event), [event]);
  const regionKey = event?.engine?.region ? ['x', 'y', 'w', 'h'].map((k) => event.engine.region[k]).join(',') : '';
  const view = useMemo(() => {
    if (!regionKey || !width || !mapH) return null;
    const [x, y, w, h] = regionKey.split(',').map(Number);
    return shapedView(clampRegion({ x, y, w, h }, width, mapH), width, mapH);
  }, [regionKey, width, mapH]);
  const capture = useMemo(() => (view ? captureView(view, width, mapH, 2) : null), [view, width, mapH]);
  const terrain = useMemo(() => (capture ? terrainCrop(replayId, capture, width, mapH) : null), [replayId, capture, width, mapH]);
  useEffect(() => { setState('loading'); }, [replayId, span?.from, span?.to, regionKey]);
  useEffect(() => {
    if (!anchor) return undefined;
    const ro = new ResizeObserver(([entry]) => setHeight(Math.round(entry.contentRect.height)));
    ro.observe(anchor);
    return () => ro.disconnect();
  }, [anchor]);
  if (!span || !view || !height || state === 'failed') return null;
  return (
    <button
      type="button"
      className={`summary-clip${state === 'ready' ? '' : ' summary-clip--loading'}`}
      data-opens-tab="events"
      style={{ height: `${height}px`, width: `${Math.round(height * ASPECT)}px` }}
      onClick={onOpen}
    >
      <HdClipPlayer
        replayId={replayId}
        window={span}
        view={view}
        capture={capture}
        focus={fightFocus(event)}
        subject={clipSubject(event)}
        framing={clipFraming(event)}
        terrain={terrain}
        style={{ left: 0, top: 0, width: '100%', height: '100%' }}
        onReady={() => setState('ready')}
        onFail={() => setState('failed')}
      />
      <span className="summary-clip-tag">{t('insight.why')} · {formatDuration(event.second)}</span>
    </button>
  );
}

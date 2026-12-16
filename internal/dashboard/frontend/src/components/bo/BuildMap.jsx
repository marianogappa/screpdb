import React, { useEffect, useMemo, useState } from 'react';
import EngineSnapshotMap from '../EngineSnapshotMap';
import { buildOrderColumns, frameCrop, snapToEngine } from '../../lib/buildOrderColumns';
import { FOE, VERDICT, YOU, fixedFrame, mmss } from '../../lib/boStory';

const ASPECT = 16 / 9;

export default function BuildMap({ replayId, group, foe, steps: timed, mapUrl, mapWidth, mapHeight, mapAlt }) {
  const [data, setData] = useState(null);
  const [snapshot, setSnapshot] = useState(null);
  const last = Math.max(0, ...(group.events || []).filter((e) => e.found).map((e) => Number(e.actual_second) || 0));
  useEffect(() => {
    let cancelled = false;
    fetch(`/api/custom/build-order/map-data?replay_id=${replayId}&player_id=${group.player_id}&until=${last + 30}`)
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => { if (!cancelled) setData(d); });
    return () => { cancelled = true; };
  }, [replayId, group.player_id, last]);
  const steps = useMemo(() => buildOrderColumns(group.events || [], data?.buildings || [], data?.source === 'engine').filter((c) => c.step && c.building), [group, data]);
  const buildings = useMemo(() => steps.map((c) => c.building), [steps]);
  const crop = useMemo(() => (data ? fixedFrame(frameCrop(data.start, buildings, mapWidth, mapHeight), ASPECT, mapWidth, mapHeight) : null), [data, buildings, mapWidth, mapHeight]);
  const second = last + 5;
  const event = useMemo(() => (crop ? { second, engine: { snapshot_second: second, region: crop } } : null), [crop, second]);
  const seconds = useMemo(() => [second], [second]);
  const colors = useMemo(() => new Map([[group.player_id, YOU], [foe?.player_id, FOE]]), [group.player_id, foe?.player_id]);
  const names = useMemo(() => new Map(), []);
  const snapped = useMemo(() => snapToEngine(buildings, snapshot, group.player_id), [buildings, snapshot, group.player_id]);
  if (!mapUrl || !event) return <div className="bst-map is-empty" />;
  const k = crop.w / 900;
  return (
    <div className="bst-map">
      <EngineSnapshotMap
        frameClassName="bo-map"
        replayId={replayId}
        event={event}
        eventSeconds={seconds}
        mapUrl={mapUrl}
        mapWidth={mapWidth}
        mapHeight={mapHeight}
        colorByPlayerId={colors}
        nameByPlayerId={names}
        mapAlt={mapAlt}
        onSnapshot={setSnapshot}
        overlay={snapped.map((b, i) => {
          const f = b.footprint;
          const verdict = timed.find((s) => s.id === `bo-${steps[i].step.key}`)?.verdict || 'none';
          return (
            <g key={`${b.building}-${b.second}`} className="bst-map-mark">
              <rect x={f.x} y={f.y} width={f.w} height={f.h} rx="4" fill="none" stroke={VERDICT[verdict]} strokeWidth="2" vectorEffect="non-scaling-stroke" />
              <rect x={f.x + f.w / 2 - 21 * k} y={f.y - 20 * k} width={42 * k} height={18 * k} rx={9 * k} fill="rgba(8,10,14,0.88)" />
              <text x={f.x + f.w / 2} y={f.y - 11 * k} fontSize={12 * k} textAnchor="middle" dominantBaseline="central" fill="#fff" fontWeight="700">{mmss(b.second + (Number(b.build_seconds) || 0))}</text>
            </g>
          );
        })}
      />
    </div>
  );
}

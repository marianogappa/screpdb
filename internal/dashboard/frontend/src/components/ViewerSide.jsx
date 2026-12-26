import React, { useEffect, useRef, useState } from 'react';
import { FOG_EXPLORED, FOG_HIDDEN, FOG_SEEN } from '../lib/hdFog';
import { useT } from '../lib/i18nContext';
import { upgradeLabel } from '../lib/calloutText';
import { cargoOf, cssOf, forEachDot, statOf, trackAt, workName, workOf, upgradesOf } from '../lib/hdClip';
import { unitName } from '../lib/boStory';
import { slugKey } from '../lib/i18n';
import { NO_UNITS, observerTakesBack } from '../lib/unitSelect';
import { getResourceIcon, getUnitIcon, getUpgradeIcon } from '../lib/gameAssets';

const NEUTRAL = 11;
const RESOURCE_CSS = '#4fd8f0';
const MINIMAP_FPS = 12;
// How dark the minimap is under each fog shade, as alpha: lit, explored, never seen.
const MINIMAP_SHADE = { [FOG_SEEN]: 0, [FOG_EXPLORED]: 130, [FOG_HIDDEN]: 235 };
const PANEL_MS = 150;
const MINIMAP_MOST_VW = 14;
const MINIMAP_MOST_VH = 30;
// The rest of the column is the controls', whose three views have to fit beside it.
const MINIMAP_MOST_OF_COLUMN = 48;

// ViewerMinimap is the game's minimap beside the Replay Viewer: the map, every unit as the game last sampled it
// and the camera's box, under the fog of war the viewer shows (stage.fog), which hides what it hides. A click or a drag on it moves the camera there. Its size sets the height of the column
// beside it, so the unit box's top meets its top and the controls' foot its foot.
export function ViewerMinimap({ stage, mapUrl, mapWidth, mapHeight, onLook }) {
  const t = useT();
  const canvasRef = useRef(null);
  const onLookRef = useRef(onLook);
  onLookRef.current = onLook;
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas || !mapWidth || !mapHeight) return undefined;
    const g = canvas.getContext('2d');
    let raf = 0;
    let last = 0;
    let drawn = null;
    let image = null;
    let size = '';
    let shadeCanvas = null;
    const img = new Image();
    img.onload = () => { image = img; drawn = null; };
    if (mapUrl) img.src = mapUrl;
    const paint = (now) => {
      raf = requestAnimationFrame(paint);
      if (now - last < 1000 / MINIMAP_FPS) return;
      last = now;
      const dpr = window.devicePixelRatio || 1;
      const w = Math.max(1, Math.round(canvas.clientWidth * dpr));
      const h = Math.max(1, Math.round(canvas.clientHeight * dpr));
      const s = stage?.current || {};
      const track = s.clip ? trackAt(s.clip.tracks, s.frame) : null;
      const cam = s.camera;
      const fog = s.fog;
      const key = [w, h, track, cam?.x, cam?.y, cam?.w, image, fog ? s.frame : ''].map(String).join(',');
      if (key === drawn && `${w}x${h}` === size) return;
      drawn = key;
      if (`${w}x${h}` !== size) {
        canvas.width = w;
        canvas.height = h;
        size = `${w}x${h}`;
      }
      g.fillStyle = '#05070b';
      g.fillRect(0, 0, w, h);
      if (image) g.drawImage(image, 0, 0, w, h);
      if (fog) {
        if (!shadeCanvas || shadeCanvas.width !== fog.tilesW || shadeCanvas.height !== fog.tilesH) {
          shadeCanvas = document.createElement('canvas');
          shadeCanvas.width = fog.tilesW;
          shadeCanvas.height = fog.tilesH;
        }
        const sg = shadeCanvas.getContext('2d');
        const pixels = sg.createImageData(fog.tilesW, fog.tilesH);
        for (let i = 0; i < fog.shade.length; i += 1) pixels.data[i * 4 + 3] = MINIMAP_SHADE[fog.shade[i]] ?? 0;
        sg.putImageData(pixels, 0, 0);
        g.imageSmoothingEnabled = false;
        g.drawImage(shadeCanvas, 0, 0, w, h);
        g.imageSmoothingEnabled = true;
      }
      const sx = w / mapWidth;
      const sy = h / mapHeight;
      if (track) {
        const least = Math.max(2, Math.round(1.5 * dpr));
        forEachDot(track, (tx, ty, tw, th, owner) => {
          const cx = (tx + tw / 2) * 32;
          const cy = (ty + th / 2) * 32;
          if (fog && (owner === NEUTRAL ? !fog.explored(cx, cy) : !fog.sees(cx, cy))) return;
          g.fillStyle = owner === NEUTRAL ? RESOURCE_CSS : cssOf(s.clip.colors[owner]);
          g.fillRect(Math.round(tx * 32 * sx), Math.round(ty * 32 * sy), Math.max(least, Math.round(tw * 32 * sx)), Math.max(least, Math.round(th * 32 * sy)));
        });
      }
      if (cam) {
        g.strokeStyle = '#ffffff';
        g.lineWidth = Math.max(1, dpr);
        g.strokeRect(cam.x * sx, cam.y * sy, cam.w * sx, cam.h * sy);
      }
    };
    raf = requestAnimationFrame(paint);
    return () => cancelAnimationFrame(raf);
  }, [stage, mapUrl, mapWidth, mapHeight]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return undefined;
    let dragging = false;
    const look = (e) => {
      const rect = canvas.getBoundingClientRect();
      if (!rect.width) return;
      onLookRef.current?.({
        x: Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width)) * mapWidth,
        y: Math.max(0, Math.min(1, (e.clientY - rect.top) / rect.height)) * mapHeight,
      });
    };
    const down = (e) => {
      if (e.button !== 0) return;
      dragging = true;
      canvas.setPointerCapture?.(e.pointerId);
      look(e);
    };
    const move = (e) => { if (dragging) look(e); };
    const up = () => { dragging = false; };
    canvas.addEventListener('pointerdown', down);
    canvas.addEventListener('pointermove', move);
    canvas.addEventListener('pointerup', up);
    canvas.addEventListener('pointercancel', up);
    return () => {
      canvas.removeEventListener('pointerdown', down);
      canvas.removeEventListener('pointermove', move);
      canvas.removeEventListener('pointerup', up);
      canvas.removeEventListener('pointercancel', up);
    };
  }, [mapWidth, mapHeight]);

  return (
    <canvas
      ref={canvasRef}
      className="viewer-minimap"
      style={{ aspectRatio: `${mapWidth} / ${mapHeight}`, width: `min(calc(${MINIMAP_MOST_VH}vh * ${mapWidth / mapHeight}), ${MINIMAP_MOST_VW}vw, ${MINIMAP_MOST_OF_COLUMN}cqw)` }}
      role="img"
      aria-label={t('viewer.minimap')}
    />
  );
}

function Meter({ label, value, most, kind }) {
  const share = most > 0 ? Math.max(0, Math.min(1, value / most)) : 0;
  return (
    <div className={`viewer-unit-meter viewer-unit-meter--${kind}`}>
      <span className="viewer-unit-meter-label">{label}</span>
      <span className="viewer-unit-meter-bar"><span style={{ width: `${share * 100}%` }} /></span>
      <span className="viewer-unit-meter-value">{most > 0 ? `${value}/${most}` : value}</span>
    </div>
  );
}

// WorkBox is what a unit is busy making, as the game's panel shows it: the picture of what is made, its name
// and how far along it is, then what is queued after it.
function WorkBox({ work, color }) {
  const t = useT();
  const upgrade = work.kind === 'research' || work.kind === 'upgrade';
  const icon = upgrade ? getUpgradeIcon(work.name) : getUnitIcon(work.name, { color });
  const name = upgrade ? t.server(`server.name.${slugKey(work.name)}`, work.name) : unitName(t, work.name);
  const share = Math.max(0, Math.min(1, work.done));
  return (
    <div className="viewer-unit-work">
      <div className="viewer-unit-work-now">
        {icon ? <img src={icon} alt="" /> : null}
        <div className="viewer-unit-work-what">
          <span>{work.kind === 'upgrade' && work.level > 1 ? `${name} ${work.level}` : name}</span>
          <span className="viewer-unit-meter-bar viewer-unit-work-bar"><span style={{ width: `${share * 100}%` }} /></span>
        </div>
        <strong>{Math.floor(share * 100)}%</strong>
      </div>
      {work.queue.length ? (
        <div className="viewer-unit-work-queue">
          {work.queue.map((q, i) => {
            const queued = getUnitIcon(q, { color });
            return <span key={i} className="viewer-unit-work-slot" title={unitName(t, q)}>{queued ? <img src={queued} alt="" /> : null}</span>;
          })}
        </div>
      ) : null}
    </div>
  );
}

// groupUpgrades is what a selection of units has between them: the levels reached, and the rest.
function groupUpgrades(clip, stats, frame) {
  const levels = new Map();
  const perks = new Set();
  for (const type of new Set(stats.map((st) => st.type))) {
    const has = upgradesOf(clip, type, stats[0].owner, frame);
    has.levels.filter((l) => l.level > 0).forEach((l) => levels.set(l.name, l));
    has.perks.forEach((p) => perks.add(p));
  }
  return { levels: [...levels.values()], perks: [...perks] };
}

// UpgradeRow is a unit's upgrades as the game's panel shows them: a picture and level for its weapons, armour and
// shields, then the ones bought once.
function UpgradeRow({ upgrades }) {
  const t = useT();
  if (!upgrades?.levels.length && !upgrades?.perks.length) return null;
  return (
    <div className="viewer-unit-upgrades">
      {upgrades.levels.map((l) => (
        <span key={l.name} className={`viewer-unit-upgrade${l.level ? '' : ' viewer-unit-upgrade--none'}`} title={upgradeLabel(t, { ...l, kind: 'upgrade' })}>
          <img src={getUpgradeIcon(l.name)} alt="" />
          <strong>{l.level ? `+${l.level}` : 0}</strong>
        </span>
      ))}
      {upgrades.perks.map((name) => (
        <span key={name} className="viewer-unit-upgrade" title={upgradeLabel(t, { name })}><img src={getUpgradeIcon(name)} alt="" /></span>
      ))}
    </div>
  );
}

const hpClass = (share) => (share > 2 / 3 ? 'high' : share > 1 / 3 ? 'mid' : 'low');

// CargoSlot is one unit in a transport, as the game's panel shows it: its picture and how much of it is left.
function CargoSlot({ unit, color }) {
  const icon = unit.typeName ? getUnitIcon(unit.typeName, { color }) : null;
  const hp = unit.mostHp > 0 ? Math.max(0, Math.min(1, unit.hp / unit.mostHp)) : 0;
  const shields = unit.mostShields > 0 ? Math.max(0, Math.min(1, unit.shields / unit.mostShields)) : null;
  return (
    <div className="viewer-unit-cargo-slot">
      {icon ? <img src={icon} alt="" /> : null}
      {shields != null ? <span className="viewer-unit-cargo-bar viewer-unit-cargo-bar--shields"><span style={{ width: `${shields * 100}%` }} /></span> : null}
      <span className={`viewer-unit-cargo-bar viewer-unit-cargo-bar--${hpClass(hp)}`}><span style={{ width: `${hp * 100}%` }} /></span>
    </div>
  );
}

// The box lifts for a moment as the reader picks something on the map, to lead the eye to what it says.
const PICKED_MS = 450;
const PICKED_LIFT = [
  { transform: 'none', borderColor: 'rgba(255, 255, 255, 0.12)', boxShadow: '0 0 0 rgba(16, 252, 24, 0)' },
  { transform: 'translateY(-4px) scale(1.03)', borderColor: '#10fc18', boxShadow: '0 6px 18px rgba(16, 252, 24, 0.35)', offset: 0.35 },
  { transform: 'none', borderColor: 'rgba(255, 255, 255, 0.12)', boxShadow: '0 0 0 rgba(16, 252, 24, 0)' },
];

// ViewerUnit is what the game shows of the units picked on the map (or, with none, stage.autoPicks: what the
// watched player has selected, or the unit the Observer clicked). One unit shows its name and owner, hit points, shields,
// energy and kills, and what it carries; several, as the game does, each one's icon and bars. All kept up as the game
// plays. Its box keeps its size with nothing in it, before a unit is
// picked and once the unit dies or leaves the view, so nothing around it moves. It lifts each time picks grows.
// In the Observer's view a pick is a quick look: the Observer's own picks come back after it (observerTakesBack).
export function ViewerUnit({ stage, selected, picks = 0, players, onGone }) {
  const boxRef = useRef(null);
  useEffect(() => {
    if (!picks || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    boxRef.current?.animate(PICKED_LIFT, { duration: PICKED_MS, easing: 'ease-out' });
  }, [picks]);
  // Where the Observer was when the reader picked what is selected.
  const pickedIn = useRef(null);
  useEffect(() => { pickedIn.current = null; }, [picks]);
  const onGoneRef = useRef(onGone);
  onGoneRef.current = onGone;
  const t = useT();
  const [shown, setShown] = useState(null);
  useEffect(() => {
    setShown(null);
    let lastKey = '';
    const met = new Set();
    const read = () => {
      const s = stage?.current || {};
      if (!selected.length || !s.observer) pickedIn.current = null;
      else if (!pickedIn.current) pickedIn.current = s.observer;
      else if (observerTakesBack(pickedIn.current, s.observer)) {
        pickedIn.current = null;
        onGoneRef.current?.(NO_UNITS);
        return;
      }
      const units = selected.length ? selected : s.autoPicks || [];
      const unit = units.length === 1 ? units[0] : 0;
      const track = s.clip ? trackAt(s.clip.tracks, s.frame) : null;
      // A unit that died or was loaded leaves the selection, as in the game. One not shown yet stays in it: the
      // moment it was selected for may still be loading.
      if (track && selected.length) {
        const here = new Set(selected.filter((u) => statOf(track, u)));
        const left = selected.filter((u) => here.has(u) || !met.has(u));
        here.forEach((u) => met.add(u));
        if (left.length < selected.length) {
          onGoneRef.current?.(left.length ? left : NO_UNITS);
          return;
        }
      }
      if (units.length > 1) {
        const group = units.map((u) => statOf(track, u)).filter(Boolean).map((st) => {
          const kind = s.clip.unitTypes.get(st.type);
          return { unit: st.unit, owner: st.owner, typeName: kind?.name || '', hp: st.hp, shields: st.shields, mostHp: kind?.hp || 0, mostShields: kind?.shields || 0 };
        });
        const owner = group.length ? [...(s.clip.slots || new Map())].find(([, slot]) => slot === group[0].owner)?.[0] : null;
        const next = { group, upgrades: groupUpgrades(s.clip, units.map((u) => statOf(track, u)).filter(Boolean), s.frame), owner, color: group.length ? cssOf(s.clip.colors[group[0].owner]) : '' };
        const key = JSON.stringify(next);
        if (key !== lastKey) {
          lastKey = key;
          setShown(next);
        }
        return;
      }
      if (!unit) {
        if (lastKey !== 'none') setShown(null);
        lastKey = 'none';
        return;
      }
      const stat = statOf(track, unit);
      const type = stat ? s.clip.unitTypes.get(stat.type) : null;
      const owner = stat ? [...(s.clip.slots || new Map())].find(([, slot]) => slot === stat.owner)?.[0] : null;
      const cargo = stat ? cargoOf(track, unit).map((c) => {
        const kind = s.clip.unitTypes.get(c.type);
        return { ...c, typeName: kind?.name || '', mostHp: kind?.hp || 0, mostShields: kind?.shields || 0 };
      }) : [];
      const work = stat ? workOf(track, unit) : null;
      const named = work ? {
        ...work,
        name: workName(s.clip.workNames, work.kind, work.what),
        queue: work.queue.map((q) => workName(s.clip.workNames, 'train', q)),
      } : null;
      const next = stat ? {
        ...stat,
        typeName: type?.name || '',
        most: type || { hp: 0, shields: 0 },
        noKills: Boolean(type?.noKills),
        noHp: Boolean(type?.noHp),
        resource: type?.resource || '',
        owner,
        color: cssOf(s.clip.colors[stat.owner]),
        cargo,
        work: named,
        upgrades: upgradesOf(s.clip, stat.type, stat.owner, s.frame),
      } : null;
      const key = next ? JSON.stringify(next) : 'gone';
      if (key === lastKey) return;
      lastKey = key;
      setShown(next);
    };
    read();
    const id = setInterval(read, PANEL_MS);
    return () => clearInterval(id);
  }, [stage, selected]);

  if (!shown) return <div ref={boxRef} className="viewer-unit viewer-unit--empty" aria-hidden="true" />;
  const player = players.find((p) => p.id === shown.owner);
  if (shown.group) {
    return (
      <div ref={boxRef} className="viewer-unit">
        <div className="viewer-unit-group">
          {shown.group.map((u) => <CargoSlot key={u.unit} unit={u} color={player?.css || shown.color} />)}
        </div>
        <strong className="viewer-unit-count">{shown.group.length}</strong>
        <UpgradeRow upgrades={shown.upgrades} />
      </div>
    );
  }
  const icon = shown.typeName ? getUnitIcon(shown.typeName, { color: player?.css || shown.color }) : null;
  return (
    <div ref={boxRef} className="viewer-unit">
      <div className="viewer-unit-head">
        {icon ? <img className="viewer-unit-icon" src={icon} alt="" /> : null}
        <div className="viewer-unit-title">
          <strong>{unitName(t, shown.typeName)}</strong>
          {player ? <span className="viewer-unit-owner" style={{ '--owner': player.css }}>{player.name}</span> : null}
        </div>
      </div>
      {shown.noHp ? null : <Meter label={t('viewer.hp')} value={shown.hp} most={shown.most.hp} kind="hp" />}
      {shown.most.shields > 0 ? <Meter label={t('viewer.shields')} value={shown.shields} most={shown.most.shields} kind="shields" /> : null}
      {shown.maxEnergy > 0 ? <Meter label={t('viewer.energy')} value={shown.energy} most={shown.maxEnergy} kind="energy" /> : null}
      {shown.work?.kind === 'resources' && shown.resource ? (
        <div className="viewer-unit-resource">
          <img src={getResourceIcon(shown.resource, player?.race)} alt="" />
          <span>{t(`viewer.${shown.resource}`)}</span>
          <strong>{shown.work.done}</strong>
        </div>
      ) : null}
      <div className="viewer-unit-foot">
        <UpgradeRow upgrades={shown.upgrades} />
        {shown.noKills ? null : <div className="viewer-unit-kills"><span>{t('viewer.kills')}</span><strong>{shown.kills}</strong></div>}
      </div>
      {shown.work && shown.work.kind !== 'resources' && shown.work.name ? <WorkBox work={shown.work} color={player?.css || shown.color} /> : null}
      {shown.cargo.length ? (
        <div className="viewer-unit-cargo">
          {shown.cargo.map((c, i) => <CargoSlot key={i} unit={c} color={player?.css || shown.color} />)}
        </div>
      ) : null}
    </div>
  );
}

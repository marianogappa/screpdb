import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { formatDuration } from '../lib/formatters';
import { MUSIC_TRACKS, TITLE_MAX, TRANSITIONS, bitrate, clampTrim, clipSeconds, fileName, moveItem, timeline, videoSize } from '../lib/reel';
import { calloutLabel } from '../lib/calloutText';
import { bindAll, canExport, createStage, drawReel, encodeMp4, itemSeconds, loadClipData, mixAudio } from '../lib/reelRender';

const PREVIEW = { landscape: [960, 540], portrait: [540, 960] };
const BLIZZARD_NOTICE = 'StarCraft © Blizzard Entertainment, Inc. All rights reserved.';
const SAVE_DELAY_MS = 600;
const MIX_DELAY_MS = 450;
const CLOCK_MS = 100;
const AUDIO_BITRATE = 192000;

const megabytes = (bits) => `${Math.max(0.1, bits / 8 / 1e6).toFixed(bits / 8 / 1e6 < 10 ? 1 : 0)} MB`;

function TrimBar({ item, playhead, titleInput, onTrim, onSeek }) {
  const t = useT();
  const ref = useRef(null);
  const length = itemSeconds(item);
  const pct = (s) => `${(s / length) * 100}%`;
  const drag = (which) => (e) => {
    e.preventDefault();
    const box = ref.current.getBoundingClientRect();
    const move = (ev) => {
      const s = Math.max(0, Math.min(length, ((ev.clientX - box.left) / box.width) * length));
      const [tin, tout] = which === 'in' ? clampTrim(length, s, item.trimOut) : clampTrim(length, item.trimIn, length - s);
      onTrim(tin, tout, which);
    };
    const up = () => {
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up);
  };
  const keep = length - item.trimIn - item.trimOut;
  return (
    <div className="video-trim">
      <div className="video-trim-head">
        <ScissorsIcon />
        <span className="video-trim-label">{t('video.trimClip')}</span>
        {titleInput || <span className="video-trim-title" title={item.title}>{item.title}</span>}
      </div>
      <div
        className="video-trim-track"
        ref={ref}
        onPointerDown={(e) => {
          if (e.target !== e.currentTarget) return;
          const box = ref.current.getBoundingClientRect();
          onSeek(((e.clientX - box.left) / box.width) * length - item.trimIn);
        }}
      >
        <div className="video-trim-cut" style={{ left: 0, width: pct(item.trimIn) }} />
        <div className="video-trim-cut" style={{ right: 0, width: pct(item.trimOut) }} />
        <div className="video-trim-keep" style={{ left: pct(item.trimIn), width: pct(keep) }} />
        <button type="button" className="video-trim-handle video-trim-handle--in" style={{ left: pct(item.trimIn) }} onPointerDown={drag('in')} aria-label={t('video.trimStart')} />
        <button type="button" className="video-trim-handle video-trim-handle--out" style={{ left: pct(length - item.trimOut) }} onPointerDown={drag('out')} aria-label={t('video.trimEnd')} />
        {playhead != null ? <div className="video-trim-playhead" style={{ left: pct(item.trimIn + playhead) }} /> : null}
      </div>
      <div className="video-trim-legend">
        <span>{formatDuration(item.trimIn)}</span>
        <span>{formatDuration(length - item.trimOut)}</span>
      </div>
    </div>
  );
}

const ScissorsIcon = () => (
  <svg viewBox="0 0 16 16" width="13" height="13" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round">
    <circle cx="4" cy="4.5" r="2" />
    <circle cx="4" cy="11.5" r="2" />
    <path d="M5.7 5.6L14 12M5.7 10.4L14 4" />
  </svg>
);

const EyeIcon = ({ off = false }) => (
  <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
    <path d="M1.5 8s2.4-4.5 6.5-4.5S14.5 8 14.5 8 12.1 12.5 8 12.5 1.5 8 1.5 8z" />
    <circle cx="8" cy="8" r="2" />
    {off ? <path d="M2.5 13.5l11-11" /> : null}
  </svg>
);

const TrashIcon = () => (
  <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
    <path d="M2.5 4h11M6.5 4V2.5h3V4M4 4l.7 9.5h6.6L12 4M6.8 6.5v4.5M9.2 6.5v4.5" />
  </svg>
);

const CrossIcon = () => (
  <svg viewBox="0 0 16 16" width="13" height="13" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round">
    <path d="M4 4l8 8M12 4l-8 8" />
  </svg>
);

const RestoreIcon = () => (
  <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
    <path d="M3 8a5 5 0 1 0 1.5-3.6M3 2.5v2.5h2.5" />
  </svg>
);

const Chevron = ({ left = false }) => (
  <svg viewBox="0 0 10 16" width="9" height="14" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
    <path d={left ? 'M7.5 2.5 2.5 8l5 5.5' : 'M2.5 2.5 7.5 8l-5 5.5'} />
  </svg>
);

function Segmented({ value, options, onChange, disabled }) {
  return (
    <div className="video-segmented" role="radiogroup">
      {options.map(([key, label]) => (
        <button key={key} type="button" role="radio" aria-checked={value === key} className={value === key ? 'is-on' : ''} disabled={disabled} onClick={() => onChange(key)}>{label}</button>
      ))}
    </div>
  );
}

// VideoExportModal previews and downloads clips of game events as one MP4: a single event, or the highlight
// reel (reel), whose order, titles and trims it saves through onSave as they change. What the preview shows,
// the file has: same frames, titles, watermark, transitions and sound.
// summary is a whole game's clips in their order: each can be left out or put back, none moved or removed.
export default function VideoExportModal({ sources, reel = false, summary = false, version, defaultTrack, raceName, onClose, onSave, onRemove }) {
  const t = useT();
  const [items, setItems] = useState(() => sources.map((s) => ({ ...s, trimIn: s.trimIn || 0, trimOut: s.trimOut || 0, data: null, failed: false })));
  const [shape, setShape] = useState('landscape');
  const [quality, setQuality] = useState('high');
  const [titles, setTitles] = useState(true);
  const [overlays, setOverlays] = useState(true);
  const [sound, setSound] = useState(false);
  const [music, setMusic] = useState(true);
  const [track, setTrack] = useState(defaultTrack || MUSIC_TRACKS[0]);
  const several = reel || summary;
  const [transition, setTransition] = useState(several ? 'crossfade' : 'cut');
  const [selected, setSelected] = useState(0);
  const [playing, setPlaying] = useState(true);
  const [clock, setClock] = useState(0);
  const [job, setJob] = useState(null);
  const supported = canExport();
  const busy = Boolean(job?.controller);

  const sourceKeys = sources.map((s) => s.key).join('|');
  useEffect(() => {
    setItems((current) => sources.map((s) => current.find((c) => c.key === s.key) || { ...s, trimIn: s.trimIn || 0, trimOut: s.trimOut || 0, data: null, failed: false }));
  }, [sourceKeys]); // eslint-disable-line react-hooks/exhaustive-deps
  const asked = useRef(new Set());
  useEffect(() => {
    items.forEach((item) => {
      if (item.data || item.failed || asked.current.has(item.key)) return;
      asked.current.add(item.key);
      loadClipData(item)
        .then((data) => setItems((current) => current.map((c) => (c.key === item.key ? { ...c, data } : c))))
        .catch(() => setItems((current) => current.map((c) => (c.key === item.key ? { ...c, failed: true } : c))));
    });
  }, [items]);

  const playable = useMemo(() => items.filter((i) => i.data && !i.skip), [items]);
  const line = useMemo(() => timeline(playable.map((i) => clipSeconds(itemSeconds(i), i.trimIn, i.trimOut)), transition), [playable, transition]);
  const opts = useMemo(() => ({ titles, overlays, calloutLabel: (c) => calloutLabel(t, c), notice: BLIZZARD_NOTICE, brand: /^v?\d/.test(String(version || '')) ? `screpdb v${String(version).replace(/^v/, '')}` : 'screpdb' }), [titles, overlays, version, t]);
  const narrowest = useMemo(() => Math.min(...playable.map((i) => i.data.narrowest[shape])), [playable, shape]);
  const size = videoSize(quality, shape, Number.isFinite(narrowest) ? narrowest : 0);
  const estimate = megabytes((bitrate(quality, size) + (sound || music ? AUDIO_BITRATE : 0)) * line.total);
  const loading = items.some((i) => !i.data && !i.failed);

  const [stage, setStage] = useState(null);
  useEffect(() => {
    const [w, h] = PREVIEW[shape];
    const s = createStage(w, h);
    setStage(s);
    return () => s?.dispose();
  }, [shape]);
  const [bound, setBound] = useState(0);
  useEffect(() => {
    if (!stage || !playable.length) return undefined;
    let cancelled = false;
    bindAll(stage, playable).then(() => { if (!cancelled) setBound((n) => n + 1); });
    return () => { cancelled = true; };
  }, [stage, playable]);

  const canvasRef = useRef(null);
  const live = useRef({});
  live.current = { stage, playable, line, opts, playing: playing && !busy, busy, version: (live.current.version || 0) + 1 };
  const timeRef = useRef(0);
  const audio = useRef({ ctx: null, buffer: null, source: null, startedAt: 0 });

  const stopAudio = () => {
    try { audio.current.source?.stop(); } catch { /* already stopped */ }
    audio.current.source = null;
  };
  const startAudio = (at) => {
    stopAudio();
    const a = audio.current;
    if (!a.ctx || !a.buffer || !live.current.playing) return;
    if (a.ctx.state === 'suspended') a.ctx.resume().catch(() => {});
    const src = a.ctx.createBufferSource();
    src.buffer = a.buffer;
    src.connect(a.ctx.destination);
    src.start(0, Math.max(0, Math.min(at, a.buffer.duration - 0.01)));
    a.source = src;
    a.startedAt = a.ctx.currentTime - at;
  };
  const seek = (s) => {
    timeRef.current = Math.max(0, Math.min(s, Math.max(0, line.total - 0.01)));
    setClock(timeRef.current);
    startAudio(timeRef.current);
  };

  useEffect(() => {
    let raf = 0;
    let last = 0;
    let shown = 0;
    let drawn = null;
    const tick = (now) => {
      const { stage: s, playable: list, line: l, opts: o, playing: on, busy: exporting, version } = live.current;
      // A still preview is not drawn again, and none while exporting, which needs the GPU to itself.
      const still = drawn && drawn.version === version && drawn.at === timeRef.current;
      if (s && l.total > 0 && !exporting && (on || !still)) {
        if (on && last) {
          timeRef.current += (now - last) / 1000;
          if (timeRef.current >= l.total) {
            timeRef.current = 0;
            startAudio(0);
          }
        }
        drawReel(s, list, l, timeRef.current, o);
        drawn = { version, at: timeRef.current };
        const c = canvasRef.current;
        if (c) {
          if (c.width !== s.width || c.height !== s.height) { c.width = s.width; c.height = s.height; }
          c.getContext('2d').drawImage(s.out, 0, 0);
        }
        if (now - shown > CLOCK_MS) { shown = now; setClock(timeRef.current); }
      }
      last = now;
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [bound]); // eslint-disable-line react-hooks/exhaustive-deps

  const mixKey = `${sound}|${music}|${track}|${titles}|${shape}|${transition}|${playable.map((i) => `${i.key}:${i.short}:${i.trimIn}:${i.trimOut}`).join(',')}`;
  useEffect(() => {
    audio.current.buffer = null;
    stopAudio();
    if (!playable.length || (!sound && !music)) return undefined;
    let cancelled = false;
    const timer = setTimeout(() => {
      mixAudio(playable, line, { sound, music, track, titles, shape }).then((buf) => {
        if (cancelled) return;
        audio.current.buffer = buf;
        startAudio(timeRef.current);
      }).catch(() => {});
    }, MIX_DELAY_MS);
    return () => { cancelled = true; clearTimeout(timer); };
  }, [mixKey]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (playing && !busy) {
      if (!audio.current.ctx) {
        const Ctx = window.AudioContext || window.webkitAudioContext;
        audio.current.ctx = Ctx ? new Ctx() : null;
      }
      audio.current.ctx?.resume?.();
      startAudio(timeRef.current);
    } else {
      stopAudio();
    }
  }, [playing, busy]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => () => { stopAudio(); audio.current.ctx?.close?.(); }, []);

  const editKey = items.map((i) => `${i.key}:${i.title}:${i.short}:${i.trimIn}:${i.trimOut}:${i.skip}`).join('|');
  const firstEdit = useRef(true);
  useEffect(() => {
    if (!reel || !onSave) return undefined;
    if (firstEdit.current) { firstEdit.current = false; return undefined; }
    const timer = setTimeout(() => onSave(items), SAVE_DELAY_MS);
    return () => clearTimeout(timer);
  }, [editKey]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape' && !busy) onClose();
      if (e.key === ' ' && e.target === document.body) { e.preventDefault(); setPlaying((p) => !p); }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [busy, onClose]);

  const stripRef = useRef(null);
  useEffect(() => {
    stripRef.current?.children[selected]?.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'smooth' });
  }, [selected]);
  const current = items[Math.min(selected, items.length - 1)];
  const currentIndex = current ? playable.indexOf(current) : -1;
  const startOf = (i) => (i >= 0 ? line.starts[i] : 0);
  const playhead = currentIndex >= 0 && clock >= startOf(currentIndex) && clock < startOf(currentIndex) + line.durations[currentIndex] ? clock - startOf(currentIndex) : null;
  const update = (key, patch) => setItems((list) => list.map((i) => (i.key === key ? { ...i, ...patch } : i)));
  const titleInput = current ? (
    <input
      type="text"
      className="video-title-input"
      value={current.title || ''}
      maxLength={TITLE_MAX}
      disabled={busy || !titles}
      onChange={(e) => update(current.key, { title: e.target.value })}
      aria-label={t('video.titleLabel')}
    />
  ) : null;
  const select = (i) => {
    setSelected(i);
    const at = playable.indexOf(items[i]);
    if (at >= 0) seek(startOf(at));
  };
  const reorder = (from, to) => {
    setItems((list) => moveItem(list, from, to));
    setSelected(to);
  };

  const download = async () => {
    const controller = new AbortController();
    setPlaying(false);
    setJob({ controller, progress: 0 });
    const out = createStage(size.width, size.height, { export: true });
    try {
      if (!out) throw new Error('WebGL');
      await bindAll(out, playable);
      const audioBuffer = await mixAudio(playable, line, { sound, music, track, titles, shape });
      const blob = await encodeMp4({ stage: out, items: playable, line, opts, audio: audioBuffer, quality, signal: controller.signal, onProgress: (p) => setJob((j) => (j?.controller === controller ? { ...j, progress: p } : j)) });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = fileName(summary ? t('video.summaryTitle') : reel ? t('video.reelFile') : playable[0]?.title);
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 60000);
      setJob({ done: true });
    } catch (err) {
      setJob(err?.name === 'AbortError' ? null : { error: String(err?.message || err) });
    } finally {
      out?.dispose();
    }
  };

  const trackLabel = (name) => {
    const m = /^([a-z]+)(\d)$/.exec(name);
    return m ? `${raceName ? raceName(m[1]) : m[1]} ${m[2]}` : name;
  };

  return (
    <div className="modal-overlay video-modal-overlay">
      <div className="modal-content video-modal" role="dialog" aria-modal="true" aria-labelledby="video-modal-title">
        <div className="modal-header">
          <h2 id="video-modal-title">{t(summary ? 'video.summaryTitle' : reel ? 'video.reelTitle' : 'video.title')}</h2>
          <button type="button" className="btn-close" onClick={() => { job?.controller?.abort(); onClose(); }} aria-label={t('feedback.close')}>×</button>
        </div>
        <div className="video-modal-body">
          <div className="video-modal-main">
            <div className={`video-preview video-preview--${shape}`}>
              <canvas ref={canvasRef} className="video-preview-canvas" onClick={() => setPlaying((p) => !p)} />
              {loading && !playable.length ? <div className="video-preview-note">{t('video.loading')}</div> : null}
              {!loading && !playable.length ? <div className="video-preview-note">{t('video.noClips')}</div> : null}
            </div>
            <div className="video-transport">
              <button type="button" className="video-play" onClick={() => setPlaying((p) => !p)} disabled={busy || !playable.length} aria-label={t(playing ? 'video.pause' : 'video.play')}>
                {playing && !busy ? '❚❚' : '▶'}
              </button>
              <div className="video-scrub-wrap">
              {several && currentIndex >= 0 && line.total > 0 ? (
                <span className="video-scrub-clip" style={{ left: `${(startOf(currentIndex) / line.total) * 100}%`, width: `${(line.durations[currentIndex] / line.total) * 100}%` }} />
              ) : null}
              <input
                type="range"
                className="video-scrub"
                style={{ '--fill': `${line.total > 0 ? (Math.min(clock, line.total) / line.total) * 100 : 0}%` }}
                min={0}
                max={Math.max(0.01, line.total)}
                step={0.01}
                value={Math.min(clock, line.total)}
                onChange={(e) => seek(Number(e.target.value))}
                disabled={busy || !playable.length}
                aria-label={t('video.position')}
              />
              </div>
              <span className="video-clock">{formatDuration(clock)} / {formatDuration(line.total)}</span>
            </div>
            {several ? (
              <ol className="video-strip" ref={stripRef} onWheel={(e) => { if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) e.currentTarget.scrollLeft += e.deltaY; }}>
                {items.map((item, i) => (
                  <li
                    key={item.key}
                    className={`video-strip-card${i === selected && !item.skip ? ' is-selected' : ''}${item.failed ? ' is-failed' : ''}${item.skip ? ' is-skipped' : ''}`}
                    draggable={reel && !busy}
                    onDragStart={(e) => { e.dataTransfer.setData('text/plain', String(i)); e.dataTransfer.effectAllowed = 'move'; }}
                    onDragOver={(e) => e.preventDefault()}
                    onDrop={(e) => { e.preventDefault(); if (reel) reorder(Number(e.dataTransfer.getData('text/plain')), i); }}
                    onClick={() => (item.skip ? update(item.key, { skip: false }) : select(i))}
                  >
                    {reel ? <button type="button" className="video-strip-move" disabled={busy || i === 0} onClick={(e) => { e.stopPropagation(); reorder(i, i - 1); }} aria-label={t('video.moveEarlier')} data-tip={t('video.moveEarlier')}><Chevron left /></button> : null}
                    <span className="video-strip-body">
                      <span className="video-strip-foot">
                        <span className="video-strip-index">{String(i + 1).padStart(2, '0')}</span>
                        <span className="video-strip-len">{item.data ? formatDuration(clipSeconds(itemSeconds(item), item.trimIn, item.trimOut)) : item.failed ? t('video.clipFailed') : '…'}</span>
                        <button
                          type="button"
                          className="video-strip-skip"
                          disabled={busy}
                          onClick={(e) => { e.stopPropagation(); update(item.key, { skip: !item.skip }); }}
                          aria-label={t(item.skip ? 'video.restore' : 'video.remove')}
                          data-tip={t(item.skip ? 'video.restore' : 'video.remove')}
                        >
                          {summary ? <EyeIcon off={!item.skip} /> : item.skip ? <RestoreIcon /> : <TrashIcon />}
                        </button>
                        {item.skip && onRemove ? (
                          <button
                            type="button"
                            className="video-strip-skip video-strip-remove"
                            disabled={busy}
                            onClick={(e) => { e.stopPropagation(); onRemove(item); }}
                            aria-label={t('video.removeForGood')}
                            data-tip={t('video.removeForGood')}
                          >
                            <CrossIcon />
                          </button>
                        ) : null}
                      </span>
                      <span className="video-strip-title" title={item.title}>{item.title}</span>
                    </span>
                    {reel ? <button type="button" className="video-strip-move" disabled={busy || i === items.length - 1} onClick={(e) => { e.stopPropagation(); reorder(i, i + 1); }} aria-label={t('video.moveLater')} data-tip={t('video.moveLater')}><Chevron /></button> : null}
                  </li>
                ))}
              </ol>
            ) : null}
            {current?.data && !current.skip ? (
              <TrimBar
                item={current}
                playhead={playhead}
                titleInput={several ? titleInput : null}
                onSeek={(s) => seek(startOf(currentIndex) + Math.max(0, s))}
                onTrim={(trimIn, trimOut, which) => {
                  update(current.key, { trimIn, trimOut });
                  const at = playable.indexOf(current);
                  const d = clipSeconds(itemSeconds(current), trimIn, trimOut);
                  timeRef.current = startOf(at) + (which === 'in' ? 0 : Math.max(0, d - 1));
                }}
              />
            ) : null}
          </div>
          <aside className="video-options">
            <label className="video-field">
              <span className="video-label">{t('video.shape')}</span>
              <Segmented value={shape} disabled={busy} onChange={setShape} options={[['landscape', t('video.landscape')], ['portrait', t('video.portrait')]]} />
            </label>
            <label className="video-field">
              <span className="video-label">{t('video.quality')}</span>
              <Segmented value={quality} disabled={busy} onChange={setQuality} options={[['high', t('video.high')], ['small', t('video.small')]]} />
              <span className="video-hint">{size.width}×{size.height} · {t('video.about', { size: estimate })}</span>
            </label>
            <div className="video-field">
              <label className="video-check">
                <input type="checkbox" checked={titles} disabled={busy} onChange={(e) => setTitles(e.target.checked)} />
                <span>{t('video.showTitle')}</span>
              </label>
              {several ? null : titleInput}
            </div>
            <label className="video-check">
              <input type="checkbox" checked={overlays} disabled={busy} onChange={(e) => setOverlays(e.target.checked)} />
              <span>{t('video.overlays')}</span>
            </label>
            <label className="video-check">
              <input type="checkbox" checked={sound} disabled={busy} onChange={(e) => setSound(e.target.checked)} />
              <span>{t('video.sound')}</span>
            </label>
            <div className="video-field">
              <label className="video-check">
                <input type="checkbox" checked={music} disabled={busy} onChange={(e) => setMusic(e.target.checked)} />
                <span>{t('video.music')}</span>
              </label>
              {music ? (
                <>
                  <select className="video-select" value={track} disabled={busy} onChange={(e) => setTrack(e.target.value)} aria-label={t('video.music')}>
                    {MUSIC_TRACKS.map((name) => <option key={name} value={name}>{trackLabel(name)}</option>)}
                  </select>
                  <span className="video-hint">{t('video.musicNote')}</span>
                </>
              ) : null}
            </div>
            {several ? (
              <label className="video-field">
                <span className="video-label">{t('video.transition')}</span>
                <select className="video-select" value={transition} disabled={busy} onChange={(e) => setTransition(e.target.value)}>
                  {TRANSITIONS.map((name) => <option key={name} value={name}>{t(`video.transitions.${name}`)}</option>)}
                </select>
              </label>
            ) : null}
            <div className="video-actions">
              {!supported ? <p className="video-error">{t('video.unsupported')}</p> : null}
              {job?.error ? <p className="video-error">{t('video.failed', { error: job.error })}</p> : null}
              {busy ? (
                <>
                  <div className="video-progress"><div style={{ width: `${Math.round((job.progress || 0) * 100)}%` }} /></div>
                  <span className="video-hint">{t('video.encoding', { percent: Math.round((job.progress || 0) * 100) })}</span>
                  <button type="button" className="video-secondary" onClick={() => job.controller.abort()}>{t('video.stop')}</button>
                </>
              ) : (
                <button type="button" className="video-primary" disabled={!supported || loading || !playable.length} onClick={download}>
                  {t('video.download')}
                </button>
              )}
              {job?.done ? <span className="video-hint">{t('video.done')}</span> : null}
            </div>
          </aside>
        </div>
      </div>
    </div>
  );
}

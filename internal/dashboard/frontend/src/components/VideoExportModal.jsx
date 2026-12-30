import React, { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { useT } from '../lib/i18nContext';
import { formatDuration } from '../lib/formatters';
import { MUSIC_TRACKS, TITLE_MAX, TRANSITIONS, TRANSITION_SECONDS, bitrate, clampTrim, clipAt, clipSeconds, fileName, timeline, titleSpan, titledSecond, videoSize } from '../lib/reel';
import { calloutLabel } from '../lib/calloutText';
import { budgetReel, reelLimit } from '../lib/reelBudget';
import { bindAll, canEncodeAudio, canExport, createStage, cutTo, drawReel, encodeMp4, forgetMusic, itemSeconds, loadClipData, mixAudio, otherSeconds, reelReady } from '../lib/reelRender';

const PREVIEW = { landscape: [960, 540], portrait: [540, 960] };
const BLIZZARD_NOTICE = 'StarCraft © Blizzard Entertainment, Inc. All rights reserved.';
const MIX_DELAY_MS = 450;
const CLOCK_MS = 100;
const CLIPS_AT_ONCE = 2;
// How far inside a clip's end its last frame is held while its end is trimmed.
const EDGE_SECONDS = 0.05;
const AUDIO_BITRATE = 192000;

const megabytes = (bits) => `${Math.max(0.1, bits / 8 / 1e6).toFixed(bits / 8 / 1e6 < 10 ? 1 : 0)} MB`;

function TrimBar({ item, playhead, titleInput, lengthButton, onTrim, onSeek }) {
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
        {lengthButton}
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

// LengthButton switches a clip between its cut and its whole length; a clip with nothing more to show has none.
function LengthButton({ item, disabled, onToggle }) {
  const t = useT();
  const seconds = otherSeconds(item);
  if (!seconds) return null;
  const tip = t(item.longer ? 'video.shorter' : 'video.longer', { length: formatDuration(seconds) });
  return (
    <button
      type="button"
      className={`video-length${item.longer ? ' is-on' : ''}`}
      disabled={disabled}
      aria-pressed={item.longer}
      aria-label={tip}
      data-tip={tip}
      onClick={(e) => { e.stopPropagation(); onToggle(); }}
    >
      <LengthIcon longer={item.longer} />
    </button>
  );
}

const LengthIcon = ({ longer }) => (
  <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
    <path d={longer ? 'M1 8h5M3.5 5.5L6 8l-2.5 2.5M15 8h-5M12.5 5.5L10 8l2.5 2.5' : 'M6.5 8H1M3.5 5.5L1 8l2.5 2.5M9.5 8H15M12.5 5.5L15 8l-2.5 2.5'} />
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

// VideoExportModal previews and downloads clips of game events as one MP4: a single event, or (summary) a
// whole game's clips in their order, each of which can be left out or put back. What the preview shows, the
// file has: same frames, titles, watermark, transitions and sound. A summary is held to a length its game asks
// for: the clips left out of it to fit wait in the strip, switched off.
export default function VideoExportModal({ sources, summary = false, gameSeconds = 0, version, defaultTrack, raceName, onClose }) {
  const t = useT();
  const [items, setItems] = useState(() => sources.map((s) => ({ ...s, trimIn: s.trimIn || 0, trimOut: s.trimOut || 0, data: null, failed: false })));
  const [shape, setShape] = useState('landscape');
  const [quality, setQuality] = useState('high');
  const [titles, setTitles] = useState(true);
  const [overlays, setOverlays] = useState(true);
  const [sound, setSound] = useState(false);
  const [music, setMusic] = useState(false);
  const [track, setTrack] = useState(defaultTrack || MUSIC_TRACKS[0]);
  const [transition, setTransition] = useState(summary ? 'crossfade' : 'cut');
  const [selected, setSelected] = useState(0);
  const [playing, setPlaying] = useState(true);
  const [clock, setClock] = useState(0);
  const [job, setJob] = useState(null);
  const supported = canExport();
  const [audible, setAudible] = useState(true);
  useEffect(() => {
    canEncodeAudio().then((can) => {
      setAudible(can);
      if (!can) { setSound(false); setMusic(false); }
    });
  }, []);
  const noAudio = audible ? {} : { 'data-tip': t('video.noAudio') };
  useEffect(() => forgetMusic, []);
  const busy = Boolean(job?.controller);

  const sourceKeys = sources.map((s) => s.key).join('|');
  useEffect(() => {
    setItems((current) => sources.map((s) => current.find((c) => c.key === s.key) || { ...s, trimIn: s.trimIn || 0, trimOut: s.trimOut || 0, data: null, failed: false }));
  }, [sourceKeys]); // eslint-disable-line react-hooks/exhaustive-deps
  const live = useRef({});
  // The first clip loads alone, art and all, to play as soon as it can, and the rest behind it.
  const loaded = useRef(new Set());
  useEffect(() => {
    const stop = new AbortController();
    const queue = sources.filter((s) => !loaded.current.has(s.key));
    const loadNext = async () => {
      const source = queue.shift();
      if (!source || stop.signal.aborted) return false;
      const got = await loadClipData(source, stop.signal).then((data) => ({ data }), () => ({ failed: true }));
      if (got.data) await live.current.stage?.bind(got.data).catch(() => {});
      if (stop.signal.aborted) return false;
      loaded.current.add(source.key);
      setItems((current) => current.map((c) => (c.key === source.key ? { ...c, ...got } : c)));
      return true;
    };
    const loadRest = async () => { while (await loadNext()); }; // eslint-disable-line no-await-in-loop
    loadNext().then(() => { for (let i = 0; i < CLIPS_AT_ONCE; i += 1) loadRest(); });
    return () => stop.abort();
  }, [sourceKeys]); // eslint-disable-line react-hooks/exhaustive-deps

  const timeRef = useRef(0);
  const resume = useRef(null);
  const loading = items.some((i) => !i.data && !i.failed);
  // The reel is fitted once, when every clip's length is known; from then on it is the user's to change. Until then
  // the clips loaded so far play, and it goes on from the same moment of the same clip.
  const [fitted, setFitted] = useState(!summary);
  useEffect(() => {
    if (fitted || loading) return;
    const used = items.filter((i) => i.data && !i.skip);
    const plan = budgetReel(used.map((i) => ({ event: i.event, seconds: itemSeconds(i), full: i.data.seconds, needs: i.data.plan?.seconds ?? i.data.seconds })), reelLimit(gameSeconds), TRANSITION_SECONDS[transition] || 0);
    const cuts = new Map(used.map((i, at) => [i.key, { skip: plan[at].skip, ...(plan[at].skip || i.longer ? {} : { cut: cutTo(i, plan[at].seconds) }) }]));
    setItems((current) => current.map((i) => ({ ...i, ...cuts.get(i.key) })));
    setFitted(true);
    const at = playable.length ? clipAt(line, timeRef.current) : -1;
    resume.current = at >= 0 ? { key: playable[at].key, local: timeRef.current - line.starts[at] } : null;
  }, [fitted, loading]); // eslint-disable-line react-hooks/exhaustive-deps
  const playable = useMemo(() => {
    const waiting = items.findIndex((i) => !i.data && !i.failed);
    return (waiting < 0 ? items : items.slice(0, waiting)).filter((i) => i.data && !i.skip);
  }, [items]);
  const line = useMemo(() => timeline(playable.map((i) => clipSeconds(itemSeconds(i), i.trimIn, i.trimOut)), transition), [playable, transition]);
  const opts = useMemo(() => ({ titles, overlays, calloutLabel: (c) => calloutLabel(t, c), notice: BLIZZARD_NOTICE, brand: /^v?\d/.test(String(version || '')) ? `screpdb v${String(version).replace(/^v/, '')}` : 'screpdb' }), [titles, overlays, version, t]);
  const narrowest = useMemo(() => Math.min(...playable.map((i) => i.data.narrowest[shape])), [playable, shape]);
  const size = videoSize(quality, shape, Number.isFinite(narrowest) ? narrowest : 0);
  const estimate = megabytes((bitrate(quality, size) + (sound || music ? AUDIO_BITRATE : 0)) * line.total);

  const [stage, setStage] = useState(null);
  useEffect(() => {
    const [w, h] = PREVIEW[shape];
    const s = createStage(w, h);
    setStage(s);
    return () => s?.dispose();
  }, [shape]);
  // A clip bound renders again, so a paused preview is drawn with it.
  const [, setBound] = useState(0);
  useEffect(() => {
    if (!stage || !playable.length) return undefined;
    let cancelled = false;
    bindAll(stage, playable).then(() => { if (!cancelled) setBound((n) => n + 1); });
    return () => { cancelled = true; };
  }, [stage, playable]);

  const canvasRef = useRef(null);
  live.current = { stage, playable, line, opts, playing: playing && !busy, busy, more: loading || !fitted, version: (live.current.version || 0) + 1 };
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

  useLayoutEffect(() => {
    if (!fitted || !resume.current) return;
    const { key, local } = resume.current;
    resume.current = null;
    const from = items.findIndex((i) => i.key === key);
    const at = playable.findIndex((i) => items.indexOf(i) >= from);
    if (at < 0) return;
    seek(line.starts[at] + (playable[at].key === key ? Math.min(local, line.durations[at] - EDGE_SECONDS) : 0));
  }, [fitted, line]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    let raf = 0;
    let last = 0;
    let held = false;
    let shown = 0;
    let drawn = null;
    const tick = (now) => {
      const { stage: s, playable: list, line: l, opts: o, playing: on, busy: exporting, more, version } = live.current;
      // A still preview is not drawn again, and none while exporting, which needs the GPU to itself.
      const still = drawn && drawn.version === version && drawn.at === timeRef.current;
      if (s && l.total > 0 && !exporting && (on || !still)) {
        // The picture holds while what comes next still loads.
        const holds = !reelReady(s, list, l, timeRef.current);
        if (held && !holds) startAudio(timeRef.current);
        held = holds;
        if (on && last && !holds) {
          timeRef.current += (now - last) / 1000;
          if (timeRef.current >= l.total && more) {
            timeRef.current = Math.max(0, l.total - 0.001);
          } else if (timeRef.current >= l.total) {
            timeRef.current = 0;
            startAudio(0);
          }
        }
        if (reelReady(s, list, l, timeRef.current)) {
          drawReel(s, list, l, timeRef.current, o);
          drawn = { version, at: timeRef.current };
        }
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
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  const mixKey = `${sound}|${music}|${track}|${titles}|${shape}|${transition}|${playable.map((i) => `${i.key}:${itemSeconds(i)}:${i.trimIn}:${i.trimOut}`).join(',')}`;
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
  // A title is written with the reel held where it shows, so each change is seen at once.
  const holdOnTitle = () => {
    setPlaying(false);
    if (currentIndex >= 0) seek(titledSecond(line, currentIndex, timeRef.current));
  };
  // A clip changes length around the reel's place in it: playing from its start shows what the change brought.
  const toggleLength = (item) => {
    const i = playable.indexOf(item);
    update(item.key, { longer: !item.longer, trimIn: 0, trimOut: 0 });
    setSelected(items.indexOf(item));
    if (i >= 0) seek(startOf(i));
  };
  const lengthButton = (item) => <LengthButton item={item} disabled={busy} onToggle={() => toggleLength(item)} />;
  const titleInput = current ? (
    <input
      type="text"
      className="video-title-input"
      value={current.title || ''}
      maxLength={TITLE_MAX}
      disabled={busy || !titles}
      onFocus={holdOnTitle}
      onChange={(e) => update(current.key, { title: e.target.value })}
      aria-label={t('video.titleLabel')}
    />
  ) : null;
  // The card, title and trims shown are those of the clip on screen while the reel plays.
  const onScreen = summary && playing && !busy && playable.length ? items.indexOf(playable[clipAt(line, clock)]) : -1;
  useEffect(() => { if (onScreen >= 0) setSelected(onScreen); }, [onScreen]);
  const select = (i) => {
    setSelected(i);
    const at = playable.indexOf(items[i]);
    if (at >= 0) seek(playing ? line.starts[at] + titleSpan(line, at)[0] : titledSecond(line, at, line.starts[at]));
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
      a.download = fileName(summary ? t('video.summaryTitle') : playable[0]?.title);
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
          <h2 id="video-modal-title">{t(summary ? 'video.summaryTitle' : 'video.title')}</h2>
          <button type="button" className="btn-close" onClick={() => { job?.controller?.abort(); onClose(); }} aria-label={t('feedback.close')}>×</button>
        </div>
        <div className="video-modal-body">
          <div className="video-modal-main">
            <div className={`video-preview video-preview--${shape}`}>
              <canvas ref={canvasRef} className="video-preview-canvas" onClick={() => setPlaying((p) => !p)} />
              {(loading || !fitted) && !playable.length ? <div className="video-preview-note">{t('video.loading')}</div> : null}
              {!loading && fitted && !playable.length ? <div className="video-preview-note">{t('video.noClips')}</div> : null}
            </div>
            <div className="video-transport">
              <button type="button" className="video-play" onClick={() => setPlaying((p) => !p)} disabled={busy || !playable.length} aria-label={t(playing ? 'video.pause' : 'video.play')}>
                {playing && !busy ? '❚❚' : '▶'}
              </button>
              <div className="video-scrub-wrap">
              {summary && currentIndex >= 0 && line.total > 0 ? (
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
            {summary ? (
              <ol className="video-strip" ref={stripRef} onWheel={(e) => { if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) e.currentTarget.scrollLeft += e.deltaY; }}>
                {items.map((item, i) => (
                  <li
                    key={item.key}
                    className={`video-strip-card${i === selected && !item.skip ? ' is-selected' : ''}${item.failed ? ' is-failed' : ''}${item.skip ? ' is-skipped' : ''}`}
                    onClick={() => (item.skip ? update(item.key, { skip: false }) : select(i))}
                  >
                    <span className="video-strip-body">
                      <span className="video-strip-foot">
                        <span className="video-strip-index">{String(i + 1).padStart(2, '0')}</span>
                        <span className="video-strip-len">{item.data ? formatDuration(clipSeconds(itemSeconds(item), item.trimIn, item.trimOut)) : item.failed ? t('video.clipFailed') : '…'}</span>
                        {item.skip || !fitted ? null : lengthButton(item)}
                        <button
                          type="button"
                          className="video-strip-skip"
                          disabled={busy}
                          onClick={(e) => { e.stopPropagation(); update(item.key, { skip: !item.skip }); }}
                          aria-label={t(item.skip ? 'video.restore' : 'video.remove')}
                          data-tip={t(item.skip ? 'video.restore' : 'video.remove')}
                        >
                          <EyeIcon off={!item.skip} />
                        </button>
                      </span>
                      <span className="video-strip-title" title={item.title}>{item.title}</span>
                    </span>
                  </li>
                ))}
              </ol>
            ) : null}
            {current?.data && !current.skip && fitted ? (
              <TrimBar
                item={current}
                playhead={playhead}
                titleInput={summary ? titleInput : null}
                lengthButton={summary ? null : lengthButton(current)}
                onSeek={(s) => seek(startOf(currentIndex) + Math.max(0, s))}
                onTrim={(trimIn, trimOut, which) => {
                  update(current.key, { trimIn, trimOut });
                  const at = playable.indexOf(current);
                  const d = clipSeconds(itemSeconds(current), trimIn, trimOut);
                  if (!summary) {
                    timeRef.current = which === 'in' ? 0 : Math.max(0, d - 1);
                    return;
                  }
                  // Held on the edge being trimmed: playing on would move to the next clip and its trims.
                  setPlaying(false);
                  const joinIn = at > 0 ? line.overlaps[at - 1] : 0;
                  timeRef.current = startOf(at) + (which === 'in' ? joinIn : Math.max(joinIn, d - (line.overlaps[at] || 0) - EDGE_SECONDS));
                  setClock(timeRef.current);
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
                <span>{t(summary ? 'video.showTitles' : 'video.showTitle')}</span>
              </label>
              {summary ? null : titleInput}
            </div>
            <label className="video-check">
              <input type="checkbox" checked={overlays} disabled={busy} onChange={(e) => setOverlays(e.target.checked)} />
              <span>{t('video.overlays')}</span>
            </label>
            <label className={`video-check${audible ? '' : ' is-off tip-hint'}`} {...noAudio}>
              <input type="checkbox" checked={sound} disabled={busy || !audible} onChange={(e) => setSound(e.target.checked)} />
              <span>{t('video.sound')}</span>
            </label>
            <div className="video-field">
              <label className={`video-check${audible ? '' : ' is-off tip-hint'}`} {...noAudio}>
                <input type="checkbox" checked={music} disabled={busy || !audible} onChange={(e) => setMusic(e.target.checked)} />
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
            {summary ? (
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

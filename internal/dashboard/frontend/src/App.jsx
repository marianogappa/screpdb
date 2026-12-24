import React, { useState, useEffect, useLayoutEffect, useMemo, useRef, useCallback } from 'react';
import { repeatsBuildName } from './lib/repeatedPills';
import { api } from './api';
import { useT, t, getLocale } from './lib/i18nContext';
import { chatUrl } from './lib/contact';
import { youTemplate } from './lib/youTemplate';
import { slugKey } from './lib/i18n';
import { turningPointSentence } from './lib/turningPoint';
import { milestoneName } from './lib/milestoneLanes';
import { localizeBaseName, localizeOpenField, localizePlace } from './lib/baseNames';
import { countryCodeToFlag, countryCodeToName } from './lib/countries';
import GlobalReplayFilterModal from './components/GlobalReplayFilterModal';
import FilterOmnibar from './components/FilterOmnibar';
import EngineProgressNote from './components/EngineProgressNote';
import FeedbackLink from './components/FeedbackDialog';
import { footerSiteUrl } from './lib/releaseNotes';
import SkillTab, { PlayersSkillTab, LEFT_EARLY_MARK, SkillCard, SkillTierChip, TIER_KEYS, tierLabel } from './components/SkillTab';
import { cardRaces, skillCardFileName } from './lib/skillCard';
import { downloadSvgAsPng } from './lib/svgPng';
import { bnetFreshness } from './lib/bnetFreshness';
import SkillExplainerLink from './components/SkillExplainer';
import EngineSnapshotMap from './components/EngineSnapshotMap';
import GameMap from './components/GameMap';
import GamingSessionPanel from './components/GamingSessionPanel';
import NoValue from './components/NoValue';
import SBDownloadButton from './components/SBDownloadButton';
import { StarButton, StarNoteInput } from './components/GameStar';
import SummaryClip from './components/SummaryClip';
import EventTimeline from './components/EventTimeline';
import MomentDetails from './components/MomentDetails';
import ViewerControls from './components/ViewerControls';
import AutoCamReview from './components/AutoCamReview';
import VideoExportModal from './components/VideoExportModal';
import HighlightVideo from './components/HighlightVideo';
import PlaysReview from './components/PlaysReview';
import { clipSource, highlightSources, useHighlights } from './lib/highlights';
import { eventHighlightKey, musicFor, reelTrack } from './lib/reel';
import { clipWindow, secondAt } from './lib/hdClip';
import { unlockAudio } from './lib/hdSound';
import { createViewerMusic } from './lib/viewerMusic';
import { ViewerMinimap, ViewerUnit } from './components/ViewerSide';
import { freeDetailsWindow } from './lib/freeView';
import { OBSERVER, createAutoCam } from './lib/autoCam';
import { splitOpeners } from './lib/openerStops';
import LanguageSwitcher from './components/LanguageSwitcher';
import TimingExplorer from './components/charts/TimingExplorer';
import BuildStory from './components/bo/BuildStory';
import { BuildOrderReferenceSwitch, MIN_PLAYER_GAMES, buildOrderLabel, hasPlayerReference } from './components/bo/buildOrderReference';
import MutaliskTimingChart from './components/charts/MutaliskTimingChart';
import MutaliskWave from './components/charts/MutaliskWave';
import SupplyTimeline from './components/charts/SupplyTimeline';
import EconomyTab from './components/charts/EconomyTab';
import { baseOutline } from './lib/baseOutline';
import HotkeyTimeline from './components/charts/HotkeyTimeline';
import HotkeyMaps from './components/charts/HotkeyMaps';
import HotkeySignature from './components/charts/HotkeySignature';
import UpdateNotice from './components/UpdateNotice';
import OneRowPills from './components/OneRowPills';
import YouAlsoPlayAs from './components/YouAlsoPlayAs';
import PlayerInsights from './components/PlayerInsights';
import CarrierTimings from './components/charts/CarrierTimings';
import HydraBustTimings from './components/charts/HydraBustTimings';
import { useChartFocus, chartMarkSecond } from './lib/chartFocus';
import AllianceTimeline from './components/charts/AllianceTimeline';
import { getUnitIcon, getWorkerIconForRace, normalizeUnitName } from './lib/gameAssets';
import {
  PILL_SURFACES,
  useMarkerRegistry,
  renderPillText,
  pillClassName,
  pillEventTypeClass,
  isBuildOrderEventType,
  isOpenerEventType,
  lookupDefinitionForPattern,
  renderAggregatePillText,
  featureIsBeta,
  betaTooltip,
  markerName,
} from './lib/markerRegistry';

// Shown on any marker/build-order pill whose detection isn't human-curated yet.
const BetaTag = () => {
  const t = useT();
  return (
    <sup className="workflow-beta-tag" data-tip={betaTooltip()} aria-label={t('marker.betaAria')}>β</sup>
  );
};

const isYouPlayer = (player) => String(player?.name || '').trim().endsWith(YOU_MARKER);

// youFill fills an event sentence with the viewer told as "you".
const youFill = (key, parts, players) => {
  const roles = Object.entries(players).filter(([, p]) => isYouPlayer(p)).map(([role]) => role);
  const words = { subject: t('you.subject'), object: t('you.object'), possessive: t('you.possessive') };
  return fillTemplate(youTemplate(t(key), roles, words, getLocale() === 'en'), parts);
};

const fillTemplate = (template, parts) => {
  const out = [];
  const re = /\{(\w+)\}/g;
  let last = 0;
  let match = re.exec(template);
  while (match) {
    if (match.index > last) out.push(template.slice(last, match.index));
    const value = parts[match[1]];
    if (value !== undefined && value !== null && value !== '') {
      out.push(<React.Fragment key={`${match[1]}-${match.index}`}>{value}</React.Fragment>);
    }
    last = match.index + match[0].length;
    match = re.exec(template);
  }
  if (last < template.length) out.push(template.slice(last));
  return <>{out}</>;
};
import {
  CompositionZones,
  CompositionZonesHeader,
  SpellcastsPill,
  collectPlayerSpells,
} from './lib/compositionPill';
import {
  getStoredBuildOrderReference,
  getDismissedUpdate,
  getStoredShowFeaturedPros,
  saveDismissedUpdate,
  saveBuildOrderReference,
  saveShowFeaturedPros,
} from './lib/dashboardStorage';
import { useStoredSetting } from './lib/useStoredSetting';
import { useScreenBackdrop } from './lib/screenBackdrop';
import { formatLoadingShortWith, isLibraryLoading, stillLoadingCopyWith } from './lib/libraryProgress';
import {
  formatDuration,
  formatMapNameWithKind,
  mapKindEmoji,
  mapKindTooltip,
  formatRelativeReplayDate,
  formatDaysAgoCompact,
  formatPercent,
  formatDaysAgoCompactWith,
} from './lib/formatters';
import {
  parseMainRouteSearch,
  buildMainRouteSearch,
  mainRouteHref,
  mainRouteSnapshotEqual,
  buildOrderKey,
  gameEventsOpen,
  MAIN_GAME_TABS,
  MAIN_PLAYER_TABS,
} from './lib/mainRoute';
import { applyShownNames, rawName, shownNamesByPlayerID } from './lib/shownNames';
import './styles.css';

// GameLength is how long the user played a game. A complete copy kept recording after they left, so the
// game's own length sits behind an asterisk instead.
function GameLength({ game }) {
  const t = useT();
  const full = Number(game?.full_duration_seconds) || 0;
  if (!full) return formatDuration(game?.duration_seconds);
  return (
    <span className="game-length-partial" data-tip={t('games.fullLength', { full: formatDuration(full) })}>
      {formatDuration(game.duration_seconds)}*
    </span>
  );
}

const getRaceIcon = (race) => {
  const value = String(race || '').toLowerCase();
  if (value === 'protoss') return getUnitIcon('probe');
  if (value === 'terran') return getUnitIcon('scv');
  if (value === 'zerg') return getUnitIcon('drone');
  return null;
};

const MAP_TILE_PIXELS = 32;

// engineMapStrokePercent is an engine event map's base outline width, in the 0 to 100 units of the older map
// overlay, so both maps draw bases alike.
const engineMapStrokePercent = (width, mapWidthPixels) => {
  const w = Number(mapWidthPixels || 0);
  return w > 0 ? (width * Math.max(2.5, w / 1100) * 100) / w : 0;
};

const normalizeEventType = (eventType) => String(eventType || '').trim().toLowerCase();

/** Aligns with NeverUsedHotkeysPlayerDetector (7+ minute replays). */
const GAME_SUMMARY_NEGATION_MIN_SECONDS = 7 * 60;


// The players-list FilterOmnibar axes. The games-played bands replaced an
// older boolean "5+ games" axis: two axes asking the same question, one of them
// unable to express "fewer than five", read as a bug rather than a choice. The
// API still accepts only_5_plus, so a saved link keeps working.
const buildPlayersOmnibarAxes = (t) => [
  { id: 'races', label: t('players.axis.race'), state: 'races', source: 'races' },
  { id: 'apm', label: t('players.axis.apm'), state: 'apm', source: 'apm' },
  { id: 'games', label: t('players.axis.gamesPlayed'), state: 'games', source: 'games' },
  { id: 'lastPlayed', label: t('players.axis.lastPlayed'), state: 'lastPlayed', source: 'last_played' },
];
const buildPlayersOmnibarStateLabels = (t) => ({
  races: t('players.axis.race'),
  apm: t('players.axis.apm'),
  games: t('players.axis.gamesPlayed'),
  lastPlayed: t('players.axis.lastPlayed'),
});
const PLAYERS_OMNIBAR_STATE_ORDER = ['races', 'apm', 'games', 'lastPlayed'];


const DROP_TRANSPORT_NAMES = { reaver_drop: 'shuttle', dt_drop: 'shuttle', ht_drop: 'shuttle', lurker_drop: 'overlord' };
const DROP_EVENT_TYPES = ['drop', 'cliff_drop', 'reaver_drop', 'dt_drop', 'ht_drop', 'lurker_drop'];
const DROP_ACTOR_EVENT_TYPES = DROP_EVENT_TYPES;

// DROP_TEXT names each drop variant: its short label and its event sentence.
// PATTERN_EVENT_TYPES are the game event types a marker pill stands for when their names differ.
const PATTERN_EVENT_TYPES = {
  made_recalls: ['recall'],
  made_drops: DROP_EVENT_TYPES,
};

const DROP_TEXT = {
  drop: { label: 'events.drop', sentence: 'events.sentence.drops' },
  cliff_drop: { label: 'events.cliffDrop', sentence: 'events.sentence.cliffDrops' },
  reaver_drop: { label: 'events.reaverDrop', sentence: 'events.sentence.reaverDrops' },
  dt_drop: { label: 'events.dtDrop', sentence: 'events.sentence.dtDrops' },
  ht_drop: { label: 'events.htDrop', sentence: 'events.sentence.htDrops' },
  lurker_drop: { label: 'events.lurkerDrop', sentence: 'events.sentence.lurkerDrops' },
};

// playerEventsOfTypes are the events a player did of any of the types, counting events folded into others.
const playerEventsOfTypes = (events, playerID, wantedTypes) => {
  const pid = Number(playerID);
  const wanted = new Set((wantedTypes || []).map((t) => normalizeEventType(t)));
  return (events || []).filter((ev) => {
    const types = [ev?.type, ...(Array.isArray(ev?.parts) ? ev.parts.map((p) => p?.type) : [])];
    if (!types.some((type) => wanted.has(normalizeEventType(type)))) return false;
    const aid = ev?.actor?.player_id;
    return aid != null && Number(aid) === pid;
  });
};

const playerIsActorForGameEventTypes = (events, playerID, wantedTypes) => playerEventsOfTypes(events, playerID, wantedTypes).length > 0;

// A pill stands for the player's first key event of its kind, else their first: the one the events list shows.
const pillEvent = (events, playerID, wantedTypes) => {
  const mine = playerEventsOfTypes(events, playerID, wantedTypes);
  return mine.find((ev) => ev?.key !== false) || mine[0] || null;
};

const dropTransportIconForRace = (race, opts) => {
  const r = String(race || '').toLowerCase();
  if (r === 'terran') return getUnitIcon('dropship', opts);
  if (r === 'protoss') return getUnitIcon('shuttle', opts);
  if (r === 'zerg') return getUnitIcon('overlord', opts);
  return getUnitIcon('dropship', opts);
};

// HEADLINE_EVENT_PILLS lead a player's pills: the events that decide games. A pill's key also names the marker
// pills it replaces.
const HEADLINE_EVENT_PILLS = [
  { type: 'hydra_bust', icon: 'hydralisk', label: 'insight.hydra_bust' },
  { type: 'vulture_runby', icon: 'vulture', label: 'events.runby' },
  { type: 'zergling_runby', icon: 'zergling', label: 'events.runby' },
  { type: 'hold_lurkers', icon: 'lurker', label: 'insight.hold_lurkers' },
  { type: 'maelstrom', icon: 'darkarchon', label: 'insight.maelstromMutas', replaces: ['made_maelstrom'] },
  { type: 'carrier_switch', icon: 'carrier', label: 'events.carrierSwitch', replaces: ['carriers'] },
  { type: 'recall', icon: 'arbiter', label: 'events.recall', replaces: ['made_recalls'] },
];

const playerGameSummarySignalParts = (player, gameEvents) => {
  const positive = [];
  const pid = player?.player_id;
  if (pid == null) return { positive: [], noScout: null };
  const events = gameEvents || [];
  const hasGameEvents = Array.isArray(gameEvents) && gameEvents.length > 0;
  if (!hasGameEvents) {
    return { positive: [], noScout: null };
  }

  for (const pill of HEADLINE_EVENT_PILLS) {
    if (playerIsActorForGameEventTypes(events, pid, [pill.type])) {
      positive.push({
        event: pillEvent(events, pid, [pill.type]),
        key: pill.type,
        replaces: pill.replaces,
        domKey: `ge-${pill.type}-${pid}`,
        icon: getUnitIcon(pill.icon),
        label: t(pill.label),
        className: 'workflow-pattern-pill workflow-pattern-pill-strong',
      });
    }
  }

  if (playerIsActorForGameEventTypes(events, pid, ['forge_snipe'])) {
    const snipe = pillEvent(events, pid, ['forge_snipe']);
    positive.push({
      event: snipe,
      key: 'forge_snipe',
      domKey: `ge-forge-snipe-${pid}`,
      icon: getUnitIcon('forge'),
      label: t('events.delaysUpgrade', { level: Number(snipe?.unit_count || 1) }),
      className: 'workflow-pattern-pill',
    });
  }

  // Drop pills — one per variant the player was the actor for. Filter UI
  // dictates the icon layout: generic Drop and Cliff drop keep the
  // single transport icon. The post-process elideGenericDropPill drops the
  // generic "drop" entry when any specific variant fired.
  const transportIcon = dropTransportIconForRace(player?.race);
  if (playerIsActorForGameEventTypes(events, pid, ['drop'])) {
    positive.push({
      event: pillEvent(events, pid, ['drop']),
      key: 'drop',
      domKey: `ge-drop-${pid}`,
      icons: [transportIcon].filter(Boolean),
      label: t('events.drop'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['cliff_drop'])) {
    positive.push({
      event: pillEvent(events, pid, ['cliff_drop']),
      key: 'cliff_drop',
      domKey: `ge-cliff-drop-${pid}`,
      icons: [getUnitIcon('dropship')].filter(Boolean),
      label: t('events.cliffDrop'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  for (const [key, unit, transport] of [['reaver_drop', 'reaver', 'shuttle'], ['dt_drop', 'darktemplar', 'shuttle'], ['ht_drop', 'hightemplar', 'shuttle'], ['lurker_drop', 'lurker', 'overlord']]) {
    if (playerIsActorForGameEventTypes(events, pid, [key])) {
      positive.push({
        event: pillEvent(events, pid, [key]),
        key,
        domKey: `ge-${key}-${pid}`,
        icons: [getUnitIcon(transport), getUnitIcon(unit)].filter(Boolean),
        label: t(DROP_TEXT[key].label),
        className: 'workflow-pattern-pill workflow-pattern-pill-strong',
      });
    }
  }
  if (playerIsActorForGameEventTypes(events, pid, ['cannon_rush'])) {
    positive.push({
      event: pillEvent(events, pid, ['cannon_rush']),
      key: `ge-cannon-${pid}`,
      icon: getUnitIcon('photoncannon'),
      label: t('events.cannonRush'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['bunker_rush'])) {
    positive.push({
      event: pillEvent(events, pid, ['bunker_rush']),
      key: `ge-bunker-${pid}`,
      icon: getUnitIcon('bunker'),
      label: t('events.bunkerRush'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['zergling_rush'])) {
    positive.push({
      event: pillEvent(events, pid, ['zergling_rush']),
      key: `ge-zergling-rush-${pid}`,
      icon: getUnitIcon('zergling'),
      label: t('events.zerglingRush'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['proxy_gate'])) {
    positive.push({
      event: pillEvent(events, pid, ['proxy_gate']),
      key: `ge-proxy-gate-${pid}`,
      icon: getUnitIcon('gateway'),
      label: t('events.proxyGateway'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['proxy_rax'])) {
    positive.push({
      event: pillEvent(events, pid, ['proxy_rax']),
      key: `ge-proxy-rax-${pid}`,
      icon: getUnitIcon('barracks'),
      label: t('events.proxyBarracks'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['proxy_factory'])) {
    positive.push({
      event: pillEvent(events, pid, ['proxy_factory']),
      key: `ge-proxy-factory-${pid}`,
      icon: getUnitIcon('factory'),
      label: t('events.proxyFactory'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['proxy_starport'])) {
    positive.push({
      event: pillEvent(events, pid, ['proxy_starport']),
      key: `ge-proxy-starport-${pid}`,
      icon: getUnitIcon('starport'),
      label: t('events.proxyStarport'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['mech_transition'])) {
    positive.push({
      event: pillEvent(events, pid, ['mech_transition']),
      key: `ge-mech-transition-${pid}`,
      icon: getUnitIcon('factory'),
      label: t('events.mechTransition'),
      className: 'workflow-pattern-pill workflow-pattern-pill-strong',
    });
  }
  if (playerIsActorForGameEventTypes(events, pid, ['long_supply_block'])) {
    const supply = { terran: 'supplydepot', protoss: 'pylon', zerg: 'overlord' }[String(player?.race || '').toLowerCase()];
    positive.push({
      event: pillEvent(events, pid, ['long_supply_block']),
      key: `ge-long-supply-block-${pid}`,
      icon: supply ? getUnitIcon(supply) : null,
      label: t('events.longSupplyBlock'),
      className: 'workflow-pattern-pill',
    });
  }

  const transport = { terran: 'dropship', protoss: 'shuttle', zerg: 'overlord' }[String(player?.race || '').toLowerCase()] || 'dropship';
  for (const [type, icon] of [
    ['elevator', transport], ['eraser', 'sciencevessel'], ['irradiates', 'sciencevessel'], ['defilers_irradiated', 'sciencevessel'],
    ['nydus_denied', 'nyduscanal'], ['lurker_contain', 'lurker'],
  ]) {
    if (playerIsActorForGameEventTypes(events, pid, [type])) {
      positive.push({
        event: pillEvent(events, pid, [type]),
        key: `ge-${type}-${pid}`,
        icon: getUnitIcon(icon),
        label: t(`insight.${type}`),
        className: 'workflow-pattern-pill workflow-pattern-pill-strong',
      });
    }
  }

  return { positive: elideGenericDropPill(positive), noScout: null };
};

// EVENT_TIMELINE_PX is the height the Game Events timeline takes under the map (styles.css --event-timeline-h).
const EVENT_TIMELINE_PX = 46;
const EVENTS_GLIDE_DELAY_MS = 500;
const SUMMARY_MAP_MIN_PX = 180;
const SUMMARY_SIDE_MIN_PX = 320;
const SUMMARY_ROW_GAPS_PX = 48;
const SUMMARY_FIT_MARGIN = 12;
const SUMMARY_CLIP_ASPECT = 4 / 3;

// GameProgress is how far into the game an event is, drawn as StarCraft draws progress. A playing clip's
// stretch of the game (loop, in seconds) shows on it at scale, its playhead moved by the clip (--clip-at on its fill).
const GameProgress = ({ progress, duration, loop, onSeek }) => {
  const at = (second) => Math.min(1, Math.max(0, second / duration)) * 100;
  const looping = loop && duration > 0;
  const seek = onSeek && duration > 0 ? (e) => {
    const box = e.currentTarget.getBoundingClientRect();
    onSeek(Math.min(1, Math.max(0, (e.clientX - box.left) / box.width)) * duration);
  } : undefined;
  return (
    <div
      className={`workflow-event-progress${seek ? ' workflow-event-progress--seek' : ''}`}
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(progress * 100)}
      onClick={seek}
    >
      <div className="workflow-event-progress-fill" style={{ width: `${looping ? at(loop.from) : progress * 100}%` }} />
      {looping ? (
        <div className="workflow-event-progress-loop" style={{ left: `${at(loop.from)}%`, width: `${Math.max(0.4, at(loop.to) - at(loop.from))}%` }}>
          <div className="workflow-event-progress-loop-fill" />
        </div>
      ) : null}
    </div>
  );
};

// Strong pills are the insights: they outrank the other game event pills for the one row there is room for.
const isStrongPill = (pill) => String(pill?.className || '').includes('workflow-pattern-pill-strong');

const TIMING_VIEW_LABELS = {
  all: 'timings.category.all',
  carrier: 'timings.category.carrier',
  hydra: 'timings.category.hydra',
  mutalisk: 'game.tabs.mutaTiming',
  supply: 'game.tabs.supply',
};

// eventChartView is the Timings view that charts a game event, if any.
const eventChartView = (event, hasMutaliskChart) => {
  if ((event?.type === 'carrier_switch' || event?.type === 'carrier_spotted' || event?.type === 'carrier_counter') && event?.carrier_reaction) return 'carrier';
  if (event?.type === 'muta_arrival' && hasMutaliskChart) return 'mutalisk';
  if (event?.type === 'hydra_bust' && event?.hydra_timings) return 'hydra';
  return '';
};

// chartOfEvent is the Timings chart a pill for this event opens instead of Game Events, if any.
const chartOfEvent = (event) => {
  if (event?.type === 'carrier_switch' && event?.carrier_reaction) return 'carrier';
  if (event?.type === 'hydra_bust' && event?.hydra_timings) return 'hydra';
  return '';
};

// A pill drawn from a game event carries the event's time on its top border and opens it in Game Events.
const renderGameSummarySignalPill = (pill, openEvent) => {
  // Backwards-compat: older entries use { icon }, drop pills use { icons: [] }.
  const icons = Array.isArray(pill.icons) ? pill.icons : (pill.icon ? [pill.icon] : []);
  // A pill opens its event only when the events list shows it; a minor event (key false) is not listed.
  const event = openEvent && pill.event && (pill.event.key !== false || chartOfEvent(pill.event)) ? pill.event : null;
  const timed = pill.event || null;
  const content = (
    <>
      {timed ? <span className="workflow-pill-legend">{formatDuration(Number(timed.second) || 0)}</span> : null}
      {icons.map((url, i) => (
        <img key={`${pill.key || pill.domKey}-i${i}`} src={url} alt="" className="workflow-pattern-icon" />
      ))}
      <span>{pill.label}</span>
    </>
  );
  if (!event) {
    return <span key={pill.domKey || pill.key} className={`${pill.className}${timed ? ' workflow-pill-legended' : ''}`} title={pill.title}>{content}</span>;
  }
  return (
    <button
      type="button"
      key={pill.domKey || pill.key}
      className={`${pill.className} workflow-pill-legended workflow-pill-link`}
      title={pill.title}
      data-opens-tab={chartOfEvent(event) ? 'timings' : 'events'}
      onClick={() => openEvent(event)}
    >
      {content}
    </button>
  );
};

const isStructuralGameEventType = (eventType) => ['player_start', 'location_inactive'].includes(normalizeEventType(eventType));

const isActorAtOwnNaturalBase = (event) => {
  const kind = String(event?.base?.kind || '').toLowerCase();
  if (kind === 'starting') {
    return false;
  }
  const actorStart = Number(event?.actor_start_clock);
  const naturalOf = event?.base?.natural_of_clock;
  if (naturalOf == null || !Number.isFinite(actorStart)) {
    return false;
  }
  const naturalOfNum = Number(naturalOf);
  return Number.isFinite(naturalOfNum) && actorStart === naturalOfNum;
};

// Used by the alliance event description for 2+ player teams.
const joinWithAnd = (items) => {
  if (!Array.isArray(items) || items.length === 0) return '';
  if (items.length === 1) return items[0];
  if (items.length === 2) return `${items[0]}${t('list.twoSeparator')}${items[1]}`;
  return `${items.slice(0, -1).join(t('list.separator'))}${t('list.lastSeparator')}${items[items.length - 1]}`;
};

// isOpenFieldLocation is true for 1v1 open-field attacks (issue #186) whose
// location is a self-contained relational phrase ("in the middle", "near X's
// base") rather than a base — so it must NOT take an "at" preposition.
const isOpenFieldLocation = (event) => String(event?.base?.kind || '').toLowerCase() === 'open_field';

// isTargetAtOwnNaturalBase is true when the attacked location is the target's
// own natural — so "X attacks Y at Y's natural" renders as the non-stuttering
// "X attacks Y at their natural" (issue #186).
const isTargetAtOwnNaturalBase = (event) => {
  if (String(event?.base?.kind || '').toLowerCase() !== 'natural') return false;
  const targetStart = Number(event?.target_start_clock);
  const naturalOf = event?.base?.natural_of_clock;
  if (naturalOf == null || !Number.isFinite(targetStart)) return false;
  return Number(naturalOf) === targetStart;
};

// attackLocationClause picks the right preposition/phrasing for an attack's
// location: the target's own natural → "at their natural"; open field → the
// bare relational phrase; otherwise "at <base>".
const isTargetAtOwnMainBase = (event) => String(event?.base?.kind || '').toLowerCase() === 'start'
  && Number(event?.base?.clock) > 0 && Number(event?.base?.clock) === Number(event?.target_start_clock);

const attackLocationClause = (event, location) => {
  const yours = isYouPlayer(event?.target);
  if (isTargetAtOwnNaturalBase(event)) return t(yours ? 'events.location.atYourNatural' : 'events.location.atTheirNatural');
  if (isTargetAtOwnMainBase(event)) return t(yours ? 'events.location.atYourMain' : 'events.location.atTheirMain');
  if (isOpenFieldLocation(event)) return location;
  return t('events.location.at', { location });
};

// fightSentence picks the sentence for an attack, a worker massacre or a long supply block from what
// the event says happened: a base destroyed, workers killed, an attack held off, a big open field win.
// Every attack names who, whom and where; when the source left one out, the sentence drops just that
// part instead of falling back to a bare "Attack". Both event renderers share it; null for other types.
const fightSentence = (event, eventType, hasActor, hasTarget, location) => {
  const o = event?.outcome;
  if (eventType === 'attack') {
    if (!hasActor) return { fallback: 'events.attack' };
    if (!hasTarget) return location ? { key: 'events.sentence.attacksAt', params: { location } } : { fallback: 'events.attack' };
    if (!location) return { key: 'events.sentence.attacksNoLocation', params: {} };
    const params = { locationClause: attackLocationClause(event, location) };
    if (o?.town_hall && isTargetAtOwnNaturalBase(event)) return { key: 'events.sentence.destroysNatural', params: {} };
    if (o?.town_hall && isTargetAtOwnMainBase(event)) return { key: 'events.sentence.destroysMain', params: {} };
    if (o?.town_hall) return { key: 'events.sentence.destroysBase', params };
    if (Number(o?.workers) >= 5) return { key: 'events.sentence.attacksKillingWorkers', params: { ...params, count: o.workers } };
    if (o && Number(o.lost) >= 400 && Number(o.lost) > 2 * Number(o.killed)) return { key: 'events.sentence.attackHeldOff', params };
    if (o && isOpenFieldLocation(event) && Number(o.killed) + Number(o.lost) >= 3000) return { key: 'events.sentence.winsFight', params };
    return { key: 'events.sentence.attacks', params };
  }
  if (eventType === 'worker_kills') {
    const count = Number(o?.workers || 0);
    if (!hasActor || !hasTarget || !location || !count) return { fallback: 'events.workerKills' };
    return { key: 'events.sentence.killsWorkers', params: { count, locationClause: attackLocationClause(event, location) } };
  }
  if (eventType === 'long_supply_block') {
    return hasActor && event?.duration_seconds
      ? { key: 'events.sentence.supplyBlocked', params: { duration: formatDuration(event.duration_seconds) } }
      : { fallback: 'events.longSupplyBlock' };
  }
  return null;
};

// INSIGHT_TYPES are the insight events: techniques and mistakes the engine proved, each with
// the sentence that says what happened. insightSentence returns null for any other type.
const INSIGHT_TYPES = new Set([
  'elevator', 'eraser', 'defilers_irradiated', 'nydus_denied', 'maelstrom',
  'undetected_cloak', 'undefended_air_harass', 'overlord_hunt', 'lurker_contain', 'overrun',
  'hydra_bust', 'vulture_runby', 'zergling_runby', 'hold_lurkers',
  'worker_stolen', 'muta_flock', 'scourged_corsairs', 'scourged_vessels', 'irradiates',
  'broodlings', 'mine_blast', 'muta_faceoff',
]);

const insightUnitName = (event) => {
  const raw = String(event?.attack_unit_types?.[0] || '').trim();
  return raw ? t.server(`server.name.${slugKey(raw)}`, raw) : '';
};

const forgeKillSuffix = (event) => {
  const kill = (event?.hydra_timings?.forge_kills || [])[0];
  return kill ? t('insight.sentence.hydraBust.forgeKill', { level: kill.level, time: formatDuration(kill.second) }) : '';
};

const darkTemplarSuffix = (event, actor) => {
  const dt = event?.hydra_timings?.dark_templar;
  if (!dt || !actor) return '';
  const how = dt.detection === 'elsewhere' ? 'elsewhere' : 'none';
  return t(`insight.sentence.hydraBust.darkTemplar.${how}`, { actor, time: formatDuration(dt.second) });
};

const insightSentence = (event, eventType, hasActor, location) => {
  if (!INSIGHT_TYPES.has(eventType)) return null;
  const fallback = `insight.${eventType}`;
  if (!hasActor) return { fallback };
  const o = event?.outcome || {};
  const count = Number(event?.unit_count || 0);
  const locationClause = location ? attackLocationClause(event, location) : '';
  const unit = insightUnitName(event);
  switch (eventType) {
    case 'elevator':
      return locationClause ? { key: 'insight.sentence.elevator', params: { count, locationClause } } : { fallback };
    case 'eraser':
      return { key: 'insight.sentence.eraser', params: { count: Number(o.workers || 0), icon: '' }, iconUnit: { sprite: 'sciencevessel', name: 'science_vessel', fallback: 'Science Vessel' } };
    case 'defilers_irradiated':
      return { key: 'insight.sentence.defilersIrradiated', params: { count } };
    case 'nydus_denied':
      return { key: o.town_hall ? 'insight.sentence.nydusDeniedBase' : 'insight.sentence.nydusDenied', params: {} };
    case 'undetected_cloak': {
      const how = ['none', 'elsewhere', 'scan'].includes(event?.result) ? event.result : 'none';
      return locationClause ? { key: `insight.sentence.cloak.${how}`, params: { unit, count, locationClause } } : { fallback };
    }
    case 'undefended_air_harass': {
      if (!locationClause || !hasActor) return { fallback };
      const defenders = Number(event?.defenders || 0);
      return defenders > 0
        ? { key: 'insight.sentence.airHarassFew', params: { unit, count: Number(o.workers || count), locationClause, defenders } }
        : { key: 'insight.sentence.airHarass', params: { unit, count: Number(o.workers || count), locationClause } };
    }
    case 'overlord_hunt': {
      const blocked = Number(event?.duration_seconds || 0);
      return blocked >= 15
        ? { key: 'insight.sentence.overlordHuntBlocked', params: { count, duration: formatDuration(blocked) } }
        : { key: 'insight.sentence.overlordHunt', params: { count } };
    }
    case 'lurker_contain':
      return { key: 'insight.sentence.lurkerContain', params: { count, duration: formatDuration(Number(event?.duration_seconds || 0)) } };
    case 'hydra_bust': {
      const how = ['busted', 'held', 'traded_well', 'traded_poorly'].includes(event?.result) ? event.result : 'traded_poorly';
      return { key: `insight.sentence.hydraBust.${how}`, params: { count } };
    }
    case 'maelstrom': {
      const killed = Number(o.killed_units || 0);
      if (killed > 0 && event?.result === 'stormed') return { key: 'insight.sentence.maelstromStormed', params: { count, killed } };
      return killed > 0
        ? { key: 'insight.sentence.maelstrom', params: { count, killed } }
        : { key: 'insight.sentence.maelstromNoKills', params: { count } };
    }
    case 'worker_stolen':
      return event?.result === 'killed'
        ? { key: 'insight.sentence.workerStolenKilled', params: {} }
        : { key: 'insight.sentence.workerStolen', params: {} };
    case 'muta_flock':
      return { key: 'insight.sentence.mutaFlock', params: { count } };
    case 'scourged_corsairs':
      return { key: 'insight.sentence.scourgedCorsairs', params: { count } };
    case 'scourged_vessels':
      return { key: 'insight.sentence.scourgedVessels', params: { count } };
    case 'irradiates':
      return { key: 'insight.sentence.irradiates', params: { count } };
    case 'broodlings':
      return { key: 'insight.sentence.broodlings', params: { count } };
    case 'mine_blast':
      return { key: 'insight.sentence.mineBlast', params: { count } };
    case 'muta_faceoff':
      return { key: 'insight.sentence.mutaFaceoff', params: { count } };
    case 'hold_lurkers':
      return event?.result === 'failed'
        ? { key: 'insight.sentence.holdLurkers.failed', params: {} }
        : { key: 'insight.sentence.holdLurkers.succeeded', params: { killed: Number(o.killed_units || 0) } };
    case 'vulture_runby':
      return { key: 'insight.sentence.vultureRunby', params: { workers: Number(o.workers || 0) } };
    case 'zergling_runby':
      return { key: 'insight.sentence.zerglingRunby', params: { workers: Number(o.workers || 0) } };
    case 'overrun': {
      if (!locationClause) return { fallback };
      const raw = String(event?.attack_unit_types?.[0] || '').trim();
      const iconUnit = raw ? { sprite: raw.toLowerCase().replace(/[^a-z]/g, ''), name: slugKey(raw), fallback: raw } : null;
      const key = Number(event?.defenders || 0) > 0 ? 'insight.sentence.overrun' : 'insight.sentence.overrunUnopposed';
      return { key, params: { count, locationClause, icon: '' }, iconUnit };
    }
    default:
      return { fallback };
  }
};

// COMBINED_CLAUSES are how an event folded into another (moments.Combinations) reads after the lead's sentence,
// by the part's type and then the lead's: a pair missing here folds in silently, as a drop into its elevator.
const COMBINED_CLAUSES = {
  undetected_cloak: {
    drop: 'after', reaver_drop: 'after', dt_drop: 'after', ht_drop: 'after', lurker_drop: 'after', elevator: 'after', lurker_contain: 'during',
  },
};

const combinedClauses = (event) => {
  const leadType = normalizeEventType(event?.type);
  return (Array.isArray(event?.parts) ? event.parts : []).map((part) => {
    const partType = normalizeEventType(part?.type);
    const when = COMBINED_CLAUSES[partType]?.[leadType];
    if (!when || partType !== 'undetected_cloak') return null;
    const how = ['none', 'elsewhere', 'scan'].includes(part?.result) ? part.result : 'none';
    return { key: `insight.clause.cloak.${when}.${how}`, params: { unit: insightUnitName(part), count: Number(part?.unit_count || 0) } };
  }).filter(Boolean);
};

// A hit on a base that fell before and was rebuilt says so, or it reads as an attack on ruins.
const rebuiltClause = (event) => {
  const fell = Number(event?.rebuilt_after_second || 0);
  return fell > 0 ? [{ key: 'events.fragment.rebuilt', params: { time: formatDuration(fell) } }] : [];
};

// consequenceClause says whether a rush or gas steal arguably slowed either player's timings, with no
// seconds: they are measured against progamers, which overstates how precise that is for anyone else.
const consequenceClause = (event) => {
  const c = event?.consequence;
  if (!c) return null;
  const named = (m) => (m ? milestoneName(t, m.key, m.kind, m.subject) : '');
  const milestone = named(c.victim_slowed);
  const actorMilestone = named(c.actor_slowed);
  let kind = '';
  if (milestone && actorMilestone) kind = 'bothSlowed';
  else if (milestone) kind = 'victimSlowed';
  else if (c.victim_on_schedule && actorMilestone) kind = 'onScheduleActorSlowed';
  else if (c.victim_on_schedule) kind = 'victimOnSchedule';
  else if (actorMilestone) kind = 'actorSlowed';
  return kind ? { key: `events.consequence.${kind}`, victim: c.victim, params: { milestone, actorMilestone } } : null;
};

const gameEventDescription = (event, registry) => {
  const lead = gameEventLeadDescription(event, registry);
  const target = String(event?.target?.name || '').trim();
  const text = [...rebuiltClause(event), ...combinedClauses(event)].reduce((out, c) => out + t(c.key, { target, ...c.params }), String(lead));
  const consequence = consequenceClause(event);
  if (!consequence) return text;
  return text + t(consequence.key, { victim: String(consequence.victim?.name || '').trim(), actor: String(event?.actor?.name || '').trim(), ...consequence.params });
};

const renderGameEventDescription = (event, registry, playerRaceByID) => {
  const lead = renderGameEventLeadDescription(event, registry, playerRaceByID);
  const clauses = [...rebuiltClause(event), ...combinedClauses(event)];
  const consequence = consequenceClause(event);
  if (clauses.length === 0 && !consequence) return lead;
  const targetSpan = gamePlayerNameSpan(event?.target, 'ct');
  return (
    <>
      {lead}
      {clauses.map((c, i) => <React.Fragment key={`clause-${i}`}>{youFill(c.key, { target: targetSpan, ...c.params }, { target: event?.target })}</React.Fragment>)}
      {consequence ? youFill(consequence.key, { victim: gamePlayerNameSpan(consequence.victim, 'cv'), actor: gamePlayerNameSpan(event?.actor, 'ca'), ...consequence.params }, { victim: consequence.victim, actor: event?.actor }) : null}
    </>
  );
};

// openFieldLabel says where a place away from bases is, in the reader's language.
const openFieldLabel = (base, event = null, options) => {
  const of = base?.open_field;
  if (!of) return '';
  if (of.relation === 'near_base') return t('events.location.nearBase', { location: ownedBaseWords(of.ref, event, options) });
  if (of.relation === 'near_player_base') return t('events.location.nearPlayerBase', { player: of.ref });
  if (of.relation === 'player_side') return t('events.location.playerSide', { player: of.ref });
  if (of.relation === 'middle') return t('events.location.middle');
  return '';
};

// ownedBaseWords tells a base named after a player already in the sentence by "your" or "their": the
// viewer's own anywhere, the target's once they are named, and the actor's when nobody else is named before
// the place ("AnimalMove recalls from their main base"), else "their own", as "their" would read as the
// target's ("X attacks Y at their own natural").
const ownedBaseWords = (name, event, { actorFirst = false } = {}) => {
  const label = String(name || '').trim();
  if (!label) return '';
  const own = (player) => {
    const who = String(player?.name || '').trim();
    return who && label.startsWith(`${who}'s `) ? label.slice(who.length + 3) : null;
  };
  const yours = label.match(new RegExp(`^.*${YOU_MARKER}'s (.+)$`));
  if (yours) return t('events.place.yours', { place: localizePlace(yours[1], t) });
  const ofTarget = event?.target ? own(event.target) : null;
  if (ofTarget != null) return t('events.place.their', { place: localizePlace(ofTarget, t) });
  const ofActor = own(event?.actor);
  if (ofActor != null) return t(actorFirst || !event?.target ? 'events.place.their' : 'events.place.theirOwn', { place: localizePlace(ofActor, t) });
  return localizeBaseName(label, t);
};

const withMineralOnly = (text, base) => {
  const raw = String(base?.name || '').toLowerCase();
  return text && base?.mineral_only === true && !raw.includes('mineral only') ? t('events.location.mineralOnly', { name: text }) : text;
};

const gameEventLocationLabel = (event) => {
  const openField = openFieldLabel(event?.base, event);
  if (openField) return openField;
  if (isOpenFieldLocation(event)) return localizeOpenField(event?.base?.name, t);
  return withMineralOnly(ownedBaseWords(event?.base?.name, event), event?.base);
};

// Same mineral-only suffix convention as gameEventLocationLabel. Empty when the
// event has no target_base, i.e. the destination is unknown.
const gameEventTargetLocationLabel = (event) => withMineralOnly(localizeBaseName(event?.target_base?.name, t), event?.target_base);

// recallFromLabel is where a recall was cast: the recaller's own base reads "their", as they are named first.
const recallFromLabel = (event) => openFieldLabel(event?.base, event, { actorFirst: true }) || ownedBaseWords(event?.base?.name, event, { actorFirst: true });

// recallDestination splits a recall's destination into the owner it is named after, if any, and the rest:
// "TZPNEWB's expa at 3's natural" is TZPNEWB and "expa at 3's natural", so the owner is drawn as a name.
const recallDestination = (event) => {
  const label = gameEventTargetLocationLabel(event);
  const raw = String(event?.target_base?.name || '').trim();
  const owner = event?.target_owner;
  const ownerName = String(owner?.name || '').trim();
  if (!label || !ownerName) return { label, owner: null, rest: '' };
  if (raw.startsWith(`${ownerName}'s `)) return { label, owner, rest: withMineralOnly(localizePlace(raw.slice(ownerName.length + 3), t), event.target_base), named: true };
  return { label, owner, rest: '', named: false };
};

// boOpenerLines groups the "bo_openers" event's per-(player × BO) entries into
// one line per player, preserving the backend's registry ordering. Each line
// carries the player identity needed by both the events-list row and the
// per-start-location map labels.
const boOpenerLines = (event) => {
  const entries = Array.isArray(event?.build_orders) ? event.build_orders : [];
  const byPlayer = new Map();
  for (const entry of entries) {
    const pid = entry?.player_id;
    if (pid == null) continue;
    const key = String(pid);
    if (!byPlayer.has(key)) {
      byPlayer.set(key, {
        playerID: pid,
        name: String(entry?.name || '').trim() || t('events.playerFallback'),
        color: entry?.color || '',
        race: entry?.race || '',
        teamWon: Boolean(entry?.team_won),
        team: entry?.team,
        startLocation: localizeBaseName(entry?.start_location, t),
        boNames: [],
      });
    }
    const rawBoName = String(entry?.build_order || '').trim();
    const boName = t.buildLabel(entry?.feature_key ? t.serverExact(`server.marker.${entry.feature_key}.name`, rawBoName) : rawBoName);
    const mods = (Array.isArray(entry?.modifiers) ? entry.modifiers.filter(Boolean) : [])
      .map((mod) => t.server(`server.name.${slugKey(mod)}`, mod));
    // Fold modifier tags into the opener name inline: "2-Rax Bio (all-in, proxy)".
    const display = boName && mods.length ? `${boName} (${mods.join(', ')})` : boName;
    const line = byPlayer.get(key);
    if (display && !line.boNames.includes(display)) line.boNames.push(display);
  }
  return Array.from(byPlayer.values());
};

// Renders one line as "X starts at L and opens with BO", dropping whichever
// clause is missing (no start location, no resolved BO, or both).
const boOpenerLineText = (line) => {
  const bo = line.boNames.join(' / ');
  const params = { name: line.name, location: line.startLocation, bo };
  if (line.startLocation && bo) return t('events.opener.startsAndOpens', params);
  if (line.startLocation) return t('events.opener.starts', params);
  if (bo) return t('events.opener.opens', params);
  return line.name;
};

const RUSH_SENTENCE_KEYS = {
  cannon_rush: 'cannonRush',
  bunker_rush: 'bunkerRush',
  zergling_rush: 'zerglingRush',
};

const PROXY_SENTENCE_KEYS = {
  proxy_gate: 'proxyGateway',
  proxy_rax: 'proxyBarracks',
  proxy_factory: 'proxyFactory',
  proxy_starport: 'proxyStarport',
};

const boEventName = (eventType, registry) => {
  const def = registry?.[eventType];
  return markerName(def) || t.server(`server.marker.${eventType}.name`, prettyPatternName(eventType.replace(/^bo_/, '')));
};

const fallbackEventName = (event) => {
  const rawType = event?.type || 'event';
  return t.server(`server.marker.${normalizeEventType(rawType)}.name`, prettyPatternName(rawType));
};

const NUKE_SENTENCE_KEYS = {
  ghost_killed: 'events.sentence.nukeGhostKilled',
  cancelled: 'events.sentence.nukeCancelled',
};

const nukeSentence = (event) => {
  const killed = Number(event?.outcome?.killed_units) || 0;
  if (event?.result === 'landed' && killed > 0) return { key: 'events.sentence.nukesKilling', count: killed };
  return { key: NUKE_SENTENCE_KEYS[event?.result] || 'events.sentence.nukes', count: killed };
};

const RECALL_WORKERS_WORTH_NAMING = 5;
const RUSH_WORKERS_WORTH_NAMING = 3;

const rushOutcomeSuffix = (event) => {
  const workers = Number(event?.outcome?.workers) || 0;
  return workers >= RUSH_WORKERS_WORTH_NAMING ? t('events.rush.killedWorkers', { count: workers }) : '';
};

const DROP_RESULT_KEYS = {
  traded_well: 'events.drop.tradedWell',
  big_trade: 'events.drop.bigTrade',
  traded_poorly: 'events.drop.tradedPoorly',
};

// A drop that killed a town hall names it: a Lair down says more than a devastating drop.
const townHallSuffix = (event) => {
  const raw = String(event?.outcome?.town_hall_unit || '').trim();
  return raw ? t('events.drop.townHall', { unit: t.server(`server.name.${slugKey(raw)}`, raw) }) : '';
};

const dropOutcomeSuffix = (event) => townHallSuffix(event) + (DROP_RESULT_KEYS[event?.result] ? t(DROP_RESULT_KEYS[event.result]) : '');

const RECALL_RESULT_KEYS = {
  razed_base: 'events.recall.razedBase',
  razed: 'events.recall.razed',
  wiped: 'events.recall.wiped',
  traded_well: 'events.recall.tradedWell',
  traded_poorly: 'events.recall.tradedPoorly',
};

// An engine recall says how many units came through; a command-inferred one, how many recalls it groups.
const recallCountFragment = (event) => {
  if (Number(event?.unit_count) > 0) return t('events.fragment.units', { count: event.unit_count });
  return Number(event?.recall_count || 0) > 1 ? t('events.fragment.count', { count: event.recall_count }) : '';
};

const recallOutcomeSuffix = (event) => {
  const hallucination = Number(event?.hallucinated) > 0 ? t('events.recall.hallucination') : '';
  const chained = event?.chained ? t('events.recall.chained') : '';
  const workers = Number(event?.outcome?.workers) || 0;
  const razedWithWorkers = event?.result === 'razed' && workers >= RECALL_WORKERS_WORTH_NAMING;
  const key = razedWithWorkers ? 'events.recall.razedWorkers' : RECALL_RESULT_KEYS[event?.result];
  return hallucination + chained + (key ? t(key, { count: Number(event?.outcome?.buildings) || 0, workers }) : '');
};

const CARRIER_SEEN_AT_ONCE = 20;
const CARRIER_ATTACKED_AT_ONCE = 30;
const CARRIER_JUDGE_AFTER = 120;
const CARRIER_RATE_WINDOW = 180;

const spokenDuration = (seconds) => {
  const s = Math.max(0, Math.round(Number(seconds) || 0));
  return s < 90 ? t('events.duration.seconds', { count: s }) : t('events.duration.minutes', { count: Math.round(s / 60) });
};

const ordinal = (n) => {
  const tens = n % 100;
  const suffix = tens >= 11 && tens <= 13 ? 'th' : ({ 1: 'st', 2: 'nd', 3: 'rd' }[n % 10] || 'th');
  return t(`events.ordinal.${suffix}`, { n });
};

const goliathsPerMinute = (r, from, to) => {
  const made = (r.goliaths_made || []).filter((g) => g.done_second > from && g.done_second <= to).length;
  return { made, rate: (made * 60) / Math.max(1, to - from) };
};

// carrierProduction says how the Terran's Goliath production changed once they saw the switch: the three minutes
// after the sighting against the stretch from the Fleet Beacon to it.
const carrierProduction = (r) => {
  const to = Math.min(r.seen_second + CARRIER_RATE_WINDOW, r.end_second);
  if (to - r.seen_second < 60) return null;
  const after = goliathsPerMinute(r, r.seen_second, to);
  if (after.made === 0) return ['events.carrier.goliathsNone', {}];
  if (after.rate < 0.5) return ['events.carrier.goliathsBarely', {}];
  const before = goliathsPerMinute(r, r.beacon_second, r.seen_second);
  if (r.seen_second - r.beacon_second < 60 || before.rate < 0.5) return ['events.carrier.goliathsRate', { count: Math.round(after.rate) }];
  const ratio = after.rate / before.rate;
  if (ratio >= 3.5) return ['events.carrier.goliathsMoreThanTriple', {}];
  if (ratio >= 2.75) return ['events.carrier.goliathsTriple', {}];
  if (ratio >= 1.8) return ['events.carrier.goliathsDouble', {}];
  if (ratio <= 0.6) return ['events.carrier.goliathsFewer', {}];
  return ['events.carrier.goliathsSteady', {}];
};

// mutaArrivalSentence is a muta_arrival event as [key, params] parts: how many Mutalisks came and the Turrets
// that met them.
const mutaArrivalSentence = (t, event) => {
  const a = event?.muta_arrival;
  const mutas = Number(a?.mutas || 0);
  const out = [['events.sentence.mutaArrival', { mutas: mutas > 0 ? t.plural('events.muta.mutasReach', mutas) : t('events.muta.someMutasReach') }]];
  if (!a) return out;
  const up = Number(a.turrets_up || 0);
  const building = Number(a.turrets_building || 0);
  if (up > 0 && building > 0) out.push(['events.muta.turretsUpAndBuilding', { up: t.plural('events.muta.turrets', up), count: building }]);
  else if (up > 0) out.push(['events.muta.turretsUp', { up: t.plural('events.muta.turrets', up) }]);
  else if (building > 0) out.push(['events.muta.turretsBuilding', { building: t.plural('events.muta.turrets', building) }]);
  else out.push(['events.muta.noTurrets', {}]);
  return out;
};

// carrierSentence is a Carrier switch event as [key, params] parts a sentence builder joins. The switch says how
// far it got before the Terran saw it; the sighting says how the Terran's Goliath production changed and when
// they attacked.
const carrierSentence = (eventType, event) => {
  const r = event?.carrier_reaction;
  if (eventType === 'carrier_switch') {
    const out = [['events.sentence.carrierSwitch', {}]];
    if (!r) return out;
    if (r.seen_second < 0) return [...out, ['events.carrier.neverSeen', {}]];
    if (r.seen_second - r.beacon_second <= CARRIER_SEEN_AT_ONCE) return [...out, ['events.carrier.seenAtOnce', {}]];
    const carriersOut = (r.carriers || []).filter((c) => c.done_second <= r.seen_second).length;
    if (carriersOut > 0) return [...out, ['events.carrier.untilOut', { nth: ordinal(carriersOut) }]];
    if ((r.carriers || []).some((c) => c.start_second <= r.seen_second)) return [...out, ['events.carrier.untilBuilding', {}]];
    return [...out, ['events.carrier.seenEarly', {}]];
  }
  const out = [[r?.seen_carrier ? 'events.sentence.carrierSpotted' : 'events.sentence.carrierSpottedBeacon', {}]];
  if (!r) return out;
  if (r.decided) out.push(['events.carrier.decided', {}]);
  const production = carrierProduction(r);
  if (production) out.push(production);
  const attackedAfter = r.charge_second - r.seen_second;
  if (r.charge_second >= 0) out.push(attackedAfter <= CARRIER_ATTACKED_AT_ONCE ? ['events.carrier.attacksNow', {}] : ['events.carrier.attacksLater', { duration: spokenDuration(attackedAfter) }]);
  else if (r.end_second - r.seen_second >= CARRIER_JUDGE_AFTER) out.push(['events.carrier.neverAttacks', {}]);
  return out;
};

const carrierCounterKey = (event) => (event?.carrier_reaction?.seen_carrier ? 'events.sentence.carrierCounter' : 'events.sentence.carrierCounterBeacon');
const carrierCounterAfter = (event) => {
  const r = event?.carrier_reaction;
  return spokenDuration(r ? r.charge_second - r.seen_second : 0);
};

const gameEventLeadDescription = (event, registry) => {
  const eventType = normalizeEventType(event?.type);
  const actor = String(event?.actor?.name || '').trim();
  const target = String(event?.target?.name || '').trim();
  const location = gameEventLocationLabel(event);

  if (eventType === 'bo_openers') {
    const lines = boOpenerLines(event);
    if (lines.length === 0) return t('events.buildOrders');
    return lines.map((line) => boOpenerLineText(line)).join(t('list.clauseSeparator'));
  }

  if (typeof eventType === 'string' && eventType.startsWith('bo_')) {
    const bo = boEventName(eventType, registry);
    return actor ? t('events.sentence.opensWith', { actor, bo }) : t('events.sentence.opensWithNoActor', { bo });
  }

  if (eventType === 'player_start') {
    if (actor && location) return t('events.sentence.startsAt', { actor, location });
    if (actor) return t('events.sentence.starts', { actor });
    return t('events.playerStart');
  }
  if (eventType === 'leave_game') return actor ? t('events.sentence.leavesGame', { actor }) : t('events.playerLeavesGame');
  if (eventType === 'player_dropped') return actor ? t('events.sentence.droppedFromGame', { actor }) : t('events.playerDroppedFromGame');
  if (eventType === 'mass_disconnect') return actor ? t('events.sentence.massDisconnect', { actor }) : t('events.massDisconnect');
  if (eventType === 'player_stopped_playing') return actor ? t('events.sentence.stopsPlaying', { actor }) : t('events.playerStopsPlaying');
  if (eventType === 'late_alliance') {
    const teams = Array.isArray(event?.alliance_teams) ? event.alliance_teams : [];
    const teamPhrases = teams
      .map((team) => Array.isArray(team) ? team.map((p) => String(p?.name || '').trim()).filter(Boolean) : [])
      .filter((names) => names.length >= 2)
      .map((names) => t('events.sentence.formAlliance', { players: joinWithAnd(names) }));
    if (teamPhrases.length > 0) return teamPhrases.join(t('list.clauseSeparator'));
    if (actor && target) return t('events.sentence.alliesWith', { actor, target });
    return actor ? t('events.sentence.formsAlliance', { actor }) : t('events.alliance');
  }
  if (eventType === 'team_stacking_detected') return t('events.teamStackingDetected');
  if (eventType === 'gas_steal') {
    if (actor && target) return t('events.sentence.gasStealAt', { actor, target });
    return actor ? t('events.sentence.gasSteal', { actor }) : t('events.gasSteal');
  }
  if (eventType === 'manner_pylon') {
    if (actor && target) return t('events.sentence.mannerPylonAt', { actor, target });
    return actor ? t('events.sentence.mannerPylon', { actor }) : t('events.mannerPylon');
  }
  if (eventType === 'first_reaver') return actor ? t('events.sentence.firstReaver', { actor }) : t('events.firstReaver');
  if (eventType === 'first_corsair') return actor ? t('events.sentence.firstCorsair', { actor }) : t('events.firstCorsair');
  if (eventType === 'speedlot') return actor ? t('events.sentence.speedlot', { actor }) : t('events.zealotSpeed');
  if (eventType === 'location_inactive') return location ? t('events.locationInactive', { location }) : t('events.locationInactiveNoLocation');
  if (eventType === 'expansion') {
    if (actor && isActorAtOwnNaturalBase(event)) return t('events.sentence.expandsToNatural', { actor });
    return actor && location ? t('events.sentence.expandsTo', { actor, location }) : t('events.expansion');
  }
  const fight = fightSentence(event, eventType, Boolean(actor), Boolean(target), location);
  if (fight) return fight.key ? t(fight.key, { actor, target, ...fight.params }) : t(fight.fallback);
  const insight = insightSentence(event, eventType, Boolean(actor), location);
  if (insight) return (insight.key ? t(insight.key, { actor, target, ...insight.params }) : t(insight.fallback)) + forgeKillSuffix(event) + darkTemplarSuffix(event, actor);
  if (eventType === 'scout') return actor && target && location ? t('events.sentence.scouts', { actor, target, location }) : t('events.scout');
  if (DROP_TEXT[eventType]) {
    const fallback = t(DROP_TEXT[eventType].label);
    if (!actor || !target || !location) return fallback;
    // event.base is the destination polygon for drops (toReplayEvent stamps
    // DstPolyID there). Source, when worldstate could resolve it, lives on
    // payload.sb → event.source_base.
    const sourceLabel = ownedBaseWords(event?.source_base?.name, event, { actorFirst: true });
    const count = Number(event?.drop_count || 0) > 1 ? t('events.fragment.transports', { count: event.drop_count }) : '';
    const from = sourceLabel ? t('events.fragment.from', { location: sourceLabel }) : '';
    // Words stand in for the transport's icon, which a plain sentence (a title, a tooltip) cannot show.
    const transport = DROP_TRANSPORT_NAMES[eventType];
    const icon = ` ${transport ? t.server(`server.name.${transport}`, transport) : t('events.transportAlt')}`;
    const params = { actor, target, location, icon, count, from };
    if (event?.result === 'devastating') return t('events.sentence.devastatingDrop', { ...params, kind: t(`events.dropKind.${eventType}`) }) + townHallSuffix(event);
    return t(DROP_TEXT[eventType].sentence, params) + dropOutcomeSuffix(event);
  }
  if (eventType === 'recall') {
    // CastRecall's X/Y is the *source* of the teleport; the destination is
    // the Arbiter's location, which the command stream doesn't carry. The
    // backend infers the destination via attack-coincidence + post-recall
    // activity heuristics (see worldstate.emitRecallEvents); when neither
    // proxy fires we surface "(destination unknown)".
    const dest = recallDestination(event);
    const count = recallCountFragment(event);
    if (!actor) return t('events.recall');
    const fromLabel = recallFromLabel(event);
    const from = fromLabel ? t('events.fragment.from', { location: fromLabel }) : '';
    const ownerName = String(dest.owner?.name || '').trim();
    const ownedPlace = isYouPlayer(dest.owner) ? t('events.place.yours', { place: dest.rest }) : t('events.place.owned', { owner: ownerName, place: dest.rest });
    const params = { actor, icon: '', count, from, owner: ownerName, location: dest.named ? ownedPlace : dest.label };
    const suffix = recallOutcomeSuffix(event);
    if (dest.label) {
      return (dest.owner && !dest.named ? t('events.sentence.recallsToOwner', params) : t('events.sentence.recallsTo', params)) + suffix;
    }
    return t('events.sentence.recallsUnknown', params) + suffix;
  }
  if (eventType === 'nydus_attack') {
    if (!actor || !target || !location) return t('events.offensiveNydus');
    return t('events.sentence.nydus', { actor, target, location, icon: '' });
  }
  if (eventType === 'nuke') {
    if (!actor || !target || !location) return t('events.nuke');
    const { key, count } = nukeSentence(event);
    return t(key, { actor, target, location, count });
  }
  if (RUSH_SENTENCE_KEYS[eventType]) {
    const kind = RUSH_SENTENCE_KEYS[eventType];
    if (actor && target) return t(`events.sentence.${kind}`, { actor, target }) + rushOutcomeSuffix(event);
    if (actor && location) return t(`events.sentence.${kind}At`, { actor, location });
    if (actor) return t(`events.sentence.${kind}NoTarget`, { actor });
    return t('events.rush');
  }
  if (eventType === 'takeover') {
    if (actor && isActorAtOwnNaturalBase(event)) return t('events.sentence.takesOverNatural', { actor });
    return actor && location ? t('events.sentence.takesOver', { actor, location }) : t('events.takeover');
  }
  if (PROXY_SENTENCE_KEYS[eventType]) {
    const kind = PROXY_SENTENCE_KEYS[eventType];
    if (actor && location) return t(`events.sentence.${kind}`, { actor, location });
    if (actor) return t(`events.sentence.${kind}NoLocation`, { actor });
    if (location) return t(`events.${kind}At`, { location });
    return t(`events.${kind}`);
  }
  if (eventType === 'became_terran') return actor ? t('events.sentence.becameTerran', { actor }) : t('events.becameTerran');
  if (eventType === 'became_zerg') return actor ? t('events.sentence.becameZerg', { actor }) : t('events.becameZerg');
  if (eventType === 'mech_transition') return actor ? t('events.sentence.mechTransition', { actor, count: Number(event?.unit_count || 0) }) : t('events.mechTransition');
  if (eventType === 'carrier_switch' || eventType === 'carrier_spotted') {
    if (!actor) return t(eventType === 'carrier_switch' ? 'events.carrierSwitch' : 'events.carrierSpotted');
    return carrierSentence(eventType, event).map(([key, params]) => t(key, { actor, target, ...params })).join('');
  }
  if (eventType === 'muta_arrival') {
    if (!actor || !target) return t('events.mutaArrival');
    return mutaArrivalSentence(t, event).map(([key, params]) => t(key, { actor, target, ...params })).join('');
  }
  if (eventType === 'maxed_out') return actor ? t('events.sentence.maxedOut', { actor }) : t('events.maxedOut');
  if (eventType === 'carrier_counter') return actor && target ? t(carrierCounterKey(event), { actor, target, duration: carrierCounterAfter(event) }) : t('events.carrierCounter');
  if (eventType === 'forge_snipe') return actor && target ? t('events.sentence.forgeSnipe', { actor, target, level: Number(event?.unit_count || 1) }) : t('events.forgeSnipe');
  return fallbackEventName(event);
};

// The backend marks the user's own players by appending this to their display
// name, so every surface gets it without threading a flag through each payload.
// Splitting it back out here is what lets the marker carry its own tooltip
// rather than sitting inert inside a string.
const YOU_MARKER = '🫵';

// What the Battle.net profile tells us about a player, rendered as a compact
// strip under their name. Every field is optional: the bridge may be off, the
// profile may not be cached yet, and plenty of accounts never ladder.

const PlayerDisplayName = ({ name }) => {
  const t = useT();
  const text = String(name ?? '');
  if (!text.endsWith(YOU_MARKER)) return <>{text}</>;
  return (
    <>
      {text.slice(0, -YOU_MARKER.length).trimEnd()}
      <span className="you-marker" data-tip={t('player.youTip')}>{YOU_MARKER}</span>
    </>
  );
};

// Built-in progamer profiles come from the embedded pro pack, not from the
// user's database. Their player keys carry the "pro:" prefix.
const FEATURED_KEY_PREFIX = 'pro:';
const isFeaturedPlayerKey = (key) => String(key || '').trim().toLowerCase().startsWith(FEATURED_KEY_PREFIX);

const ProPhoto = ({ url, name, large, credit }) => {
  const t = useT();
  const cls = large ? 'pro-photo pro-photo-large' : 'pro-photo';
  if (!url) {
    return <span className={`pro-photo-placeholder ${large ? 'pro-photo-large' : ''}`} aria-hidden="true">★</span>;
  }
  const img = <img className={cls} src={url} alt={name ? t('player.portraitAlt', { name }) : t('player.portraitAltGeneric')} title={credit ? t('player.photoCredit') : undefined} loading="lazy" />;
  if (!credit) return img;
  return <a href={credit} target="_blank" rel="noopener noreferrer" className="pro-photo-link" title={t('player.photoCredit')}>{img}</a>;
};

const FeaturedBadge = ({ compact }) => {
  const t = useT();
  return (
    <span className="featured-badge" title={t('player.featured.badgeTitle')}>
      ★{compact ? '' : t('player.featured.badgeLabel')}
    </span>
  );
};

// Country codes arrive from the SC:R bridge after the page has already
// rendered, because fetching them is rate-limited and deliberately slow. Rather
// than block the render or make the user reload, the page keeps polling a
// cache-only endpoint and publishes what lands here; every flag reads through
// it, so flags appear in place as they resolve.
const CountryFlagOverrideContext = React.createContext(null);

const CountryFlag = ({ code, playerKey }) => {
  const overrides = React.useContext(CountryFlagOverrideContext);
  const resolved = code || (playerKey ? overrides?.[String(playerKey).trim().toLowerCase()] : null);
  if (!resolved) return null;
  const flag = countryCodeToFlag(resolved);
  if (!flag) return null;
  return <span className="country-flag" title={countryCodeToName(resolved)}>{flag}</span>;
};

// COUNTRY_FLAG_POLL_MS paces the cache-only poll: it costs one local DB read and
// no bridge budget, so the cadence is chosen for how fast flags feel like they
// arrive rather than for cost. COUNTRY_FLAG_POLL_MAX_TICKS stops a page that
// will never resolve (players with no Battle.net profile) polling for ever.
// The games list refreshes on library progress at most this often, since
// progress events can arrive several times a second during the initial load.

const COUNTRY_FLAG_POLL_MS = 2000;
const COUNTRY_FLAG_POLL_MAX_TICKS = 45;

// Polling stops as soon as nothing is outstanding and the server reports no
// backfill in flight.
const isShieldBatteryKey = (key) => String(key || '').startsWith('sb:');

const SB_LADDER_LABELS = { '1v1': '1v1', '2v2': '2v2', '2v2bgh': '2v2 BGH' };

function ShieldBatterySection({ profile, refreshing }) {
  const t = useT();
  const ladder = Array.isArray(profile?.ladder) ? profile.ladder : [];
  const main = ladder[0];
  return (
    <div className="wps-section">
      <div className="workflow-card-title wps-section-title wps-section-title--with-notice">
        <span>{t('player.sb.title')}</span>
        {(profile?.accounts || []).map((a) => (
          <a key={a.url} className="wps-section-link" href={a.url} target="_blank" rel="noopener noreferrer">{a.name} ↗</a>
        ))}
        {refreshing ? (
          <span className="engine-notice engine-notice--running" role="status">{t('player.sb.refreshing')}</span>
        ) : null}
      </div>
      {!profile ? (
        <div className="chart-empty">{refreshing ? t('player.sb.fetchingProfile') : t('player.sb.unavailable')}</div>
      ) : (<>
        <div className="wps-stats">
          <div className="wps-stat">
            <span className="wps-stat-label">{t('player.bnet.ladder')}</span>
            <span className="wps-stat-value">
              {main ? t('player.bnet.mmr', { mmr: main.rating }) : t('player.bnet.unranked')}
            </span>
            {ladder.map((l) => (
              <span key={l.type} className="wps-stat-sub">
                {`${SB_LADDER_LABELS[l.type] || l.type} #${l.rank} · ${l.rating} · ${l.wins}-${l.losses}`}
              </span>
            ))}
          </div>
          <div className="wps-stat">
            <span className="wps-stat-label">{t('player.stats.games')}</span>
            <span className="wps-stat-value">{Number(profile.lifetime_games || 0).toLocaleString()}</span>
          </div>
          <div className="wps-stat">
            <span className="wps-stat-label">{t('common.lastPlayed')}</span>
            <span className="wps-stat-value">{profile.last_played_at ? formatRelativeReplayDate(profile.last_played_at) : <NoValue />}</span>
          </div>
        </div>
      </>)}
    </div>
  );
}

// A ShieldBattery game opens its results page on shieldbattery.net from
// anywhere on the row except the opponent links, which open the local player.
const externalGameRowProps = (url) => {
  if (!url) return {};
  const open = () => window.open(url, '_blank', 'noopener,noreferrer');
  return {
    role: 'link',
    tabIndex: 0,
    'data-href': url,
    'data-linked': 'true',
    onClick: (e) => { if (!e.target.closest('button, a')) open(); },
    onKeyDown: (e) => { if (e.key === 'Enter') open(); },
  };
};

// A built-in pro may play on both servers. Their games read as one history,
// newest first, with a server column only when both servers show up in it.
const sbMatchup = (g) => {
  const opponents = g.opponents || [];
  if (g.race && opponents.length === 1 && opponents[0].race) {
    return `${g.race.slice(0, 1)}v${opponents[0].race.slice(0, 1)}`;
  }
  return SB_LADDER_LABELS[g.matchmaking_type] || g.matchmaking_type || '';
};

const mergeServerRecentGames = (bnetGames, sbGames) => [
  ...(bnetGames || []).map((g) => ({
    key: `bnet:${g.match_guid || g.game_id || g.played_at}`,
    server: 'bnet',
    race: g.race,
    playedAt: g.played_at,
    mapName: g.map_name,
    ladder: !!g.ladder,
    type: g.matchup,
    playerCount: g.player_count,
    durationSeconds: g.duration_seconds,
    result: g.result,
    apm: g.apm,
    opponents: (g.opponents || []).map((o) => ({ name: o.toon, race: o.race })),
  })),
  ...(sbGames || []).map((g) => ({
    key: `sb:${g.id}`,
    server: 'sb',
    id: g.id,
    replay_id: g.replay_id,
    download_error: g.download_error,
    no_replay: !!g.no_replay,
    url: g.url,
    race: g.race,
    playedAt: g.played_at,
    mapName: g.map_name,
    ladder: !!g.ranked,
    type: sbMatchup(g),
    durationSeconds: g.duration_seconds,
    result: g.result,
    opponents: (g.opponents || []).map((o) => ({ name: o.name, race: o.race, playerKey: o.player_key, local: o.local })),
  })),
].sort((a, b) => String(b.playedAt || '').localeCompare(String(a.playedAt || '')));

function useCountryFlagBackfill(missingKeys, enabled) {
  const [overrides, setOverrides] = useState({});
  const missingSignature = missingKeys.join(',');

  useEffect(() => {
    if (!enabled || missingKeys.length === 0) return undefined;
    let cancelled = false;
    let ticks = 0;
    let timer = null;

    const poll = async () => {
      if (cancelled) return;
      ticks += 1;
      try {
        const res = await api.getBnetCountryCodes(missingKeys);
        if (cancelled) return;
        const codes = res?.country_codes || {};
        if (Object.keys(codes).length > 0) {
          setOverrides((prev) => ({ ...prev, ...codes }));
        }
        const stillMissing = missingKeys.some((k) => !codes[k]);
        if (!stillMissing || (!res?.pending && ticks >= 2) || ticks >= COUNTRY_FLAG_POLL_MAX_TICKS) {
          return;
        }
      } catch {
        // A failed poll is not worth surfacing: the flag simply stays absent.
        if (ticks >= COUNTRY_FLAG_POLL_MAX_TICKS) return;
      }
      timer = setTimeout(poll, COUNTRY_FLAG_POLL_MS);
    };

    timer = setTimeout(poll, COUNTRY_FLAG_POLL_MS);
    return () => {
      cancelled = true;
      if (timer) clearTimeout(timer);
    };
    // missingSignature stands in for missingKeys so a re-render with an
    // equivalent array does not restart the poll.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [missingSignature, enabled]);

  return overrides;
}

const IDENTITY_ICONS = {
  'fingerprint-confirmed': (
    <svg viewBox="0 0 24 24" fillRule="evenodd">
      <path className="ib-subject" d="M13.24 4.63L12.42 3.88L11.77 3.50L11.61 3.35L11.24 3.18L10.65 2.97L9.95 2.79L9.20 2.66L8.36 2.60L7.81 2.64L6.90 2.80L6.38 2.94L5.59 3.24L5.24 3.44L5.09 3.58L4.86 3.67L4.18 4.21L4.00 4.30L3.41 4.87L3.27 5.06L3.24 5.15L2.72 5.80L2.40 6.35L2.24 6.69L2.09 7.09L1.82 8.02L1.72 8.49L1.62 9.39L1.62 9.82L1.71 10.68L1.79 11.12L2.02 11.93L2.27 12.59L2.53 13.08L3.02 13.74L3.21 14.04L3.96 14.79L4.34 15.09L5.20 15.63L6.15 16.07L6.58 16.23L7.35 16.42L8.01 16.52L8.53 16.54L9.68 16.37L10.71 16.11L11.19 15.92L12.11 15.43L12.43 15.34L12.62 15.43L12.67 15.69L12.60 16.12L12.47 16.47L12.29 16.75L12.07 16.96L11.47 17.22L10.33 17.57L9.48 17.72L8.59 17.78L7.82 17.78L7.21 17.72L6.60 17.59L5.90 17.38L5.19 17.10L4.48 16.74L3.96 16.44L3.63 16.16L3.37 16.00L2.16 14.80L2.03 14.57L1.86 14.42L1.82 14.29L1.43 13.74L1.09 13.01L0.72 12.04L0.49 11.26L0.39 10.60L0.35 9.82L0.36 8.99L0.43 8.27L0.58 7.59L0.86 6.77L1.31 5.70L1.38 5.57L1.45 5.52L1.54 5.28L1.75 5.04L1.96 4.65L2.28 4.31L2.36 4.14L3.31 3.19L3.48 3.11L3.67 2.92L3.80 2.87L4.34 2.49L5.02 2.14L5.94 1.76L6.37 1.62L7.18 1.44L8.33 1.33L9.05 1.34L9.87 1.42L10.77 1.65L11.46 1.88L12.06 2.12L12.76 2.52L13.30 2.94L13.44 2.99L13.59 3.16L13.70 3.20L13.93 3.38L14.55 4.00L14.73 4.23L14.79 4.36L15.02 4.56L15.06 4.70L15.40 5.14L15.55 5.47L15.65 5.57L15.81 5.86L16.22 6.88L16.45 7.75L16.61 8.72L16.65 9.67L16.60 10.57L16.42 11.59L16.30 11.84L16.13 12.02L15.91 12.15L15.42 12.30L14.93 12.53L14.87 12.47L14.88 12.27L15.22 10.97L15.33 9.90L15.30 8.77L15.14 7.80L14.80 6.75L14.62 6.35L14.46 6.19L14.36 5.94L14.12 5.65L13.99 5.39ZM5.31 7.01L5.52 6.90L5.73 6.69L6.01 6.52L6.32 6.23L6.76 5.93L7.36 5.69L7.68 5.61L8.32 5.52L8.91 5.53L9.34 5.58L10.05 5.84L10.74 6.26L11.53 6.99L11.70 7.30L12.16 7.93L12.26 8.17L12.36 8.27L12.57 8.68L12.97 9.61L13.14 10.08L13.31 10.87L13.27 11.73L13.10 12.30L12.62 12.95L12.40 13.44L12.28 13.55L12.12 13.93L11.88 14.27L11.78 14.36L11.57 14.44L11.29 14.41L11.17 14.29L11.14 14.06L11.21 13.85L11.50 13.44L11.58 13.22L11.76 13.01L11.91 12.66L12.10 12.43L12.35 11.90L12.51 11.26L12.45 10.68L12.23 9.94L11.89 9.12L11.43 8.27L10.81 7.37L10.47 7.05L10.14 6.81L9.79 6.63L9.25 6.43L8.46 6.38L8.12 6.40L7.52 6.50L7.25 6.59L6.80 6.81L6.26 7.22L6.17 7.25L5.82 7.57L4.78 8.66L4.47 9.03L4.41 9.15L4.18 9.37L4.12 9.49L3.99 9.57L3.60 9.62L3.44 9.56L3.38 9.43L3.39 9.14L3.50 8.91L3.79 8.60L3.87 8.43L4.11 8.14L4.93 7.32ZM8.96 7.18L9.59 7.35L9.94 7.52L10.21 7.79L10.40 7.89L10.76 8.31L10.97 8.61L11.06 8.84L11.16 8.94L11.26 9.15L11.46 9.84L11.51 10.39L11.49 10.98L11.40 11.54L11.21 12.13L10.85 12.98L10.41 13.90L10.18 14.32L10.08 14.42L9.98 14.67L9.82 14.81L9.65 15.13L9.53 15.27L9.37 15.37L9.20 15.41L9.03 15.40L8.87 15.32L8.82 15.10L8.83 14.89L8.90 14.76L9.03 14.65L9.07 14.51L9.18 14.42L9.22 14.29L9.44 14.02L9.90 13.19L9.95 12.96L10.12 12.68L10.18 12.44L10.37 12.12L10.58 11.56L10.68 11.15L10.75 10.63L10.74 10.29L10.68 9.94L10.45 9.31L10.33 9.09L10.01 8.66L9.43 8.16L9.27 8.06L8.94 7.96L8.28 7.92L7.85 7.98L7.33 8.20L7.02 8.42L6.76 8.66L6.57 8.96L6.41 9.13L6.18 9.51L5.62 10.69L5.25 11.14L5.16 11.31L4.61 11.76L4.11 12.07L3.92 12.09L3.76 12.03L3.63 11.91L3.57 11.72L3.59 11.51L3.66 11.36L3.79 11.25L4.37 10.92L4.74 10.54L4.80 10.38L5.19 9.79L5.29 9.44L5.58 8.90L5.93 8.43L6.40 7.93L6.94 7.55L7.24 7.40L7.79 7.20L8.25 7.13ZM19.71 20.69L19.41 20.36L19.39 20.24L19.67 20.07L20.30 19.48L20.39 19.30L20.87 18.65L21.05 18.22L21.12 18.19L22.63 19.64L23.56 20.65L23.62 20.86L23.65 21.16L23.61 21.67L23.51 21.91L23.34 22.14L23.10 22.36L22.85 22.53L22.62 22.62L22.38 22.67L21.89 22.65L21.69 22.59L21.27 22.23ZM8.31 14.25L8.18 14.45L8.01 14.61L7.95 14.76L7.78 14.91L7.71 15.07L7.50 15.22L7.33 15.24L7.04 15.13L6.97 15.05L6.94 14.85L7.21 14.41L7.83 13.57L8.42 12.66L8.65 12.22L8.98 11.40L9.12 10.72L9.06 10.01L9.00 9.85L8.85 9.64L8.58 9.48L8.38 9.46L8.16 9.51L7.96 9.62L7.80 9.76L7.65 10.02L7.31 10.94L7.15 11.20L7.04 11.31L6.85 11.73L6.73 11.84L6.38 12.42L6.17 12.61L6.06 12.82L5.56 13.35L5.19 13.65L5.05 13.72L4.84 13.74L4.69 13.71L4.58 13.62L4.52 13.50L4.49 13.29L4.52 13.18L4.60 13.08L5.53 12.22L5.69 11.94L5.92 11.67L6.27 11.09L6.95 9.71L7.32 9.15L7.61 8.91L7.86 8.76L8.09 8.70L8.52 8.67L8.80 8.71L9.07 8.81L9.41 9.04L9.59 9.25L9.75 9.55L9.88 9.94L9.94 10.67L9.83 11.43L9.55 12.21L9.11 13.07ZM11.96 5.22L12.11 5.37L12.48 5.88L12.95 6.68L13.26 7.31L13.36 7.65L13.34 7.86L13.25 7.99L13.11 8.06L12.84 8.06L12.65 7.93L12.23 7.05L11.92 6.47L11.73 6.21L11.24 5.66L11.04 5.56L10.77 5.30L10.17 4.99L9.39 4.74L8.84 4.64L8.31 4.63L7.81 4.67L7.35 4.77L6.74 4.99L6.38 5.19L5.75 5.72L5.62 5.76L5.57 5.89L5.29 6.15L5.18 6.37L5.01 6.52L4.90 6.75L4.54 7.13L4.42 7.21L4.19 7.25L4.02 7.21L3.90 7.04L3.90 6.88L3.96 6.68L4.44 5.99L4.53 5.79L5.34 4.91L5.51 4.83L5.75 4.62L6.10 4.40L6.64 4.15L7.35 3.89L7.73 3.83L8.70 3.80L9.37 3.86L9.92 3.99L10.39 4.15L10.97 4.44L11.48 4.80ZM7.70 11.40L7.81 11.15L7.98 10.93L8.12 10.84L8.30 10.80L8.43 10.86L8.47 10.94L8.48 11.17L8.40 11.41L8.24 11.75L8.21 11.93L8.09 12.06L7.94 12.41L7.79 12.58L7.60 13.00L7.49 13.10L7.40 13.34L7.23 13.52L6.62 14.56L6.53 14.67L6.37 14.77L6.06 14.77L5.98 14.72L5.89 14.51L5.94 14.15L6.19 13.84L6.58 13.19L6.76 13.03L6.91 12.71L7.01 12.62L7.18 12.39Z"/>
      <path className="ib-disc" d="M12.39 14.99L12.62 14.41L13.20 13.48L14.07 12.68L14.83 12.16L15.51 11.86L16.28 11.70L17.18 11.68L17.62 11.72L18.47 11.90L19.23 12.22L19.95 12.70L20.60 13.33L21.13 14.10L21.52 14.99L21.72 16.02L21.72 17.10L21.55 18.01L21.13 18.98L20.73 19.48L20.64 19.68L20.03 20.27L19.40 20.71L18.66 21.06L17.75 21.28L16.67 21.32L15.50 21.21L14.96 21.00L14.67 20.78L14.05 20.43L13.82 20.24L13.08 19.44L12.60 18.67L12.39 18.14L12.24 17.57L12.13 16.66L12.16 15.84Z"/>
      <path className="ib-glyph" d="M16.15 18.63L16.29 18.66L16.57 18.52L16.94 18.22L18.88 16.28L19.10 15.94L19.74 15.21L19.83 15.03L19.84 14.86L19.71 14.62L19.57 14.54L19.18 14.50L18.97 14.54L18.63 14.72L18.37 14.99L18.27 15.21L17.91 15.63L16.67 16.86L16.24 17.23L16.09 17.15L14.86 16.04L14.71 15.97L14.62 15.97L14.42 16.02L14.23 16.15L14.15 16.24L14.07 16.47L14.07 16.62L14.19 16.84L14.42 17.14L15.23 17.93L15.62 18.27Z"/>
    </svg>
  ),
  'fingerprint-high': (
    <svg viewBox="0 0 24 24" fillRule="evenodd">
      <path className="ib-subject" d="M15.52 10.91L15.65 10.04L15.66 9.34L15.63 8.96L15.58 8.55L15.38 7.66L15.03 6.60L14.75 6.03L14.59 5.85L14.52 5.65L14.32 5.45L14.06 5.02L13.76 4.74L13.51 4.40L13.36 4.34L12.95 3.95L12.46 3.60L11.45 3.06L10.62 2.74L9.59 2.54L8.52 2.48L7.63 2.56L6.72 2.78L5.85 3.14L5.61 3.19L5.09 3.54L4.81 3.67L4.51 3.86L3.69 4.58L3.54 4.83L3.20 5.15L3.14 5.29L2.70 5.87L2.41 6.39L2.13 7.05L1.89 7.82L1.74 8.65L1.67 9.51L1.68 10.25L1.74 10.79L1.91 11.56L2.10 12.12L2.42 12.80L2.84 13.54L3.31 14.18L3.90 14.82L4.22 15.02L4.78 15.49L5.30 15.81L5.93 16.10L6.61 16.33L7.33 16.50L8.05 16.60L8.77 16.62L9.47 16.56L9.81 16.50L10.59 16.29L12.06 15.68L12.34 15.46L12.83 15.18L13.01 14.99L13.09 14.97L13.10 15.02L12.90 15.71L12.74 16.64L12.64 16.81L12.51 16.94L12.20 17.11L11.83 17.21L11.23 17.47L10.62 17.67L9.48 17.88L8.78 17.94L8.12 17.93L7.42 17.86L6.72 17.73L5.81 17.48L5.39 17.31L5.05 17.12L4.87 17.09L4.60 16.89L3.79 16.43L3.22 15.99L2.65 15.48L2.41 15.22L2.34 15.08L2.10 14.87L2.01 14.69L1.80 14.47L1.72 14.25L1.53 14.02L1.29 13.59L0.94 12.81L0.65 11.98L0.46 11.20L0.37 10.35L0.35 9.39L0.39 8.54L0.49 7.89L0.75 6.94L1.06 6.10L1.29 5.63L1.47 5.44L1.66 5.05L2.00 4.64L2.17 4.33L2.82 3.62L3.20 3.24L3.38 3.14L3.59 2.92L3.76 2.84L4.02 2.60L4.37 2.44L4.62 2.24L5.49 1.82L6.31 1.54L7.21 1.33L8.08 1.21L8.89 1.18L9.69 1.24L10.49 1.37L11.33 1.61L12.23 1.96L12.82 2.23L13.10 2.45L13.59 2.73L13.74 2.89L13.85 2.94L14.11 3.15L14.98 4.03L15.08 4.23L15.34 4.52L15.62 4.92L15.98 5.54L16.22 6.02L16.34 6.43L16.60 7.06L16.84 8.08L16.92 9.00L16.88 10.64L16.83 11.09L16.69 11.77L16.58 12.01L16.42 12.20L16.23 12.31L15.82 12.42L15.45 12.61L15.19 12.68L15.03 12.81L14.96 12.79L14.95 12.70L15.10 12.39L15.24 11.98ZM7.30 5.69L7.85 5.52L8.14 5.47L8.78 5.45L9.35 5.51L9.48 5.58L9.96 5.68L10.25 5.79L10.62 6.01L10.81 6.20L10.96 6.26L11.41 6.69L11.72 7.07L12.40 8.19L12.99 9.52L13.20 10.12L13.29 10.70L13.28 11.43L13.16 11.97L12.89 12.64L12.64 12.88L12.55 13.03L12.21 13.74L11.99 14.13L11.87 14.29L11.64 14.49L11.41 14.56L11.23 14.50L11.10 14.30L11.14 14.07L11.29 13.72L12.13 12.13L12.31 11.68L12.41 11.29L12.43 10.96L12.38 10.56L12.06 9.53L11.43 8.11L11.24 7.83L11.12 7.59L11.00 7.44L10.60 7.06L10.35 6.87L9.80 6.57L9.49 6.46L8.92 6.32L8.20 6.30L7.84 6.34L7.55 6.44L6.69 6.89L6.43 7.09L6.28 7.26L6.05 7.38L5.71 7.72L5.61 7.91L5.43 8.11L4.75 8.78L4.58 9.07L4.06 9.61L3.97 9.67L3.82 9.69L3.66 9.63L3.53 9.50L3.47 9.31L3.53 9.00L3.76 8.71L3.80 8.58L4.09 8.32L4.23 8.07L4.59 7.69L5.34 6.99L5.97 6.57L6.50 6.05L6.73 5.92ZM8.94 11.14L9.01 10.89L9.03 10.33L8.96 9.97L8.80 9.69L8.69 9.59L8.42 9.51L8.14 9.57L8.02 9.63L7.85 9.80L7.68 10.14L7.64 10.28L7.66 10.37L7.72 10.43L8.14 10.45L8.23 10.51L8.27 10.60L8.27 10.73L8.19 11.10L7.82 11.95L7.68 12.09L7.53 12.45L7.37 12.63L7.17 12.99L7.06 13.27L6.97 13.63L6.79 14.06L6.66 14.26L6.54 14.37L6.45 14.62L6.35 14.76L6.12 14.79L5.92 14.72L5.81 14.54L5.80 14.28L5.90 14.04L6.14 13.69L6.30 13.35L6.72 12.82L6.77 12.53L6.67 12.21L6.66 12.28L6.44 12.35L6.34 12.52L6.19 12.59L5.87 12.88L5.47 13.29L5.21 13.64L5.03 13.70L4.78 13.73L4.60 13.66L4.54 13.40L4.60 13.07L4.88 12.85L5.16 12.56L5.29 12.51L5.50 12.29L5.72 12.15L6.35 11.47L6.56 11.17L6.83 10.61L6.96 10.10L7.12 9.66L7.38 9.21L7.62 9.05L7.80 8.85L8.10 8.71L8.56 8.65L8.80 8.69L9.06 8.79L9.20 8.89L9.46 9.19L9.60 9.40L9.70 9.65L9.80 10.26L9.80 10.62L9.72 11.23L9.44 11.99L9.36 12.33L9.16 12.73L8.98 12.93L8.82 13.29L8.51 13.67L8.11 14.34L7.91 14.53L7.86 14.68L7.69 14.89L7.42 15.16L7.16 15.25L6.92 15.19L6.84 15.12L6.78 14.91L6.84 14.72L7.00 14.46L7.85 13.27L8.12 12.84L8.36 12.41ZM10.25 11.98L10.52 11.18L10.63 10.53L10.60 9.99L10.43 9.41L10.16 8.84L10.02 8.62L9.72 8.32L9.26 8.03L8.95 7.93L8.60 7.89L8.21 7.92L7.78 8.06L7.34 8.30L6.98 8.60L6.65 9.02L5.80 10.63L5.57 10.99L5.34 11.28L4.73 11.85L4.32 12.10L4.04 12.15L3.91 12.11L3.79 12.01L3.67 11.81L3.65 11.66L3.68 11.50L3.79 11.35L4.37 11.03L4.80 10.68L5.13 10.15L5.57 9.29L6.00 8.53L6.20 8.26L6.60 7.85L7.10 7.51L7.67 7.23L8.22 7.10L8.73 7.08L9.17 7.13L9.68 7.33L10.02 7.59L10.27 7.71L10.68 8.13L10.84 8.35L11.11 8.85L11.31 9.42L11.42 10.02L11.45 10.60L11.38 11.26L11.26 11.65L10.96 12.37L10.93 12.58L10.81 12.75L10.79 12.90L10.57 13.38L9.83 14.75L9.50 15.27L9.31 15.43L9.09 15.50L8.88 15.49L8.75 15.45L8.68 15.36L8.65 15.11L8.70 14.99L9.25 14.14L9.60 13.51ZM23.36 22.30L23.12 22.56L22.99 22.60L22.83 22.73L22.72 22.77L22.08 22.82L21.74 22.68L21.33 22.42L20.85 22.02L19.88 21.07L19.61 20.79L19.47 20.59L19.66 20.40L20.40 19.79L20.52 19.58L20.75 19.37L20.77 19.26L20.91 19.13L21.16 18.73L21.36 18.74L21.69 18.93L22.13 19.30L23.56 20.80L23.65 21.13L23.65 21.69L23.60 21.94ZM6.33 5.20L5.99 5.46L5.40 6.05L5.23 6.27L5.13 6.47L4.79 6.87L4.66 7.10L4.36 7.17L4.16 7.17L4.06 7.11L4.03 6.94L4.05 6.67L4.18 6.36L4.58 5.84L4.64 5.69L4.93 5.42L5.13 5.12L5.43 4.84L5.84 4.53L6.59 4.10L7.18 3.86L8.18 3.74L9.12 3.74L9.90 3.84L10.70 4.11L11.12 4.38L11.35 4.46L11.53 4.64L11.64 4.69L11.88 4.89L12.54 5.63L13.07 6.47L13.30 6.98L13.44 7.42L13.47 7.60L13.44 7.85L13.32 7.98L13.16 8.04L12.98 8.02L12.83 7.95L12.68 7.71L12.55 7.28L12.35 6.82L12.22 6.62L12.10 6.51L11.97 6.20L11.79 6.04L11.73 5.90L11.35 5.53L10.98 5.25L10.57 5.01L10.09 4.81L9.54 4.65L8.98 4.55L8.19 4.55L7.70 4.62L7.26 4.74L6.87 4.91Z"/>
      <path className="ib-disc" d="M20.89 19.73L20.28 20.38L19.59 20.89L18.59 21.37L17.86 21.55L16.73 21.57L15.85 21.40L14.90 21.04L14.12 20.45L13.34 19.65L13.00 19.03L12.83 18.86L12.57 18.17L12.45 17.40L12.43 16.42L12.56 15.46L12.86 14.60L13.06 14.19L13.56 13.48L14.31 12.74L14.70 12.54L14.82 12.40L15.03 12.27L15.65 12.01L16.34 11.88L17.43 11.81L18.04 11.85L18.49 11.96L19.51 12.41L20.07 12.82L20.73 13.44L21.28 14.19L21.68 15.04L21.90 15.91L21.98 17.12L21.84 17.98L21.53 18.80Z"/>
      <path className="ib-glyph" d="M19.02 16.29L18.97 16.48L18.77 16.72L18.58 16.81L18.16 16.81L17.93 16.72L17.74 16.57L17.65 16.37L17.42 16.16L17.16 15.77L17.00 15.73L16.80 15.56L16.55 15.44L16.18 15.38L15.79 15.40L15.22 15.62L14.79 15.95L14.64 16.14L14.55 16.38L14.36 16.60L14.31 16.78L14.33 16.98L14.38 17.14L14.51 17.27L14.87 17.33L15.16 17.18L15.55 16.68L15.72 16.56L16.09 16.47L16.29 16.52L16.51 16.65L17.15 17.34L17.50 17.64L18.00 17.81L18.64 17.79L19.06 17.68L19.43 17.46L19.75 17.17L20.02 16.66L20.03 16.23L19.98 16.07L19.86 15.97L19.67 15.94L19.33 15.97L19.17 16.07Z"/>
    </svg>
  ),
  'account-confirmed': (
    <svg viewBox="0 0 24 24" fillRule="evenodd">
      <path className="ib-subject" d="M1.47 12.89L1.49 15.57L1.52 16.38L1.57 16.82L1.64 16.90L2.60 16.97L4.45 17.02L10.83 17.07L13.57 17.15L15.43 17.30L16.38 17.51L16.45 17.79L15.57 18.00L13.76 18.15L11.00 18.22L7.29 18.22L2.50 18.14L1.42 18.07L0.91 17.79L0.57 17.41L0.42 17.05L0.39 16.22L0.35 12.51L0.36 7.45L0.37 5.95L0.40 5.15L0.43 5.03L0.59 4.76L0.85 4.45L1.02 4.30L1.37 4.10L1.57 4.03L2.90 3.98L5.34 3.95L13.61 3.93L19.62 4.00L20.95 4.06L21.33 4.25L21.49 4.38L21.77 4.72L21.88 5.35L21.95 6.45L22.01 9.99L21.96 11.47L21.82 12.43L21.62 12.87L21.34 12.79L21.12 12.27L20.98 11.33L20.91 9.96L20.91 8.16L20.85 5.83L20.79 5.31L20.71 5.21L19.48 5.13L17.10 5.08L8.89 5.06L2.97 5.13L1.72 5.21L1.62 5.31L1.55 5.70L1.47 7.39ZM3.33 14.44L3.35 13.91L3.46 13.39L3.75 12.79L4.04 12.39L4.42 12.05L4.89 11.77L5.46 11.55L6.20 11.43L7.14 11.40L7.97 11.48L8.31 11.55L8.86 11.78L9.33 12.10L9.73 12.48L9.97 12.77L10.21 13.31L10.32 13.88L10.31 14.72L10.28 14.80L10.21 14.86L10.19 14.96L10.04 15.06L7.61 15.11L4.87 15.10L3.62 15.06L3.50 14.98L3.38 14.81ZM6.20 10.62L5.83 10.44L5.53 10.21L5.32 9.95L5.12 9.59L5.06 9.28L5.04 8.84L5.07 8.62L5.19 8.20L5.29 8.00L5.53 7.66L5.81 7.41L6.19 7.19L6.42 7.13L7.01 7.11L7.58 7.21L7.88 7.35L8.15 7.57L8.40 7.84L8.58 8.15L8.70 8.48L8.75 8.83L8.72 9.21L8.60 9.61L8.29 10.17L8.06 10.40L7.77 10.57L7.39 10.71L7.03 10.78L6.72 10.77ZM15.86 10.48L17.93 10.49L18.90 10.55L19.06 10.74L19.10 10.93L19.10 11.10L19.00 11.30L18.79 11.42L16.29 11.47L12.67 11.45L12.22 11.42L12.00 11.26L11.93 11.09L11.93 10.86L12.00 10.71L12.05 10.64L12.21 10.59L12.48 10.55L13.36 10.50ZM14.38 8.69L12.83 8.67L12.36 8.63L12.09 8.57L11.97 8.41L11.92 8.26L11.97 8.05L12.09 7.89L12.55 7.83L14.69 7.77L16.36 7.77L18.50 7.83L18.96 7.89L19.08 8.05L19.13 8.20L19.11 8.33L18.92 8.57L18.67 8.63L17.63 8.69ZM14.90 13.19L16.31 13.20L16.74 13.22L17.09 13.27L17.16 13.32L17.26 13.47L17.29 13.57L17.27 13.78L17.14 14.01L16.78 14.10L16.14 14.15L15.23 14.18L14.04 14.18L12.49 14.12L12.13 14.06L12.05 13.98L11.97 13.77L11.97 13.65L12.05 13.41L12.11 13.33L12.26 13.24L12.88 13.19Z"/>
      <path className="ib-disc" d="M23.28 14.66L23.59 15.41L23.75 16.26L23.75 17.14L23.58 17.99L23.17 18.99L22.80 19.44L22.72 19.64L22.23 20.09L21.62 20.55L21.02 20.85L20.33 21.03L19.15 21.08L18.15 20.98L17.59 20.77L17.25 20.54L16.85 20.34L16.20 19.74L15.61 19.00L15.30 18.37L15.14 17.81L15.07 16.69L15.13 15.65L15.46 14.74L15.87 14.06L16.64 13.23L16.85 13.14L16.96 13.01L17.21 12.84L17.81 12.54L18.51 12.36L19.63 12.31L20.47 12.44L21.31 12.74L22.02 13.17L22.61 13.70L22.87 14.00Z"/>
      <path className="ib-glyph" d="M20.11 17.42L21.66 15.88L21.83 15.69L21.87 15.57L21.97 15.48L21.98 15.19L21.90 15.02L21.75 14.87L21.63 14.84L21.31 14.86L21.05 15.02L20.21 15.79L18.76 17.30L18.62 17.22L17.77 16.39L17.42 16.18L17.08 16.23L16.94 16.34L16.86 16.52L16.85 16.75L17.13 17.22L18.12 18.29L18.55 18.61L18.76 18.64L18.91 18.57Z"/>
    </svg>
  ),
  'account-high': (
    <svg viewBox="0 0 24 24" fillRule="evenodd">
      <path className="ib-subject" d="M19.74 3.96L20.75 4.00L21.34 4.10L21.60 4.25L21.84 4.48L22.05 4.77L22.21 5.14L22.26 6.77L22.26 10.27L22.19 11.73L22.05 12.67L21.84 13.09L21.56 12.99L21.35 12.45L21.21 11.48L21.14 10.07L21.12 6.81L21.07 5.84L20.99 5.30L20.89 5.20L19.64 5.13L17.24 5.08L8.99 5.05L5.43 5.08L3.02 5.14L1.76 5.23L1.65 5.34L1.56 6.12L1.50 7.57L1.47 9.67L1.49 14.55L1.52 15.99L1.57 16.75L1.64 16.85L2.61 16.93L4.48 16.99L10.94 17.04L13.71 17.12L15.57 17.27L16.53 17.49L16.58 17.77L15.68 17.98L13.84 18.12L11.06 18.19L4.50 18.18L1.51 18.11L1.08 17.92L0.70 17.57L0.60 17.43L0.45 17.12L0.40 16.27L0.35 12.51L0.39 5.88L0.42 5.05L0.47 4.92L0.75 4.52L1.03 4.28L1.19 4.18L1.57 4.03L2.78 3.98L8.25 3.93ZM5.59 11.47L5.97 11.41L6.70 11.39L7.95 11.43L8.21 11.46L8.73 11.64L9.31 11.97L9.64 12.25L9.76 12.46L9.97 12.68L10.20 13.09L10.30 13.34L10.35 13.63L10.34 14.42L10.31 14.66L10.19 14.96L10.11 15.01L9.65 15.04L7.59 15.06L4.77 15.02L3.95 14.97L3.51 14.92L3.46 14.85L3.40 14.57L3.40 13.85L3.49 13.40L3.65 13.00L3.78 12.78L4.15 12.33L4.57 11.95L5.02 11.69ZM5.57 10.17L5.41 10.02L5.20 9.63L5.12 9.27L5.10 8.83L5.12 8.61L5.23 8.21L5.39 7.87L5.64 7.55L6.03 7.31L6.41 7.16L6.62 7.12L7.07 7.10L7.29 7.12L7.71 7.25L8.08 7.45L8.33 7.64L8.49 7.85L8.70 8.26L8.78 8.61L8.80 9.02L8.77 9.23L8.65 9.64L8.45 10.01L8.23 10.28L7.98 10.47L7.45 10.70L7.24 10.74L6.80 10.75L6.37 10.68L6.08 10.59L5.83 10.44ZM17.11 10.47L18.42 10.48L19.06 10.54L19.13 10.59L19.22 10.74L19.27 11.06L19.25 11.15L19.17 11.29L19.07 11.39L18.97 11.43L16.47 11.46L12.78 11.43L12.33 11.41L12.12 11.25L12.04 11.08L12.05 10.84L12.16 10.67L12.24 10.59L12.53 10.53L13.72 10.47ZM14.95 7.76L17.82 7.78L18.67 7.81L19.13 7.86L19.24 8.00L19.29 8.27L19.24 8.44L19.13 8.58L18.66 8.63L17.78 8.67L14.82 8.68L12.67 8.62L12.20 8.56L12.05 8.32L12.03 8.19L12.08 8.04L12.26 7.82L12.37 7.76ZM14.76 13.17L16.34 13.18L17.11 13.25L17.26 13.36L17.31 13.44L17.35 13.66L17.31 13.86L17.17 14.04L16.82 14.10L16.19 14.14L15.29 14.16L13.22 14.14L12.59 14.10L12.24 14.04L12.09 13.87L12.03 13.71L12.04 13.55L12.12 13.38L12.24 13.29L12.45 13.22L12.92 13.17Z"/>
      <path className="ib-disc" d="M16.34 13.68L16.61 13.41L16.89 13.27L17.11 13.06L17.69 12.76L18.71 12.49L19.71 12.39L20.47 12.49L21.09 12.69L21.81 13.06L22.10 13.34L22.23 13.39L22.44 13.58L23.16 14.48L23.44 15.04L23.70 16.02L23.75 16.89L23.69 17.63L23.42 18.36L22.81 19.42L22.33 19.98L21.83 20.38L21.10 20.79L20.40 21.01L19.55 21.07L18.78 21.01L17.99 20.79L17.21 20.41L16.86 20.17L16.30 19.69L15.90 19.13L15.55 18.38L15.29 17.48L15.20 16.64L15.22 16.24L15.42 15.40L15.79 14.55Z"/>
      <path className="ib-glyph" d="M20.25 16.82L20.12 16.76L19.42 15.98L19.16 15.73L18.95 15.65L18.36 15.62L17.90 15.76L17.68 15.88L17.30 16.20L16.94 16.70L16.89 16.90L16.98 17.12L17.12 17.28L17.41 17.34L17.64 17.20L18.03 16.70L18.17 16.60L18.46 16.51L18.64 16.56L18.85 16.69L19.55 17.39L19.88 17.67L20.10 17.73L20.53 17.77L20.82 17.72L21.12 17.60L21.54 17.31L21.77 17.07L21.97 16.78L22.01 16.59L21.98 16.38L21.93 16.29L21.76 16.16L21.40 16.11L21.15 16.29L20.93 16.66L20.79 16.81L20.55 16.89Z"/>
    </svg>
  ),
};


// ── Identity display ───────────────────────────────────────────────────────
// A row has space for one name. When we have both the account's name and a
// detected pro, these decide which one earns the space.

const IDENTITY_HOMOGLYPHS = 'il1|';
const IDENTITY_VOWELS = 'aeiouy';
const QWERTY_ROWS = ['qwertyuiop', 'asdfghjkl', 'zxcvbnm'];

const QWERTY_NEIGHBOURS = (() => {
  const map = {};
  const add = (a, b) => {
    if (!a || !b) return;
    (map[a] = map[a] || new Set()).add(b);
    (map[b] = map[b] || new Set()).add(a);
  };
  QWERTY_ROWS.forEach((row, r) => {
    [...row].forEach((ch, c) => {
      add(ch, row[c + 1]);
      const below = QWERTY_ROWS[r + 1];
      if (below) { add(ch, below[c]); add(ch, below[c - 1]); }
    });
  });
  return map;
})();

const normalizeIdentityName = (value) => String(value || '').toLowerCase().replace(/[^a-z0-9]/g, '');

// Fraction of adjacent letter pairs that neighbour each other on a QWERTY
// keyboard. A mashed name scores high; a word scores low.
const keyboardMashRatio = (letters) => {
  if (letters.length < 2) return 0;
  let adjacent = 0;
  for (let i = 0; i < letters.length - 1; i += 1) {
    const a = letters[i];
    const b = letters[i + 1];
    if (a === b || QWERTY_NEIGHBOURS[a]?.has(b)) adjacent += 1;
  }
  return adjacent / (letters.length - 1);
};

// isUninformativeName reports whether a name carries no identity of its own:
// a homoglyph barcode, an all-digit handle, or a keyboard mash. It is
// deliberately conservative, because a false positive replaces a real name
// with a guess, while a false negative merely shows both names.
const isUninformativeName = (value) => {
  const s = normalizeIdentityName(value);
  if (s.length < 4) return false;
  const letters = s.replace(/[0-9]/g, '');
  if (letters.length === 0) return true;
  const homoglyphs = [...s].filter((c) => IDENTITY_HOMOGLYPHS.includes(c)).length / s.length;
  if (homoglyphs >= 0.7) return true;
  const vowels = [...letters].filter((c) => IDENTITY_VOWELS.includes(c)).length / letters.length;
  // The length floor keeps short clan-tagged handles (ncsmind) out of it.
  if (s.length >= 9 && vowels < 0.15) return true;
  if (vowels < 0.34 && keyboardMashRatio(letters) >= 0.5) return true;
  return false;
};

// True when showing both names would say the same thing twice, e.g. C9_FlaSh
// alongside FlaSh.
const proNameEchoesPlayerName = (playerName, proLabel) => {
  const a = normalizeIdentityName(playerName);
  const b = normalizeIdentityName(proLabel);
  return b.length >= 3 && (a.includes(b) || b.includes(a));
};

const shownNamesOf = (players) => shownNamesByPlayerID(
  (Array.isArray(players) ? players : []).map((p) => ({ ...p, name: rawName(p) })),
  (p) => identityDisplay(p.name, p.primary_badge).name,
);

const buildOrderDomId = (key) => `build-order-${String(key).replace(/[^A-Za-z0-9_-]/g, '-')}`;

const gameWithShownNames = (game) => applyShownNames(game, shownNamesOf(game?.players));

// identityDisplay resolves one player's line: which name to print, whether the
// pro's name still needs saying, and the real name to keep for the tooltip
// when it has been displaced.
const identityDisplay = (playerName, badge) => {
  if (!badge || !badge.label) return { name: playerName, showProName: false, originalName: '' };
  if (isUninformativeName(playerName)) {
    return { name: t.proNameShort(badge.label, badge.name_ko), showProName: false, originalName: playerName };
  }
  const shownProName = t.proNameShort(badge.label, badge.name_ko);
  if (shownProName === badge.label && proNameEchoesPlayerName(playerName, badge.label)) {
    return { name: playerName, showProName: false, originalName: '' };
  }
  return { name: playerName, showProName: true, originalName: '' };
};

const badgeTierLabel = (t, badge) => {
  if (!badge) return '';
  const key = `identity.${badge.kind}.${badge.tier}`;
  return t(key, { name: t.proName(badge.label, badge.name_ko) });
};

const buildBadgeTooltip = (t, badge, secondaryBadge, originalName) => {
  if (!badge) return '';
  const parts = [badgeTierLabel(t, badge)];
  if (badge.kind === 'fingerprint') parts.push(t('fingerprint.tooltip'));
  if (secondaryBadge) {
    parts.push(badgeTierLabel(t, secondaryBadge));
    if (secondaryBadge.kind === 'fingerprint') parts.push(t('fingerprint.tooltip'));
  }
  // When the row printed the pro's name instead of the account's, the account
  // name is still the fact on record, so the hover keeps it.
  if (originalName) parts.push(t('identity.badge.playedAs', { name: originalName }));
  return parts.filter(Boolean).join(' · ');
};

// showAll renders an icon per claim we hold, for surfaces with room for the
// full picture; every other surface shows only the winning claim's icon, which
// the backend has already resolved by precedence.
// Several of the surfaces that carry a badge live inside a cell with
// overflow:hidden, which clips an absolutely positioned tooltip no matter what
// z-index it claims. Positioning it fixed at hover time takes it out of every
// clip and stacking context; the cost is having to place it by hand.
const IDENTITY_TOOLTIP_GAP = 8;

const placeIdentityTooltip = (event) => {
  const badge = event.currentTarget;
  const tip = badge.querySelector('.identity-badge-tooltip');
  if (!tip) return;
  const anchorRect = badge.getBoundingClientRect();
  tip.style.visibility = 'hidden';
  tip.style.left = '0px';
  tip.style.top = '0px';
  tip.style.transform = 'none';
  const tipRect = tip.getBoundingClientRect();
  const above = anchorRect.top >= tipRect.height + IDENTITY_TOOLTIP_GAP;
  const margin = 8;
  let left = anchorRect.left + anchorRect.width / 2 - tipRect.width / 2;
  left = Math.min(Math.max(left, margin), window.innerWidth - tipRect.width - margin);
  const top = above
    ? anchorRect.top - tipRect.height - IDENTITY_TOOLTIP_GAP
    : anchorRect.bottom + IDENTITY_TOOLTIP_GAP;
  tip.style.left = `${Math.round(left)}px`;
  tip.style.top = `${Math.round(top)}px`;
  tip.style.visibility = '';
};

const IdentityBadge = ({ badge, secondaryBadge, compact, variant, showAll, parens, hideLabel, originalName }) => {
  const t = useT();
  if (!badge) return null;
  const icon = IDENTITY_ICONS[`${badge.kind}-${badge.tier}`];
  if (!icon) return null;
  const secondaryIcon = showAll && secondaryBadge
    ? IDENTITY_ICONS[`${secondaryBadge.kind}-${secondaryBadge.tier}`]
    : null;
  const tooltip = buildBadgeTooltip(t, badge, secondaryBadge, originalName);
  const proName = parens ? t.proNameShort(badge.label, badge.name_ko) : t.proName(badge.label, badge.name_ko);
  const nameEl = badge.liquipedia
    ? <a href={badge.liquipedia} target="_blank" rel="noopener noreferrer">{proName}</a>
    : proName;
  const variantClass = variant ? ` identity-badge--${variant}` : '';
  // data-tier drives the qualifier disc's colour, per icon: on the player page
  // two icons of different tiers sit side by side.
  const icons = (
    <>
      <span className="identity-badge-icon" data-tier={badge.tier}>{icon}</span>
      {secondaryIcon ? (
        <span className="identity-badge-icon" data-tier={secondaryBadge.tier}>{secondaryIcon}</span>
      ) : null}
    </>
  );
  if (compact) {
    return (
      <span className={`identity-badge identity-badge--compact${variantClass}`} onMouseEnter={placeIdentityTooltip} onFocus={placeIdentityTooltip}>
        {icons}
        <span className="identity-badge-tooltip">{tooltip}</span>
      </span>
    );
  }
  return (
    <span className={`identity-badge${variantClass}${parens ? ' identity-badge--parens' : ''}`} onMouseEnter={placeIdentityTooltip} onFocus={placeIdentityTooltip}>
      {parens ? <span className="identity-badge-paren" aria-hidden="true">(</span> : null}
      {icons}
      <span className="identity-badge-tooltip">{tooltip}</span>
      {hideLabel ? null : <span className="identity-badge-label">{nameEl}</span>}
      {parens ? <span className="identity-badge-paren" aria-hidden="true">)</span> : null}
    </span>
  );
};

const BotBadge = ({ isBot, games }) => {
  const t = useT();
  const gameCount = Number(games || 0);
  if (!isBot && gameCount <= 0) return null;
  const tooltip = isBot ? t('bot.tooltip.game') : t('bot.tooltip.player', { count: gameCount });
  return (
    <span
      className="identity-badge identity-badge--compact bot-badge"
      onMouseEnter={placeIdentityTooltip}
      onFocus={placeIdentityTooltip}
      tabIndex={0}
      aria-label={t('bot.badge.alt')}
    >
      <span className="bot-badge-icon" aria-hidden="true">🤖</span>
      <span className="identity-badge-tooltip">{tooltip}</span>
    </span>
  );
};

const FingerprintBadge = ({ match, compact, badge }) => {
  if (badge) return <IdentityBadge badge={badge} compact={compact} />;
  if (!match) return null;
  const t = useT();
  const proName = t.proName(match.label, match.name_ko);
  const tierLabel = match.tier === 'confirmed' ? t('identity.fingerprint.confirmed', { name: proName })
    : match.tier === 'high' ? t('identity.fingerprint.high', { name: proName })
    : match.confidence === 'high' ? t('fingerprint.likely')
    : t('fingerprint.possibly');
  const nameEl = match.liquipedia
    ? <a href={match.liquipedia} target="_blank" rel="noopener noreferrer">{proName}</a>
    : proName;
  if (compact) {
    return (
      <span className="workflow-fingerprint-icon-wrap">
        <a href="https://github.com/marianogappa/scfingerprint" target="_blank" rel="noopener noreferrer" className="workflow-fingerprint-icon-link">
          <span className="workflow-fingerprint-emoji">🔎</span>
        </a>
        <span className="workflow-fingerprint-tooltip">{t('fingerprint.compactTooltip', { confidence: tierLabel, name: proName })}</span>
      </span>
    );
  }
  return (
    <span className="workflow-fingerprint-match-row">
      <span className="workflow-fingerprint-icon-wrap">
        <a href="https://github.com/marianogappa/scfingerprint" target="_blank" rel="noopener noreferrer" className="workflow-fingerprint-icon-link">
          <span className="workflow-fingerprint-emoji">🔎</span>
        </a>
        <span className="workflow-fingerprint-tooltip">{t('fingerprint.tooltip')}</span>
      </span>
      <span className="workflow-fingerprint-label">{fillTemplate(t('fingerprint.label'), { confidence: tierLabel, name: nameEl })}</span>
    </span>
  );
};

const gamePlayerNameSpan = (player, key) => {
  const name = String(player?.name || '').trim();
  if (!name) return null;
  return (
    <span key={key} className="workflow-event-row-player">
      <PlayerSwatch color={player?.color} title={name} />
      {name}
    </span>
  );
};

// Same sentence as gameEventDescription, but with actor and target wrapped in
// colored spans for the event-row body; the string variant remains for search
// and dedup keys. playerRaceByID inlines race-correct icons without requiring
// the backend to embed race on every event row.
const renderGameEventLeadDescription = (event, registry, playerRaceByID) => {
  const eventType = normalizeEventType(event?.type);
  const actorName = String(event?.actor?.name || '').trim();
  const targetName = String(event?.target?.name || '').trim();
  const location = gameEventLocationLabel(event);
  const actorSpan = gamePlayerNameSpan(event?.actor, 'a');
  const targetSpan = gamePlayerNameSpan(event?.target, 't');
  const fill = (key, parts) => youFill(key, parts, { actor: event?.actor, target: event?.target, owner: event?.target_owner });

  if (eventType === 'bo_openers') {
    const lines = boOpenerLines(event);
    if (lines.length === 0) return t('events.buildOrders');
    return (
      <span className="workflow-bo-openers">
        {lines.map((line) => {
          const raceIcon = getRaceIcon(line.race);
          const nameSpan = (
            <span className="workflow-event-row-player">
              <PlayerSwatch color={line.color} title={line.name} />
              {line.name}
            </span>
          );
          const bo = line.boNames.join(' / ');
          const parts = { name: nameSpan, location: line.startLocation, bo };
          return (
            <span key={`bo-line-${line.playerID}`} className="workflow-bo-openers-line">
              {raceIcon ? <img src={raceIcon} alt={line.race || t('race.alt')} className="unit-icon-inline workflow-bo-openers-race" /> : null}
              {line.teamWon ? <span className="workflow-crown" title={t('common.winner')}>👑</span> : null}
              {line.startLocation && bo ? fill('events.opener.startsAndOpens', parts)
                : line.startLocation ? fill('events.opener.starts', parts)
                  : bo ? fill('events.opener.opens', parts)
                    : nameSpan}
            </span>
          );
        })}
      </span>
    );
  }

  if (typeof eventType === 'string' && eventType.startsWith('bo_')) {
    const bo = boEventName(eventType, registry);
    if (!actorName) return t('events.sentence.opensWithNoActor', { bo });
    return fill('events.sentence.opensWith', { actor: actorSpan, bo });
  }

  if (eventType === 'player_start') {
    if (actorName && location) return fill('events.sentence.startsAt', { actor: actorSpan, location });
    if (actorName) return fill('events.sentence.starts', { actor: actorSpan });
    return t('events.playerStart');
  }
  if (eventType === 'leave_game') return actorName ? fill('events.sentence.leavesGame', { actor: actorSpan }) : t('events.playerLeavesGame');
  if (eventType === 'player_dropped') return actorName ? fill('events.sentence.droppedFromGame', { actor: actorSpan }) : t('events.playerDroppedFromGame');
  if (eventType === 'mass_disconnect') return actorName ? fill('events.sentence.massDisconnect', { actor: actorSpan }) : t('events.massDisconnect');
  if (eventType === 'player_stopped_playing') return actorName ? fill('events.sentence.stopsPlaying', { actor: actorSpan }) : t('events.playerStopsPlaying');
  if (eventType === 'late_alliance') {
    const teams = Array.isArray(event?.alliance_teams) ? event.alliance_teams : [];
    const teamPhrases = teams
      .map((team) => Array.isArray(team) ? team.filter((p) => String(p?.name || '').trim()) : [])
      .filter((row) => row.length >= 2);
    if (teamPhrases.length > 0) {
      return (
        <>
          {teamPhrases.map((row, ti) => {
            const spans = row.map((p, pi) => (
              <React.Fragment key={`a-${ti}-${pi}`}>
                {gamePlayerNameSpan(p, `a-${ti}-p-${pi}`)}
                {pi < row.length - 2 ? t('list.separator') : null}
                {pi === row.length - 2 ? (row.length === 2 ? t('list.twoSeparator') : t('list.lastSeparator')) : null}
              </React.Fragment>
            ));
            return (
              <React.Fragment key={`team-${ti}`}>
                {ti > 0 ? t('list.clauseSeparator') : null}
                {fill('events.sentence.formAlliance', { players: spans })}
              </React.Fragment>
            );
          })}
        </>
      );
    }
    if (actorName && targetName) return fill('events.sentence.alliesWith', { actor: actorSpan, target: targetSpan });
    return actorName ? fill('events.sentence.formsAlliance', { actor: actorSpan }) : t('events.alliance');
  }
  if (eventType === 'team_stacking_detected') return t('events.teamStackingDetected');
  if (eventType === 'gas_steal') {
    if (actorName && targetName) return fill('events.sentence.gasStealAt', { actor: actorSpan, target: targetSpan });
    return actorName ? fill('events.sentence.gasSteal', { actor: actorSpan }) : t('events.gasSteal');
  }
  if (eventType === 'manner_pylon') {
    if (actorName && targetName) return fill('events.sentence.mannerPylonAt', { actor: actorSpan, target: targetSpan });
    return actorName ? fill('events.sentence.mannerPylon', { actor: actorSpan }) : t('events.mannerPylon');
  }
  if (eventType === 'first_reaver') return actorName ? fill('events.sentence.firstReaver', { actor: actorSpan }) : t('events.firstReaver');
  if (eventType === 'first_corsair') return actorName ? fill('events.sentence.firstCorsair', { actor: actorSpan }) : t('events.firstCorsair');
  if (eventType === 'speedlot') return actorName ? fill('events.sentence.speedlot', { actor: actorSpan }) : t('events.zealotSpeed');
  if (eventType === 'location_inactive') return location ? t('events.locationInactive', { location }) : t('events.locationInactiveNoLocation');
  if (eventType === 'expansion') {
    if (actorName && isActorAtOwnNaturalBase(event)) return fill('events.sentence.expandsToNatural', { actor: actorSpan });
    return actorName && location ? fill('events.sentence.expandsTo', { actor: actorSpan, location }) : t('events.expansion');
  }
  const fight = fightSentence(event, eventType, Boolean(actorName), Boolean(targetName), location);
  if (fight) return fight.key ? fill(fight.key, { actor: actorSpan, target: targetSpan, ...fight.params }) : t(fight.fallback);
  const insight = insightSentence(event, eventType, Boolean(actorName), location);
  if (insight) {
    if (!insight.key) return t(insight.fallback);
    const iconURL = insight.iconUnit ? getUnitIcon(insight.iconUnit.sprite) : null;
    const iconName = insight.iconUnit ? t.server(`server.name.${insight.iconUnit.name}`, insight.iconUnit.fallback) : '';
    const icon = iconURL ? <img src={iconURL} alt={iconName} title={iconName} className="workflow-event-row-recall-arbiter" /> : '';
    const sentence = fill(insight.key, { actor: actorSpan, target: targetSpan, ...insight.params, icon });
    const suffix = forgeKillSuffix(event) + darkTemplarSuffix(event, actorName);
    return suffix ? <>{sentence}{suffix}</> : sentence;
  }
  if (eventType === 'scout') {
    return actorName && targetName && location
      ? fill('events.sentence.scouts', { actor: actorSpan, target: targetSpan, location })
      : t('events.scout');
  }
  if (eventType === 'nydus_attack') {
    if (!actorName || !targetName || !location) return t('events.offensiveNydus');
    const nydusURL = getUnitIcon('nyduscanal');
    const nydusName = t.server('server.name.nydus_canal', 'Nydus Canal');
    const nydusIcon = nydusURL ? (
      <img src={nydusURL} alt={nydusName} title={nydusName} className="workflow-event-row-recall-arbiter" />
    ) : null;
    return fill('events.sentence.nydus', { actor: actorSpan, target: targetSpan, location, icon: nydusIcon });
  }
  if (DROP_TEXT[eventType]) {
    const fallback = t(DROP_TEXT[eventType].label);
    if (!actorName || !targetName || !location) return fallback;
    const sourceLabel = ownedBaseWords(event?.source_base?.name, event, { actorFirst: true });
    const count = Number(event?.drop_count || 0) > 1 ? t('events.fragment.transports', { count: event.drop_count }) : '';
    const from = sourceLabel ? t('events.fragment.from', { location: sourceLabel }) : '';
    // Inline vessel icon right after the verb — race-correct transport. Mirrors
    // the Arbiter-icon-after-"recalls" pattern. The trailing row-icon strip
    // strips the vessel to avoid duplication (see gameEventRowIconEntries).
    const actorPidForRace = Number(event?.actor?.player_id || 0);
    const actorRace = playerRaceByID && actorPidForRace > 0 ? (playerRaceByID.get(actorPidForRace) || '') : '';
    const vesselURL = dropTransportIconForRace(actorRace);
    const vesselName = (() => {
      const r = actorRace.toLowerCase();
      if (r === 'terran') return t.server('server.name.dropship', 'Dropship');
      if (r === 'protoss') return t.server('server.name.shuttle', 'Shuttle');
      if (r === 'zerg') return t.server('server.name.overlord', 'Overlord');
      return t('events.transportAlt');
    })();
    const vesselIcon = vesselURL ? (
      <img src={vesselURL} alt={vesselName} title={vesselName} className="workflow-event-row-recall-arbiter" />
    ) : null;
    const parts = { actor: actorSpan, target: targetSpan, location, icon: vesselIcon, count, from };
    if (event?.result === 'devastating') return <>{fill('events.sentence.devastatingDrop', { ...parts, kind: t(`events.dropKind.${eventType}`) })}{townHallSuffix(event)}</>;
    return <>{fill(DROP_TEXT[eventType].sentence, parts)}{dropOutcomeSuffix(event)}</>;
  }
  if (eventType === 'recall') {
    if (!actorName) return t('events.recall');
    const dest = recallDestination(event);
    const targetOwnerSpan = gamePlayerNameSpan(dest.owner, 'to');
    const count = recallCountFragment(event);
    const arbiterIconURL = getUnitIcon('arbiter');
    const arbiterName = t.server('server.name.arbiter', 'Arbiter');
    const arbiterIcon = arbiterIconURL ? (
      <img src={arbiterIconURL} alt={arbiterName} title={arbiterName} className="workflow-event-row-recall-arbiter" />
    ) : null;
    const fromLabel = recallFromLabel(event);
    const from = fromLabel ? t('events.fragment.from', { location: fromLabel }) : '';
    const destination = !dest.named ? dest.label
      : isYouPlayer(dest.owner) ? t('events.place.yours', { place: dest.rest })
        : fillTemplate(t('events.place.owned'), { owner: targetOwnerSpan, place: dest.rest });
    const parts = { actor: actorSpan, icon: arbiterIcon, count, from, owner: targetOwnerSpan, location: destination };
    const sentence = dest.label
      ? fill(dest.owner && !dest.named ? 'events.sentence.recallsToOwner' : 'events.sentence.recallsTo', parts)
      : fill('events.sentence.recallsUnknown', parts);
    const suffix = recallOutcomeSuffix(event);
    return suffix ? <>{sentence}{suffix}</> : sentence;
  }
  if (eventType === 'nuke') {
    if (!actorName || !targetName || !location) return t('events.nuke');
    const { key, count } = nukeSentence(event);
    return fill(key, { actor: actorSpan, target: targetSpan, location, count });
  }
  if (RUSH_SENTENCE_KEYS[eventType]) {
    const kind = RUSH_SENTENCE_KEYS[eventType];
    if (actorName && targetName) {
      const sentence = fill(`events.sentence.${kind}`, { actor: actorSpan, target: targetSpan });
      const suffix = rushOutcomeSuffix(event);
      return suffix ? <>{sentence}{suffix}</> : sentence;
    }
    if (actorName && location) return fill(`events.sentence.${kind}At`, { actor: actorSpan, location });
    if (actorName) return fill(`events.sentence.${kind}NoTarget`, { actor: actorSpan });
    return t('events.rush');
  }
  if (eventType === 'takeover') {
    if (actorName && isActorAtOwnNaturalBase(event)) return fill('events.sentence.takesOverNatural', { actor: actorSpan });
    return actorName && location ? fill('events.sentence.takesOver', { actor: actorSpan, location }) : t('events.takeover');
  }
  if (PROXY_SENTENCE_KEYS[eventType]) {
    const kind = PROXY_SENTENCE_KEYS[eventType];
    if (actorName && location) return fill(`events.sentence.${kind}`, { actor: actorSpan, location });
    if (actorName) return fill(`events.sentence.${kind}NoLocation`, { actor: actorSpan });
    if (location) return t(`events.${kind}At`, { location });
    return t(`events.${kind}`);
  }
  if (eventType === 'became_terran') return actorName ? fill('events.sentence.becameTerran', { actor: actorSpan }) : t('events.becameTerran');
  if (eventType === 'became_zerg') return actorName ? fill('events.sentence.becameZerg', { actor: actorSpan }) : t('events.becameZerg');
  if (eventType === 'mech_transition') return actorName ? fill('events.sentence.mechTransition', { actor: actorSpan, count: Number(event?.unit_count || 0) }) : t('events.mechTransition');
  if (eventType === 'carrier_switch' || eventType === 'carrier_spotted') {
    if (!actorName) return t(eventType === 'carrier_switch' ? 'events.carrierSwitch' : 'events.carrierSpotted');
    return carrierSentence(eventType, event).map(([key, params]) => <React.Fragment key={key}>{fill(key, { actor: actorSpan, target: targetSpan, ...params })}</React.Fragment>);
  }
  if (eventType === 'muta_arrival') {
    if (!actorName || !targetName) return t('events.mutaArrival');
    return mutaArrivalSentence(t, event).map(([key, params]) => <React.Fragment key={key}>{fill(key, { actor: actorSpan, target: targetSpan, ...params })}</React.Fragment>);
  }
  if (eventType === 'maxed_out') return actorName ? fill('events.sentence.maxedOut', { actor: actorSpan }) : t('events.maxedOut');
  if (eventType === 'carrier_counter') return actorName && targetName ? fill(carrierCounterKey(event), { actor: actorSpan, target: targetSpan, duration: carrierCounterAfter(event) }) : t('events.carrierCounter');
  if (eventType === 'forge_snipe') return actorName && targetName ? fill('events.sentence.forgeSnipe', { actor: actorSpan, target: targetSpan, level: Number(event?.unit_count || 1) }) : t('events.forgeSnipe');
  return fallbackEventName(event);
};

const gameEventTopicKey = (topicIndex) => `game-event-${topicIndex}`;

const parseGameEventTopicKey = (key) => {
  const m = /^game-event-(\d+)$/.exec(String(key || ''));
  if (!m) return null;
  const idx = Number(m[1]);
  return Number.isFinite(idx) ? idx : null;
};

// scPlayerColorMap is loaded once at app boot from /api/screp-colors and holds
// the engine's canonical name->#rrggbb mapping (keys normalized: lowercase,
// spaces stripped). Module-level because the helpers below are called from
// both module scope and component scope; React state (in the component) is
// what triggers re-render after this is populated.
let scPlayerColorMap = {};
const setScPlayerColorMapModule = (m) => {
  scPlayerColorMap = m && typeof m === 'object' ? m : {};
};

const playerColorToCss = (colorValue) => {
  const value = String(colorValue || '').trim();
  if (!value) return '#9ca3af';
  if (value.startsWith('#')) return value;
  const key = value.toLowerCase().replace(/\s+/g, '');
  return scPlayerColorMap[key] || value.toLowerCase();
};

/** The replay's player colour, as a swatch welded to the name.
 *
 *  It used to be the name's `color`. The SC:R palette was designed as unit
 *  fills over bright terrain, not as 12px text on #0f1016: Brown came out at
 *  1.92:1 and Navy at 1.94:1 against the app background, where WCAG AA wants
 *  4.5:1. The old workaround bolted a white text-shadow onto a hardcoded
 *  `black | navy | darkblue` allowlist — which missed Brown, the worst case.
 *
 *  A swatch fixes both halves: the hue keeps full chroma (so the colour you
 *  remember from the game still finds the name instantly, and still keys it to
 *  the base on the map) while the name itself renders in legible ink. */
const PlayerSwatch = ({ color, title }) => {
  const css = playerColorToCss(color);
  if (!css) return null;
  return (
    <span
      className="rd-swatch"
      style={{ background: css }}
      title={title || String(color || '')}
      aria-hidden="true"
    />
  );
};

// highlightPlayerID dims every start location but one, so hovering a player in
// the table below answers "which corner was theirs" without a legend lookup.
// Null means no highlight, which is the ordinary state.
const renderSummaryMapStack = ({
  legendItems,
  showLegend = true,
  imageUrl,
  mapWidth,
  mapHeight,
  mapAlt,
  bounds,
  startPolygons,
  highlightPlayerID = null,
  maxHeight = '240px',
  onBaseHover = null,
}) => (
  <>
    {showLegend && (legendItems || []).length > 0 ? (
      <div className="workflow-event-map-legend workflow-summary-map-legend">
        {(legendItems || []).map((item) => (
          <span
            key={`sum-leg-${item.name}`}
            className="workflow-event-map-legend-item"
          >
            <PlayerSwatch color={item.color} title={item.name} />
            {item.name}
          </span>
        ))}
      </div>
    ) : null}
    <GameMap
      className="workflow-event-map-frame workflow-summary-map-frame"
      mapUrl={imageUrl}
      mapWidth={mapWidth}
      mapHeight={mapHeight}
      maxHeight={maxHeight}
      alt={mapAlt}
    >
      {bounds && (startPolygons || []).length > 0 ? (
        <svg className="workflow-event-map-overlay" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
          {(startPolygons || []).map((overlay) => {
            const dimmed = highlightPlayerID != null && overlay.playerID !== highlightPlayerID;
            const picked = highlightPlayerID != null && overlay.playerID === highlightPlayerID;
            return (
              <polygon
                key={overlay.key}
                points={overlay.points}
                className={`workflow-event-map-base-polygon${dimmed ? ' is-dimmed' : ''}${picked ? ' is-highlighted' : ''}`}
                style={{
                  // The picked base keeps its owner's colour and simply gets more
                  // of it; recolouring would break the one association the map
                  // already teaches.
                  fill: `${overlay.ownerColor}${picked ? 'cc' : '66'}`,
                  stroke: overlay.teamColor || overlay.ownerColor,
                  strokeWidth: picked ? Math.max(overlay.strokeWidth || 0.4, 0.9) : (overlay.strokeWidth || 0.4),
                }}
                onMouseMove={onBaseHover ? (e) => onBaseHover(overlay, e) : undefined}
                onMouseLeave={onBaseHover ? () => onBaseHover(null) : undefined}
              >
                {onBaseHover ? null : <title>{overlay.ownerName}</title>}
              </polygon>
            );
          })}
        </svg>
      ) : null}
    </GameMap>
  </>
);

// renderMapNameWithKind renders the map name with its kind emoji as a hover
// target (instant "Money map" tooltip) instead of the plain prefixed string.
const renderMapNameWithKind = (mapName, mapKind) => {
  const emoji = mapKindEmoji(mapKind);
  const tip = mapKindTooltip(mapKind);
  return (
    <>
      {emoji ? <span className="workflow-map-kind-emoji" data-tip={tip}>{emoji}</span> : null}
      {emoji ? ' ' : ''}
      {String(mapName || '')}
    </>
  );
};

// Gathers featuring chip keys from the replay: narrative game_events by
// event_type, marker detections by event_type, plus a couple of aliases for
// composite chips ("mind_control" from became_terran/became_zerg, and the UI's
// short "recalls"/"nukes" labels).
const collectFeaturingKeysFromMainGame = (mainGame) => {
  // The row carries detected_second + payload so pill labels with
  // {minute}/{timestamp}/{subject} placeholders can interpolate.
  const keys = new Set();
  const rowByKey = {};
  const isMoney = String(mainGame?.map_kind || '') === 'Money';

  (mainGame?.game_events || []).forEach((ev) => {
    const t = normalizeEventType(ev?.type);
    if (t === 'zergling_rush')  keys.add('zergling_rush');
    if (t === 'cannon_rush')    keys.add('cannon_rush');
    if (t === 'bunker_rush')    keys.add('bunker_rush');
    if (t === 'proxy_gate')     keys.add('proxy_gate');
    if (t === 'proxy_rax')      keys.add('proxy_rax');
    if (t === 'proxy_factory')  keys.add('proxy_factory');
    if (t === 'proxy_starport') keys.add('proxy_starport');
    // Every drop variant lights the generic 'drop' key and subtypes also light
    // their own; the elision below drops the generic chip when a specific variant
    // is present, avoiding a redundant "Drop + Cliff drop".
    if (t === 'drop' || t === 'cliff_drop') {
      keys.add('drop');
      keys.add(t);
    }
  });

  (mainGame?.players || []).forEach((p) => {
    (p.detected_patterns || []).forEach((pat) => {
      const key = pat?.event_type;
      if (!key) return;
      // Money maps suppress build-order chips on the replay-summary
      // featuring strip — opener timings on Big Game Hunters / Fastest
      // are uninformative. Per-player BO summary pills + the BO tab are
      // populated separately (player.detected_patterns + build_orders),
      // so they keep showing.
      if (isMoney && typeof key === 'string' && key.startsWith('bo_')) return;
      keys.add(key);
      if (!rowByKey[key]) rowByKey[key] = pat;
      if (key === 'became_terran' || key === 'became_zerg') keys.add('mind_control');
    });
  });

  return { keys, rowByKey };
};

// Ordering and game-event-only metadata come from the backend's
// featuring_order and game_event_features lists; marker pills come from the
// registry's games_list field, with a minimal fallback for markers without one.
//
// Build-order openers are deliberately EXCLUDED: this strip is for
// game-characterising signatures and events, not the opener, which has its own
// per-player pill and Build Orders tab. The games-list rows keep their opener
// chip via the separate server-built `game.featuring` path.
// elideGenericDropPill drops the generic "drop" pill when a more specific
// variant is present. It operates on { key, ... } entries so the same helper
// serves the featuring strip, per-player signal pills and the games-list column.
const SPECIFIC_DROP_KEYS = new Set(['cliff_drop', 'reaver_drop', 'dt_drop', 'ht_drop', 'lurker_drop']);
const elideGenericDropPill = (pills) => {
  if (!Array.isArray(pills) || pills.length === 0) return pills;
  const hasSpecific = pills.some((p) => SPECIFIC_DROP_KEYS.has(String(p?.key || '')));
  if (!hasSpecific) return pills;
  return pills.filter((p) => String(p?.key || '') !== 'drop');
};

// elideGenericDropLabels mirrors elideGenericDropPill for the games-list, whose
// Featuring column carries plain strings rather than objects. Matched on the
// pre-timestamp prefix so suffixes like " 7:59" don't break detection.
const SPECIFIC_DROP_LABEL_PREFIXES = ['Cliff drop', 'Reaver drop', 'DT drop'];
const elideGenericDropLabels = (labels) => {
  if (!Array.isArray(labels) || labels.length === 0) return labels;
  const startsWith = (s, prefix) => typeof s === 'string' && (s === prefix || s.startsWith(`${prefix} `));
  const hasSpecific = labels.some((l) => SPECIFIC_DROP_LABEL_PREFIXES.some((p) => startsWith(l, p)));
  if (!hasSpecific) return labels;
  return labels.filter((l) => !startsWith(l, 'Drop'));
};

// FeaturingCell keeps the games-list Featuring column on a single row, with a
// trailing "…" toggle to expand and wrap when the pills overflow. The toggle
// stops click propagation so it doesn't open the game the row links to.
/** Featuring is the derived insight — the reason this table exists — so every
 *  marker renders. It used to crop to one row behind a "…" toggle, which hid
 *  content in 83 of 100 rows while the player names beside it rendered in full. */
function FeaturingCell({ featuring, featuringKeys, starred = false, starNote = '' }) {
  const t = useT();
  const keyByLabel = new Map((featuring || []).map((label, idx) => [label, featuringKeys?.[idx] || '']));
  const labels = elideGenericDropLabels(featuring || []);

  if (labels.length === 0 && !starred) {
    return <span className="rd-no-feature">{t('games.noMarkers')}</span>;
  }

  return (
    <div className="workflow-featuring-wrap">
      <div className="workflow-pattern-pills">
        {starred ? <StarPill note={starNote} otherLabels={labels} /> : null}
        {labels.map((pill, pillIdx) => {
          const key = keyByLabel.get(pill);
          return (
            <span key={`${pillIdx}-${pill}`} className="workflow-pattern-pill workflow-feature-pill">
              <span>{key ? t.server(`server.chip.featuring.${key}.label`, pill) : t.buildLabel(pill)}</span>
            </span>
          );
        })}
      </div>
    </div>
  );
}

// The note is cut to the row's longest marker so a starred game never gets the widest pill.
const STAR_PILL_MIN_CHARS = 10;
function StarPill({ note, otherLabels }) {
  const t = useT();
  const text = String(note || '').trim();
  const limit = Math.max(STAR_PILL_MIN_CHARS, ...otherLabels.map((label) => String(label).length));
  const shown = text.length > limit ? `${text.slice(0, limit - 1).trimEnd()}…` : text;
  return (
    <span className="workflow-pattern-pill workflow-feature-pill game-star-pill" title={text || undefined}>
      <span>★ {shown || t('omnibar.axis.starred')}</span>
    </span>
  );
}

// Prefer fixed map-dimension bounds when the API provides them. Polygon coords
// from scmapanalyzer are in pixels on a map sized MapWidth*32 x MapHeight*32
// (1 map-tile = 32 px = 4 minitiles, minitile is scmapanalyzer's TilePoint
// unit). Previously we fit bounds to the extent of polygon points which
// stretched overlays away from their real positions when bases didn't span
// the whole map.
const mapBoundsFromDimensions = (widthPixels, heightPixels) => {
  const w = Number(widthPixels);
  const h = Number(heightPixels);
  if (!Number.isFinite(w) || !Number.isFinite(h) || w <= 0 || h <= 0) return null;
  return { minX: 0, minY: 0, maxX: w, maxY: h };
};

// polygonCenter is the vertex average, which is visually closer to "the middle
// of the painted area" than scmapanalyzer's base.center (biased toward mineral
// mass). Used to position the townhall overlay icon on expansion events.
const polygonCenter = (polygon) => {
  if (!Array.isArray(polygon) || polygon.length < 3) return null;
  let sumX = 0;
  let sumY = 0;
  let count = 0;
  polygon.forEach((p) => {
    const x = Number(p?.x);
    const y = Number(p?.y);
    if (Number.isFinite(x) && Number.isFinite(y)) {
      sumX += x;
      sumY += y;
      count += 1;
    }
  });
  if (count === 0) return null;
  return { x: sumX / count, y: sumY / count };
};

// Axis-aligned min/max in the polygon's own coordinate space — pixels for raw
// event polygons, percent for already-converted overlay polys. Null for
// malformed polygons (<3 vertices).
const polygonBoundingBox = (polygon) => {
  if (!Array.isArray(polygon) || polygon.length < 3) return null;
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  let count = 0;
  polygon.forEach((p) => {
    const x = Number(p?.x);
    const y = Number(p?.y);
    if (!Number.isFinite(x) || !Number.isFinite(y)) return;
    if (x < minX) minX = x;
    if (y < minY) minY = y;
    if (x > maxX) maxX = x;
    if (y > maxY) maxY = y;
    count += 1;
  });
  if (count === 0) return null;
  return { minX, minY, maxX, maxY };
};

// The area of the axis-aligned BOUNDING BOX, not the polygon's true area. Used
// to compare the relative size of a player's bases when picking an anchor
// polygon for the trained-units overlay.
const polygonBoundingBoxArea = (polygon) => {
  const bb = polygonBoundingBox(polygon);
  if (!bb) return 0;
  return Math.max(0, bb.maxX - bb.minX) * Math.max(0, bb.maxY - bb.minY);
};

// Infinity if either argument is missing.
const distanceBetween = (a, b) => {
  if (!a || !b) return Infinity;
  const dx = Number(a.x) - Number(b.x);
  const dy = Number(a.y) - Number(b.y);
  if (!Number.isFinite(dx) || !Number.isFinite(dy)) return Infinity;
  return Math.sqrt(dx * dx + dy * dy);
};

// Clamped at the segment endpoints, so points "past" either end measure to that
// endpoint rather than to the infinite line.
const distanceToSegment = (p, from, to) => {
  if (!p || !from || !to) return Infinity;
  const px = Number(p.x);
  const py = Number(p.y);
  const ax = Number(from.x);
  const ay = Number(from.y);
  const bx = Number(to.x);
  const by = Number(to.y);
  if (![px, py, ax, ay, bx, by].every(Number.isFinite)) return Infinity;
  const dx = bx - ax;
  const dy = by - ay;
  const lenSq = dx * dx + dy * dy;
  if (lenSq <= 1e-9) return Math.sqrt((px - ax) * (px - ax) + (py - ay) * (py - ay));
  let t = ((px - ax) * dx + (py - ay) * dy) / lenSq;
  t = Math.max(0, Math.min(1, t));
  const cx = ax + t * dx;
  const cy = ay + t * dy;
  return Math.sqrt((px - cx) * (px - cx) + (py - cy) * (py - cy));
};

const mapBoundsFromGameEvents = (events) => {
  const points = [];
  (Array.isArray(events) ? events : []).forEach((event) => {
    const center = event?.base?.center;
    if (Number.isFinite(center?.x) && Number.isFinite(center?.y)) {
      points.push({ x: Number(center.x), y: Number(center.y) });
    }
    const polygon = Array.isArray(event?.base?.polygon) ? event.base.polygon : [];
    polygon.forEach((point) => {
      if (Number.isFinite(point?.x) && Number.isFinite(point?.y)) {
        points.push({ x: Number(point.x), y: Number(point.y) });
      }
    });
    const ownership = Array.isArray(event?.ownership) ? event.ownership : [];
    ownership.forEach((entry) => {
      const baseCenter = entry?.base?.center;
      if (Number.isFinite(baseCenter?.x) && Number.isFinite(baseCenter?.y)) {
        points.push({ x: Number(baseCenter.x), y: Number(baseCenter.y) });
      }
      const basePolygon = Array.isArray(entry?.base?.polygon) ? entry.base.polygon : [];
      basePolygon.forEach((point) => {
        if (Number.isFinite(point?.x) && Number.isFinite(point?.y)) {
          points.push({ x: Number(point.x), y: Number(point.y) });
        }
      });
    });
  });
  if (points.length === 0) return null;
  let minX = points[0].x;
  let minY = points[0].y;
  let maxX = points[0].x;
  let maxY = points[0].y;
  points.forEach((point) => {
    minX = Math.min(minX, point.x);
    minY = Math.min(minY, point.y);
    maxX = Math.max(maxX, point.x);
    maxY = Math.max(maxY, point.y);
  });
  const pad = 32;
  minX -= pad;
  minY -= pad;
  maxX += pad;
  maxY += pad;
  if (maxX - minX < 1) maxX = minX + 1;
  if (maxY - minY < 1) maxY = minY + 1;
  return { minX, minY, maxX, maxY };
};

const mapPointToPercent = (point, bounds) => {
  if (!point || !bounds) return null;
  const x = Number(point?.x);
  const y = Number(point?.y);
  if (!Number.isFinite(x) || !Number.isFinite(y)) return null;
  const width = bounds.maxX - bounds.minX;
  const height = bounds.maxY - bounds.minY;
  if (!Number.isFinite(width) || !Number.isFinite(height) || width <= 0 || height <= 0) return null;
  const px = ((x - bounds.minX) / width) * 100;
  const py = ((y - bounds.minY) / height) * 100;
  const clamp = (value) => Math.max(0, Math.min(100, value));
  return { x: clamp(px), y: clamp(py) };
};

// Recall is in this list now that the backend infers the destination — the
// arrow draws from the cast point (source) to the inferred Arbiter location.
// The recall arrow is suppressed at render time when no destination was
// inferred (target_base missing) so we don't draw a misleading vector.
const isArrowEventType = (eventType) => ['attack', 'scout', ...DROP_EVENT_TYPES, 'nydus_attack', 'nuke', 'cannon_rush', 'bunker_rush', 'zergling_rush', 'proxy_gate', 'proxy_rax', 'proxy_factory', 'proxy_starport', 'recall'].includes(String(eventType || '').toLowerCase());

const fallbackOverlayUnitNamesForEvent = (eventType, actorRace) => {
  const normalized = normalizeEventType(eventType);
  if (normalized === 'zergling_rush') return ['zergling'];
  if (normalized === 'cannon_rush') return ['photoncannon'];
  if (normalized === 'bunker_rush') return ['bunker'];
  if (normalized === 'proxy_gate') return ['gateway'];
  if (normalized === 'proxy_rax') return ['barracks'];
  if (normalized === 'proxy_factory') return ['factory'];
  if (normalized === 'proxy_starport') return ['starport'];
  // cliff_drop is a Terran-only marker classification, dropship is always correct.
  if (normalized === 'cliff_drop') return ['dropship'];
  if (normalized === 'reaver_drop') return ['shuttle', 'reaver'];
  if (normalized === 'dt_drop') return ['shuttle', 'darktemplar'];
  if (normalized === 'ht_drop') return ['shuttle', 'hightemplar'];
  if (normalized === 'lurker_drop') return ['overlord', 'lurker'];
  if (normalized === 'drop') {
    const r = String(actorRace || '').toLowerCase();
    if (r === 'protoss') return ['shuttle'];
    if (r === 'zerg') return ['overlord'];
    return ['dropship'];
  }
  if (normalized === 'nuke') return ['ghost'];
  if (normalized === 'nydus_attack') return ['nyduscanal'];
  if (normalized === 'recall') return ['arbiter'];
  if (normalized === 'became_terran' || normalized === 'became_zerg') return ['darkarchon'];
  return [];
};

// gameEventRowIconEntries mirrors the units rendered on the map overlay so the
// row carries the same visual signal. The leave-game flag comes back as an emoji
// entry; everything else is a unit/building icon URL.
const gameEventRowIconEntries = (event, playerRaceByID, registry) => {
  if (!event) return [];
  const normalized = normalizeEventType(event?.type);
  const actorPid = Number(event?.actor?.player_id || 0);
  const actorRace = playerRaceByID && actorPid > 0 ? playerRaceByID.get(actorPid) : '';

  if (normalized.startsWith('bo_')) {
    const def = registry?.[normalized];
    const iconKey = def?.events_list?.icon_key
      || def?.games_list?.icon_key
      || def?.summary_player?.icon_key
      || '';
    if (!iconKey) return [];
    const icon = getUnitIcon(iconKey);
    if (!icon) return [];
    const label = boEventName(normalized, registry);
    return [{ src: icon, alt: label, title: label }];
  }
  if (normalized === 'leave_game') {
    return [{ emoji: '🏳️', alt: t('events.icon.leftGame.alt'), title: t('events.icon.leftGame.title') }];
  }
  if (normalized === 'player_dropped') {
    return [{ emoji: '🔌', alt: t('events.icon.dropped.alt'), title: t('events.icon.dropped.title') }];
  }
  if (normalized === 'mass_disconnect') {
    return [{ emoji: '🔌', alt: t('events.icon.massDisconnect.alt'), title: t('events.icon.massDisconnect.title') }];
  }
  if (normalized === 'player_stopped_playing') {
    return [{ emoji: '💤', alt: t('events.icon.stoppedPlaying.alt'), title: t('events.icon.stoppedPlaying.title') }];
  }
  if (normalized === 'late_alliance') {
    return [{ emoji: '🤝', alt: t('events.icon.lateAlliance.alt'), title: t('events.icon.lateAlliance.title') }];
  }
  if (normalized === 'team_stacking_detected') {
    return [{ emoji: '😈', alt: t('events.icon.teamStacking.alt'), title: t('events.icon.teamStacking.title') }];
  }
  if (normalized === 'long_supply_block') {
    const supply = { terran: 'supplydepot', protoss: 'pylon', zerg: 'overlord' }[String(actorRace || '').toLowerCase()];
    const icon = supply ? getUnitIcon(supply) : null;
    return icon ? [{ src: icon, alt: t('events.longSupplyBlock'), title: t('events.longSupplyBlock') }] : [];
  }
  if (normalized === 'expansion' || normalized === 'takeover') {
    const icon = getExpansionMarkerIconForRace(actorRace);
    if (!icon) return [];
    return [{ src: icon, alt: t('events.icon.townhall.alt'), title: t('events.expansion') }];
  }
  let unitNames = Array.isArray(event?.attack_unit_types) && event.attack_unit_types.length > 0
    ? event.attack_unit_types
    : fallbackOverlayUnitNamesForEvent(event?.type, actorRace);
  // Recalls render the Arbiter inline next to the verb in the row body
  // (see renderGameEventDescription), so drop it from the trailing icon
  // strip to avoid duplication. The remaining units are what got recalled.
  if (normalized === 'recall') {
    unitNames = unitNames.filter((name) => String(name || '').toLowerCase() !== 'arbiter');
  }
  // Drops render the vessel (Dropship/Shuttle/Overlord) inline next to the
  // verb in the row body. Strip it from the trailing icon strip so the
  // trailing icons are just the dropped units.
  if (DROP_EVENT_TYPES.includes(normalized)) {
    const transports = new Set(['dropship', 'shuttle', 'overlord']);
    unitNames = unitNames.filter((name) => !transports.has(String(name || '').toLowerCase()));
  }
  const seen = new Set();
  const entries = [];
  for (const name of unitNames) {
    const icon = getUnitIcon(name);
    if (!icon) continue;
    if (seen.has(icon)) continue;
    seen.add(icon);
    const unitLabel = t.server(`server.name.${slugKey(name)}`, name);
    entries.push({ src: icon, alt: unitLabel, title: unitLabel });
    if (entries.length >= 4) break;
  }
  return entries;
};

const EMOJI_GLYPHS = { '🏳️': 'flag', '🔌': 'plug', '💤': 'sleep', '🤝': 'alliance', '😈': 'alliance' };

// timelineIcon is the one picture a game event's timeline tick shows: what carried it out (the transport of
// a drop, the Arbiter of a recall), else its first unit, else a glyph.
const timelineIcon = (event, playerRaceByID, registry) => {
  const type = normalizeEventType(event?.type);
  const race = playerRaceByID?.get(Number(event?.actor?.player_id || 0)) || '';
  if (DROP_EVENT_TYPES.includes(type)) return { src: dropTransportIconForRace(race) };
  if (type === 'recall') return { src: getUnitIcon('arbiter') };
  if (type === 'bo_openers') return { glyph: 'flag' };
  const first = gameEventRowIconEntries(event, playerRaceByID, registry)[0];
  if (first?.src) return { src: first.src };
  if (first?.emoji) return { glyph: EMOJI_GLYPHS[first.emoji] || 'fight' };
  return { glyph: 'fight' };
};

const eventActorID = (event) => {
  const id = Number(event?.actor?.player_id);
  return Number.isFinite(id) && id > 0 ? id : null;
};

const getExpansionMarkerIconForRace = (race, opts) => {
  const value = String(race || '').trim().toLowerCase();
  if (value === 'terran') return getUnitIcon('commandcenter', opts);
  if (value === 'zerg') return getUnitIcon('hatchery', opts);
  if (value === 'protoss') return getUnitIcon('nexus', opts);
  return null;
};


const prettyRaceName = (race) => {
  const value = String(race || '').trim().toLowerCase();
  if (value === 'terran') return t('race.terran');
  if (value === 'zerg') return t('race.zerg');
  if (value === 'protoss') return t('race.protoss');
  return race || t('race.unknown');
};

const raceLabel = (race) => (race ? prettyRaceName(race) : '');

const BUILDING_TYPE_KEYS = new Set([
  'academy', 'arbitertribunal', 'armory', 'assimilator', 'barracks', 'bunker', 'citadelofadun', 'comsat', 'commandcenter',
  'controltower', 'covertops', 'creepcolony', 'cyberneticscore', 'defilermound', 'engineeringbay', 'evolutionchamber',
  'extractor', 'factory', 'fleetbeacon', 'forge', 'gateway', 'greaterspire', 'hatchery', 'hive', 'hydraliskden', 'infestedcc',
  'lair', 'machineshop', 'missileturret', 'nexus', 'nyduscanal', 'observatory', 'photoncannon', 'physicslab', 'pylon',
  'queensnest', 'refinery', 'roboticsfacility', 'roboticssupportbay', 'sciencefacility', 'shieldbattery', 'spawningpool', 'spire',
  'sporecolony', 'stargate', 'starport', 'sunkencolony', 'supplydepot', 'templararchives', 'ultraliskcavern',
]);

const WORKER_UNIT_KEYS = new Set(['scv', 'drone', 'probe']);
const SPELLCASTER_UNIT_KEYS = new Set([
  'ghost', 'medic', 'sciencevessel', 'queen', 'defiler', 'hightemplar', 'darkarchon', 'arbiter',
]);

const UNIT_TIER_MAP = {
  scv: 1, drone: 1, probe: 1, marine: 1, firebat: 1, medic: 1, vulture: 1, goliath: 2, ghost: 2, wraith: 2, valkyrie: 2,
  siegetank: 2, siegetanktankmode: 2, siegetankturrettankmode: 2, terransiegetanksiegemode: 2, siegetankturretsiegemode: 2,
  sciencevessel: 2, dropship: 2, battlecruiser: 3,
  zergling: 1, hydralisk: 1, lurker: 2, mutalisk: 2, scourge: 2, queen: 2, defiler: 2, guardian: 3, devourer: 3, ultralisk: 3,
  zealot: 1, dragoon: 1, darktemplar: 2, hightemplar: 2, reaver: 2, shuttle: 2, observer: 2, corsair: 2, scout: 2, archon: 3, arbiter: 3, carrier: 3,
};

const BUILDING_TIER_MAP = {
  commandcenter: 1, supplydepot: 1, barracks: 1, refinery: 1, engineeringbay: 1, missileturret: 1, bunker: 1, academy: 1,
  factory: 2, armory: 2, starport: 2, comsat: 2, machineshop: 2, controltower: 2, sciencefacility: 2, physicslab: 3, covertops: 3,
  nexus: 1, pylon: 1, gateway: 1, assimilator: 1, forge: 1, photoncannon: 1, cyberneticscore: 1, shieldbattery: 1,
  roboticsfacility: 2, citadelofadun: 2, stargate: 2, observatory: 2, roboticssupportbay: 2, templararchives: 2, fleetbeacon: 3, arbitertribunal: 3,
  hatchery: 1, spawningpool: 1, extractor: 1, evolutionchamber: 1, creepcolony: 1, hydraliskden: 1, lair: 2, sporecolony: 2, sunkencolony: 2,
  nyduscanal: 2, queensnest: 2, hive: 3, spire: 2, greaterspire: 3, ultraliskcavern: 3, defilermound: 3, infestedcc: 3,
};
const DEFENSIVE_BUILDING_KEYS = new Set([
  'photoncannon',
  'sporecolony',
  'sunkencolony',
  'creepcolony',
  'missileturret',
]);

// Engine event views are 4:3 (regionAspect on the server) and fill the viewport's height; the title sits on the map.
const ENGINE_EVENT_ASPECT = 4 / 3;
// A timing opens the Replay Viewer this long before the thing finished, so it is seen finishing.
const MOMENT_LEAD_SECONDS = 5;
// An event with nothing to play stands this long before the next one in Events.
const STILL_EVENT_MS = 4000;

// prettyPatternName titles an event_type ("zergling_rush" → "Zergling Rush") for
// timeline entries with no dedicated phrase.
const prettyPatternName = (patternName) => {
  const trimmed = String(patternName || '').trim();
  if (!trimmed) return '';
  const splitUppercase = trimmed.replace(/([a-z0-9])([A-Z])/g, '$1 $2');
  return splitUppercase
    .replace(/_/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
    .replace(/\b\w/g, (c) => c.toUpperCase());
};

// Suppresses markers the Summary row shouldn't render as pills even though the
// backend stored them: viewport_multitasking drives its own widget, and
// made_drops de-dupes against the narrative drop game_events when
// trustGameEventsForDrops is set, since those are already rendered as
// game-event pills.
const shouldHidePatternFromSummaryPills = (pattern, trustGameEventsForDrops) => {
  const featureKey = pattern?.event_type;
  if (featureKey === 'viewport_multitasking') return true;
  if (trustGameEventsForDrops && featureKey === 'made_drops') return true;
  return false;
};

const filterSummaryPillPatterns = (patterns, trustGameEventsForDrops = false) => {
  const filtered = (patterns || []).filter((pattern) => !shouldHidePatternFromSummaryPills(pattern, trustGameEventsForDrops)
    && !repeatsBuildName(pattern?.event_type, patterns));
  // The opening build order always leads the row (it's the headline signal and
  // now has a guaranteed pill). After that, pills read chronologically by
  // detected_second — mid-game markers like SK Terran / Mech Transition, then
  // hotkey/absence markers which carry an end-of-replay second. Patterns
  // without a detected_second sort to the end. Stable tiebreak via index.
  const indexed = filtered.map((pattern, idx) => ({ pattern, idx }));
  indexed.sort((a, b) => {
    const aBO = isBuildOrderEventType(a.pattern?.event_type) ? 0 : 1;
    const bBO = isBuildOrderEventType(b.pattern?.event_type) ? 0 : 1;
    if (aBO !== bBO) return aBO - bBO;
    const ta = Number.isFinite(a.pattern?.detected_second) ? a.pattern.detected_second : Number.POSITIVE_INFINITY;
    const tb = Number.isFinite(b.pattern?.detected_second) ? b.pattern.detected_second : Number.POSITIVE_INFINITY;
    if (ta !== tb) return ta - tb;
    return a.idx - b.idx;
  });
  return indexed.map((entry) => entry.pattern);
};

// findPatternEvent is the game event a marker pill is about: the same kind, by the same player, near its time.
// MUTALISK_TIMING_PATTERNS are the marker pills the Mutalisk timing chart in Timings explains.
const MUTALISK_TIMING_PATTERNS = new Set(['mutalisk_timing', 'turret_timing']);
const opensMutaliskChart = (game, pattern) => MUTALISK_TIMING_PATTERNS.has(String(pattern?.event_type || ''))
  && Array.isArray(game?.mutalisk_timing_chart) && game.mutalisk_timing_chart.length > 0;

const findPatternEvent = (events, player, pattern) => {
  const kinds = PATTERN_EVENT_TYPES[pattern?.event_type] || [normalizeEventType(pattern?.event_type)];
  const at = Number(pattern?.detected_second);
  return (events || []).find((e) => kinds.includes(normalizeEventType(e?.type))
    && Number(e?.actor?.player_id) === Number(player?.player_id)
    && Math.abs(Number(e?.second) - at) <= 30);
};

// urlEvent is the event a link to a game asks it to open at, as event=<type>@<second>.
const urlEvent = () => {
  if (typeof window === 'undefined') return null;
  const [type, second] = String(new URLSearchParams(window.location.search).get('event') || '').split('@');
  return type && Number.isFinite(Number(second)) ? { type, second: Number(second) } : null;
};

// pendingEventIndex finds, in a freshly opened game, the event a pill elsewhere stood for: one of its kinds,
// counting folded parts, by the same player, nearest in time.
const pendingEventIndex = (events, pending) => {
  const kinds = (pending.kinds || [pending.type]).map(normalizeEventType);
  const actor = pending.actor?.player_id;
  let best = -1;
  let bestGap = Infinity;
  events.forEach((e, idx) => {
    const types = [e?.type, ...(Array.isArray(e?.parts) ? e.parts.map((part) => part?.type) : [])].map(normalizeEventType);
    if (!types.some((type) => kinds.includes(type))) return;
    if (actor != null && Number(e?.actor?.player_id) !== Number(actor)) return;
    const gap = pending.second == null ? idx : Math.abs(Number(e?.second) - Number(pending.second));
    if (gap < bestGap) {
      best = idx;
      bestGap = gap;
    }
  });
  return best;
};

// renderPlayerFeaturingPills is a player's Featuring pills in one game, the same wherever they show: the opener,
// the game event pills, then the remaining markers and the spellcasts. links say where each pill opens.
const renderPlayerFeaturingPills = (game, player, registry, links) => {
  const events = Array.isArray(game?.game_events) ? game.game_events : [];
  const parts = playerGameSummarySignalParts(player, game?.game_events);
  parts.positive = parts.positive.filter((pill) => !repeatsBuildName(pill.event?.type, player?.detected_patterns));
  const patterns = filterSummaryPillPatterns(player?.detected_patterns, events.length > 0);
  const bo = patterns.filter((p) => isOpenerEventType(p?.event_type));
  const shownAsEvent = new Set(parts.positive.flatMap((pill) => [pill.key, ...(pill.replaces || [])]));
  const rest = patterns.filter((p) => !isOpenerEventType(p?.event_type) && !shownAsEvent.has(p?.event_type));
  const phases = Array.isArray(game?.unit_composition_markers)
    ? game.unit_composition_markers.filter((m) => m.player_id === player?.player_id)
    : [];
  const prefix = `${game?.replay_id}-${player?.player_id}`;
  return (
    <OneRowPills className="workflow-pattern-pills">
      {bo.map((pattern, idx) => renderPatternPill(pattern, `${prefix}-bo-${idx}`, undefined, registry, links.buildOrder(pattern)))}
      {parts.positive.filter(isStrongPill).map((pill) => renderGameSummarySignalPill(pill, links.openEvent))}
      {rest.map((pattern, idx) => renderPatternPill(pattern, `${prefix}-${idx}`, undefined, registry, links.patternEvent(pattern), true))}
      {parts.positive.filter((p) => !isStrongPill(p)).map((pill) => renderGameSummarySignalPill(pill, links.openEvent))}
      <SpellcastsPill spells={collectPlayerSpells(phases)} />
    </OneRowPills>
  );
};

// timed puts a pill's time on its top border, the label without it, as the summary does for every pill.
const renderPatternPill = (pattern, keyPrefix, team, registry, link, timed = false) => {
  if (!registry) return null;
  const def = lookupDefinitionForPattern(registry, pattern);
  if (!def) return null;
  const rendered = renderPillText(def, PILL_SURFACES.summaryPlayer, pattern);
  if (!rendered) return null;
  // Opener pills (a build order, or the "opener unresolved" N/A) carry a small
  // "BUILD ORDER" legend on their top border instead of an inline prefix — the
  // legend + accent colour identify the pill type.
  const isOpener = isOpenerEventType(pattern?.event_type);
  // A top-border legend names the pill type (opener); the Spellcasts pill
  // carries its own legend (see SpellcastsPill).
  const legend = isOpener ? t('pill.buildOrderLegend') : (timed && !def.whole_game ? rendered.timestamp : null);
  const label = timed && !isOpener ? rendered.timeless : rendered.label;
  const className = `${pillClassName(rendered.style)} ${pillEventTypeClass(pattern?.event_type)} ${legend ? 'workflow-pill-legended' : ''}`.trim();
  const key = `${keyPrefix}-${team ? `team-${team}-` : ''}${pattern?.event_type || ''}-${pattern?.detected_second ?? ''}`;
  const content = (
    <>
      {legend ? <span className="workflow-pill-legend">{legend}</span> : null}
      {team !== undefined ? <span className="team-dot" style={{ backgroundColor: getTeamColor(team) }}></span> : null}
      {rendered.icon ? <img src={rendered.icon} alt="" className="workflow-pattern-icon" /> : null}
      {label ? <span>{label}</span> : null}
      {featureIsBeta(def) ? <BetaTag /> : null}
    </>
  );
  if (link) {
    return (
      <a
        key={key}
        className={`${className} workflow-pill-link`}
        title={rendered.title || undefined}
        href={link.href}
        data-opens-tab={link.tab}
        onClick={(event) => {
          if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
          event.preventDefault();
          link.onOpen();
        }}
      >
        {content}
      </a>
    );
  }
  return (
    <span key={key} className={className} title={rendered.title || undefined}>
      {content}
    </span>
  );
};

const TEAM_COLORS = ['#60A5FA', '#F472B6', '#34D399', '#FBBF24', '#A78BFA', '#22D3EE', '#FB7185', '#4ADE80'];

const getTeamColor = (team) => {
  const n = Number(team) || 0;
  return TEAM_COLORS[Math.abs(n) % TEAM_COLORS.length];
};

const teamColorRgba = (team, alpha = 0.14) => {
  const hex = getTeamColor(team).replace('#', '');
  const expanded = hex.length === 3 ? hex.split('').map((c) => `${c}${c}`).join('') : hex;
  const r = parseInt(expanded.slice(0, 2), 16);
  const g = parseInt(expanded.slice(2, 4), 16);
  const b = parseInt(expanded.slice(4, 6), 16);
  return `rgba(${Number.isNaN(r) ? 96 : r}, ${Number.isNaN(g) ? 165 : g}, ${Number.isNaN(b) ? 250 : b}, ${alpha})`;
};

const MAIN_GAMES_PAGE_SIZE = 50;
const MAIN_PLAYERS_PAGE_SIZE = 30;

const toggleFilterValue = (values, value) => {
  const normalized = String(value || '').trim();
  if (!normalized) return values;
  if (values.includes(normalized)) {
    return values.filter((item) => item !== normalized);
  }
  return [...values, normalized];
};

const teamGroupsFromPlayers = (players) => {
  const groups = [];
  const byTeam = new Map();
  (players || []).forEach((player) => {
    const team = Number(player?.team || 0);
    if (!byTeam.has(team)) {
      byTeam.set(team, []);
      groups.push(byTeam.get(team));
    }
    byTeam.get(team).push(player);
  });
  return groups;
};

const playersHaveDistinctTeams = (players) => new Set((players || []).map((p) => Number(p?.team || 0))).size > 1;

// Target players per visual row in the games-list Players cell. Teams are
// balanced across ceil(players / this) rows and never split, so the row break
// always falls between teams.
const PLAYERS_PER_LIST_ROW = 4;

// Package-manager installs can't self-update, so we surface the exact upgrade
// command with a one-click copy button plus a link to the release notes.
function App() {
  const t = useT();
  const initialMainRoute = useMemo(
    () => parseMainRouteSearch(typeof window !== 'undefined' ? window.location.search : ''),
    [],
  );
  const markerRegistryState = useMarkerRegistry();
  const markerRegistry = markerRegistryState.markers;
  const markerDefinitions = markerRegistryState;
  // Game-event features (drop subtypes, mind_control, rushes, proxies) keyed
  // by their event_type — used by aggregate pill renderers to surface
  // multi-icon pills for subtypes that aren't in the marker registry.
  const mainPlayerGameEventFeaturesByKey = useMemo(() => {
    const out = {};
    (markerRegistryState?.game_event_features || []).forEach((f) => { if (f?.key) out[f.key] = f; });
    return out;
  }, [markerRegistryState?.game_event_features]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [showGlobalReplayFilter, setShowGlobalReplayFilter] = useState(false);
  const [settingsInitialTab, setSettingsInitialTab] = useState('folder');
  const [replayCount, setReplayCount] = useState(null);
  const [currentVersion, setCurrentVersion] = useState('');
  const [currentCommit, setCurrentCommit] = useState('');
  const [latestVersion, setLatestVersion] = useState('');
  const [latestVersionUrl, setLatestVersionUrl] = useState('');
  const [updateStatus, setUpdateStatus] = useState(null);
  const [updateApplying, setUpdateApplying] = useState(false);
  const [updateApplied, setUpdateApplied] = useState(false);
  const [updateError, setUpdateError] = useState('');
  const [dismissedUpdate, setDismissedUpdate] = useState(getDismissedUpdate);
  const [stopped, setStopped] = useState(false);
  const [bnetStatus, setBnetStatus] = useState(null);
  // A link to a built-in profile works without replays, so it is not hidden behind the empty-library prompt.
  const emptyDbAutoOpenRef = useRef(initialMainRoute.view === 'player' && isFeaturedPlayerKey(initialMainRoute.playerKey));
  const [globalReplayFilterConfig, setGlobalReplayFilterConfig] = useState(null);
  const [globalReplayFilterSaving, setGlobalReplayFilterSaving] = useState(false);
  const [globalReplayFilterError, setGlobalReplayFilterError] = useState('');
  const [libraryMessage, setLibraryMessage] = useState('');
  const [libraryStatus, setLibraryStatus] = useState('idle');
  const [libraryProgress, setLibraryProgress] = useState(null);
  const [replayDirInput, setReplayDirInput] = useState('');
  const [savedReplayDir, setSavedReplayDir] = useState('');
  const [librarySettingsLoading, setLibrarySettingsLoading] = useState(false);
  const [librarySettingsSaving, setLibrarySettingsSaving] = useState(false);
  const [isSampleSet, setIsSampleSet] = useState(false);
  const [detectedReplayDir, setDetectedReplayDir] = useState('');
  const [sampleSetLoading, setSampleSetLoading] = useState(false);
  const [sampleNotice, setSampleNotice] = useState('');
  // The most recent `corpus` block seen on a list/insight response. Preferred
  // over the websocket status for "is the corpus complete?" because it is the
  // truth about the data actually on screen; the websocket is the fallback
  // until a response has arrived.
  const [responseCorpus, setResponseCorpus] = useState(null);
  const librarySocketRef = useRef(null);
  const [activeView, setActiveView] = useState(() => initialMainRoute.view);
  const [mainGames, setMainGames] = useState([]);
  const [mainGamesLoading, setMainGamesLoading] = useState(false);
  // Rows a background refresh just changed; they carry the update flash until
  // the timer clears them.
  const [mainGamesUpdatedIds, setMainGamesUpdatedIds] = useState(() => new Set());
  // Games of this list that turned to engine data in a way the page cannot show in place (moved or
  // left the page). The list never re-sorts under the user; the chip offers the refresh instead.
  const [mainGamesEngineStale, setMainGamesEngineStale] = useState(0);
  const [engineCoverage, setEngineCoverage] = useState(null);
  const engineEnabled = Boolean(engineCoverage && engineCoverage.state !== 'off');
  const mainGamesUpdatedTimerRef = useRef(null);
  const [mainGamesPage, setMainGamesPage] = useState(1);
  const [mainGamesTotal, setMainGamesTotal] = useState(0);
  const [mainGamesFilterOptions, setMainGamesFilterOptions] = useState({
    players: [],
    maps: [],
    durations: [],
    featuring: [],
    matchups: [],
    map_kinds: [],
  });
  const [mainGamesFilters, setMainGamesFilters] = useState({
    player: [],
    map: [],
    duration: [],
    featuring: [],
    matchup: [],
    mapKind: [],
    starred: [],
    name: '',
  });
  const mainGamesTableRef = useRef(null);
  const [mainGameDetailLoading, setMainGameDetailLoading] = useState(false);
  const [mainPlayerLoading, setMainPlayerLoading] = useState(false);
  const [selectedReplayId, setSelectedReplayId] = useState(() => initialMainRoute.replayId);
  const [selectedPlayerKey, setSelectedPlayerKey] = useState(() => initialMainRoute.playerKey || '');
  const [mainGame, setMainGame] = useState(null);
  const [mainGameTab, setMainGameTab] = useState(() => initialMainRoute.gameTab);
  const eventsTabOpen = gameEventsOpen(activeView, mainGameTab);
  const [mainGameBuildOrder, setMainGameBuildOrder] = useState(() => initialMainRoute.buildOrder);
  // Which player's name the pointer is on, so the map can pick out their start
  // location. The name column alone carries this: it is the player, so hovering
  // it is the natural gesture, and lighting the map from anywhere in the row
  // meant the map flickered while reading across pills that have tooltips of
  // their own.
  const [mainGameHoverPlayerID, setMainGameHoverPlayerID] = useState(null);
  const [mainSelectedGameEventKey, setMainSelectedGameEventKey] = useState('');
  const [mainGameSeeLoading, setMainGameSeeLoading] = useState(false);
  const [mainGameSeeNotice, setMainGameSeeNotice] = useState('');
  const [mainGameSeeNoticeError, setMainGameSeeNoticeError] = useState(false);
  const mainGameSeeNoticeTimerRef = useRef(null);
  const suppressUrlSyncRef = useRef(false);
  const openMainGameRef = useRef(null);
  const [summaryMapEl, setSummaryMapEl] = useState(null);
  const [summaryMapPx, setSummaryMapPx] = useState(240);
  const [summaryBaseHover, setSummaryBaseHover] = useState(null);
  const [mainEventsLayoutEl, setMainEventsLayoutEl] = useState(null);
  const [mainEventsMapColPx, setMainEventsMapColPx] = useState(0);
  const openMainPlayerRef = useRef(null);
  const selectedPlayerKeyRef = useRef(null);
  const refreshFeaturedPlayerBnetRef = useRef(null);
  // "Latest-ref" pattern: the mount-once library websocket handler needs to
  // read the *current* games-list filter/page state and call the *current*
  // refresh functions. Its dependency array intentionally excludes these to
  // avoid reconnect churn, so we mirror them into refs re-assigned on every
  // render.
  const refreshAfterLibraryLoadRef = useRef(null);
  // Progress and corpus events only touch the lists that new replays affect
  // (games, players, session); never the active game/player view or the
  // histograms, which would blink on every event during the initial load.
  const refreshGamesListRef = useRef(null);
  const refreshPlayersListRef = useRef(null);
  const loadGamingSessionRef = useRef(null);
  const activeViewRef = useRef(null);
  const mainGamesFiltersRef = useRef(null);
  const mainGamesRequestSeqRef = useRef(0);
  const mainPlayersRequestSeqRef = useRef(0);
  const mainGamesPageRef = useRef(null);
  const mainGamesRef = useRef([]);
  const mainGameRef = useRef(null);
  const applyEngineUpgradesRef = useRef(null);
  // The game whose engine pass just finished while it was open: the tab row says so for a few seconds.
  const [mainEngineReadyFor, setMainEngineReadyFor] = useState(null);
  const [mainPlayer, setMainPlayer] = useState(null);
  const [mainGameHotkeys, setMainGameHotkeys] = useState(null);
  const [mainGameHotkeysLoading, setMainGameHotkeysLoading] = useState(false);
  const [mainGameHotkeysError, setMainGameHotkeysError] = useState('');
  const [mainPlayerHotkeySig, setMainPlayerHotkeySig] = useState(null);
  const [mainPlayerHotkeySigLoading, setMainPlayerHotkeySigLoading] = useState(false);
  const [mainPlayerHotkeySigError, setMainPlayerHotkeySigError] = useState('');
  const [mainPlayerLastGames, setMainPlayerLastGames] = useState(null);
  const [mainPlayerLastGameDetails, setMainPlayerLastGameDetails] = useState({});
  const [mainPlayerLastGamesLoading, setMainPlayerLastGamesLoading] = useState(false);
  const [mainPlayerLastGamesError, setMainPlayerLastGamesError] = useState('');
  const [mainPlayerKnownAliases, setMainPlayerKnownAliases] = useState({});
  const [mainPlayerChatSummary, setMainPlayerChatSummary] = useState(null);
  const [mainPlayerChatSummaryLoading, setMainPlayerChatSummaryLoading] = useState(false);
  const [mainPlayerChatSummaryError, setMainPlayerChatSummaryError] = useState('');
  // Per-outlier-category state. Each category fires its own request so
  // pills stream into the UI as each finishes (instead of all-or-nothing
  // on a 60-90s monolithic /summary/special). Keyed by lowercase
  // category label ("order", "build", ...).
  const [mainPlayers, setMainPlayers] = useState([]);
  const [mainPlayersFeatured, setMainPlayersFeatured] = useState([]);
  const [mainPlayersFeaturedExpanded, setMainPlayersFeaturedExpanded] = useState(false);
  const [showFeaturedPros, setShowFeaturedPros] = useState(() => getStoredShowFeaturedPros());
  const [mainPlayersLoading, setMainPlayersLoading] = useState(false);
  const [mainPlayersPage, setMainPlayersPage] = useState(1);
  const [mainPlayersTotal, setMainPlayersTotal] = useState(0);
  const [mainPlayersSortBy, setMainPlayersSortBy] = useState('games');
  const [mainPlayersSortDir, setMainPlayersSortDir] = useState('desc');
  const [mainPlayersTab, setMainPlayersTab] = useState(() => initialMainRoute.playersTab);
  const [mainPlayerTab, setMainPlayerTab] = useState(() => initialMainRoute.playerTab);
  const [mainPlayerSubtab, setMainPlayerSubtab] = useState(() => initialMainRoute.playerSubtab || '');
  const [mainPlayersFilterOptions, setMainPlayersFilterOptions] = useState({
    races: [],
    apm: [],
    games: [],
    last_played: [],
  });
  const [mainPlayersFilters, setMainPlayersFilters] = useState({
    name: '',
    onlyFivePlus: false,
    lastPlayed: [],
    races: [],
    apm: [],
    games: [],
  });
  const [mainPlayersSkill, setMainPlayersSkill] = useState(null);
  const [mainPlayersSkillLoading, setMainPlayersSkillLoading] = useState(false);
  const [mainPlayersSkillError, setMainPlayersSkillError] = useState('');
  // Used purely as a re-render trigger after the screp engine color map loads;
  // the actual map lives at module scope (see scPlayerColorMap above) so the
  // module-level helpers (playerColorToCss) can consume it.
  const [, setScColorMapLoaded] = useState(false);
  const [productionView, setProductionView] = useState('all');
  const [productionSubFilter, setProductionSubFilter] = useState('all');
  const [productionNameFilter, setProductionNameFilter] = useState('');
  const [mainTimingCategory, setMainTimingCategory] = useState(() => initialMainRoute.timing || 'all');
  const [mainTimingShow, setMainTimingShow] = useState(() => initialMainRoute.timingShow);
  const [mainTimingPhase, setMainTimingPhase] = useState(() => initialMainRoute.timingPhase);

  const loadGlobalReplayFilterConfig = async () => {
    const data = await api.getGlobalReplayFilter();
    setGlobalReplayFilterConfig(data);
    return data;
  };

  // silent: refresh triggered by a background library event, not the user.
  // The table stays mounted (no loading swap), untouched rows keep their
  // rendered identity, and only rows whose content actually changed are
  // replaced and briefly highlighted — so an enrichment landing reads as "that
  // one game updated", not as the whole list flickering.
  const loadMainGames = async ({ page = mainGamesPage, filters = mainGamesFilters, silent = false } = {}) => {
    // Typing a name fires one request per keystroke; only the newest may land.
    // A silent refresh never supersedes a visible load, or its spinner would stick.
    if (!silent) mainGamesRequestSeqRef.current += 1;
    const seq = mainGamesRequestSeqRef.current;
    const stale = () => seq !== mainGamesRequestSeqRef.current;
    try {
      if (!silent) {
        setMainGamesLoading(true);
        setMainGamesEngineStale(0);
      }
      const safePage = Math.max(1, Number(page) || 1);
      const offset = (safePage - 1) * MAIN_GAMES_PAGE_SIZE;
      const data = await api.listGames({
        limit: MAIN_GAMES_PAGE_SIZE,
        offset,
        filters,
      });
      if (stale()) return;
      const items = data?.items || [];
      if (silent) {
        mergeMainGamesSilently(items);
      } else {
        setMainGames(items);
      }
      setMainGamesTotal(Number(data?.total) || 0);
      if (data?.filter_options) {
        setMainGamesFilterOptions(data.filter_options);
      }
      if (data?.corpus) setResponseCorpus(data.corpus);
    } catch (err) {
      if (silent || stale()) return;
      setError(err.message);
    } finally {
      if (!silent && !stale()) setMainGamesLoading(false);
    }
  };

  const updateGameStar = async (replayId, starred, note = '') => {
    const apply = (game) => (game?.replay_id === replayId ? { ...game, starred, star_note: starred ? note : '' } : game);
    setMainGames((prev) => prev.map(apply));
    setMainGame((prev) => apply(prev));
    try {
      await api.setStar(replayId, { starred, note });
      if (activeViewRef.current === 'games') void loadMainGames({ silent: true });
    } catch (err) {
      setError(err.message);
    }
  };

  // mergeReplayRows reconciles a background refetch into a rendered games
  // list: identical rows keep their existing objects (so React leaves their
  // DOM alone), changed or new rows are swapped in and reported for the update
  // flash.
  const mergeReplayRows = (prev, items) => {
    const prevById = new Map(prev.map((game) => [game.replay_id, game]));
    const changedIds = [];
    let identical = items.length === prev.length;
    const rows = items.map((game, i) => {
      const existing = prevById.get(game.replay_id);
      if (existing && JSON.stringify(existing) === JSON.stringify(game)) {
        if (identical && prev[i] !== existing) identical = false;
        return existing;
      }
      identical = false;
      changedIds.push(game.replay_id);
      return game;
    });
    return { rows, changedIds, identical };
  };

  // markGameRowsUpdated puts rows on the update flash and schedules its fade.
  // One shared set covers every list rendered through renderGamesListTable.
  const markGameRowsUpdated = (changedIds) => {
    if (changedIds.length === 0) return;
    setMainGamesUpdatedIds((current) => {
      const next = new Set(current);
      for (const id of changedIds) next.add(id);
      return next;
    });
    if (mainGamesUpdatedTimerRef.current) window.clearTimeout(mainGamesUpdatedTimerRef.current);
    mainGamesUpdatedTimerRef.current = window.setTimeout(() => {
      setMainGamesUpdatedIds(new Set());
      mainGamesUpdatedTimerRef.current = null;
    }, 4000);
  };

  // patchEngineUpgrades swaps the upgraded games' rows in place, keeping the page's membership and
  // order. When the refetched page would differ, the rows stay put and the refresh chip counts them.
  const patchEngineUpgrades = async (upgraded) => {
    const current = mainGamesRef.current || [];
    const visible = current.filter((game) => upgraded.has(game.replay_id));
    if (visible.length === 0) return;
    const page = Math.max(1, Number(mainGamesPageRef.current) || 1);
    const data = await api.listGames({
      limit: MAIN_GAMES_PAGE_SIZE,
      offset: (page - 1) * MAIN_GAMES_PAGE_SIZE,
      filters: mainGamesFiltersRef.current || {},
    });
    const items = data?.items || [];
    const fetchedById = new Map(items.map((game) => [game.replay_id, game]));
    const latest = mainGamesRef.current || [];
    const sameOrder = items.length === latest.length
      && items.every((game, i) => game.replay_id === latest[i].replay_id);
    if (!sameOrder) {
      setMainGamesEngineStale((count) => count + visible.length);
      return;
    }
    setMainGames(latest.map((game) => (
      upgraded.has(game.replay_id) && fetchedById.has(game.replay_id) ? fetchedById.get(game.replay_id) : game
    )));
  };

  // The open game turns to engine data where it stands: no loading state, tabs and filters kept.
  const refreshOpenGameSilently = async (replayId) => {
    const data = await api.getGame(replayId);
    if (mainGameRef.current?.replay_id === replayId) setMainGame(gameWithShownNames(data));
  };

  const applyEngineUpgrades = async (ids) => {
    if (!Array.isArray(ids) || ids.length === 0) return;
    const upgraded = new Set(ids);
    try {
      const openGameId = mainGameRef.current?.replay_id;
      if (activeViewRef.current === 'game' && upgraded.has(openGameId) && mainGameRef.current?.engine_pending) {
        setMainEngineReadyFor(openGameId);
        setTimeout(() => setMainEngineReadyFor((id) => (id === openGameId ? null : id)), 6000);
      }
      await Promise.all([
        activeViewRef.current === 'game' && upgraded.has(openGameId) ? refreshOpenGameSilently(openGameId) : null,
        patchEngineUpgrades(upgraded),
      ]);
    } catch (err) {
      console.error('Failed to apply engine upgrades:', err);
    }
  };

  // An unchanged page is a no-op.
  const mergeMainGamesSilently = (items) => {
    const { rows, changedIds, identical } = mergeReplayRows(mainGamesRef.current || [], items);
    if (identical) return;
    setMainGames(rows);
    markGameRowsUpdated(changedIds);
  };

  const loadMainPlayers = async ({
    page = mainPlayersPage,
    filters = mainPlayersFilters,
    sortBy = mainPlayersSortBy,
    sortDir = mainPlayersSortDir,
  } = {}) => {
    mainPlayersRequestSeqRef.current += 1;
    const seq = mainPlayersRequestSeqRef.current;
    const stale = () => seq !== mainPlayersRequestSeqRef.current;
    try {
      setMainPlayersLoading(true);
      const safePage = Math.max(1, Number(page) || 1);
      const offset = (safePage - 1) * MAIN_PLAYERS_PAGE_SIZE;
      const data = await api.listPlayers({
        limit: MAIN_PLAYERS_PAGE_SIZE,
        offset,
        sortBy,
        sortDir,
        filters,
      });
      if (stale()) return;
      setMainPlayers(data?.items || []);
      setMainPlayersFeatured(Array.isArray(data?.featured_players) ? data.featured_players : []);
      setMainPlayersTotal(Number(data?.total) || 0);
      if (data?.filter_options) {
        setMainPlayersFilterOptions(data.filter_options);
      }
      if (data?.corpus) setResponseCorpus(data.corpus);
    } catch (err) {
      if (stale()) return;
      setError(err.message);
    } finally {
      if (!stale()) setMainPlayersLoading(false);
    }
  };

  const loadMainPlayersSkill = async () => {
    try {
      setMainPlayersSkillLoading(true);
      setMainPlayersSkillError('');
      setMainPlayersSkill(await api.getPlayersSkill());
    } catch (err) {
      setMainPlayersSkillError(err.message || t('errors.loadPlayersHistogram'));
      setMainPlayersSkill(null);
    } finally {
      setMainPlayersSkillLoading(false);
    }
  };

  const loadScrepColors = async () => {
    try {
      const data = await api.getScrepColors();
      setScPlayerColorMapModule(data);
      setScColorMapLoaded(true);
    } catch (err) {
      console.error('Failed to load screp colors:', err);
    }
  };

  const pendingGameEventRef = useRef(urlEvent());
  const openMainGame = async (replayId, options = {}) => {
    try {
      setMainGameDetailLoading(true);
      setError(null);
      if (mainGameSeeNoticeTimerRef.current) {
        window.clearTimeout(mainGameSeeNoticeTimerRef.current);
        mainGameSeeNoticeTimerRef.current = null;
      }
      setMainGameSeeNotice('');
      setMainGameSeeNoticeError(false);
      const data = await api.getGame(replayId);
      setMainGame(gameWithShownNames(data));
      setMainGameHotkeys(null);
      setMainGameHotkeysError('');
      setMainGameHotkeysLoading(false);
      const wantTab = options.initialGameTab;
      let nextTab = wantTab && MAIN_GAME_TABS.includes(String(wantTab).trim().toLowerCase())
        ? String(wantTab).trim().toLowerCase()
        : 'summary';
      // Build Orders / Mutalisk Timing tabs are hidden when no data was
      // detected; don't leave the user stranded on an invisible tab.
      const hasBuildOrders = Array.isArray(data?.build_orders) && data.build_orders.length > 0;
      if (nextTab === 'build-orders' && !hasBuildOrders) {
        nextTab = 'summary';
      }
      const hasMutaliskTiming = Array.isArray(data?.mutalisk_timing_chart) && data.mutalisk_timing_chart.length > 0;
      const eventChart = chartOfEvent(options.initialEvent);
      if (options.initialEvent) nextTab = eventChart ? 'timings' : 'events';
      pendingGameEventRef.current = eventChart ? null : options.initialEvent || pendingGameEventRef.current;
      setMainGameTab(nextTab);
      setMainGameBuildOrder(nextTab === 'build-orders' ? (options.initialBuildOrder || '') : '');
      setMainSelectedGameEventKey('');
      setSelectedReplayId(replayId);
      setProductionView('all');
      setProductionSubFilter('all');
      setProductionNameFilter('');
      const wantTiming = options.initialTiming || 'all';
      const timingAvailable = wantTiming === 'mutalisk' ? hasMutaliskTiming
        : wantTiming === 'carrier' || wantTiming === 'hydra' ? (data?.game_events || []).some((e) => chartOfEvent(e) === wantTiming)
          : true;
      setMainTimingCategory(eventChart || (timingAvailable ? wantTiming : 'all'));
      setMainTimingShow(options.initialTimingShow || '');
      setMainTimingPhase(options.initialTimingPhase || '');
      navigateMainView('game');
    } catch (err) {
      setError(err.message);
    } finally {
      setMainGameDetailLoading(false);
    }
  };

  const copyMainGameToWatchMe = async (variant) => {
    const replayId = mainGame?.replay_id;
    if (!replayId || mainGameSeeLoading) return;
    if (mainGameSeeNoticeTimerRef.current) {
      window.clearTimeout(mainGameSeeNoticeTimerRef.current);
      mainGameSeeNoticeTimerRef.current = null;
    }
    try {
      setMainGameSeeLoading(true);
      setMainGameSeeNotice('');
      setMainGameSeeNoticeError(false);
      await api.seeGame(replayId, variant);
      setMainGameSeeNotice(t(variant === 'complete' ? 'game.stage.copiedComplete' : 'game.stage.copied'));
      mainGameSeeNoticeTimerRef.current = window.setTimeout(() => {
        setMainGameSeeNotice('');
        mainGameSeeNoticeTimerRef.current = null;
      }, 5000);
    } catch (err) {
      setMainGameSeeNotice(err.message || t('game.stage.failed'));
      setMainGameSeeNoticeError(true);
    } finally {
      setMainGameSeeLoading(false);
    }
  };

  const loadMainPlayerLastGames = async (playerKey) => {
    const normalizedPlayerKey = String(playerKey || '').trim().toLowerCase();
    if (!normalizedPlayerKey) return;
    try {
      setMainPlayerLastGamesLoading(true);
      setMainPlayerLastGamesError('');
      const data = await api.getPlayerLastGames(normalizedPlayerKey);
      const games = data?.last_games || [];
      setMainPlayerLastGames(games);
      setMainPlayerLastGameDetails({});
      games.forEach((g) => {
        api.getGame(g.replay_id)
          .then((detail) => setMainPlayerLastGameDetails((prev) => ({ ...prev, [g.replay_id]: gameWithShownNames(detail) })))
          .catch(() => {});
      });
    } catch (err) {
      setMainPlayerLastGamesError(err.message || t('errors.loadLastGames'));
      setMainPlayerLastGames([]);
    } finally {
      setMainPlayerLastGamesLoading(false);
    }
  };

  const loadMainGameHotkeys = async (replayId) => {
    if (!replayId) return;
    try {
      setMainGameHotkeysLoading(true);
      setMainGameHotkeysError('');
      const data = await api.getGameHotkeys(replayId);
      setMainGameHotkeys(applyShownNames(data, shownNamesOf(mainGameRef.current?.players)) || null);
    } catch (err) {
      setMainGameHotkeysError(err.message || t('errors.loadHotkeyStreams'));
      setMainGameHotkeys(null);
    } finally {
      setMainGameHotkeysLoading(false);
    }
  };

  const loadMainPlayerHotkeySignature = async (playerKey) => {
    const normalizedPlayerKey = String(playerKey || '').trim().toLowerCase();
    if (!normalizedPlayerKey) return;
    try {
      setMainPlayerHotkeySigLoading(true);
      setMainPlayerHotkeySigError('');
      const data = await api.getPlayerHotkeySignature(normalizedPlayerKey);
      setMainPlayerHotkeySig(data || null);
    } catch (err) {
      setMainPlayerHotkeySigError(err.message || t('errors.loadHotkeySignature'));
      setMainPlayerHotkeySig(null);
    } finally {
      setMainPlayerHotkeySigLoading(false);
    }
  };

  const loadMainPlayerChatSummary = async (playerKey) => {
    const normalizedPlayerKey = String(playerKey || '').trim().toLowerCase();
    if (!normalizedPlayerKey) return;
    try {
      setMainPlayerChatSummaryLoading(true);
      setMainPlayerChatSummaryError('');
      const data = await api.getPlayerChatSummary(normalizedPlayerKey);
      setMainPlayerChatSummary(data?.chat_summary || null);
    } catch (err) {
      setMainPlayerChatSummaryError(err.message || t('errors.loadChatSummary'));
      setMainPlayerChatSummary(null);
    } finally {
      setMainPlayerChatSummaryLoading(false);
    }
  };

  const openMainPlayer = async (playerKey, options = {}) => {
    const normalizedPlayerKey = String(playerKey || '').trim().toLowerCase();
    // Navigate first, fetch second. Previously the player overview fetch
    // (~10s on large corpora) blocked navigation, so clicking a player
    // produced a long blank gap before the page rendered. Now we set
    // state and route immediately — the page renders its skeleton
    // (matchups & format card grid via /summary/per-matchup, special
    // pills via /summary/special) while the overview backfills in
    // parallel. Each section has its own loading state already.
    setError(null);
    setMainPlayer(null);
    setMainPlayerLoading(true);
    setMainPlayerLastGames(null);
    setMainPlayerLastGamesError('');
    setMainPlayerLastGamesLoading(false);
    setMainPlayerChatSummary(null);
    setMainPlayerChatSummaryError('');
    setMainPlayerChatSummaryLoading(false);
    setMainPlayerHotkeySig(null);
    setMainPlayerHotkeySigError('');
    setMainPlayerHotkeySigLoading(false);
    setSelectedPlayerKey(normalizedPlayerKey);
    const wantTab = options.initialPlayerTab;
    const nextTab = wantTab && MAIN_PLAYER_TABS.includes(String(wantTab).trim().toLowerCase())
      ? String(wantTab).trim().toLowerCase()
      : 'summary';
    setMainPlayerTab(nextTab);
    setMainPlayerSubtab('');
    navigateMainView('player');
    // Background-fetch the overview without blocking navigation.
    api.getPlayer(playerKey)
      .then((data) => setMainPlayer(data))
      .catch((err) => setError(err.message))
      .finally(() => setMainPlayerLoading(false));
  };

  const loadLibrarySettings = async () => {
    try {
      setLibrarySettingsLoading(true);
      const data = await api.getLibrarySettings();
      const nextReplayDir = String(data?.replay_dir || '');
      setReplayDirInput(nextReplayDir);
      setSavedReplayDir(nextReplayDir);
      setIsSampleSet(Boolean(data?.is_sample_set));
      setDetectedReplayDir(String(data?.detected_replay_dir || ''));
      if (data?.sample_auto_loaded) {
        // The backend fell back to the example replays because it couldn't find
        // the user's replay folder. Suppress the empty-library auto-open of the
        // modal and show a dismissable notice instead.
        emptyDbAutoOpenRef.current = true;
        setSampleNotice(t('library.message.sampleNotice'));
      }
      return nextReplayDir;
    } catch (err) {
      setLibraryMessage(err.message || t('library.message.loadSettingsFailed'));
      return '';
    } finally {
      setLibrarySettingsLoading(false);
    }
  };

  const persistReplayDir = async (replayDir = replayDirInput) => {
    const trimmed = String(replayDir || '').trim();
    if (!trimmed) {
      throw new Error(t('library.message.folderRequired'));
    }

    setLibrarySettingsSaving(true);
    try {
      const data = await api.updateLibrarySettings({ replay_dir: trimmed });
      const nextReplayDir = String(data?.replay_dir || trimmed);
      setReplayDirInput(nextReplayDir);
      setSavedReplayDir(nextReplayDir);
      setIsSampleSet(Boolean(data?.is_sample_set));
      setDetectedReplayDir(String(data?.detected_replay_dir || ''));
      return nextReplayDir;
    } finally {
      setLibrarySettingsSaving(false);
    }
  };

  const handleLoadSampleSet = async () => {
    const confirmed = window.confirm(t('library.message.confirmLoadSample'));
    if (!confirmed) {
      return;
    }
    setLibraryMessage('');
    setSampleSetLoading(true);
    try {
      await api.loadSampleSet();
      await loadLibrarySettings();
      setLibraryMessage(t('library.switchedToExamples'));
    } catch (err) {
      setLibraryMessage(err.message || t('library.message.loadSampleFailed'));
    } finally {
      setSampleSetLoading(false);
    }
  };

  const handleUseDetectedFolder = async () => {
    if (!detectedReplayDir) {
      return;
    }
    setLibraryMessage('');
    try {
      setReplayDirInput(detectedReplayDir);
      await persistReplayDir(detectedReplayDir);
      await loadLibrarySettings();
      setLibraryMessage(t('library.folderSaved'));
    } catch (err) {
      setLibraryMessage(err.message || t('library.message.switchFolderFailed'));
    }
  };

  openMainGameRef.current = openMainGame;
  openMainPlayerRef.current = openMainPlayer;

  useEffect(() => {
    setLoading(false);
    loadGlobalReplayFilterConfig().catch((err) => {
      console.error('Failed to load global replay filter config:', err);
    });
    loadScrepColors();
    // Resolve library settings (incl. the one-shot sample-auto-loaded signal)
    // before the health check so it can decide whether to auto-open the modal.
    loadLibrarySettings().finally(() => checkHealthStatus());
    // eslint-disable-next-line react-hooks/exhaustive-deps -- mount-only.
  }, []);

  useEffect(() => {
    if (initialMainRoute.view === 'game' && initialMainRoute.replayId != null) {
      void openMainGame(initialMainRoute.replayId, { initialGameTab: initialMainRoute.gameTab, initialBuildOrder: initialMainRoute.buildOrder, initialTiming: initialMainRoute.timing, initialTimingShow: initialMainRoute.timingShow, initialTimingPhase: initialMainRoute.timingPhase });
    } else if (initialMainRoute.view === 'player' && initialMainRoute.playerKey) {
      void openMainPlayer(initialMainRoute.playerKey, {
        initialPlayerTab: initialMainRoute.playerTab,
        initialPlayerSubtab: initialMainRoute.playerSubtab,
      });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- one-time hydration from initial URL.
  }, []);

  useEffect(() => {
    if (!currentVersion || currentVersion === 'dev') return undefined;
    let cancelled = false;
    (async () => {
      try {
        // The binary performs the GitHub check and verification; the UI only
        // renders the result and offers a one-click, verified self-update.
        const status = await api.getUpdateStatus();
        if (cancelled || !status) return;
        setUpdateStatus(status);
        if (status.latest_version) setLatestVersion(String(status.latest_version));
        if (status.latest_release_url) setLatestVersionUrl(String(status.latest_release_url));
      } catch (_err) {
        // Silently ignore — offline, rate-limited, etc. Notice just stays hidden.
      }
    })();
    return () => { cancelled = true; };
  }, [currentVersion]);

  // Poll Battle.net bridge connection status. The backend caches the result
  // from its own 30-second probe loop, so this read is cheap.
  const bnetReconnectingRef = useRef(false);
  useEffect(() => {
    if (stopped) return undefined;
    let cancelled = false;
    const poll = async () => {
      try {
        const status = await api.getBnetStatus();
        if (cancelled) return;
        if (bnetReconnectingRef.current) {
          if (status.disabled || status.state === 'not_running') return;
          bnetReconnectingRef.current = false;
        }
        setBnetStatus(status);
      } catch (_err) {
        // Silently ignore — server may be shutting down.
      }
    };
    poll();
    const id = setInterval(poll, 10000);
    return () => { cancelled = true; clearInterval(id); };
  }, [stopped]);

  const bnetState = bnetStatus?.state || 'not_running';
  const bnetDisabled = Boolean(bnetStatus?.disabled);
  const bnetLive = !bnetDisabled && bnetState === 'connected';
  useEffect(() => {
    if (bnetLive) refreshFeaturedPlayerBnetRef.current?.();
  }, [bnetLive]);
  const sbPresent = bnetStatus?.shieldbattery || null;
  // The top bar shows one SC:R pill, for the server played on last: ShieldBattery while a game there is fresh,
  // Battle.net while it is connected, otherwise whichever has the latest game. A user who only plays on
  // ShieldBattery never sees the Battle.net pill.
  const sbIsLatest = Boolean(sbPresent) && (
    Number(bnetStatus?.bnet_games ?? 1) === 0
    || sbPresent.recent
    || (!bnetLive && Date.parse(sbPresent.last_game_at || 0) >= Date.parse(bnetStatus?.bnet_last_game_at || 0))
  );
  const sbStatus = sbIsLatest ? sbPresent : null;
  const showBnetPill = !sbIsLatest;
  const bnetRequestsToday = bnetStatus?.requests_today ?? 0;
  const bnetCooldownUntil = bnetStatus?.cooldown_until ? new Date(bnetStatus.cooldown_until) : null;
  const bnetCoolingDown = Boolean(bnetCooldownUntil) && bnetCooldownUntil > new Date();

  const [featureFlags, setFeatureFlags] = useState({});
  const [featureFlagsSaving, setFeatureFlagsSaving] = useState(false);
  const [featureFlagsMessage, setFeatureFlagsMessage] = useState('');
  const [featureFlagsMessageIsError, setFeatureFlagsMessageIsError] = useState(false);
  const [gamingSession, setGamingSession] = useState(null);
  const gamingSessionRef = useRef(null);
  const [gamingSessionLoading, setGamingSessionLoading] = useState(false);
  const [gamingSessionError, setGamingSessionError] = useState('');

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await api.getFeatureFlags();
        if (!cancelled) setFeatureFlags(res?.feature_flags || {});
      } catch {
        // Flags default off; a failed load simply leaves the previews hidden.
      }
    })();
    return () => { cancelled = true; };
  }, []);

  const handleFeatureFlagToggle = async (key, enabled) => {
    try {
      setFeatureFlagsSaving(true);
      setFeatureFlagsMessage('');
      setFeatureFlagsMessageIsError(false);
      const res = await api.setFeatureFlag(key, enabled);
      setFeatureFlags(res?.feature_flags || {});
    } catch (err) {
      setFeatureFlagsMessage(err.message || t('settings.errors.saveFlag'));
      setFeatureFlagsMessageIsError(true);
    } finally {
      setFeatureFlagsSaving(false);
    }
  };

  // The session is refetched whenever the flag turns on and whenever the user
  // opens the view, so a game finishing mid-visit shows up on the next look.
  // A silent call (background library events) keeps the panel mounted, keeps
  // unchanged game rows' identity, flashes the changed ones, and swallows
  // errors — the same treatment as the games list.
  const loadGamingSession = useCallback(async ({ silent = false } = {}) => {
    try {
      if (!silent) {
        setGamingSessionLoading(true);
        setGamingSessionError('');
      }
      const res = await api.getGamingSession();
      const prev = gamingSessionRef.current;
      if (silent && prev && res) {
        const { rows, changedIds, identical } = mergeReplayRows(prev.games || [], res.games || []);
        if (identical && JSON.stringify({ ...prev, games: [] }) === JSON.stringify({ ...res, games: [] })) {
          return;
        }
        setGamingSession({ ...res, games: rows });
        markGameRowsUpdated(changedIds);
        return;
      }
      setGamingSession(res);
    } catch (err) {
      if (!silent) setGamingSessionError(err.message || t('session.message.loadFailed'));
    } finally {
      if (!silent) setGamingSessionLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadGamingSession();
  }, [loadGamingSession]);

  // Every player currently on screen that has no flag yet. The poll below asks
  // only about these, and only while the bridge could still produce an answer.
  const missingCountryCodeKeys = useMemo(() => {
    const keys = new Set();
    const consider = (player) => {
      const key = String(player?.player_key || '').trim().toLowerCase();
      if (!key || player?.country_code || isShieldBatteryKey(key)) return;
      keys.add(key);
    };
    (mainPlayers || []).forEach(consider);
    (mainGames || []).forEach((game) => (game?.players || []).forEach(consider));
    (mainGame?.players || []).forEach(consider);
    if (mainPlayer) consider(mainPlayer);
    return [...keys].sort();
  }, [mainPlayers, mainGames, mainGame, mainPlayer]);

  const countryCodeOverrides = useCountryFlagBackfill(
    missingCountryCodeKeys,
    !bnetDisabled && bnetState === 'connected',
  );
  const bnetTipSuffix = bnetDisabled ? ''
    : bnetCoolingDown
      ? t('bnet.tip.requestsPaused', { used: bnetRequestsToday, time: bnetCooldownUntil.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) })
      : t('bnet.tip.requests', { used: bnetRequestsToday });

  const sbCooldownUntil = sbStatus?.cooldown_until ? new Date(sbStatus.cooldown_until) : null;
  const sbTipSuffix = sbCooldownUntil && sbCooldownUntil > new Date()
    ? t('bnet.tip.requestsPaused', { used: sbStatus.requests_today ?? 0, time: sbCooldownUntil.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) })
    : t('bnet.tip.requests', { used: sbStatus?.requests_today ?? 0 });

  const handleBnetToggle = useCallback(async () => {
    const newDisabled = !bnetDisabled;
    if (newDisabled) {
      setBnetStatus({ state: 'not_running', addr: '', disabled: true });
    } else {
      bnetReconnectingRef.current = true;
      setBnetStatus({ state: 'reconnecting', addr: '', disabled: false });
    }
    try {
      await api.setBnetDisabled(newDisabled);
    } catch (err) {
      console.error('Failed to toggle Battle.net bridge:', err);
      bnetReconnectingRef.current = false;
    }
  }, [bnetDisabled]);

  const updateAvailable = Boolean(updateStatus?.update_available);
  const selfUpdateSupported = Boolean(updateStatus?.self_update_supported);
  const updateLatest = String(updateStatus?.latest_version || latestVersion || '');
  const updateReleaseUrl = String(updateStatus?.latest_release_url || latestVersionUrl || 'https://github.com/marianogappa/screpdb/releases/latest');
  // A failed update (often antivirus or a firewall blocking the app's download)
  // falls back to a browser download. On Windows, opening that download
  // replaces the installed copy; elsewhere the release page explains each asset.
  const updateFailed = Boolean(updateError) || Boolean(updateStatus?.update_failed);
  const updateDownloadUrl = updateStatus?.os === 'windows' && updateStatus?.download_url
    ? String(updateStatus.download_url)
    : updateReleaseUrl;
  // When the app can't swap its own binary, surface the exact upgrade command to
  // run: the package manager for scoop/brew installs, or a re-run of the install
  // script when the install dir is read-only on macOS/Linux (empty otherwise).
  const updateManagerCommand = (() => {
    const reason = updateStatus?.reason || '';
    const manager = updateStatus?.package_manager || '';
    const os = updateStatus?.os || '';
    if (reason === 'managed') {
      if (manager === 'scoop') return 'scoop update screpdb';
      if (manager === 'homebrew') return 'brew update && brew upgrade screpdb';
      return '';
    }
    if (reason === 'not-writable' && os !== 'windows') {
      return 'curl -fsSL https://raw.githubusercontent.com/marianogappa/screpdb/main/install.sh | sh';
    }
    return '';
  })();
  const updateManualReason = (() => {
    const reason = updateStatus?.reason || '';
    if (reason === 'managed') return t('update.viaPackageManager', { manager: updateStatus?.package_manager || '' });
    if (reason === 'not-writable') return t('update.notWritable');
    if (reason === 'unsupported-platform') return t('update.unsupportedPlatform');
    return '';
  })();

  const handleApplyUpdate = async () => {
    if (updateApplying || updateApplied) return;
    setUpdateError('');
    setUpdateApplying(true);
    try {
      const res = await api.applyUpdate();
      if (res?.success) {
        setUpdateApplied(true);
      } else {
        throw new Error(res?.error || t('update.failed'));
      }
    } catch (err) {
      setUpdateError(String(err?.message || err));
    } finally {
      setUpdateApplying(false);
    }
  };

  const updateState = updateApplied ? 'applied' : updateApplying ? 'applying' : updateFailed ? 'failed' : 'available';
  const update = updateAvailable || updateStatus?.update_failed ? {
    state: updateState,
    from: currentVersion,
    to: updateLatest,
    canApply: selfUpdateSupported,
    command: updateManagerCommand,
    manualReason: updateManualReason,
    downloadUrl: updateDownloadUrl,
    releaseUrl: updateReleaseUrl,
    onApply: handleApplyUpdate,
  } : null;
  const updateDismissed = dismissedUpdate === updateLatest;

  const handleQuit = () => {
    if (stopped) return;
    if (!window.confirm(t('quit.confirm'))) return;
    // The server dies ~500ms after acknowledging, so the request may resolve or
    // error as the socket drops — either way it's on its way down. Show the
    // stopped screen regardless.
    api.quit().catch(() => {}).finally(() => setStopped(true));
  };

  const buildOrderHref = (key) => mainRouteHref(buildMainRouteSearch({
    activeView: 'game',
    selectedReplayId,
    mainGameTab: 'build-orders',
    mainGameBuildOrder: key,
  }));

  const openBuildOrder = (key) => {
    setMainGameBuildOrder(key);
    setMainGameTab('build-orders');
  };

  const buildOrderLinkFor = (player, pattern) => {
    const bo = (mainGame?.build_orders || []).find((b) => b.player_id === player.player_id && b.feature_key === pattern?.event_type);
    if (!bo) return undefined;
    const key = buildOrderKey(bo);
    return { href: buildOrderHref(key), onOpen: () => openBuildOrder(key), tab: 'build-orders' };
  };

  useEffect(() => {
    if (mainGameTab !== 'build-orders' || !mainGameBuildOrder || !mainGame) return undefined;
    // Charts size themselves after mount, so the section's final position is only known a moment later.
    const timer = window.setTimeout(() => {
      document.getElementById(buildOrderDomId(mainGameBuildOrder))?.scrollIntoView({ block: 'start' });
    }, 150);
    return () => window.clearTimeout(timer);
  }, [mainGameTab, mainGameBuildOrder, mainGame?.replay_id]);

  useEffect(() => {
    if (suppressUrlSyncRef.current) return;
    const next = buildMainRouteSearch({
      activeView,
      selectedReplayId,
      selectedPlayerKey,
      mainGameTab,
      mainGameBuildOrder,
      mainTimingView: mainTimingCategory,
      mainTimingShow,
      mainTimingPhase,
      mainPlayersTab,
      mainPlayerTab,
      mainPlayerSubtab,
    });
    if (typeof window !== 'undefined' && mainRouteSnapshotEqual(window.location.search, next && next.length ? `?${next}` : '')) {
      return;
    }
    if (typeof window === 'undefined') return;
    window.history.pushState({ __spa: 1 }, '', mainRouteHref(next));
  }, [activeView, selectedReplayId, selectedPlayerKey, mainGameTab, mainGameBuildOrder, mainTimingCategory, mainTimingShow, mainTimingPhase, mainPlayersTab, mainPlayerTab, mainPlayerSubtab]);

  useEffect(() => {
    const onPopState = () => {
      suppressUrlSyncRef.current = true;
      const r = parseMainRouteSearch(window.location.search);
      setActiveView(r.view);
      setSelectedReplayId(r.replayId);
      setSelectedPlayerKey(r.playerKey || '');
      setMainGameTab(r.gameTab);
      setMainGameBuildOrder(r.buildOrder);
      setMainTimingCategory(r.timing || 'all');
      setMainTimingShow(r.timingShow);
      setMainTimingPhase(r.timingPhase);
      setMainPlayersTab(r.playersTab);
      setMainPlayerTab(r.playerTab);
      setMainPlayerSubtab(r.playerSubtab || '');
      const finish = () => {
        suppressUrlSyncRef.current = false;
      };
      if (r.view === 'game' && r.replayId != null) {
        const p = openMainGameRef.current?.(r.replayId, { initialGameTab: r.gameTab, initialBuildOrder: r.buildOrder, initialTiming: r.timing, initialTimingShow: r.timingShow, initialTimingPhase: r.timingPhase });
        if (p && typeof p.finally === 'function') {
          p.finally(finish);
        } else {
          finish();
        }
      } else if (r.view === 'player' && r.playerKey) {
        const p = openMainPlayerRef.current?.(r.playerKey, {
          initialPlayerTab: r.playerTab,
          initialPlayerSubtab: r.playerSubtab,
        });
        if (p && typeof p.finally === 'function') {
          p.finally(finish);
        } else {
          finish();
        }
      } else {
        finish();
      }
    };
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, []);

  useEffect(() => {
    if (activeView !== 'player' || !selectedPlayerKey) return;
    if (mainPlayerTab !== 'summary') return;
    if (isFeaturedPlayerKey(selectedPlayerKey)) return;
    if (!mainPlayerLastGames && !mainPlayerLastGamesLoading && !mainPlayerLastGamesError) {
      loadMainPlayerLastGames(selectedPlayerKey);
    }
  }, [activeView, selectedPlayerKey, mainPlayerTab, mainPlayerLastGames, mainPlayerLastGamesLoading, mainPlayerLastGamesError]);

  useEffect(() => {
    if (activeView !== 'game' || !selectedReplayId) return;
    if (mainGameTab !== 'hotkeys') return;
    if (!mainGameHotkeys && !mainGameHotkeysLoading && !mainGameHotkeysError) {
      loadMainGameHotkeys(selectedReplayId);
    }
  }, [activeView, selectedReplayId, mainGameTab, mainGameHotkeys, mainGameHotkeysLoading, mainGameHotkeysError]);

  useEffect(() => {
    if (activeView !== 'player' || !selectedPlayerKey) return;
    if (!mainPlayerHotkeySig && !mainPlayerHotkeySigLoading && !mainPlayerHotkeySigError) {
      loadMainPlayerHotkeySignature(selectedPlayerKey);
    }
  }, [activeView, selectedPlayerKey, mainPlayerHotkeySig, mainPlayerHotkeySigLoading, mainPlayerHotkeySigError]);

  // The Hotkeys tab only exists for a player with hotkey cards; landing on it without any goes to Summary.
  const mainPlayerHasHotkeys = (mainPlayerHotkeySig?.cards || []).some((card) => card.keys?.length);
  const chartFocus = useChartFocus(selectedReplayId);
  const timingFocus = chartFocus?.tab === 'timings' ? chartFocus : null;
  useEffect(() => {
    if (timingFocus) setMainTimingCategory(timingFocus.target);
  }, [timingFocus?.target, selectedReplayId, mainGame?.replay_id]);
  const mainPlayerInsights = Array.isArray(mainPlayer?.insights) ? mainPlayer.insights : [];
  const mainPlayerHasInsights = mainPlayerInsights.length > 0;
  useEffect(() => {
    if (mainPlayerTab === 'hotkeys' && mainPlayerHotkeySig && !mainPlayerHasHotkeys) setMainPlayerTab('summary');
  }, [mainPlayerTab, mainPlayerHotkeySig, mainPlayerHasHotkeys]);

  useEffect(() => {
    if (activeView !== 'player' || !selectedPlayerKey) return;
    if (mainPlayerTab !== 'chat-summary') return;
    if (isFeaturedPlayerKey(selectedPlayerKey)) return;
    if (!mainPlayerChatSummary && !mainPlayerChatSummaryLoading && !mainPlayerChatSummaryError) {
      loadMainPlayerChatSummary(selectedPlayerKey);
    }
  }, [activeView, selectedPlayerKey, mainPlayerTab, mainPlayerChatSummary, mainPlayerChatSummaryLoading, mainPlayerChatSummaryError]);

  // Derive known aliases from the server-side local_player_key field on each
  // toon, which is cheaper than one API call per toon.
  useEffect(() => {
    const toons = mainPlayer?.bnet_profile?.toons || [];
    const found = {};
    for (const toon of toons) {
      if (toon.local_player_key) {
        found[toon.local_player_key] = true;
      }
    }
    setMainPlayerKnownAliases(found);
  }, [mainPlayer?.bnet_profile]);

  useEffect(() => {
    loadMainGames({ page: mainGamesPage, filters: mainGamesFilters });
  }, [mainGamesPage, mainGamesFilters]);

  useEffect(() => {
    loadMainPlayers({
      page: mainPlayersPage,
      filters: mainPlayersFilters,
      sortBy: mainPlayersSortBy,
      sortDir: mainPlayersSortDir,
    });
  }, [mainPlayersPage, mainPlayersFilters, mainPlayersSortBy, mainPlayersSortDir]);

  useEffect(() => {
    if (activeView !== 'players' || mainPlayersTab !== 'skill') return;
    if (!mainPlayersSkill && !mainPlayersSkillLoading && !mainPlayersSkillError) {
      loadMainPlayersSkill();
    }
  }, [activeView, mainPlayersTab, mainPlayersSkill, mainPlayersSkillLoading, mainPlayersSkillError]);

  useEffect(() => {
    let unmounted = false;
    let reconnectTimer = null;
    let reconnectAttempt = 0;
    let socket = null;
    let lastStatus = '';
    let connectedBefore = false;

    // A tab left in the background gets its timers throttled and its socket
    // closed, so it can miss every change while it sleeps. Whatever arrives
    // after a gap is not enough: the page reloads what it is showing.
    const refreshAfterGap = () => {
      void refreshGamesListRef.current?.();
      if (activeViewRef.current === 'players') void refreshPlayersListRef.current?.();
      void loadGamingSessionRef.current?.({ silent: true });
      void checkHealthStatus();
    };

    const applyStatus = (status) => {
      const next = String(status || 'idle');
      setLibraryStatus(next);
      // A read (initial or after a folder change) just finished: everything on
      // screen was computed from a partial corpus, so refresh broadly once. A
      // first snapshot that is already `watching` is skipped because the mount
      // effects are loading those views right now anyway.
      if (next === 'watching' && lastStatus && lastStatus !== 'watching') {
        void refreshAfterLibraryLoadRef.current?.();
        void loadGamingSessionRef.current?.();
      }
      lastStatus = next;
    };

    const connect = () => {
      if (unmounted) return;
      if (reconnectTimer) {
        window.clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      socket = api.createLibraryEventsSocket();
      librarySocketRef.current = socket;

      socket.onopen = () => {
        reconnectAttempt = 0;
        if (connectedBefore) refreshAfterGap();
        connectedBefore = true;
      };

      socket.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
          if (message.type === 'snapshot') {
            if (message.engine) setEngineCoverage(message.engine);
            if (message.progress) setLibraryProgress(message.progress);
            if (message.error) setLibraryMessage(message.error);
            applyStatus(message.status);
            return;
          }

          if (message.type === 'progress') {
            if (message.progress) setLibraryProgress(message.progress);
            if (message.status) setLibraryStatus(String(message.status));
            return;
          }

          if (message.type === 'status') {
            if (message.error) setLibraryMessage(message.error);
            applyStatus(message.status);
            return;
          }

          if (message.type === 'engine') {
            if (message.engine) setEngineCoverage(message.engine);
            const upgraded = message.engine?.upgraded || [];
            void applyEngineUpgradesRef.current?.(upgraded);
            // The session's Skill is computed from engine data, which lands after the session first loads.
            const session = gamingSessionRef.current;
            if (session?.has_session && upgraded.length > 0
              && ((!session.stats?.skill && activeViewRef.current === 'session') || upgraded.some((id) => session.games?.some((g) => g.replay_id === id)))) {
              void loadGamingSessionRef.current?.({ silent: true });
            }
            return;
          }

          if (message.type === 'corpus') {
            void refreshGamesListRef.current?.();
            if (activeViewRef.current === 'players') void refreshPlayersListRef.current?.();
            void loadGamingSessionRef.current?.({ silent: true });
            return;
          }

          // A Battle.net answer landed. The session is reloaded silently, which
          // keeps the panel mounted and swaps only the rows that changed, so a
          // sweep fills the liveness rows in one by one as the answers arrive
          // instead of the page showing a stale picture until something else
          // happens to refetch it.
          if (message.type === 'observation') {
            void loadGamingSessionRef.current?.({ silent: true });
            refreshFeaturedPlayerBnetRef.current?.();
          }
        } catch (err) {
          console.error('Failed to parse library events message:', err);
        }
      };

      socket.onerror = () => {
      };

      socket.onclose = () => {
        if (librarySocketRef.current === socket) {
          librarySocketRef.current = null;
        }
        if (unmounted) return;
        // Reconnect with backoff: 2s, 5s, 10s, then 30s thereafter.
        const delays = [2000, 5000, 10000, 30000];
        const delay = delays[Math.min(reconnectAttempt, delays.length - 1)];
        reconnectAttempt += 1;
        reconnectTimer = window.setTimeout(connect, delay);
      };
    };

    connect();

    // Waking up must not wait out a backoff that grew while the tab slept.
    const onWake = () => {
      if (unmounted || document.visibilityState !== 'visible') return;
      const state = socket?.readyState;
      if (state === WebSocket.OPEN) {
        refreshAfterGap();
        return;
      }
      if (state !== WebSocket.CONNECTING) {
        reconnectAttempt = 0;
        connect();
      }
    };
    document.addEventListener('visibilitychange', onWake);
    window.addEventListener('online', onWake);

    return () => {
      unmounted = true;
      document.removeEventListener('visibilitychange', onWake);
      window.removeEventListener('online', onWake);
      if (reconnectTimer) {
        window.clearTimeout(reconnectTimer);
        reconnectTimer = null;
      }
      if (librarySocketRef.current === socket) {
        librarySocketRef.current = null;
      }
      if (socket) {
        socket.close();
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- mount-once: WS lives for the whole app session, independent of modal visibility.
  }, []);

  useEffect(() => {
    if (!showGlobalReplayFilter) return undefined;
    setLibraryMessage('');
    void loadLibrarySettings();
    return undefined;
    // eslint-disable-next-line react-hooks/exhaustive-deps -- only refresh settings + clear message when the modal opens.
  }, [showGlobalReplayFilter]);

  useEffect(() => () => {
    if (mainGameSeeNoticeTimerRef.current) {
      window.clearTimeout(mainGameSeeNoticeTimerRef.current);
    }
  }, []);

  const checkHealthStatus = async () => {
    try {
      const data = await api.getHealth();
      const totalReplays = Number(data?.total_replays || 0);
      setReplayCount(totalReplays);
      if (data?.version) {
        setCurrentVersion(String(data.version));
      }
      if (data?.commit) {
        setCurrentCommit(String(data.commit));
      }
      const library = data?.library || null;
      if (library?.status) {
        setLibraryStatus(String(library.status));
        setLibraryProgress((current) => current || {
          generation: library.generation,
          version: library.version,
          phase: library.phase,
          total: library.total,
          loaded: library.loaded,
          failed: library.failed,
          skipped: library.skipped,
          replay_dir: library.replay_dir,
        });
      }
      if (totalReplays === 0 && !isLibraryLoading(library?.status) && !emptyDbAutoOpenRef.current) {
        emptyDbAutoOpenRef.current = true;
        setSettingsInitialTab('folder');
        setShowGlobalReplayFilter(true);
      }
      return data;
    } catch (err) {
      console.error('Failed to check health status:', err);
      return null;
    }
  };

  const handleSaveReplayDir = async () => {
    setLibraryMessage('');
    try {
      await persistReplayDir(replayDirInput);
      await loadLibrarySettings();
      setLibraryMessage(t('library.folderSaved'));
    } catch (err) {
      setLibraryMessage(err.message || t('library.message.saveFolderFailed'));
    }
  };

  const refreshDataAfterGlobalReplayFilterSave = async () => {
    await Promise.all([
      loadMainGames({ page: mainGamesPage, filters: mainGamesFilters }),
      loadMainPlayers({
        page: mainPlayersPage,
        filters: mainPlayersFilters,
        sortBy: mainPlayersSortBy,
        sortDir: mainPlayersSortDir,
      }),
      checkHealthStatus(),
    ]);

    if (activeView === 'game' && selectedReplayId) {
      try {
        await openMainGame(selectedReplayId);
      } catch (err) {
        console.error('Failed to reload main game after global filter save:', err);
      }
    }
    if (activeView === 'player' && selectedPlayerKey) {
      try {
        await openMainPlayer(selectedPlayerKey);
      } catch (err) {
        console.error('Failed to reload main player after global filter save:', err);
      }
    }
    if (mainPlayersSkill) {
      loadMainPlayersSkill();
    }
  };

  // A built-in pro page asks Battle.net for its accounts' newest games when it
  // opens; the answer lands later, so the Battle.net section is swapped in
  // place when it does, without remounting the page.
  const refreshFeaturedPlayerBnet = () => {
    const key = selectedPlayerKeyRef.current;
    if (activeViewRef.current !== 'player' || !isFeaturedPlayerKey(key)) return;
    api.getPlayer(key).then((data) => {
      setMainPlayer((prev) => (prev && data && prev.player_key === data.player_key
        ? {
          ...prev,
          bnet_profile: data.bnet_profile,
          bnet_games: data.bnet_games,
          bnet_refreshing: data.bnet_refreshing,
          sb_profile: data.sb_profile,
          sb_refreshing: data.sb_refreshing,
          country_code: data.country_code || prev.country_code,
        }
        : prev));
    }).catch(() => {});
  };

  // Lightweight list-only refreshes used by the library events path. No
  // active-view re-fetch, no histogram reloads: just the lists that newly
  // loaded replays affect.
  const refreshGameListOnly = async () => {
    try {
      await loadMainGames({ page: mainGamesPage, filters: mainGamesFilters, silent: true });
    } catch (err) {
      console.error('Failed to refresh game list after library update:', err);
    }
  };
  const refreshPlayersListOnly = async () => {
    try {
      await loadMainPlayers({
        page: mainPlayersPage,
        filters: mainPlayersFilters,
        sortBy: mainPlayersSortBy,
        sortDir: mainPlayersSortDir,
      });
    } catch (err) {
      console.error('Failed to refresh players list after library update:', err);
    }
  };

  // Keep the latest-ref pattern wiring up to date. Assigning during render
  // (rather than in an effect) is the standard React pattern and is safe
  // because we only *read* these refs from event/timer callbacks, never
  // during the render itself.
  refreshAfterLibraryLoadRef.current = refreshDataAfterGlobalReplayFilterSave;
  refreshGamesListRef.current = refreshGameListOnly;
  refreshPlayersListRef.current = refreshPlayersListOnly;
  loadGamingSessionRef.current = loadGamingSession;
  activeViewRef.current = activeView;
  selectedPlayerKeyRef.current = selectedPlayerKey;
  refreshFeaturedPlayerBnetRef.current = refreshFeaturedPlayerBnet;
  mainGamesFiltersRef.current = mainGamesFilters;
  mainGamesPageRef.current = mainGamesPage;
  mainGamesRef.current = mainGames;
  mainGameRef.current = mainGame;
  applyEngineUpgradesRef.current = applyEngineUpgrades;

  // Aggregates recompute at every tenth of engine coverage, not on every batch, so a page that
  // stays open during a cold start redraws ten times rather than once every few seconds.
  const engineCoverageStep = engineCoverage?.total
    ? Math.floor((10 * (Number(engineCoverage.games) || 0)) / Number(engineCoverage.total))
    : 0;
  const lastEngineCoverageStepRef = useRef(engineCoverageStep);
  useEffect(() => {
    if (lastEngineCoverageStepRef.current === engineCoverageStep) return;
    lastEngineCoverageStepRef.current = engineCoverageStep;
    if (mainPlayersSkill) loadMainPlayersSkill();
    if (activeView === 'players' && mainPlayers.length) {
      api.listPlayers({
        limit: MAIN_PLAYERS_PAGE_SIZE,
        offset: (Math.max(1, Number(mainPlayersPage) || 1) - 1) * MAIN_PLAYERS_PAGE_SIZE,
        sortBy: mainPlayersSortBy,
        sortDir: mainPlayersSortDir,
        filters: mainPlayersFilters,
      }).then((data) => {
        const skillByKey = new Map((data?.items || []).map((p) => [p.player_key, p.skill]));
        setMainPlayers((prev) => prev.map((p) => (skillByKey.has(p.player_key) ? { ...p, skill: skillByKey.get(p.player_key) } : p)));
      }).catch(() => {});
    }
    if (activeView !== 'player' || !selectedPlayerKey || isFeaturedPlayerKey(selectedPlayerKey)) return;
    const key = selectedPlayerKey;
    api.getPlayer(key).then((data) => {
      if (!data?.engine) return;
      setMainPlayer((prev) => (prev && prev.player_key === data.player_key ? { ...prev, engine: data.engine, skill: data.skill } : prev));
    }).catch(() => {});
  }, [engineCoverageStep]);
  gamingSessionRef.current = gamingSession;

  // Corpus completeness for partial-load states. The `corpus` block on the
  // most recent response wins when it describes the same generation the
  // websocket is reporting; otherwise (a folder change bumped the generation,
  // or no response has arrived yet) the websocket status decides.
  const libraryLoading = (() => {
    const wsGeneration = Number(libraryProgress?.generation);
    const responseGeneration = Number(responseCorpus?.generation);
    const sameGeneration = !Number.isFinite(wsGeneration) || !Number.isFinite(responseGeneration) || responseGeneration >= wsGeneration;
    if (responseCorpus && sameGeneration && typeof responseCorpus.complete === 'boolean') {
      return !responseCorpus.complete;
    }
    return isLibraryLoading(libraryStatus);
  })();
  const libraryLoadingCopy = libraryLoading ? stillLoadingCopyWith(t) : '';
  const mainPlayersShowSkill = engineEnabled && mainPlayers.some((p) => p.skill);
  const engineProgressNote = (
    <EngineProgressNote
      coverage={engineCoverage}
      allCores={Boolean(featureFlags?.engine_pass_all_cores)}
      onSpeedUp={() => openSettings('spicy')}
    />
  );
  const libraryWasLoadingRef = useRef(libraryLoading);
  useEffect(() => {
    const finished = libraryWasLoadingRef.current && !libraryLoading;
    libraryWasLoadingRef.current = libraryLoading;
    if (finished && mainPlayersSkill) loadMainPlayersSkill();
    if (finished && activeView === 'player' && selectedPlayerKey) loadMainPlayerHotkeySignature(selectedPlayerKey);
  }, [libraryLoading]);

  const openSettings = (tab) => {
    setGlobalReplayFilterError('');
    loadGlobalReplayFilterConfig().catch((err) => {
      console.error('Failed to refresh global replay filter config:', err);
    });
    setSettingsInitialTab(tab);
    setShowGlobalReplayFilter(true);
  };

  const handleSaveGlobalReplayFilter = async (nextConfig) => {
    try {
      setGlobalReplayFilterSaving(true);
      setGlobalReplayFilterError('');
      const saved = await api.updateGlobalReplayFilter(nextConfig);
      setGlobalReplayFilterConfig(saved);
      // The panel saves on every change now, so it must stay open. Closing it
      // here used to be the Save button's "done" signal.
      await refreshDataAfterGlobalReplayFilterSave();
    } catch (err) {
      setGlobalReplayFilterError(err.message || t('settings.errors.save'));
    } finally {
      setGlobalReplayFilterSaving(false);
    }
  };

  const toggleMainGameMultiFilter = (name, value) => {
    setMainGamesPage(1);
    setMainGamesFilters((prev) => ({
      ...prev,
      [name]: toggleFilterValue(prev[name] || [], value),
    }));
  };

  const clearMainGamesFilters = () => {
    setMainGamesPage(1);
    setMainGamesFilters({
      player: [],
      map: [],
      duration: [],
      featuring: [],
      matchup: [],
      mapKind: [],
      starred: [],
      name: '',
    });
  };

  const setMainPlayersSingleFilter = (name, nextValue) => {
    setMainPlayersPage(1);
    setMainPlayersFilters((prev) => ({
      ...prev,
      [name]: nextValue,
    }));
  };

  const toggleMainPlayersMultiFilter = (name, value) => {
    setMainPlayersPage(1);
    setMainPlayersFilters((prev) => ({
      ...prev,
      [name]: toggleFilterValue(prev[name] || [], value),
    }));
  };

  const clearMainPlayersFilters = () => {
    setMainPlayersPage(1);
    setMainPlayersFilters({
      name: '',
      onlyFivePlus: false,
      lastPlayed: [],
      races: [],
      apm: [],
      games: [],
    });
    setMainPlayersSortBy('games');
    setMainPlayersSortDir('desc');
  };

  const setMainPlayersSort = (sortBy) => {
    setMainPlayersPage(1);
    setMainPlayersSortBy((prevSortBy) => {
      if (prevSortBy === sortBy) {
        setMainPlayersSortDir((prevDir) => (prevDir === 'asc' ? 'desc' : 'asc'));
        return prevSortBy;
      }
      setMainPlayersSortDir(sortBy === 'games' || sortBy === 'last_played' ? 'desc' : 'asc');
      return sortBy;
    });
  };

  const navigateMainView = (nextView) => {
    setActiveView((currentView) => {
      if (currentView === nextView) return currentView;
      return nextView;
    });
  };

  // Player names render in the standard foreground. The rank palette that used
  // to tint them (15 categorical hues assigned to the most-played players)
  // encoded games-played — which the sorted Games column already shows — at the
  // cost of 16 competing hues per screen, two of them below WCAG AA. The
  // replay's own player colour is a different thing entirely and is kept: it is
  // shown as a swatch on the game-detail screens, where it keys a name to its
  // base on the map.
  const renderPlayerLabel = (name) => (
    <span><PlayerDisplayName name={name} /></span>
  );

  const renderPlayerLinkLabel = (name, playerKey) => {
    if (!playerKey) return <span><PlayerDisplayName name={name} /></span>;
    return (
      <button
        type="button"
        className="workflow-player-name-link"
        title={t('player.analyze')}
        onClick={(e) => { e.stopPropagation(); openMainPlayer(playerKey); }}
      >
        <PlayerDisplayName name={name} />
      </button>
    );
  };

  const renderPlayersMatchup = (label) => {
    const sides = String(label || '').split(' vs ');
    return sides.map((side, sideIndex) => {
      const names = String(side || '')
        .trim()
        .split(', ')
        .map((n) => n.trim())
        .filter(Boolean);
      return (
        <span key={`${side}-${sideIndex}`}>
          {names.map((name, idx) => (
            <span key={`${name}-${idx}`}>
              {renderPlayerLabel(name)}
              {idx < names.length - 1 ? ', ' : ''}
            </span>
          ))}
          {sideIndex < sides.length - 1 ? ' vs ' : ''}
        </span>
      );
    });
  };

  const renderWorkerIcon = (race) => {
    const url = getWorkerIconForRace(race);
    if (!url) return null;
    return <img src={url} alt={raceLabel(race)} title={raceLabel(race)} className="workflow-race-icon" />;
  };

  /** Report-page title. Deliberately NOT the games-list cell: a heading wants
   *  the match, not the metadata. Race icon and name only, teams joined by
   *  "vs", winner in weight. Colour, country, fingerprint and crown all live
   *  in the roster below, where there is room to align them. */
  const renderGameTitlePlayers = (game) => {
    const players = Array.isArray(game?.players) ? game.players : [];
    if (players.length === 0) {
      return renderPlayersMatchup(game?.players_label || '');
    }
    const winnerKnown = players.some((player) => player.team_won);
    const teams = playersHaveDistinctTeams(players)
      ? teamGroupsFromPlayers(players)
      : [players];

    return (
      <span className="workflow-game-title-players">
        {teams.map((team, teamIdx) => (
          <React.Fragment key={`title-team-${teamIdx}`}>
            {teamIdx > 0 ? <span className="workflow-game-title-vs">vs</span> : null}
            <span className="workflow-game-title-side">
              {team.map((player) => (
                <span
                  key={player.player_id}
                  className={`workflow-game-title-player${winnerKnown && player.team_won ? ' rd-won' : ''}`}
                >
                  {renderWorkerIcon(player.race)}
                  {(() => {
                    const shown = identityDisplay(rawName(player), player.primary_badge);
                    return (
                      <>
                        <PlayerDisplayName name={shown.name} />
                        <BotBadge isBot={player.is_bot} />
                        {player.primary_badge ? (
                          <IdentityBadge
                            badge={player.primary_badge}
                            secondaryBadge={player.secondary_badge}
                            variant="game-title"
                            parens
                            hideLabel={!shown.showProName}
                            originalName={shown.originalName}
                          />
                        ) : null}
                      </>
                    );
                  })()}
                </span>
              ))}
            </span>
          </React.Fragment>
        ))}
      </span>
    );
  };

  const renderMainGameListPlayers = (game, linkPlayerNames = true) => {
    const players = Array.isArray(game?.players) ? game.players : [];
    if (players.length === 0) {
      return renderPlayersMatchup(game?.players_label || '');
    }
    const renderName = (player) => (linkPlayerNames
      ? renderPlayerLinkLabel(player.name, player.player_key)
      : <span className="workflow-team-player-name"><PlayerDisplayName name={player.name} /></span>);
    const showFlags = linkPlayerNames || players.length < 8;
    const stackingMarker = game?.team_stacking ? (
      <span
        className="workflow-team-stacking-marker"
        data-tip={t('games.teamStackingTip')}
      >
        😈
      </span>
    ) : null;

    // The winning side reads as weight rather than a crown per name. Only mark
    // sides when the replay actually recorded a winner, otherwise every name
    // would be dimmed as a loser.
    // The roster answers "who beat whom", which is a fact about the match, so it
    // reads team_won for everyone. How an individual player personally fared is
    // the result glyph's job, in its own column. Mixing the two put a greyed-out
    // name in the middle of its own winning side.
    const winnerKnown = players.some((player) => player.team_won);
    const outcomeClass = (player) => (winnerKnown
      ? (player.team_won ? ' rd-won' : ' rd-lost')
      : '');

    // One layout for every player count. A 1v1 is two teams of one, so it goes
    // through exactly the same grid as a 4x2; nothing branches on size.
    const hasTeams = playersHaveDistinctTeams(players);
    const teams = hasTeams ? teamGroupsFromPlayers(players) : [players];
    const noTeamInfo = !hasTeams && players.length > 1;
    const warningText = game?.team_info_incomplete
      ? t('games.teamInfoIncomplete')
      : t('games.noTeamInfo');

    // Teams are distributed evenly over as many rows as the players need, and a
    // team is never split across a break: 4 teams of 2 give 2 teams per row,
    // 2 teams of 4 give one team per row.
    const rowCount = Math.max(1, Math.ceil(players.length / PLAYERS_PER_LIST_ROW));
    const teamsPerRow = Math.max(1, Math.ceil(teams.length / rowCount));

    // Chunk the teams into explicit rows rather than letting them wrap: a
    // wrap point depends on rendered width, so it lands wherever it fits
    // (3 teams then 1) instead of where the team shape says it should.
    const teamRows = [];
    for (let i = 0; i < teams.length; i += teamsPerRow) {
      teamRows.push(teams.slice(i, i + teamsPerRow));
    }

    return (
      <span
        className="workflow-team-matchup workflow-team-matchup--rows"
        style={{ gridTemplateColumns: `repeat(${teamsPerRow}, max-content max-content)` }}
      >
        {teamRows.map((row, rowIdx) => {
          const teamsBefore = rowIdx * teamsPerRow;
          return (
            <span className="workflow-team-row" key={`team-row-${rowIdx}`}>
              {row.map((team, idxInRow) => {
                const isLastTeamOverall = teamsBefore + idxInRow === teams.length - 1;
                return (
                  <React.Fragment key={`team-${teamsBefore + idxInRow}`}>
                    <span className="workflow-team-side">
                      {team.map((player) => (
                        <span
                          key={player.player_id}
                          className={`workflow-team-player-pill${outcomeClass(player)}`}
                        >
                          {renderWorkerIcon(player.race)}
                          {showFlags ? <CountryFlag code={player.country_code} playerKey={player.player_key} /> : null}
                          {(() => {
                            const shown = identityDisplay(player.name, player.primary_badge);
                            return (
                              <>
                                {renderName({ ...player, name: shown.name })}
                                <BotBadge isBot={player.is_bot} />
                                {player.primary_badge ? (
                                  <IdentityBadge
                                    badge={player.primary_badge}
                                    secondaryBadge={player.secondary_badge}
                                    variant="games-list"
                                    parens
                                    hideLabel={!shown.showProName}
                                    originalName={shown.originalName}
                                  />
                                ) : <FingerprintBadge match={player.fingerprint_match} compact />}
                              </>
                            );
                          })()}
                        </span>
                      ))}
                    </span>
                    <span className="workflow-team-vs">
                      {isLastTeamOverall || idxInRow === row.length - 1 ? '' : 'vs'}
                    </span>
                  </React.Fragment>
                );
              })}
              {rowIdx === teamRows.length - 1 && noTeamInfo ? (
                <span className="workflow-no-team-warning" data-tip={warningText}>⚠️</span>
              ) : null}
              {rowIdx === teamRows.length - 1 ? stackingMarker : null}
            </span>
          );
        })}
      </span>
    );
  };

  // Every games list renders through here, so a second list cannot drift from
  // the main one's columns, widths and row behaviour the way the session view
  // had (it was missing the data-table and --main classes, so it lost the
  // column widths, and it linked player names, which swallowed the row click).
  // Your own result in one glyph, for the session view. The crown is the app's
  // winning idiom everywhere else, so it is the one used here too; a drop is
  // neither a loss nor an unknown and keeps its own mark.
  const renderYourResultCell = (game) => {
    const you = (game.players || []).find((p) => String(p?.name ?? '').endsWith(YOU_MARKER));
    if (!you) return null;
    // --debug appends the reasoning to the tooltip. English only on purpose: it
    // is a diagnostic, not product copy.
    const withTrace = (label) => (you.outcome_trace?.length ? `${label}\n\n${you.outcome_trace.join('\n')}` : label);
    if (you.dropped || you.player_outcome === 'disconnected') {
      return <span title={withTrace(t('player.result.disconnected'))} aria-label={t('player.result.disconnected')}>{'\u{1F50C}'}</span>;
    }
    if (you.player_outcome === 'won') {
      return <span title={withTrace(t('player.result.win'))} aria-label={t('player.result.win')}>{'\u{1F451}'}</span>;
    }
    if (you.player_outcome === 'lost') {
      // You left; your side went on to take it. One situation, one glyph — far
      // clearer than a cross sitting beside your own winning roster.
      if (you.team_won) {
        return <span title={withTrace(t('player.result.leftSideWon'))} aria-label={t('player.result.leftSideWon')}>{'\u{1F3F3}\uFE0F'}</span>;
      }
      return <span title={withTrace(t('player.result.loss'))} aria-label={t('player.result.loss')}>{'\u274c'}</span>;
    }
    return <span title={withTrace(t('player.result.undetermined'))} aria-label={t('player.result.undetermined')}>{'\u2753'}</span>;
  };

  const renderGamesListTable = ({ games, tableRef = null, selectedId = null, showYourResult = false }) => {
    // When every game on screen is 2-player (1v1) the Players column is narrow
    // and the table leaves horizontal slack; bump type/icons up from the
    // compact 8-player defaults to use it.
    const allTwoPlayer = games.length > 0
      && games.every((game) => (Array.isArray(game?.players) ? game.players.length : 0) <= 2);
    return (
      <table
        ref={tableRef}
        className={`data-table workflow-table workflow-games-list-table workflow-games-list-table--main${allTwoPlayer ? ' workflow-games-list-table--roomy' : ''}`}
      >
        <thead>
          <tr>
            <th className="wgl-head-played">{t('games.table.played')}</th>
            {showYourResult ? <th className="wgl-head-result" aria-label="" /> : null}
            <th className="wgl-head-players">{t('games.table.players')}</th>
            <th className="wgl-head-map">{t('common.map')}</th>
            <th className="wgl-head-time">{t('common.time')}</th>
            <th className="wgl-head-featuring">{t('common.featuring')}</th>
          </tr>
        </thead>
        <tbody>
          {games.map((game) => (
            <tr
              key={game.replay_id}
              className={[
                selectedId === game.replay_id ? 'workflow-selected-row' : '',
                mainGamesUpdatedIds.has(game.replay_id) ? 'workflow-row-updated' : '',
              ].filter(Boolean).join(' ')}
              onClick={() => openMainGame(game.replay_id)}
            >
              <td className="workflow-games-list-played">{formatRelativeReplayDate(game.replay_date)}</td>
              {showYourResult ? <td className="workflow-games-list-result">{renderYourResultCell(game)}</td> : null}
              <td className="workflow-games-list-players">{renderMainGameListPlayers(game, false)}</td>
              <td className="workflow-games-list-map">{renderMapNameWithKind(game.map_name, game.map_kind)}</td>
              <td className="workflow-games-list-duration">
                <GameLength game={game} />
              </td>
              <td className="workflow-games-list-featuring">
                <FeaturingCell featuring={game.featuring} featuringKeys={game.featuring_keys} starred={Boolean(game.starred)} starNote={game.star_note || ''} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    );
  };


  const topicFilteredGameEvents = useMemo(() => {
    const allEvents = Array.isArray(mainGame?.game_events) ? mainGame.game_events : [];
    const isOpeners = (event) => normalizeEventType(event?.type) === 'bo_openers';
    const openers = allEvents.filter(isOpeners);
    const perPlayer = mainGame?.mode === 'engine'
      ? openers.flatMap((o) => splitOpeners(o, allEvents, Number(mainGame?.map_width_pixels) || 0, Number(mainGame?.map_height_pixels) || 0))
      : openers;
    const openersFirst = [...perPlayer, ...allEvents.filter((event) => !isOpeners(event))];
    const visibleEvents = openersFirst.filter((event) => {
      if (isStructuralGameEventType(event?.type)) {
        return false;
      }
      if (event?.key === false) {
        return false;
      }
      if (normalizeEventType(event?.type) === 'takeover') {
        return false;
      }
      // Scouts are intentionally not surfaced: a scout's timing is misleading
      // (instantaneous for Zerg overlords, late for P/T) and we can't tell if
      // it actually arrived. Dropped per issue #159 — the BO openers carry the
      // early-game signal instead.
      if (normalizeEventType(event?.type) === 'scout') {
        return false;
      }
      return true;
    });
    const deduped = [];
    for (let idx = 0; idx < visibleEvents.length; idx += 1) {
      const event = visibleEvents[idx];
      const prev = deduped.length > 0 ? deduped[deduped.length - 1] : null;
      // Recall combos (multiple recalls within seconds of each other) are
      // pre-collapsed on the backend (worldstate clusters by source base with
      // a 20s sliding gap). At this layer recalls dedup like every other
      // event — identical adjacent descriptions are redundant.
      if (prev && gameEventDescription(prev, markerRegistry) === gameEventDescription(event, markerRegistry)) {
        continue;
      }
      deduped.push(event);
    }
    return deduped;
  }, [mainGame?.game_events, mainGame?.mode, mainGame?.map_width_pixels, mainGame?.map_height_pixels, markerRegistry, t]);

  const mainEngineEventSeconds = useMemo(() => {
    const seconds = (mainGame?.game_events || []).filter((e) => e?.engine).map((e) => e.engine.snapshot_second);
    return [...new Set(seconds)].sort((a, b) => a - b);
  }, [mainGame?.game_events]);
  // A game's first exact snapshot replays it up to its last event. Starting that when the game opens has its
  // events ready by the time anyone looks at them, instead of their units arriving seconds after the map.
  useEffect(() => {
    const replayId = mainGame?.replay_id;
    if (!replayId || mainGame?.mode !== 'engine' || mainEngineEventSeconds.length === 0) return;
    api.getEngineSnapshot(replayId, mainEngineEventSeconds[0], { exact: true, seconds: mainEngineEventSeconds }).catch(() => {});
  }, [mainGame?.replay_id, mainGame?.mode, mainEngineEventSeconds]);
  const mainMapVisual = mainGame?.map_visual || {};
  const mainMapVisualURL = String(mainMapVisual?.url || '').trim();
  const mainMapVisualThumbURL = String(mainMapVisual?.thumbnail_url || mainMapVisualURL).trim();
  const mainMapVisualAvailable = Boolean(mainMapVisual?.available && mainMapVisualURL);
  const mainScreenBackdrop = useScreenBackdrop(mainMapVisualAvailable && mainEngineEventSeconds.length > 0 ? mainMapVisualURL : '');
  const mainEventMapBounds = useMemo(
    () =>
      mapBoundsFromDimensions(mainGame?.map_width_pixels, mainGame?.map_height_pixels) ||
      mapBoundsFromGameEvents(mainGame?.game_events || []),
    [mainGame?.game_events, mainGame?.map_width_pixels, mainGame?.map_height_pixels],
  );
  const selectedMainGameEvent = useMemo(() => {
    if (!topicFilteredGameEvents.length) return null;
    const topicIdx = parseGameEventTopicKey(mainSelectedGameEventKey);
    if (topicIdx != null && topicIdx >= 0 && topicIdx < topicFilteredGameEvents.length) {
      return topicFilteredGameEvents[topicIdx];
    }
    return topicFilteredGameEvents[0];
  }, [topicFilteredGameEvents, mainSelectedGameEventKey]);
  const mainGamePlayers = mainGame?.players || [];
  // The Build Orders tab shows one player at a time: the linked build order's player, else the viewer,
  // else the first player. A player whose build matched several overlapping definitions defaults to the
  // most detailed one.
  const mainBuildOrderView = useMemo(() => {
    const groups = Array.isArray(mainGame?.build_orders) ? mainGame.build_orders : [];
    if (groups.length === 0) return null;
    const order = (mainGame?.players || []).map((p) => p.player_id);
    const byPlayer = new Map();
    groups.forEach((bo) => {
      if (!byPlayer.has(bo.player_id)) byPlayer.set(bo.player_id, []);
      byPlayer.get(bo.player_id).push(bo);
    });
    const players = [...byPlayer.entries()]
      .sort(([a], [b]) => order.indexOf(a) - order.indexOf(b))
      .map(([playerId, list]) => ({
        playerId,
        name: list[0].name,
        groups: list,
        primary: list.reduce((best, bo) => ((bo.events?.length || 0) > (best.events?.length || 0) ? bo : best), list[0]),
      }));
    const linked = groups.find((bo) => buildOrderKey(bo) === mainGameBuildOrder);
    const you = (mainGame?.players || []).find((p) => isYouPlayer(p) && byPlayer.has(p.player_id));
    // A link names a player and a build order; if that player's build order reads differently now, the link
    // still opens their tab.
    const linkedPlayerId = Number(String(mainGameBuildOrder || '').split(':')[0]) || null;
    const entry = players.find((p) => p.playerId === (linked?.player_id ?? linkedPlayerId ?? you?.player_id))
      || players.find((p) => p.playerId === you?.player_id)
      || players[0];
    const group = linked || entry.primary;
    return { players, groups: entry.groups, group, key: buildOrderKey(group) };
  }, [mainGame, mainGameBuildOrder]);
  const [mainBuildOrderReference, chooseBuildOrderReference] = useStoredSetting(getStoredBuildOrderReference, saveBuildOrderReference);
  const mainBuildOrderIsYou = isYouPlayer(mainGame?.players?.find((p) => p.player_id === mainBuildOrderView?.group?.player_id));
  const mainMilestones = (mainGame?.milestones || []).find((m) => m.player_id === mainBuildOrderView?.group?.player_id) || null;
  const mainBuildOrderHasPlayerReference = Boolean(mainBuildOrderView?.group && hasPlayerReference(mainBuildOrderView.group))
    || Boolean(mainMilestones?.rows?.some((row) => row.usual));
  const mainHasProTimings = mainGamePlayers.length === 2 && mainGame?.map_kind !== 'Money';
  const mainBuildOrderShownReference = !mainHasProTimings ? 'player' : mainBuildOrderHasPlayerReference ? mainBuildOrderReference : 'pro';
  const mainBuildOrderSwitch = mainBuildOrderView ? (
    <BuildOrderReferenceSwitch
      reference={mainBuildOrderShownReference}
      onChange={chooseBuildOrderReference}
      playerLabel={mainBuildOrderIsYou ? t('chart.bo.ref.yours') : t('chart.bo.ref.player', { name: mainBuildOrderView.group.name })}
      proUnavailable={mainHasProTimings ? null : t('chart.bo.ref.proUnavailable')}
      playerUnavailable={mainBuildOrderHasPlayerReference ? null : t('chart.bo.ref.playerUnavailable', { games: MIN_PLAYER_GAMES })}
    />
  ) : null;
  const mainGameIsEngine = mainGame?.mode === 'engine';
  const mainGameHasSkill = mainGame?.skill_status === 'ok';
  const mainGameSkillUnratedReason = { too_short: 'skill.status.tooShort', custom_rules: 'skill.status.customRules' }[mainGame?.skill_status];
  const mainGameShowsSkill = mainGame?.skill_status === 'ok' && mainGamePlayers.some((p) => p.skill?.combined);
  // Engine supply is worth its own tab; the command-inferred estimate stays a Timings sub-tab.
  const mainSupplyFromEngine = mainGamePlayers.length > 0
    && mainGamePlayers.every((p) => Array.isArray(p.supply_curve) && p.supply_curve.length > 0);
  useEffect(() => {
    if (!mainGame || mainGame.replay_id !== selectedReplayId) return;
    if (mainGameTab === 'economy' && !mainSupplyFromEngine) {
      setMainGameTab('timings');
      setMainTimingCategory('supply');
    } else if (mainGameTab === 'timings' && mainTimingCategory === 'supply' && mainSupplyFromEngine) {
      setMainTimingCategory('expansion_gas');
      setMainGameTab('economy');
    }
  }, [mainGame, selectedReplayId, mainGameTab, mainTimingCategory, mainSupplyFromEngine]);
  // A team game has a turning point per losing team; the summary shows the last, the one that ended it.
  const mainGameYouWhy = useMemo(() => (mainGame?.game_events || []).find((e) => e?.why_roles?.includes('you')) || null, [mainGame]);
  const mainGameFinalWhy = useMemo(() => (mainGame?.game_events || []).find((e) => e?.why_roles?.includes('final')) || null, [mainGame]);
  const mainGameWhyEvent = mainGameYouWhy || mainGameFinalWhy;
  const eventsGlideTimer = useRef(0);
  useEffect(() => () => clearTimeout(eventsGlideTimer.current), []);
  const mainGameYouLeftNote = useMemo(() => {
    const you = (mainGame?.players || []).find((p) => String(p?.name || '').endsWith(YOU_MARKER));
    const left = Number(you?.left_second || 0);
    return left > 0 ? t('insight.youLeftAt', { time: formatDuration(left) }) : null;
  }, [mainGame]);
  // Following a link to an event glides the page to the events once, a moment after the tab opens, so the
  // reader sees where they went.
  const showInGameEvents = (event) => {
    setMainGameTab('events');
    const idx = topicFilteredGameEvents.indexOf(event);
    if (idx >= 0) setMainSelectedGameEventKey(gameEventTopicKey(idx));
    clearTimeout(eventsGlideTimer.current);
    eventsGlideTimer.current = setTimeout(() => {
      document.querySelector('.workflow-events-layout')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }, EVENTS_GLIDE_DELAY_MS);
  };
  const openMainGameEvent = (event) => {
    const chart = chartOfEvent(event);
    if (chart) {
      setMainTimingCategory(chart);
      setMainGameTab('timings');
      return;
    }
    showInGameEvents(event);
  };
  // gameEventLink opens the listed game event of a type in Game Events, or is null when the list does not show one.
  const gameEventLink = (type) => {
    const event = topicFilteredGameEvents.find((e) => e?.type === type);
    return event ? () => showInGameEvents(event) : null;
  };
  // A turning point card: what it is, the sentence that opens the event, and the button that stages the
  // recording it happened in. With no turning point the card is just its button.
  const renderTurningPoint = (event) => {
    const sentence = turningPointSentence(t, event);
    if (!sentence) return renderGameEventDescription(event, markerRegistry, mainEventRaceByPlayerID);
    const parts = Object.fromEntries(Object.entries(sentence.params).map(([name, value]) => {
      if (value?.player) return [name, gamePlayerNameSpan(value.player, `tp-${name}`)];
      if (value?.possessive) return [name, fillTemplate(t('turningPoint.possessiveName'), { name: gamePlayerNameSpan(value.possessive, `tp-${name}`) })];
      return [name, value];
    }));
    return (
      <>
        {sentence.lead ? <span className="insight-why-ally">{t(sentence.lead)} </span> : null}
        {fillTemplate(t(sentence.key), parts)}
      </>
    );
  };
  const renderTurningPointCard = (key, labelKey, event, buttons, note) => {
    if (!event && !buttons.some(Boolean) && !note) return null;
    return (
      <div key={key} className={event ? 'insight-why-watch' : 'insight-why-bare'}>
        {event ? (
          <>
            <span className="insight-why-label">{t(labelKey)} · {formatDuration(event.second)}</span>
            <button type="button" className="insight-why-watch-text" data-opens-tab="events" onClick={() => showInGameEvents(event)}>
              {renderTurningPoint(event)}
            </button>
          </>
        ) : null}
        <div className="workflow-game-stage-buttons">
          {buttons}
          {!event && note ? <span className="insight-why-note">{note}</span> : null}
        </div>
      </div>
    );
  };
  const stageButton = (variant, labelKey, tipKey) => (
    <button
      key={variant || 'one'}
      type="button"
      className="btn-switch btn-switch-see-replay workflow-meta-stage-btn"
      disabled={mainGameSeeLoading}
      data-tip={t(tipKey)}
      onClick={() => copyMainGameToWatchMe(variant)}
    >
      {mainGameSeeLoading ? t('game.stage.copying') : t(labelKey)}
    </button>
  );
  const armyTimingsLink = (phase) => ((mainGame?.unit_composition_markers || []).some((m) => m.phase === phase && m.units?.length) ? {
    href: `?view=game&replay=${mainGame.replay_id}&gameTab=timings&show=army&phase=${phase}`,
    tab: 'timings',
    onOpen: () => {
      setMainTimingCategory('all');
      setMainTimingShow('army');
      setMainTimingPhase(phase);
      setMainGameTab('timings');
    },
  } : null);
  const openTimingsTab = () => {
    if (mainGameTab === 'timings') return;
    setMainTimingShow('');
    setMainTimingPhase('');
    setMainGameTab('timings');
  };
  // A marker pill opens the game event it matches, the same kind by the same player near its time, when the
  // events list shows one.
  const patternEventLink = (player, pattern) => {
    if (opensMutaliskChart(mainGame, pattern)) {
      return {
        href: `?view=game&replay=${mainGame.replay_id}&gameTab=timings&timing=mutalisk`,
        tab: 'timings',
        onOpen: () => { setMainTimingCategory('mutalisk'); setMainGameTab('timings'); },
      };
    }
    const event = findPatternEvent(topicFilteredGameEvents, player, pattern);
    if (!event && mainGame?.replay_id && mainMomentsOpen) {
      const def = lookupDefinitionForPattern(markerRegistry, pattern);
      const subject = !def?.whole_game && renderPillText(def, PILL_SURFACES.summaryPlayer, pattern)?.iconKey;
      const second = Number(pattern?.detected_second);
      if (subject && second > 0) {
        return {
          href: `?view=game&replay=${mainGame.replay_id}&gameTab=events`,
          tab: 'events',
          onOpen: () => openMainMoment({ playerId: player?.player_id, subject, second }),
        };
      }
    }
    if (!event || !mainGame?.replay_id) return undefined;
    const chart = chartOfEvent(event);
    if (chart) return { href: `?view=game&replay=${mainGame.replay_id}&gameTab=timings&timing=${chart}`, tab: 'timings', onOpen: () => openMainGameEvent(event) };
    return { href: `?view=game&replay=${mainGame.replay_id}&gameTab=events`, tab: 'events', onOpen: () => openMainGameEvent(event) };
  };
  const selectedMainGameEventKeyResolved = useMemo(() => {
    if (!selectedMainGameEvent) return '';
    const idx = topicFilteredGameEvents.indexOf(selectedMainGameEvent);
    if (idx < 0) return '';
    return gameEventTopicKey(idx);
  }, [topicFilteredGameEvents, selectedMainGameEvent]);
  useEffect(() => {
    if (topicFilteredGameEvents.length === 0) {
      if (mainSelectedGameEventKey) setMainSelectedGameEventKey('');
      return;
    }
    const pending = pendingGameEventRef.current;
    if (pending) {
      pendingGameEventRef.current = null;
      const idx = pendingEventIndex(topicFilteredGameEvents, pending);
      if (idx >= 0) {
        setMainSelectedGameEventKey(gameEventTopicKey(idx));
        return;
      }
    }
    const topicIdx = parseGameEventTopicKey(mainSelectedGameEventKey);
    if (topicIdx != null && topicIdx >= 0 && topicIdx < topicFilteredGameEvents.length) {
      return;
    }
    setMainSelectedGameEventKey(gameEventTopicKey(0));
  }, [topicFilteredGameEvents, mainSelectedGameEventKey]);

  const mainGameTeamByPlayerID = useMemo(() => {
    const m = new Map();
    (Array.isArray(mainGamePlayers) ? mainGamePlayers : []).forEach((p) => {
      if (p?.player_id != null) m.set(String(p.player_id), p.team);
    });
    return m;
  }, [mainGamePlayers]);
  // Team-colour polygon borders apply only when there's a real team (≥2 players
  // sharing one). 1v1 / 1v1v1 / FFA — every player on their own team — keep the
  // plain player-colour border. Guard on ≥2 distinct teams too so a replay with
  // no team info (everyone on team 0) isn't mistaken for one big team.
  const isTeamGame = useMemo(() => {
    const counts = new Map();
    (Array.isArray(mainGamePlayers) ? mainGamePlayers : []).forEach((p) => {
      counts.set(p?.team, (counts.get(p?.team) || 0) + 1);
    });
    if (counts.size < 2) return false;
    return [...counts.values()].some((n) => n >= 2);
  }, [mainGamePlayers]);
  const polygonStrokeFor = (ownerColor, team) => (
    isTeamGame && team != null
      ? { teamColor: getTeamColor(team), strokeWidth: 0.9 }
      : { teamColor: ownerColor, strokeWidth: 0.4 }
  );
  const selectedMainGameOwnershipPolygons = useMemo(() => {
    const ownership = Array.isArray(selectedMainGameEvent?.ownership) ? selectedMainGameEvent.ownership : [];
    return ownership
      .map((entry, idx) => {
        const polygon = Array.isArray(entry?.base?.polygon) ? entry.base.polygon : [];
        if (polygon.length < 3 || !entry?.owner || !mainEventMapBounds) return null;
        const points = polygon
          .map((point) => mapPointToPercent(point, mainEventMapBounds))
          .filter(Boolean)
          .map((point) => `${point.x},${point.y}`)
          .join(' ');
        if (!points) return null;
        const ownerColor = playerColorToCss(entry.owner.color);
        const team = mainGameTeamByPlayerID.get(String(entry.owner.player_id));
        return {
          key: `ownership-${idx}-${entry.base?.name || 'base'}`,
          points,
          ownerName: entry.owner.name,
          ownerPlayerID: Number(entry.owner.player_id || 0),
          baseName: String(entry.base?.name || '').trim(),
          ownerColor,
          ...polygonStrokeFor(ownerColor, team),
        };
      })
      .filter(Boolean);
  }, [selectedMainGameEvent, mainEventMapBounds, mainGameTeamByPlayerID, isTeamGame]);
  const selectedMainGameLegend = useMemo(() => {
    return (Array.isArray(mainGamePlayers) ? mainGamePlayers : [])
      .map((player) => ({
        name: player?.name || '',
        rawColor: player?.color || '',
        color: playerColorToCss(player?.color),
      }))
      .filter((player) => player.name);
  }, [mainGamePlayers]);
  const summaryMapStartPolygons = useMemo(() => {
    const bounds = mainEventMapBounds;
    if (!bounds) return [];
    const events = Array.isArray(mainGame?.game_events) ? mainGame.game_events : [];
    const acc = [];
    events.forEach((ev, idx) => {
      if (normalizeEventType(ev?.type) !== 'player_start') return;
      if (!ev?.actor) return;
      const polygon = Array.isArray(ev?.base?.polygon) ? ev.base.polygon : [];
      if (polygon.length < 3) return;
      const percentPoints = baseOutline(polygon, MAP_TILE_PIXELS)
        .map((point) => mapPointToPercent(point, bounds))
        .filter(Boolean);
      const points = percentPoints.map((point) => `${point.x},${point.y}`).join(' ');
      if (!points) return;
      const pid = eventActorID(ev);
      const centroid = percentPoints.reduce(
        (acc2, p) => ({ x: acc2.x + p.x / percentPoints.length, y: acc2.y + p.y / percentPoints.length }),
        { x: 0, y: 0 },
      );
      const team = pid != null ? mainGameTeamByPlayerID.get(String(pid)) : undefined;
      const ownerColor = playerColorToCss(ev.actor.color);
      acc.push({
        key: `sum-start-poly-${pid != null ? pid : idx}`,
        points,
        centroid,
        playerID: pid,
        ownerName: String(ev.actor.name || '').trim() || t('events.playerFallback'),
        baseName: String(ev?.base?.name || '').trim(),
        ownerColor,
        ...polygonStrokeFor(ownerColor, team),
        engineStroke: engineMapStrokePercent(isTeamGame && team != null ? 7 : 3, mainGame?.map_width_pixels),
      });
    });
    return acc;
  }, [mainGame?.game_events, mainGame?.map_width_pixels, mainEventMapBounds, mainGameTeamByPlayerID, isTeamGame, t]);
  // The BO openers event sits at 0:00 with no persisted ownership snapshot, so
  // draw the starting-location polygons directly from the player_start events.
  // Every other event keeps using its ownership snapshot.
  const selectedMainGameMapPolygons = useMemo(() => {
    const nt = normalizeEventType(selectedMainGameEvent?.type);
    if (nt === 'bo_openers') return summaryMapStartPolygons;
    // When a player leaves or stops playing, their territory vanishes from the
    // map (the marker takes its place at the last-known location).
    if (nt === 'leave_game' || nt === 'player_dropped' || nt === 'mass_disconnect' || nt === 'player_stopped_playing') {
      const goneID = Number(selectedMainGameEvent?.actor?.player_id || 0);
      if (goneID > 0) {
        return selectedMainGameOwnershipPolygons.filter((p) => p.ownerPlayerID !== goneID);
      }
    }
    return selectedMainGameOwnershipPolygons;
  }, [selectedMainGameEvent, summaryMapStartPolygons, selectedMainGameOwnershipPolygons]);
  // Per-start-location labels for the consolidated BO openers event: race icon
  // + crown + name on line 1, BO name(s) on line 2, painted on each player's
  // starting polygon. Only computed when that event is selected.
  const selectedMainGameBOLabels = useMemo(() => {
    if (normalizeEventType(selectedMainGameEvent?.type) !== 'bo_openers') return [];
    const lines = boOpenerLines(selectedMainGameEvent);
    if (lines.length === 0) return [];
    const lineByPlayer = new Map(lines.map((line) => [String(line.playerID), line]));
    return summaryMapStartPolygons
      .map((poly) => {
        const line = poly.playerID != null ? lineByPlayer.get(String(poly.playerID)) : null;
        if (!line || !poly.centroid) return null;
        return {
          key: `bo-label-${poly.key}`,
          x: poly.centroid.x,
          y: poly.centroid.y,
          name: line.name,
          color: playerColorToCss(line.color),
          rawColor: line.color,
          race: line.race,
          teamWon: line.teamWon,
          boNames: line.boNames,
        };
      })
      .filter(Boolean);
  }, [selectedMainGameEvent, summaryMapStartPolygons]);
  const selectedMainGameArrow = useMemo(() => {
    if (!selectedMainGameEvent || !isArrowEventType(selectedMainGameEvent.type)) return null;
    // Recall arrow: source (cast click) → target (inferred Arbiter location).
    // Suppress when no destination was inferred — drawing a vector to the
    // source would be a misleading "from→to itself".
    if (normalizeEventType(selectedMainGameEvent.type) === 'recall') {
      const targetAnchor = polygonCenter(selectedMainGameEvent?.target_base?.polygon)
        || selectedMainGameEvent?.target_base?.center
        || selectedMainGameEvent?.target_point;
      if (!targetAnchor) return null;
      const sourceAnchor = polygonCenter(selectedMainGameEvent?.base?.polygon)
        || selectedMainGameEvent?.base?.center
        || selectedMainGameEvent?.source_point;
      const fromRaw = mapPointToPercent(sourceAnchor, mainEventMapBounds);
      const toRaw = mapPointToPercent(targetAnchor, mainEventMapBounds);
      if (!fromRaw || !toRaw) return null;
      // Pull both endpoints inward so the arrow doesn't crash into either
      // overlay icon: head stays clear of the Arbiter at the destination, and
      // the tail starts a few % past the recalled-units cluster at the source.
      // The pullback is clamped to a fraction of the arrow length so very
      // short arrows don't invert.
      const dx = toRaw.x - fromRaw.x;
      const dy = toRaw.y - fromRaw.y;
      const len = Math.sqrt(dx * dx + dy * dy);
      const headPullback = Math.min(6, len * 0.4);
      const tailPullback = Math.min(6, len * 0.4);
      const headFactor = len > 0 ? Math.max(0, len - headPullback) / len : 1;
      const tailFactor = len > 0 ? Math.min(1, tailPullback / len) : 0;
      const adjustedTo = {
        x: fromRaw.x + dx * headFactor,
        y: fromRaw.y + dy * headFactor,
      };
      const adjustedFrom = {
        x: fromRaw.x + dx * tailFactor,
        y: fromRaw.y + dy * tailFactor,
      };
      return {
        from: adjustedFrom,
        to: adjustedTo,
        sourceAnchor: fromRaw,
        color: playerColorToCss(selectedMainGameEvent?.actor?.color),
      };
    }
    // Drop arrow: source_base (where the player loaded — falls back to start
    // base on the backend when no Load was paired) → event.base (destination,
    // where the unload happened). The dropped-unit overlay is anchored at the
    // source so the user sees "here's what got loaded" at the tail.
    const eventType = normalizeEventType(selectedMainGameEvent.type);
    if ([...DROP_EVENT_TYPES, 'nydus_attack'].includes(eventType)) {
      const sourceAnchor = polygonCenter(selectedMainGameEvent?.source_base?.polygon)
        || selectedMainGameEvent?.source_base?.center
        || selectedMainGameEvent?.source_point;
      const targetAnchor = polygonCenter(selectedMainGameEvent?.base?.polygon)
        || selectedMainGameEvent?.base?.center
        || selectedMainGameEvent?.target_point;
      const fromRaw = mapPointToPercent(sourceAnchor, mainEventMapBounds);
      const toRaw = mapPointToPercent(targetAnchor, mainEventMapBounds);
      if (!fromRaw || !toRaw) return null;
      const dx = toRaw.x - fromRaw.x;
      const dy = toRaw.y - fromRaw.y;
      const len = Math.sqrt(dx * dx + dy * dy);
      const headPullback = Math.min(6, len * 0.4);
      const tailPullback = Math.min(6, len * 0.4);
      const headFactor = len > 0 ? Math.max(0, len - headPullback) / len : 1;
      const tailFactor = len > 0 ? Math.min(1, tailPullback / len) : 0;
      return {
        from: { x: fromRaw.x + dx * tailFactor, y: fromRaw.y + dy * tailFactor },
        to: { x: fromRaw.x + dx * headFactor, y: fromRaw.y + dy * headFactor },
        sourceAnchor: fromRaw,
        color: playerColorToCss(selectedMainGameEvent?.actor?.color),
      };
    }
    // actor_origin is the source player's starting location. If inactivity
    // rules have stripped ownership of that starting base, anchor the arrow
    // at any base the actor still owns at event time so the visual matches
    // the player's actual map presence.
    const actorID = Number(selectedMainGameEvent?.actor?.player_id || 0);
    const ownership = Array.isArray(selectedMainGameEvent?.ownership) ? selectedMainGameEvent.ownership : [];
    const ownedByActor = ownership.filter((entry) => Number(entry?.owner?.player_id || 0) === actorID && entry?.base?.center);
    const startingOwned = ownedByActor.some((entry) => String(entry?.base?.kind || '').toLowerCase() === 'starting');
    let originPoint = selectedMainGameEvent?.actor_origin;
    if (!startingOwned && ownedByActor.length > 0) {
      originPoint = ownedByActor[0]?.base?.center;
    }
    const from = mapPointToPercent(originPoint, mainEventMapBounds);
    const to = mapPointToPercent(selectedMainGameEvent?.base?.center, mainEventMapBounds);
    if (!from || !to) return null;
    return {
      from,
      to,
      color: playerColorToCss(selectedMainGameEvent?.actor?.color),
    };
  }, [selectedMainGameEvent, mainEventMapBounds]);
  // Map sprites take the acting player's color in their team-color areas, as in the game.
  const selectedActorIconOpts = useMemo(() => {
    const actorPid = Number(selectedMainGameEvent?.actor?.player_id || 0);
    const actorRow = mainGamePlayers.find((player) => Number(player?.player_id || 0) === actorPid);
    return { color: actorRow ? playerColorToCss(actorRow.color) : undefined };
  }, [selectedMainGameEvent, mainGamePlayers]);
  const selectedMainGameArrowUnits = useMemo(() => {
    if (!selectedMainGameArrow || !selectedMainGameEvent) return [];
    const actorPid = Number(selectedMainGameEvent?.actor?.player_id || 0);
    const actorRow = mainGamePlayers.find((player) => Number(player?.player_id || 0) === actorPid);
    let unitNames = Array.isArray(selectedMainGameEvent.attack_unit_types) && selectedMainGameEvent.attack_unit_types.length > 0
      ? selectedMainGameEvent.attack_unit_types
      : fallbackOverlayUnitNamesForEvent(selectedMainGameEvent.type, actorRow?.race);
    // For recalls: show recalled units (Zealot/Dragoon/etc.) at the source
    // for any inference path (attack-coincidence or post-recall activity)
    // — the backend harvests army composition either way. Always strip
    // "Arbiter" — the recall overlay paints it separately at the
    // destination; painting it at source too would duplicate the icon.
    const eventTypeForOverlay = normalizeEventType(selectedMainGameEvent.type);
    if (eventTypeForOverlay === 'recall') {
      // No destination → no source→target arrow → no source units.
      if (!selectedMainGameEvent?.target_base) return [];
      unitNames = unitNames.filter((name) => String(name || '').toLowerCase() !== 'arbiter');
    }
    // For drops: strip the transport itself (Dropship/Shuttle/Overlord) from
    // the source-side unit overlay — the transport icon is painted separately
    // at the destination. Workers (SCV/Probe/Drone) and combat units stay.
    if (DROP_EVENT_TYPES.includes(eventTypeForOverlay)) {
      const transports = new Set(['dropship', 'shuttle', 'overlord']);
      unitNames = unitNames.filter((name) => !transports.has(String(name || '').toLowerCase()));
    }
    return unitNames
      .map((name) => ({ name, icon: getUnitIcon(name, selectedActorIconOpts) }))
      .filter((item) => item.icon)
      .slice(0, 4);
  }, [selectedMainGameArrow, selectedMainGameEvent, mainGamePlayers, selectedActorIconOpts]);
  const selectedMainGameExpansionOverlay = useMemo(() => {
    if (normalizeEventType(selectedMainGameEvent?.type) !== 'expansion') return null;
    // Prefer the polygon's geometric center over scmapanalyzer's base.center —
    // the latter is pulled toward mineral-cluster mass and lands visibly
    // off-center on asymmetric bases. Fall back to base.center when polygon
    // data is missing.
    const anchor = polygonCenter(selectedMainGameEvent?.base?.polygon)
      || selectedMainGameEvent?.base?.center;
    if (!anchor) return null;
    const playerID = Number(selectedMainGameEvent?.actor?.player_id || 0);
    const actorRow = mainGamePlayers.find((player) => Number(player?.player_id || 0) === playerID);
    const icon = getExpansionMarkerIconForRace(actorRow?.race, selectedActorIconOpts);
    if (!icon) return null;
    const point = mapPointToPercent(anchor, mainEventMapBounds);
    if (!point) return null;
    return { icon, point };
  }, [selectedMainGameEvent, mainGamePlayers, mainEventMapBounds, selectedActorIconOpts]);
  // Drop overlay: anchor the race-correct transport vessel (Dropship/Shuttle/
  // Overlord) at the destination, mirroring the Arbiter overlay used for
  // recalls. Always render when the event is a drop variant — drops are
  // defined by the vessel and the icon is the most recognizable signal.
  const selectedMainGameDropOverlay = useMemo(() => {
    const evType = normalizeEventType(selectedMainGameEvent?.type);
    if (!DROP_EVENT_TYPES.includes(evType)) return null;
    const anchor = polygonCenter(selectedMainGameEvent?.base?.polygon)
      || selectedMainGameEvent?.base?.center
      || selectedMainGameEvent?.target_point;
    if (!anchor) return null;
    const actorPid = Number(selectedMainGameEvent?.actor?.player_id || 0);
    const actorRow = mainGamePlayers.find((player) => Number(player?.player_id || 0) === actorPid);
    const icon = dropTransportIconForRace(actorRow?.race, selectedActorIconOpts);
    if (!icon) return null;
    const point = mapPointToPercent(anchor, mainEventMapBounds);
    if (!point) return null;
    return { icon, point };
  }, [selectedMainGameEvent, mainGamePlayers, mainEventMapBounds, selectedActorIconOpts]);
  // Recall overlay: anchor the Arbiter at the inferred destination when known
  // (target_base populated by the backend's attack-coincidence / post-recall
  // activity proxies); otherwise fall back to the cast point. The arrow
  // useMemo above already draws source→target when both endpoints exist.
  const selectedMainGameRecallOverlay = useMemo(() => {
    if (normalizeEventType(selectedMainGameEvent?.type) !== 'recall') return null;
    const targetAnchor = polygonCenter(selectedMainGameEvent?.target_base?.polygon)
      || selectedMainGameEvent?.target_base?.center
      || selectedMainGameEvent?.target_point;
    const sourceAnchor = polygonCenter(selectedMainGameEvent?.base?.polygon)
      || selectedMainGameEvent?.base?.center
      || selectedMainGameEvent?.source_point;
    const anchor = targetAnchor || sourceAnchor;
    if (!anchor) return null;
    const icon = getUnitIcon('arbiter', selectedActorIconOpts);
    if (!icon) return null;
    const point = mapPointToPercent(anchor, mainEventMapBounds);
    if (!point) return null;
    return { icon, point };
  }, [selectedMainGameEvent, mainEventMapBounds, selectedActorIconOpts]);
  // Proxy building overlay: paint the proxied building (Gateway / Barracks /
  // Factory / Starport) at its placement coordinates for any proxy_* event —
  // the backend already populates base coordinates for these.
  const selectedMainGameProxyBuildingOverlay = useMemo(() => {
    const nt = normalizeEventType(selectedMainGameEvent?.type);
    const iconKey = {
      proxy_gate: 'gateway',
      proxy_rax: 'barracks',
      proxy_factory: 'factory',
      proxy_starport: 'starport',
    }[nt];
    if (!iconKey) return null;
    const anchor = polygonCenter(selectedMainGameEvent?.base?.polygon)
      || selectedMainGameEvent?.base?.center;
    if (!anchor) return null;
    const icon = getUnitIcon(iconKey, selectedActorIconOpts);
    if (!icon) return null;
    const point = mapPointToPercent(anchor, mainEventMapBounds);
    if (!point) return null;
    return { icon, point };
  }, [selectedMainGameEvent, mainEventMapBounds, selectedActorIconOpts]);
  // Alliance overlay: for late_alliance events, render one 🤝 emoji per pair
  // of allied players at the midpoint between their bases, plus a pair of
  // bidirectional arrows running base↔🤝 in each player's color. The pair is
  // skipped entirely when either player has no owned base at event time (per
  // the spec — alliance is between active footprints, not absent ones).
  const selectedMainGameAllianceOverlay = useMemo(() => {
    if (normalizeEventType(selectedMainGameEvent?.type) !== 'late_alliance') return null;
    if (!mainEventMapBounds) return null;
    const teams = Array.isArray(selectedMainGameEvent?.alliance_teams) ? selectedMainGameEvent.alliance_teams : [];
    if (teams.length === 0) return null;
    const ownership = Array.isArray(selectedMainGameEvent?.ownership) ? selectedMainGameEvent.ownership : [];
    const anchorForPlayer = (playerID) => {
      const owned = ownership.filter((entry) => Number(entry?.owner?.player_id || 0) === playerID && entry?.base?.center);
      if (owned.length === 0) return null;
      const preferred = owned.find((entry) => String(entry?.base?.kind || '').toLowerCase() === 'starting') || owned[0];
      const point = mapPointToPercent(preferred?.base?.center, mainEventMapBounds);
      if (!point) return null;
      return { point, base: preferred.base };
    };
    const pairs = [];
    const consumedBases = [];
    for (const team of teams) {
      if (!Array.isArray(team) || team.length < 2) continue;
      for (let i = 0; i < team.length; i += 1) {
        for (let j = i + 1; j < team.length; j += 1) {
          const a = team[i];
          const b = team[j];
          const aAnchor = anchorForPlayer(Number(a?.player_id || 0));
          const bAnchor = anchorForPlayer(Number(b?.player_id || 0));
          if (!aAnchor || !bAnchor) continue;
          pairs.push({
            key: `${Number(a?.player_id || 0)}-${Number(b?.player_id || 0)}`,
            a: { from: aAnchor.point, color: playerColorToCss(a?.color) },
            b: { from: bAnchor.point, color: playerColorToCss(b?.color) },
            mid: { x: (aAnchor.point.x + bAnchor.point.x) / 2, y: (aAnchor.point.y + bAnchor.point.y) / 2 },
          });
          consumedBases.push(aAnchor.base, bAnchor.base);
        }
      }
    }
    if (pairs.length === 0) return null;
    return { pairs, consumedBases };
  }, [selectedMainGameEvent, mainEventMapBounds]);
  // Animation category for the selected event — drives the per-type map
  // animation (scoped via a class on the map frame) so each event type unfolds
  // with its own choreography rather than a single generic fade.
  const selectedEventAnimCategory = useMemo(() => {
    const nt = normalizeEventType(selectedMainGameEvent?.type);
    if (!nt) return '';
    if (DROP_EVENT_TYPES.includes(nt)) return 'drop';
    if (nt === 'recall') return 'recall';
    if (nt === 'nuke') return 'nuke';
    if (nt === 'leave_game' || nt === 'player_dropped' || nt === 'mass_disconnect' || nt === 'player_stopped_playing') return 'leaves';
    if (nt === 'late_alliance') return 'alliance';
    if (nt === 'became_terran' || nt === 'became_zerg') return 'became';
    if (['cannon_rush', 'bunker_rush', 'zergling_rush', 'proxy_gate', 'proxy_rax', 'proxy_factory', 'proxy_starport'].includes(nt)) return 'rush';
    if (nt === 'attack') return 'attack';
    if (selectedMainGameExpansionOverlay) return 'expansion';
    if (selectedMainGameArrow) return 'attack';
    return '';
  }, [selectedMainGameEvent, selectedMainGameExpansionOverlay, selectedMainGameArrow]);
  // Last location the selected event's actor owned a base — found by scanning the
  // ownership snapshots up to this event. Used to anchor events whose own snapshot
  // doesn't carry a base (a player leaving, stopping, or being mind-controlled).
  const selectedActorLastBasePoint = useMemo(() => {
    if (!mainEventMapBounds) return null;
    const actorID = Number(selectedMainGameEvent?.actor?.player_id || 0);
    if (!actorID) return null;
    const events = Array.isArray(mainGame?.game_events) ? mainGame.game_events : [];
    const cutoff = Number(selectedMainGameEvent?.second);
    let bestCenter = null;
    let bestSecond = -1;
    for (const ev of events) {
      const sec = Number(ev?.second) || 0;
      if (Number.isFinite(cutoff) && sec > cutoff) continue;
      const own = Array.isArray(ev?.ownership) ? ev.ownership : [];
      const mine = own.filter((o) => Number(o?.owner?.player_id || 0) === actorID && (o?.base?.center || o?.base?.polygon));
      if (mine.length === 0 || sec < bestSecond) continue;
      const preferred = mine.find((o) => String(o?.base?.kind || '').toLowerCase() === 'starting') || mine[0];
      const c = polygonCenter(preferred?.base?.polygon) || preferred?.base?.center;
      if (c) { bestCenter = c; bestSecond = sec; }
    }
    return bestCenter ? mapPointToPercent(bestCenter, mainEventMapBounds) : null;
  }, [selectedMainGameEvent, mainGame?.game_events, mainEventMapBounds]);
  // Leave / stop-playing: the player's territory vanishes and a prominent flag
  // (left) or zzz (stopped) marker takes its place at their last-known base.
  const selectedLeaveMarker = useMemo(() => {
    const nt = normalizeEventType(selectedMainGameEvent?.type);
    const leaveTypes = ['leave_game', 'player_dropped', 'mass_disconnect', 'player_stopped_playing'];
    if (!leaveTypes.includes(nt)) return null;
    const actorID = Number(selectedMainGameEvent?.actor?.player_id || 0);
    const actorRow = mainGamePlayers.find((p) => Number(p?.player_id || 0) === actorID);
    const name = actorRow?.name || selectedMainGameEvent?.actor?.name || t('events.playerFallback');
    const emoji = nt === 'player_stopped_playing' ? '💤' : (nt === 'player_dropped' || nt === 'mass_disconnect') ? '🔌' : '🏳️';
    const label = nt === 'player_stopped_playing' ? t('events.stoppedPlaying') : t('events.leftGame');
    return { playerID: actorID, name, emoji, label, color: playerColorToCss(actorRow?.color) };
  }, [selectedMainGameEvent, mainGamePlayers, t]);
  const selectedLeaveInfo = useMemo(() => (
    selectedLeaveMarker && selectedActorLastBasePoint ? { ...selectedLeaveMarker, point: selectedActorLastBasePoint } : null
  ), [selectedLeaveMarker, selectedActorLastBasePoint]);
  // Became Terran/Zerg (mind control): a Dark Archon icon planted prominently at
  // the mind-controlled player's last-known base.
  const selectedBecameOverlay = useMemo(() => {
    if (selectedEventAnimCategory !== 'became' || !selectedActorLastBasePoint) return null;
    const icon = getUnitIcon('darkarchon', selectedActorIconOpts);
    if (!icon) return null;
    return { icon, point: selectedActorLastBasePoint };
  }, [selectedEventAnimCategory, selectedActorLastBasePoint, selectedActorIconOpts]);
  // Focal point of the selected event: where the action happens on the map, so
  // the narration caption can sit right below it (rather than pinned to the map
  // bottom). `travel` events move from source→target — the caption (and the
  // moving icons) travel together along that path; static events anchor in place.
  // Events with no map anchor (e.g. the opener summary) return null → the caption
  // falls back to the bottom of the map.
  const selectedEventFocus = useMemo(() => {
    const cat = selectedEventAnimCategory;
    const arrow = selectedMainGameArrow;
    if ((cat === 'attack' || cat === 'rush' || cat === 'drop' || cat === 'nuke') && arrow) {
      return { travel: true, from: arrow.from, to: arrow.to };
    }
    // Recall: units start at the source, the Arbiter crosses to the destination,
    // and the units reappear there. Travel when both endpoints are known.
    if (cat === 'recall' && selectedMainGameRecallOverlay) {
      if (arrow) return { travel: true, from: arrow.from, to: selectedMainGameRecallOverlay.point };
      return { travel: false, from: selectedMainGameRecallOverlay.point, to: selectedMainGameRecallOverlay.point };
    }
    if (cat === 'expansion' && selectedMainGameExpansionOverlay) {
      return { travel: false, from: selectedMainGameExpansionOverlay.point, to: selectedMainGameExpansionOverlay.point };
    }
    if (cat === 'leaves' && selectedLeaveInfo) {
      return { travel: false, from: selectedLeaveInfo.point, to: selectedLeaveInfo.point };
    }
    if (cat === 'became' && selectedBecameOverlay) {
      return { travel: false, from: selectedBecameOverlay.point, to: selectedBecameOverlay.point };
    }
    if (cat === 'alliance' && selectedMainGameAllianceOverlay?.pairs?.length) {
      const mid = selectedMainGameAllianceOverlay.pairs[0].mid;
      return { travel: false, from: mid, to: mid };
    }
    if (selectedMainGameDropOverlay) {
      return { travel: false, from: selectedMainGameDropOverlay.point, to: selectedMainGameDropOverlay.point };
    }
    if (selectedMainGameProxyBuildingOverlay) {
      return { travel: false, from: selectedMainGameProxyBuildingOverlay.point, to: selectedMainGameProxyBuildingOverlay.point };
    }
    return null;
  }, [selectedEventAnimCategory, selectedMainGameArrow, selectedMainGameExpansionOverlay, selectedMainGameRecallOverlay, selectedLeaveInfo, selectedBecameOverlay, selectedMainGameAllianceOverlay, selectedMainGameDropOverlay, selectedMainGameProxyBuildingOverlay]);
  // Map aspect ratio (w/h) so the frame can be capped by viewport height while
  // preserving shape. BW maps are typically square (→ 1).
  const mainEventMapAspect = useMemo(() => {
    const w = Number(mainGame?.map_width_pixels) || 0;
    const h = Number(mainGame?.map_height_pixels) || 0;
    return (w > 0 && h > 0) ? w / h : 1;
  }, [mainGame?.map_width_pixels, mainGame?.map_height_pixels]);
  const summaryShowsClip = Boolean(featureFlags?.hd_clips && mainGameWhyEvent && clipWindow(mainGameWhyEvent));
  // The Summary map, and the turning point loop beside it, grow until the page, footer included, fills the
  // window, leaving the column between them room for its card and buttons.
  useLayoutEffect(() => {
    if (mainGameTab !== 'summary' || !summaryMapEl) return undefined;
    const fit = () => {
      const row = summaryMapEl.closest('.workflow-summary-map-row');
      const panel = summaryMapEl.closest('.workflow-card, .workflow-panel') || row;
      const footer = document.querySelector('.app-footer');
      if (!row || !footer) return;
      const shown = summaryMapEl.getBoundingClientRect().height;
      const contentBottom = panel.getBoundingClientRect().bottom + window.scrollY;
      const byHeight = shown + window.innerHeight - footer.offsetHeight - contentBottom - SUMMARY_FIT_MARGIN;
      const shares = mainEventMapAspect + (summaryShowsClip ? SUMMARY_CLIP_ASPECT : 0);
      const byWidth = (row.clientWidth - SUMMARY_SIDE_MIN_PX - SUMMARY_ROW_GAPS_PX) / shares;
      const next = Math.round(Math.max(SUMMARY_MAP_MIN_PX, Math.min(byHeight, byWidth)));
      setSummaryMapPx((prev) => (Math.abs(prev - next) > 2 ? next : prev));
    };
    fit();
    const ro = new ResizeObserver(fit);
    ro.observe(summaryMapEl.closest('.workflow-summary-map-row') || summaryMapEl);
    window.addEventListener('resize', fit);
    return () => { ro.disconnect(); window.removeEventListener('resize', fit); };
  }, [mainGameTab, summaryMapEl, mainEventMapAspect, summaryShowsClip, mainGame?.replay_id]);
  // Size the map column to the smaller of 70% of the section or the width at
  // which the map's height fits the viewport — and hand any leftover width to
  // the events list (rather than leaving slack in a fixed 70% column).
  useLayoutEffect(() => {
    if (!eventsTabOpen) return undefined;
    const el = mainEventsLayoutEl;
    if (!el) return undefined;
    const compute = () => {
      if (window.innerWidth <= 1100) { setMainEventsMapColPx(0); return; }
      const layoutW = el.clientWidth;
      const widthBound = 0.7 * layoutW;
      const stageAspect = mainEngineEventSeconds.length ? ENGINE_EVENT_ASPECT : mainEventMapAspect;
      const heightBound = stageAspect * (window.innerHeight - EVENT_TIMELINE_PX);
      setMainEventsMapColPx(Math.max(0, Math.round(Math.min(widthBound, heightBound))));
    };
    compute();
    const ro = new ResizeObserver(compute);
    ro.observe(el);
    window.addEventListener('resize', compute);
    return () => { ro.disconnect(); window.removeEventListener('resize', compute); };
  }, [eventsTabOpen, mainEventsLayoutEl, mainEventMapAspect, mainEngineEventSeconds.length]);
  // The events tab snaps the map and its title to the viewport once scrolled near, and holds there while the
  // reader browses events. It is set before paint, so no other tab ever renders with it and snaps.
  useLayoutEffect(() => {
    if (!eventsTabOpen) return undefined;
    document.documentElement.classList.add('events-snap');
    return () => document.documentElement.classList.remove('events-snap');
  }, [eventsTabOpen]);
  // Slide the moving overlays (army icons, drop vessel, narration caption) from
  // the event's source point to its target point. Done via the Web Animations
  // API rather than CSS keyframes because @keyframes can't read the per-event
  // endpoint values; left/top are % of the frame, so this stays correct at any
  // map size. Re-runs on each selection (the elements remount with a fresh key).
  useLayoutEffect(() => {
    if (!eventsTabOpen) return;
    const focus = selectedEventFocus;
    if (!focus || !focus.travel) return;
    if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    const frame = document.querySelector('.workflow-event-map-panel .workflow-event-map-frame');
    if (!frame) return;
    const cat = selectedEventAnimCategory;
    const fromXY = { left: `${focus.from.x}%`, top: `${focus.from.y}%` };
    const toXY = { left: `${focus.to.x}%`, top: `${focus.to.y}%` };
    const slide = { duration: 2300, easing: 'cubic-bezier(0.4, 0.1, 0.5, 1)', fill: 'both' };
    const run = (sel, keyframes, opts) => {
      const el = frame.querySelector(sel);
      if (el && typeof el.animate === 'function') el.animate(keyframes, opts);
    };
    // The caption always slides with the action.
    run('.workflow-event-map-narration--travel', [fromXY, toXY], slide);
    if (cat === 'drop') {
      // Vessel crosses to the target, then vanishes (the cargo is unloaded).
      run('.workflow-event-map-vessel--travel', [
        { ...fromXY, opacity: 1, offset: 0 },
        { ...toXY, opacity: 1, offset: 0.72 },
        { ...toXY, opacity: 0, offset: 1 },
      ], { duration: 2500, easing: 'ease-in', fill: 'both' });
    } else if (cat === 'recall') {
      // Arbiter crosses to the destination; the units blink out at the source
      // and reappear at the destination as it arrives. The Arbiter rides an
      // inset stretch of the path (like the old arrow) so it doesn't sit on top
      // of the units waiting at either end.
      const lerp = (a, b, t) => ({ left: `${a.x + (b.x - a.x) * t}%`, top: `${a.y + (b.y - a.y) * t}%` });
      run('.workflow-event-map-arbiter--travel', [
        lerp(focus.from, focus.to, 0.25),
        lerp(focus.from, focus.to, 0.78),
      ], { duration: 2600, easing: 'ease-in-out', fill: 'both' });
      run('.workflow-event-map-unit-overlay', [
        { ...fromXY, opacity: 1, offset: 0 },
        { ...fromXY, opacity: 1, offset: 0.32 },
        { ...fromXY, opacity: 0, offset: 0.46 },
        { ...toXY, opacity: 0, offset: 0.6 },
        { ...toXY, opacity: 1, offset: 1 },
      ], { duration: 3200, easing: 'ease', fill: 'both' });
    } else {
      // Attack / rush / nuke: the army marches to the target.
      run('.workflow-event-map-unit-overlay--travel', [fromXY, toXY], slide);
    }
  }, [eventsTabOpen, selectedEventFocus, selectedEventAnimCategory, selectedMainGameEventKeyResolved]);
  // The located caption is centred on its focal point; near a map edge a wide
  // line would spill past the frame (which clips). Cap its width to what fits on
  // the tighter side of the point so it wraps to more lines instead of clipping.
  useLayoutEffect(() => {
    if (!eventsTabOpen) return;
    const focus = selectedEventFocus;
    const frame = document.querySelector('.workflow-event-map-panel .workflow-event-map-frame');
    const cap = frame && frame.querySelector('.workflow-event-map-narration--located');
    if (!focus || !cap) return;
    const frameW = frame.clientWidth;
    if (!frameW) return;
    const centerX = (focus.to.x / 100) * frameW;
    const avail = 2 * Math.min(centerX, frameW - centerX) - 16;
    cap.style.maxWidth = `${Math.round(Math.max(96, Math.min(240, avail)))}px`;
  }, [eventsTabOpen, selectedEventFocus, selectedMainGameEventKeyResolved, mainEventsMapColPx]);
  // Trained-units overlay (issue #122): a chip with each player's army
  // composition on their largest owned polygon at the selected event's moment.
  // Workers and Overlord are filtered out by the backend.
  //
  // Pre-indexed per-player sample arrays sorted by second, memoized once per
  // replay load, for the binary-search lookup below.
  const mainGameTrainedUnitsByPlayer = useMemo(() => {
    const timeline = Array.isArray(mainGame?.trained_units_timeline) ? mainGame.trained_units_timeline : [];
    const byPlayer = new Map();
    for (const s of timeline) {
      const pid = Number(s?.player_id);
      const sec = Number(s?.second);
      const unit = String(s?.unit_type || '');
      if (!Number.isFinite(pid) || !Number.isFinite(sec) || !unit) continue;
      if (!byPlayer.has(pid)) byPlayer.set(pid, []);
      byPlayer.get(pid).push({ sec, unit });
    }
    // The backend emits in command order, but adding build time can shuffle
    // adjacent entries when fast units precede slow ones in the same morph row.
    for (const arr of byPlayer.values()) arr.sort((a, b) => a.sec - b.sec);
    return byPlayer;
  }, [mainGame?.trained_units_timeline]);

  // Top 4 unit types by count for the event's second; everything else collapses
  // into a "+N" pill.
  const selectedMainGameTrainedUnitsByPlayer = useMemo(() => {
    const eventSec = Number(selectedMainGameEvent?.second);
    if (!Number.isFinite(eventSec)) return new Map();
    const out = new Map();
    for (const [pid, samples] of mainGameTrainedUnitsByPlayer.entries()) {
      // Binary search for the right boundary: samples with sec ≤ eventSec.
      let lo = 0;
      let hi = samples.length;
      while (lo < hi) {
        const mid = (lo + hi) >>> 1;
        if (samples[mid].sec <= eventSec) lo = mid + 1;
        else hi = mid;
      }
      if (lo === 0) continue;
      const counts = new Map();
      for (let i = 0; i < lo; i += 1) {
        const u = samples[i].unit;
        counts.set(u, (counts.get(u) || 0) + 1);
      }
      const ranked = Array.from(counts.entries())
        .map(([name, count]) => ({ name, count }))
        .sort((a, b) => (b.count - a.count) || a.name.localeCompare(b.name));
      const items = ranked.slice(0, 4);
      const more = ranked.slice(4).reduce((acc, x) => acc + x.count, 0);
      out.set(pid, { items, more });
    }
    return out;
  }, [mainGameTrainedUnitsByPlayer, selectedMainGameEvent?.second]);

  // Per-player render data anchored at the centroid of the player's chosen base,
  // in percent space. Placement is pessimistic and per-base:
  //
  //   1. Mark every base another overlay will paint on as off-limits (arrow
  //      endpoints, the townhall icon, the leave-flag base). Arrow events claim
  //      TWO bases, source and target.
  //   2. Take the player's first non-off-limits base, preferring
  //      starting → natural → other expansions.
  //   3. Anchor at its polygon centroid, or skip the chip when every owned base
  //      is off-limits.
  const selectedMainGameTrainedUnitsAnchors = useMemo(() => {
    if (!selectedMainGameEvent || !mainEventMapBounds) return [];
    if (selectedMainGameTrainedUnitsByPlayer.size === 0) return [];
    const ownership = Array.isArray(selectedMainGameEvent?.ownership) ? selectedMainGameEvent.ownership : [];
    if (ownership.length === 0) return [];

    // Hashes a polygon by its first three vertices, to test whether an ownership
    // entry is the same base as the event's base / target_base / source_base.
    const basePolygonKey = (polygon) => {
      if (!Array.isArray(polygon) || polygon.length === 0) return '';
      return polygon.slice(0, 3).map((p) => `${Math.round(Number(p?.x))}.${Math.round(Number(p?.y))}`).join('|');
    };
    const baseCenterKey = (center) => {
      if (!center) return '';
      return `c${Math.round(Number(center.x))}.${Math.round(Number(center.y))}`;
    };
    const offLimitsKeys = new Set();
    const claimBase = (base) => {
      if (!base) return;
      const pk = basePolygonKey(base.polygon);
      if (pk) offLimitsKeys.add(pk);
      const ck = baseCenterKey(base.center);
      if (ck) offLimitsKeys.add(ck);
    };
    // event.base is always off-limits — it's where the action's primary
    // overlay (arrow target, expansion icon, leave flag, recall source,
    // drop destination) is painted.
    claimBase(selectedMainGameEvent.base);
    // For arrow events, the source side is also off-limits.
    // - Recall: event.target_base is the inferred Arbiter destination
    //   (gets the Arbiter overlay).
    // - Drop: event.source_base is the loading base (gets the units
    //   overlay); event.target_base is the destination (gets the vessel
    //   overlay, plus duplicates event.base).
    // - Attack/scout/rush/nuke: the arrow originates from the actor's
    //   start base, which sits in event.ownership too — we approximate
    //   by claiming the polygon underneath selectedMainGameArrow.from.
    claimBase(selectedMainGameEvent.target_base);
    claimBase(selectedMainGameEvent.source_base);
    // For attack/scout/rush/nuke events the source isn't a discrete base
    // field — find the ownership entry whose center is closest to the
    // arrow's from-anchor in percent space, and mark it off-limits.
    if (selectedMainGameArrow?.from && !selectedMainGameEvent.source_base) {
      let bestEntry = null;
      let bestDist = Infinity;
      for (const entry of ownership) {
        const c = polygonCenter(entry?.base?.polygon) || entry?.base?.center;
        const cp = c ? mapPointToPercent(c, mainEventMapBounds) : null;
        if (!cp) continue;
        const d = distanceBetween(cp, selectedMainGameArrow.from);
        if (d < bestDist) {
          bestDist = d;
          bestEntry = entry;
        }
      }
      if (bestEntry && bestDist < 8) claimBase(bestEntry.base);
    }
    // Alliance overlay: every base anchoring a 🤝 arrow is off-limits so
    // the player's trained-units chip moves to a different owned base
    // (preserving production info when one exists, hiding when it doesn't).
    if (selectedMainGameAllianceOverlay?.consumedBases) {
      for (const b of selectedMainGameAllianceOverlay.consumedBases) claimBase(b);
    }

    const isOffLimits = (base) => {
      if (!base) return true;
      const pk = basePolygonKey(base.polygon);
      if (pk && offLimitsKeys.has(pk)) return true;
      const ck = baseCenterKey(base.center);
      if (ck && offLimitsKeys.has(ck)) return true;
      return false;
    };

    const ownedByPlayer = new Map();
    for (const entry of ownership) {
      const pid = Number(entry?.owner?.player_id || 0);
      if (!pid) continue;
      if (!entry?.base?.polygon) continue;
      if (!ownedByPlayer.has(pid)) ownedByPlayer.set(pid, []);
      ownedByPlayer.get(pid).push(entry);
    }

    const playerIDs = Array.from(ownedByPlayer.keys()).sort((a, b) => a - b);
    const out = [];

    for (const pid of playerIDs) {
      const composition = selectedMainGameTrainedUnitsByPlayer.get(pid);
      if (!composition || composition.items.length === 0) continue;

      const bases = ownedByPlayer.get(pid) || [];
      if (bases.length === 0) continue;

      // Priority: starting → natural → other expansions (by polygon
      // bounding-box area as a stable tiebreak). Skip off-limits bases
      // AND any base whose centroid would land within 9% of the arrow
      // segment (the arrow is the event's primary visual — adjacent
      // bases sometimes put a chip uncomfortably close to the line).
      const ranked = [...bases].sort((a, b) => {
        const ak = String(a.base?.kind || '').toLowerCase();
        const bk = String(b.base?.kind || '').toLowerCase();
        const rank = (k) => (k === 'starting' ? 0 : k === 'natural' ? 1 : 2);
        const r = rank(ak) - rank(bk);
        if (r !== 0) return r;
        return polygonBoundingBoxArea(b.base.polygon) - polygonBoundingBoxArea(a.base.polygon);
      });
      const ARROW_AVOID_PCT = 9;
      const arrowFrom = selectedMainGameArrow?.from || null;
      const arrowTo = selectedMainGameArrow?.to || null;
      // Alliance overlay segments base→midpoint per pair — chips should also
      // stay clear of these so 🤝 + arrows aren't covered by production icons.
      const allianceSegments = (selectedMainGameAllianceOverlay?.pairs || []).flatMap((pair) => ([
        [pair.a.from, pair.mid],
        [pair.b.from, pair.mid],
      ]));
      let anchorBase = null;
      let point = null;
      for (const b of ranked) {
        if (isOffLimits(b.base)) continue;
        const cRaw = polygonCenter(b.base.polygon) || b.base.center;
        if (!cRaw) continue;
        const pct = mapPointToPercent(cRaw, mainEventMapBounds);
        if (!pct) continue;
        if (arrowFrom && arrowTo) {
          const d = distanceToSegment(pct, arrowFrom, arrowTo);
          if (d < ARROW_AVOID_PCT) continue;
        }
        let tooClose = false;
        for (const [from, to] of allianceSegments) {
          if (distanceToSegment(pct, from, to) < ARROW_AVOID_PCT) { tooClose = true; break; }
        }
        if (tooClose) continue;
        anchorBase = b;
        point = pct;
        break;
      }
      if (!anchorBase || !point) continue;

      out.push({
        playerID: pid,
        color: playerColorToCss(anchorBase.owner?.color),
        point,
        items: composition.items,
        more: composition.more,
      });
    }

    return out;
  }, [
    selectedMainGameEvent,
    mainEventMapBounds,
    selectedMainGameTrainedUnitsByPlayer,
    selectedMainGameArrow,
    selectedMainGameAllianceOverlay,
  ]);

  const mainPlayerNameWidthCh = useMemo(() => {
    const longestNameLength = mainGamePlayers.reduce((longest, player) => {
      const nameLength = String(rawName(player)).trim().length;
      return Math.max(longest, nameLength);
    }, 0);
    if (!longestNameLength) return 15;
    return Math.max(12, Math.min(24, longestNameLength + 3));
  }, [mainGamePlayers]);
  const mainPlayersById = useMemo(
    () => new Map(mainGamePlayers.map((player) => [player.player_id, player])),
    [mainGamePlayers],
  );
  const mainEventRaceByPlayerID = useMemo(
    () => new Map(mainGamePlayers.map((player) => [Number(player?.player_id || 0), String(player?.race || '').trim()])),
    [mainGamePlayers],
  );
  // The events in the order the timeline shows them, each with what its tick needs.
  const mainMomentPlayers = useMemo(() => mainGamePlayers.map((p) => ({ player_id: p.player_id, name: p.name, css: playerColorToCss(p.color), race: p.race, team: p.team })), [mainGamePlayers]);
  const mainEventStops = useMemo(() => topicFilteredGameEvents.map((event, idx) => ({
    key: gameEventTopicKey(idx),
    second: Number(event.second) || 0,
    event,
    why: Boolean(event.why),
    label: `${formatDuration(event.second)} ${gameEventDescription(event, markerRegistry)}`,
    icon: timelineIcon(event, mainEventRaceByPlayerID, markerRegistry),
  })), [topicFilteredGameEvents, mainEventRaceByPlayerID, markerRegistry]);
  const [mainEventArrow, setMainEventArrow] = useState('');
  const mainEventArrowRelease = useRef(0);
  const [mainClipSecond, setMainClipSecond] = useState(null);
  const [mainClipCameras, setMainClipCameras] = useState(null);
  const [mainFreeSecond, setMainFreeSecond] = useState(null);
  const [mainFreeFocus, setMainFreeFocus] = useState(null);
  const enterMainFree = useCallback((second, focus = null) => {
    const at = Math.max(0, Math.round(second));
    setMainClipCameras(null);
    setMainClipSecond(at);
    setMainFreeSecond(at);
    setMainFreeFocus(focus);
  }, []);
  const mainMomentsOpen = Boolean(featureFlags?.hd_clips) && mainEngineEventSeconds.length > 0;
  // openMainMoment plays the game in the Replay Viewer from a little before a player finished making subject,
  // centred on where it was made, so the reader sees it finish. With no place known it opens at the time alone.
  const openMainMoment = useCallback(async ({ playerId, subject, second }) => {
    const replayId = mainGame?.replay_id;
    if (!replayId) return;
    const at = Math.max(0, Math.round(Number(second) || 0));
    const where = playerId != null && subject ? await api.getEngineWhere(replayId, { playerId, subject, second: at }).catch(() => null) : null;
    const done = where ? where.done : at;
    setMainGameTab('events');
    enterMainFree(Math.max(0, done - MOMENT_LEAD_SECONDS), where ? { x: where.x, y: where.y } : null);
    window.scrollTo({ top: 0 });
  }, [mainGame?.replay_id, enterMainFree]);
  const selectMainEvent = useCallback((key) => {
    setMainFreeSecond(null);
    setMainSelectedGameEventKey(key);
  }, []);
  // Picking another event leaves free mode; the first event chosen as the viewer opens does not, so a moment
  // opened from another tab stays on.
  const lastMainEventKey = useRef('');
  useEffect(() => {
    const was = lastMainEventKey.current;
    lastMainEventKey.current = selectedMainGameEventKeyResolved;
    if (!was) return;
    setMainClipSecond(null);
    setMainClipCameras(null);
    setMainFreeSecond(null);
  }, [selectedMainGameEventKeyResolved]);
  useEffect(() => {
    lastMainEventKey.current = '';
    setMainClipSecond(null);
    setMainClipCameras(null);
    setMainFreeSecond(null);
  }, [mainGame?.replay_id]);
  useEffect(() => () => clearTimeout(mainEventArrowRelease.current), []);
  const stepMainEvent = useCallback((dir) => {
    setMainFreeSecond(null);
    if (mainEventStops.length === 0) return;
    if (Number.isFinite(mainFreeSecond)) {
      const at = Number.isFinite(mainClipSecond) ? mainClipSecond : mainFreeSecond;
      const nearest = dir > 0
        ? mainEventStops.find((stop) => stop.second > at) || mainEventStops[mainEventStops.length - 1]
        : [...mainEventStops].reverse().find((stop) => stop.second < at) || mainEventStops[0];
      setMainSelectedGameEventKey(nearest.key);
      return;
    }
    const cur = mainEventStops.findIndex((stop) => stop.key === selectedMainGameEventKeyResolved);
    const next = cur < 0 ? (dir > 0 ? 0 : mainEventStops.length - 1) : Math.min(mainEventStops.length - 1, Math.max(0, cur + dir));
    setMainSelectedGameEventKey(mainEventStops[next].key);
  }, [mainEventStops, selectedMainGameEventKeyResolved, mainFreeSecond, mainClipSecond]);
  const [mainPaused, setMainPaused] = useState(false);
  const [mainMuted, setMainMuted] = useState(true);
  const mainManual = Number.isFinite(mainFreeSecond);
  // In Auto-cam the game plays on as in Manual, under a camera that moves itself: the Observer's, or a
  // player's own (mainAutoPov is OBSERVER or that player's id). Leaving the free views leaves it.
  const [mainAutoPov, setMainAutoPov] = useState(null);
  const [mainAutoZoom, setMainAutoZoom] = useState(1);
  useEffect(() => { if (!mainManual) setMainAutoPov(null); }, [mainManual]);
  const mainViewMode = !mainManual ? 'events' : mainAutoPov != null ? 'auto' : 'manual';
  const mainPovPlayers = useMemo(() => mainGamePlayers.map((p) => ({ id: p.player_id, name: p.name, css: playerColorToCss(p.color) })), [mainGamePlayers]);
  const mainPlayerIdsKey = mainPovPlayers.map((p) => p.id).join(',');
  const mainAutoCam = useMemo(
    () => (mainAutoPov == null ? null : createAutoCam({ pov: mainAutoPov, playerIds: mainPlayerIdsKey ? mainPlayerIdsKey.split(',').map(Number) : [] })),
    [mainAutoPov, mainPlayerIdsKey, mainGame?.replay_id],
  );
  const zoomMainAutoCam = useCallback((factor) => setMainAutoZoom((z) => Math.min(3, Math.max(0.5, z * factor))), []);
  const [mainCycleLit, setMainCycleLit] = useState(false);
  const mainCycleLitRelease = useRef(0);
  useEffect(() => () => clearTimeout(mainCycleLitRelease.current), []);
  const lightMainCycleKey = useCallback(() => {
    setMainCycleLit(true);
    clearTimeout(mainCycleLitRelease.current);
    mainCycleLitRelease.current = setTimeout(() => setMainCycleLit(false), 700);
  }, []);
  const toggleMainPaused = useCallback(() => setMainPaused((p) => !p), []);
  const toggleMainMuted = useCallback(() => {
    unlockAudio();
    setMainMuted((m) => !m);
  }, []);
  // The Replay Viewer's minimap and unit panel read what plays from mainStage; mainSelectedUnit is the unit
  // picked on the map (its index + 1), for the game being watched.
  const mainStage = useRef({});
  const [mainSelectedUnit, setMainSelectedUnit] = useState(0);
  useEffect(() => { setMainSelectedUnit(0); }, [mainGame?.replay_id]);
  const clearMainSelectedUnit = useCallback(() => setMainSelectedUnit(0), []);
  const [mainMusic, setMainMusic] = useState(false);
  const [mainShort, setMainShort] = useState(false);
  const toggleMainMusic = useCallback(() => {
    unlockAudio();
    setMainMusic((m) => !m);
  }, []);
  const viewerMusic = useRef(null);
  useEffect(() => () => viewerMusic.current?.dispose(), []);
  // Manual and Auto-cam play the game on from where it is, under the reader's camera or one that moves itself;
  // Events goes back to the event nearest.
  const setMainViewMode = useCallback((mode, pov = OBSERVER) => {
    const at = Number.isFinite(mainClipSecond) ? mainClipSecond : Number(selectedMainGameEvent?.second) || 0;
    if (mode === 'manual' || mode === 'auto') {
      setMainAutoPov(mode === 'auto' ? pov : null);
      if (!mainManual) enterMainFree(at);
      return;
    }
    setMainAutoPov(null);
    if (!mainManual || mainEventStops.length === 0) return;
    const nearest = mainEventStops.reduce((best, stop) => (Math.abs(stop.second - at) < Math.abs(best.second - at) ? stop : best));
    setMainFreeSecond(null);
    setMainSelectedGameEventKey(nearest.key);
  }, [mainClipSecond, selectedMainGameEvent, mainManual, mainEventStops, enterMainFree]);
  // V steps through every view: Events, the Observer, each player's own, then Manual; Shift+V goes back.
  const mainViewStops = useMemo(() => [
    { mode: 'events' },
    { mode: 'auto', pov: OBSERVER },
    ...mainPovPlayers.map((p) => ({ mode: 'auto', pov: p.id })),
    { mode: 'manual' },
  ], [mainPovPlayers]);
  const cycleMainView = useCallback((dir) => {
    const cur = mainViewStops.findIndex((v) => v.mode === mainViewMode && (v.mode !== 'auto' || v.pov === mainAutoPov));
    const next = mainViewStops[(Math.max(0, cur) + dir + mainViewStops.length) % mainViewStops.length];
    setMainViewMode(next.mode, next.pov);
  }, [mainViewStops, mainViewMode, mainAutoPov, setMainViewMode]);
  const pickMainView = useCallback((mode, pov) => {
    setMainViewMode(mode, pov);
    lightMainCycleKey();
  }, [setMainViewMode, lightMainCycleKey]);
  const [playsReview, setPlaysReview] = useState(null);
  // A click on the minimap takes the camera there, leaving Auto-cam for the reader's own camera.
  const lookMainMinimap = useCallback((pt) => {
    if (mainAutoPov != null) setMainAutoPov(null);
    mainStage.current.lookAt?.(pt);
  }, [mainAutoPov]);
  // The music is the race of the player Auto-cam follows, else the first player's, as the game plays it.
  const mainMusicRace = (mainGamePlayers.find((p) => p.player_id === mainAutoPov) || mainGamePlayers[0])?.race || '';
  const mainMusicOn = mainMusic && mainMomentsOpen && mainGameTab === 'events' && !mainPaused;
  useEffect(() => {
    if (!mainMusicOn) {
      viewerMusic.current?.pause();
      return;
    }
    if (!viewerMusic.current) viewerMusic.current = createViewerMusic();
    viewerMusic.current.play(mainMusicRace, Number(mainGame?.replay_id) || 1);
  }, [mainMusicOn, mainMusicRace, mainGame?.replay_id]);
  // In Events each event plays once and the next follows; the last one stays. A play under review plays to its
  // end and over again, so overlapping events cannot cut it short.
  const reviewingPlay = Boolean(playsReview?.queue?.length);
  const mainAutoplay = mainMomentsOpen && !mainManual && !reviewingPlay;
  const advanceMainEvent = useCallback(() => {
    if (!mainAutoplay) return;
    const cur = mainEventStops.findIndex((stop) => stop.key === selectedMainGameEventKeyResolved);
    if (cur >= 0 && cur < mainEventStops.length - 1) setMainSelectedGameEventKey(mainEventStops[cur + 1].key);
  }, [mainAutoplay, mainEventStops, selectedMainGameEventKeyResolved]);
  // An event still playing when the next one starts gives way to it there, rather than showing the start of
  // the next one again once it ends.
  useEffect(() => {
    if (!mainAutoplay || mainPaused || !Number.isFinite(mainClipSecond)) return;
    const cur = mainEventStops.findIndex((stop) => stop.key === selectedMainGameEventKeyResolved);
    const next = cur >= 0 ? mainEventStops[cur + 1] : null;
    const playing = clipWindow(selectedMainGameEvent);
    // A second from past this event's own clip is the clip before it still reporting, not this one running on.
    if (playing && mainClipSecond > secondAt(playing.to)) return;
    if (next && next.second > mainEventStops[cur].second && mainClipSecond >= next.second) advanceMainEvent();
  }, [mainAutoplay, mainPaused, mainClipSecond, mainEventStops, selectedMainGameEventKeyResolved, advanceMainEvent, selectedMainGameEvent]);
  const mainNextStopEvent = useMemo(() => {
    const cur = mainEventStops.findIndex((stop) => stop.key === selectedMainGameEventKeyResolved);
    return cur >= 0 ? mainEventStops[cur + 1]?.event || null : null;
  }, [mainEventStops, selectedMainGameEventKeyResolved]);
  const mainEventHasClip = Boolean(clipWindow(selectedMainGameEvent));
  useEffect(() => {
    if (!eventsTabOpen || !mainAutoplay || mainPaused || mainEventHasClip) return undefined;
    const timer = setTimeout(advanceMainEvent, STILL_EVENT_MS);
    return () => clearTimeout(timer);
  }, [eventsTabOpen, mainAutoplay, mainPaused, mainEventHasClip, advanceMainEvent]);
  // Left/Right step through the events; the step buttons beside the progress bar light up with them, so the keys teach
  // themselves. In Manual the arrows move the camera instead. P pauses. Ignored while typing in a text field.
  useEffect(() => {
    if (!eventsTabOpen) return undefined;
    const handler = (e) => {
      const target = e.target;
      const tag = String(target?.tagName || '').toLowerCase();
      if (target?.isContentEditable || tag === 'input' || tag === 'textarea' || tag === 'select') return;
      if ((e.key === 'p' || e.key === 'P') && mainMomentsOpen && !e.metaKey && !e.ctrlKey && !e.altKey) {
        e.preventDefault();
        toggleMainPaused();
        return;
      }
      if ((e.key === 'v' || e.key === 'V') && mainMomentsOpen && !e.metaKey && !e.ctrlKey && !e.altKey) {
        e.preventDefault();
        cycleMainView(e.shiftKey ? -1 : 1);
        return;
      }
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
      if (mainManual) return;
      e.preventDefault();
      const dir = e.key === 'ArrowRight' ? 1 : -1;
      stepMainEvent(dir);
      setMainEventArrow(dir > 0 ? 'next' : 'prev');
      clearTimeout(mainEventArrowRelease.current);
      mainEventArrowRelease.current = setTimeout(() => setMainEventArrow(''), 160);
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [eventsTabOpen, stepMainEvent, mainManual, mainMomentsOpen, toggleMainPaused, cycleMainView]);
  // The event's title sits on its map; an event with no place of its own (a game phase, the openers) has it
  // in the middle. Game time is the progress bar along the stage, not part of the title.
  const stageEventType = normalizeEventType(selectedMainGameEvent?.type);
  const openersTitle = t(isTeamGame ? 'events.stageTitle.openers' : 'events.stageTitle.openersNoTeams');
  const allOpeners = stageEventType === 'bo_openers' && !selectedMainGameEvent?.engine;
  const stageTitle = !selectedMainGameEvent ? null
    : allOpeners ? openersTitle
      : renderGameEventDescription(selectedMainGameEvent, markerRegistry, mainEventRaceByPlayerID);
  const stageTitleText = !selectedMainGameEvent ? ''
    : allOpeners ? openersTitle
      : String(gameEventDescription(selectedMainGameEvent, markerRegistry) || '');
  const stageTitleCentered = allOpeners || !selectedMainGameEvent?.engine?.region;
  const highlights = useHighlights(Boolean(featureFlags?.hd_clips));
  const [videoModal, setVideoModal] = useState(null);
  const clipTitleOf = (event) => String(gameEventDescription(event, markerRegistry) || '');
  const mainPlayerShowsPlays = Boolean(featureFlags?.hd_clips) && String(mainPlayer?.player_name || '').endsWith(YOU_MARKER);
  const stageClipEvent = Boolean(featureFlags?.hd_clips) && mainViewMode === 'events' && selectedMainGameEvent && clipWindow(selectedMainGameEvent) && mainGame?.map_width_pixels
    && (mainGame.game_events || []).some((e) => eventHighlightKey(0, e) === eventHighlightKey(0, selectedMainGameEvent)) ? selectedMainGameEvent : null;
  const stageClipStarred = stageClipEvent ? highlights.isStarred(mainGame.replay_id, stageClipEvent) : false;
  const openVideo = (modal) => {
    setVideoModal({ ...modal, wasPaused: mainPaused });
    setMainPaused(true);
  };
  const closeVideo = () => {
    setMainPaused(Boolean(videoModal?.wasPaused));
    setVideoModal(null);
  };
  const downloadStageClip = () => {
    const source = clipSource({ key: 'clip', replayId: mainGame.replay_id, event: stageClipEvent, game: mainGame, title: stageTitleText });
    openVideo({ reel: false, sources: [source], track: musicFor(source.race) });
  };
  const removeFromReel = (item) => {
    setVideoModal((m) => (m ? { ...m, sources: m.sources.filter((x) => x.key !== item.key) } : m));
    highlights.star(item.replayId, item.event, false).catch(() => {});
  };
  const startPlaysReview = (order) => {
    setPlaysReview({ order, loading: true, queue: [], index: 0 });
    api.getPlaysReview({ order })
      .then((queue) => {
        const after = queue.findLastIndex((q) => q.verdict) + 1;
        const index = after < queue.length ? after : Math.max(0, queue.findIndex((q) => !q.verdict));
        setPlaysReview({ order, queue, index });
      })
      .catch(() => setPlaysReview({ order, queue: [], index: 0 }));
  };
  useEffect(() => {
    const order = new URLSearchParams(window.location.search).get('review');
    if (['top', 'random', 'kinds'].includes(order)) startPlaysReview(order);
  }, []); // eslint-disable-line react-hooks/exhaustive-deps
  const reviewItem = playsReview?.queue[playsReview.index];
  useEffect(() => {
    if (reviewItem) openMainGame(reviewItem.game.replay_id, { initialEvent: reviewItem.event });
  }, [reviewItem?.key]); // eslint-disable-line react-hooks/exhaustive-deps
  const judgePlay = (item, judged) => {
    api.savePlayReview({
      key: item.key,
      ...judged,
      order: playsReview?.order,
      rank: item.rank,
      score: item.score,
      replay_id: item.game.replay_id,
      map: item.game.map_name,
      type: item.event.type,
      second: item.event.second,
      actor_player_id: item.event.actor?.player_id,
      outcome: item.event.outcome || null,
      camera_mode: mainViewMode,
    }).catch(() => {});
    setPlaysReview((r) => (r ? { ...r, queue: r.queue.map((q) => (q.key === item.key ? { ...q, verdict: judged.verdict } : q)) } : r));
  };
  const openReel = async () => {
    const sources = await highlightSources(highlights.list, clipTitleOf);
    openVideo({ reel: true, sources, track: reelTrack(sources) });
  };
  const stageProgress = selectedMainGameEvent && Number(mainGame?.duration_seconds) > 0
    ? Math.min(1, Math.max(0, Number(selectedMainGameEvent.second || 0) / Number(mainGame.duration_seconds)))
    : null;
  const hasTeamInfo = useMemo(() => {
    const uniqueTeams = new Set(mainGamePlayers.map((player) => player.team));
    return uniqueTeams.size > 1;
  }, [mainGamePlayers]);
  const [mainEventMapPanelEl, setMainEventMapPanelEl] = useState(null);
  const hoverSummaryBase = (overlay, e) => {
    if (!overlay || !summaryMapEl) { setSummaryBaseHover(null); return; }
    const box = summaryMapEl.getBoundingClientRect();
    setSummaryBaseHover({ x: e.clientX - box.left, y: e.clientY - box.top, name: overlay.ownerName, color: overlay.ownerColor });
  };
  // Hover tooltip for the Game Events map: surfaces the owner (and base) of the
  // polygon under the cursor without crowding the map with always-on labels.
  const [mainEventMapHover, setMainEventMapHover] = useState(null);
  const updateMainEventMapHover = (event, payload) => {
    if (!mainEventMapPanelEl) return;
    const rect = mainEventMapPanelEl.getBoundingClientRect();
    setMainEventMapHover({
      x: event.clientX - rect.left + 12,
      y: event.clientY - rect.top + 12,
      ...payload,
    });
  };
  const clearMainEventMapHover = () => setMainEventMapHover(null);

  const mainCarrierEvent = useMemo(
    () => (Array.isArray(mainGame?.game_events) ? mainGame.game_events : []).find((e) => e?.type === 'carrier_switch' && e?.carrier_reaction) || null,
    [mainGame?.game_events],
  );
  const mainHydraEvent = useMemo(
    () => (Array.isArray(mainGame?.game_events) ? mainGame.game_events : []).find((e) => e?.type === 'hydra_bust' && e?.hydra_timings) || null,
    [mainGame?.game_events],
  );
  const mainHasMutaliskTiming = Array.isArray(mainGame?.mutalisk_timing_chart) && mainGame.mutalisk_timing_chart.length > 0;
  const mainTimingViews = [
    'all',
    ...(mainCarrierEvent ? ['carrier'] : []),
    ...(mainHydraEvent ? ['hydra'] : []),
    ...(mainHasMutaliskTiming ? ['mutalisk'] : []),
    ...(mainSupplyFromEngine ? [] : ['supply']),
  ];
  const mainTimingView = mainTimingViews.includes(mainTimingCategory) ? mainTimingCategory : 'all';

  // `view` selects the universe ('all' / 'units' / 'buildings') and
  // productionSubFilter narrows further. Under 'all', tier filters target the union
  // of UNIT_TIER_MAP and BUILDING_TIER_MAP, and 'defenses' is building-only so it
  // filters units out.
  const filterProductionEntries = (entries, view) => {
    const mode = productionSubFilter;
    const nameNeedle = String(productionNameFilter).trim().toLowerCase();
    return (entries || []).filter((entry) => {
      const unitType = String(entry?.unit_type || '');
      const key = normalizeUnitName(unitType);
      const isBuilding = (typeof entry?.is_building === 'boolean')
        ? entry.is_building
        : BUILDING_TYPE_KEYS.has(key);
      if (view === 'units' && isBuilding) return false;
      if (view === 'buildings' && !isBuilding) return false;
      if (nameNeedle && !unitType.toLowerCase().includes(nameNeedle)) return false;
      if (mode === 'all') return true;
      if (mode === 'workers') return !isBuilding && WORKER_UNIT_KEYS.has(key);
      if (mode === 'non-workers') return !isBuilding && !WORKER_UNIT_KEYS.has(key);
      if (mode === 'spellcasters') return !isBuilding && SPELLCASTER_UNIT_KEYS.has(key);
      if (mode === 'defenses') return isBuilding && DEFENSIVE_BUILDING_KEYS.has(key);
      if (mode === 'tier-1') return isBuilding ? BUILDING_TIER_MAP[key] === 1 : UNIT_TIER_MAP[key] === 1;
      if (mode === 'tier-2') return isBuilding ? BUILDING_TIER_MAP[key] === 2 : UNIT_TIER_MAP[key] === 2;
      if (mode === 'tier-3') return isBuilding ? BUILDING_TIER_MAP[key] === 3 : UNIT_TIER_MAP[key] === 3;
      return true;
    });
  };

  const mainGamesTotalPages = Math.max(1, Math.ceil((Number(mainGamesTotal) || 0) / MAIN_GAMES_PAGE_SIZE));
  const mainGamesFrom = mainGames.length === 0 ? 0 : ((mainGamesPage - 1) * MAIN_GAMES_PAGE_SIZE) + 1;
  const mainGamesTo = mainGames.length === 0
    ? 0
    : Math.min((mainGamesPage - 1) * MAIN_GAMES_PAGE_SIZE + mainGames.length, Number(mainGamesTotal) || 0);
  // Scale the Games bar to the largest value on THIS page, so the column reads
  // as a quantity. That is what the rank palette was gesturing at and could not
  // deliver: 15 categorical hues cannot be ordered by eye.
  const mainPlayersMaxGames = mainPlayers.reduce(
    (max, player) => Math.max(max, Number(player.games_played || 0)),
    0,
  );
  const mainPlayersTotalPages = Math.max(1, Math.ceil((Number(mainPlayersTotal) || 0) / MAIN_PLAYERS_PAGE_SIZE));
  const mainPlayersFrom = mainPlayers.length === 0 ? 0 : ((mainPlayersPage - 1) * MAIN_PLAYERS_PAGE_SIZE) + 1;
  const mainPlayersTo = mainPlayers.length === 0
    ? 0
    : Math.min((mainPlayersPage - 1) * MAIN_PLAYERS_PAGE_SIZE + mainPlayers.length, Number(mainPlayersTotal) || 0);
  const toggleShowFeaturedPros = () => {
    setShowFeaturedPros((prev) => {
      saveShowFeaturedPros(!prev);
      return !prev;
    });
  };
  const playersOmnibarAxes = useMemo(() => buildPlayersOmnibarAxes(t), [t]);
  const playersOmnibarStateLabels = useMemo(() => buildPlayersOmnibarStateLabels(t), [t]);
  const renderFeaturedToggle = (count) => (
    <label className="workflow-featured-toggle" title={t('players.featuredToggleTip')}>
      <input type="checkbox" checked={showFeaturedPros} onChange={toggleShowFeaturedPros} />
      <span>{count ? t('players.showFeaturedCount', { count }) : t('players.showFeatured')}</span>
    </label>
  );
  const mainPlayersSortIndicator = (sortBy) => {
    if (mainPlayersSortBy !== sortBy) return '';
    return mainPlayersSortDir === 'asc' ? '↑' : '↓';
  };

  if (stopped) {
    return (
      <div className="app app-stopped">
        <div className="app-stopped-card">
          <div className="app-stopped-icon">⏻</div>
          <h1>{t('stopped.title')}</h1>
          <p>{t('stopped.body')}</p>
          <p className="app-stopped-hint">{t('stopped.hint')}</p>
        </div>
      </div>
    );
  }

  return (
    <CountryFlagOverrideContext.Provider value={countryCodeOverrides}>
    <div className={`app${playsReview?.queue.length ? ' app--reviewing' : ''}`}>
      {playsReview?.loading || (playsReview && !playsReview.queue.length) ? (
        <div className="plays-review plays-review--note">
          <span>{t(playsReview.loading ? 'review.loading' : 'review.empty')}</span>
          <button type="button" className="plays-review-close" onClick={() => setPlaysReview(null)} aria-label={t('review.close')}>×</button>
        </div>
      ) : null}
      {playsReview?.queue.length ? (
        <PlaysReview
          queue={playsReview.queue}
          index={playsReview.index}
          onIndex={(index) => setPlaysReview((r) => (r ? { ...r, index } : r))}
          onVerdict={judgePlay}
          onClose={() => setPlaysReview(null)}
        />
      ) : null}
      {videoModal ? (
        <VideoExportModal
          key={videoModal.reel ? 'reel' : 'clip'}
          sources={videoModal.sources}
          reel={videoModal.reel}
          version={currentVersion}
          defaultTrack={videoModal.track}
          raceName={(race) => t(`race.${race}`)}
          onClose={closeVideo}
          onRemove={videoModal.reel ? removeFromReel : undefined}
          onSave={videoModal.reel ? (items) => { highlights.save(items).catch(() => {}); } : undefined}
        />
      ) : null}
      <div className={`dashboard-container${activeView === 'games' ? ' dashboard-container--full' : ''}`}>
        <div className="workflow-nav workflow-nav-app">
          <div className="workflow-nav-group">
            <button type="button" className={`btn-manage ${activeView === 'games' ? 'workflow-nav-active' : ''}`} onClick={() => navigateMainView('games')}>{t('nav.games')}</button>
            {gamingSession?.you_player_key ? (
              <button
                type="button"
                className={`btn-manage ${activeView === 'player' && selectedPlayerKey === gamingSession.you_player_key ? 'workflow-nav-active' : ''}`}
                onClick={() => openMainPlayer(gamingSession.you_player_key)}
              >
                {t('nav.you')}
              </button>
            ) : null}
            <button type="button" className={`btn-manage ${activeView === 'players' ? 'workflow-nav-active' : ''}`} onClick={() => navigateMainView('players')}>{t('nav.players')}</button>
            {gamingSession?.has_session ? (
              <button
                type="button"
                className={`btn-manage ${activeView === 'session' ? 'workflow-nav-active' : ''}`}
                onClick={() => navigateMainView('session')}
              >
                {gamingSession.active ? t('nav.session') : t('nav.lastSession')}
              </button>
            ) : null}
          </div>
          <div className="workflow-nav-group">
            <button
              type="button"
              onClick={() => openSettings('folder')}
              className="workflow-nav-text-action"
            >
              {t('nav.settings')}
              {!showGlobalReplayFilter && isLibraryLoading(libraryStatus) ? (
                <span className="ingest-running-badge tip-below" data-tip={t('library.readingFolderTip')}>
                  {formatLoadingShortWith(t)}
                </span>
              ) : null}
            </button>
          </div>
          <div className="workflow-nav-group workflow-nav-group-right">
            {update && !updateDismissed ? (
              <UpdateNotice update={update} onDismiss={() => { saveDismissedUpdate(updateLatest); setDismissedUpdate(updateLatest); }} />
            ) : null}
            {sbStatus ? (
              <span
                className={`bnet-pill sb-pill sb-pill--${sbStatus.recent ? 'recent' : 'idle'} tip-below`}
                data-tip={t(sbStatus.recent ? 'sb.tip.recent' : 'sb.tip.idle') + sbTipSuffix}
              >
                <span className="bnet-pill-dot" />
                SC:R
              </span>
            ) : null}
            {showBnetPill ? (
            <button
              type="button"
              className={`bnet-pill bnet-pill--${bnetDisabled ? 'disabled' : bnetState} tip-below`}
              data-tip={
                (bnetDisabled ? t('bnet.tip.disabled')
                : bnetState === 'reconnecting' ? t('bnet.tip.scanning')
                : bnetState === 'connected' ? t('bnet.tip.connected')
                : bnetState === 'offline' ? t('bnet.tip.offline')
                : t('bnet.tip.notDetected')) + bnetTipSuffix
              }
              onClick={handleBnetToggle}
              disabled={bnetState === 'reconnecting'}
            >
              <span className="bnet-pill-dot" />
              {bnetDisabled ? t('bnet.pill.off')
                : bnetState === 'reconnecting' ? t('bnet.pill.scanning')
                : bnetState === 'connected' ? 'SC:R'
                : bnetState === 'offline' ? t('bnet.pill.offline')
                : 'SC:R'}
            </button>
            ) : null}
            <button
              type="button"
              onClick={handleQuit}
              className="workflow-nav-text-action workflow-nav-quit tip-below"
              data-tip={t('quit.tip')}
            >
              {t('quit.button')}
            </button>
          </div>
        </div>

        {error && (
          <div className="error-message" role="alert">
            <span className="error-message-text">{error}</span>
            <button
              type="button"
              className="error-message-dismiss"
              aria-label={t('errors.dismiss')}
              title={t('common.dismiss')}
              onClick={() => setError(null)}
            >
              ×
            </button>
          </div>
        )}

        {activeView === 'games' && (
          <div className="workflow-panel">
            <FilterOmnibar
              filterOptions={mainGamesFilterOptions}
              selected={mainGamesFilters}
              total={mainGamesTotal}
              onToggle={toggleMainGameMultiFilter}
              onClear={clearMainGamesFilters}
              loading={libraryLoading}
              textFilter={{
                value: mainGamesFilters.name,
                onChange: (value) => {
                  setMainGamesPage(1);
                  setMainGamesFilters((prev) => ({ ...prev, name: value }));
                },
                placeholder: t('games.filterPlaceholder'),
              }}
            />
            {mainGamesLoading ? (
              <div className="loading">{t('games.loading')}</div>
            ) : (
              <>
                {mainGamesEngineStale > 0 ? (
                  <button
                    type="button"
                    className="engine-refresh-chip"
                    onClick={() => { void loadMainGames({ page: mainGamesPage, filters: mainGamesFilters }); }}
                  >
                    {t.plural('engine.updated', mainGamesEngineStale)}
                  </button>
                ) : null}
                {renderGamesListTable({
                  games: mainGames,
                  tableRef: mainGamesTableRef,
                  selectedId: selectedReplayId,
                })}
                <div className="workflow-pagination-row workflow-pagination-row-centered">
                  <button
                    type="button"
                    className="btn-switch"
                    disabled={mainGamesPage <= 1 || mainGamesLoading}
                    onClick={() => setMainGamesPage((prev) => Math.max(1, prev - 1))}
                    aria-label={t('pagination.previous')}
                  >
                    {'<'}
                  </button>
                  <span>{t('pagination.range', { from: mainGamesFrom, to: mainGamesTo, total: mainGamesTotal })}</span>
                  <button
                    type="button"
                    className="btn-switch"
                    disabled={mainGamesPage >= mainGamesTotalPages || mainGamesLoading}
                    onClick={() => setMainGamesPage((prev) => Math.min(mainGamesTotalPages, prev + 1))}
                    aria-label={t('pagination.next')}
                  >
                    {'>'}
                  </button>
                </div>
              </>
            )}
          </div>
        )}

        {activeView === 'session' && (
          <GamingSessionPanel
            session={gamingSession}
            loading={gamingSessionLoading}
            error={gamingSessionError}
            onPlayerClick={openMainPlayer}
            showSkill={engineEnabled}
            renderBadge={(player) => (
              <>
                <BotBadge games={player.bot_games} />
                {player.primary_badge ? <IdentityBadge badge={player.primary_badge} variant="players-list" /> : null}
              </>
            )}
            renderName={(opponent) => (
              <button
                type="button"
                className="workflow-player-name-link workflow-name-with-flag"
                onClick={() => openMainPlayer(opponent.player_key)}
                title={t('player.analyze')}
              >
                <CountryFlag code={opponent.country_code} playerKey={opponent.player_key} />
                {opponent.player_name}
              </button>
            )}
          >
            {renderGamesListTable({ games: gamingSession?.games || [], showYourResult: true })}
          </GamingSessionPanel>
        )}

        {activeView === 'players' && (
          <div className="workflow-panel">
            <div className="workflow-players-tab-stack">
              <div className="workflow-production-tabs workflow-game-main-tabs" role="tablist" aria-label={t('players.sectionsAria')}>
                <button
                  type="button"
                  role="tab"
                  aria-selected={mainPlayersTab === 'summary'}
                  className={`workflow-production-tab ${mainPlayersTab === 'summary' ? 'workflow-production-tab-active' : ''}`}
                  onClick={() => setMainPlayersTab('summary')}
                >
                  {t('tabs.summary')}
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={mainPlayersTab === 'skill'}
                  className={`workflow-production-tab ${mainPlayersTab === 'skill' ? 'workflow-production-tab-active' : ''}`}
                  onClick={() => setMainPlayersTab('skill')}
                >
                  {t('game.tabs.skill')}
                </button>
                {mainPlayersTab === 'skill' ? engineProgressNote : null}
              </div>
            </div>

            {mainPlayersTab === 'summary' ? (
              <>
                <FilterOmnibar
                  filterOptions={mainPlayersFilterOptions}
                  axes={playersOmnibarAxes}
                  stateLabels={playersOmnibarStateLabels}
                  stateOrder={PLAYERS_OMNIBAR_STATE_ORDER}
                  noun="players"
                  loading={libraryLoading}
                  selected={{
                    races: mainPlayersFilters.races || [],
                    apm: mainPlayersFilters.apm || [],
                    games: mainPlayersFilters.games || [],
                    lastPlayed: mainPlayersFilters.lastPlayed || [],
                  }}
                  total={mainPlayersTotal}
                  textFilter={{
                    value: mainPlayersFilters.name,
                    onChange: (value) => setMainPlayersSingleFilter('name', value),
                    placeholder: t('players.filterPlaceholder'),
                  }}
                  onToggle={(state, key) => toggleMainPlayersMultiFilter(state, key)}
                  onClear={clearMainPlayersFilters}
                  textMatches={{
                    label: t('players.builtInMatches'),
                    items: mainPlayersFeatured.map((pro) => ({
                      id: pro.player_key,
                      label: t.proName(pro.player_name, pro.name_ko),
                      iconUrl: pro.photo_url,
                      onPick: () => openMainPlayer(pro.player_key),
                    })),
                  }}
                />
                {mainPlayersLoading ? (
                  <div className="loading">{t('players.loading')}</div>
                ) : (
                  <>
                    {mainPlayersFeatured.length > 0 ? (() => {
                      // Seventy built-in rows would bury the user's own players, so the
                      // group opens with one row and expands on demand. A name filter
                      // already narrows it, so filtered results always show in full.
                      const filtering = String(mainPlayersFilters.name || '').trim() !== '';
                      const collapsedCount = 8;
                      const showAll = filtering || mainPlayersFeaturedExpanded || mainPlayersFeatured.length <= collapsedCount;
                      const visible = showAll ? mainPlayersFeatured : mainPlayersFeatured.slice(0, collapsedCount);
                      return (
                      <div className="workflow-featured-players">
                        <div className="workflow-featured-grid">
                          {visible.map((pro) => (
                            <div
                              key={pro.player_key}
                              className={`workflow-featured-row ${selectedPlayerKey === pro.player_key ? 'workflow-selected-row' : ''}`}
                              role="button"
                              tabIndex={0}
                              onClick={() => openMainPlayer(pro.player_key)}
                              onKeyDown={(e) => { if (e.key === 'Enter') openMainPlayer(pro.player_key); }}
                            >
                              <ProPhoto url={pro.photo_url} name={t.proName(pro.player_name, pro.name_ko)} />
                              <span className="workflow-featured-name">
                                <span><CountryFlag code={pro.country_code} />{t.locale === 'ko' && pro.name_ko ? pro.name_ko : pro.player_name}</span>
                                {t.locale === 'ko' && pro.name_ko ? <span className="workflow-featured-handle">{pro.player_name}</span> : null}
                                {filtering ? <span><FeaturedBadge /></span> : null}
                              </span>
                            </div>
                          ))}
                          {!filtering && mainPlayersFeatured.length > collapsedCount ? (
                            <button type="button" className="workflow-link-btn workflow-featured-expand" onClick={() => setMainPlayersFeaturedExpanded((prev) => !prev)}>
                              {mainPlayersFeaturedExpanded ? t('players.showFewer') : t('players.showAll', { count: mainPlayersFeatured.length })}
                            </button>
                          ) : null}
                        </div>
                      </div>
                      );
                    })() : null}
                    <table className="data-table workflow-table workflow-players-list-table">
                      <thead>
                        <tr>
                          <th className="workflow-sortable" onClick={() => setMainPlayersSort('name')}>{t('common.name')} {mainPlayersSortIndicator('name')}</th>
                          <th className="wpl-identity-head" aria-label="" />
                          <th className="workflow-sortable" onClick={() => setMainPlayersSort('race')}>{t('players.table.race')} {mainPlayersSortIndicator('race')}</th>
                          <th className="workflow-sortable" onClick={() => setMainPlayersSort('games')}>{t('players.table.games')} {mainPlayersSortIndicator('games')}</th>
                          <th className="workflow-sortable" onClick={() => setMainPlayersSort('apm')}>{t('players.table.avgApm')} {mainPlayersSortIndicator('apm')}</th>
                          <th className="workflow-sortable" onClick={() => setMainPlayersSort('last_played')}>{t('common.lastPlayed')} {mainPlayersSortIndicator('last_played')}</th>
                          {mainPlayersShowSkill ? <th>{t('game.tabs.skill')}</th> : null}
                        </tr>
                      </thead>
                      <tbody>
                        {mainPlayers.map((player) => (
                          <tr key={player.player_key} className={selectedPlayerKey === player.player_key ? 'workflow-selected-row' : ''} onClick={() => openMainPlayer(player.player_key)}>
                            <td className="wpl-name-cell"><span className="workflow-name-with-flag"><CountryFlag code={player.country_code} playerKey={player.player_key} /><PlayerDisplayName name={player.player_name} /><BotBadge games={player.bot_games} /></span></td>
                            <td className="wpl-identity-cell">
                              {player.primary_badge ? <IdentityBadge badge={player.primary_badge} variant="players-list" /> : null}
                            </td>
                            <td>{raceLabel(player.race)}</td>
                            <td>
                              <span className="rd-qty">
                                <span className="rd-qty-num">{player.games_played}</span>
                                <span
                                  className="rd-qty-bar"
                                  style={{ width: `${mainPlayersMaxGames ? Math.max(2, (Number(player.games_played || 0) / mainPlayersMaxGames) * 100) : 0}%` }}
                                />
                              </span>
                            </td>
                            <td>{Number(player.average_apm || 0).toFixed(1)}</td>
                            <td>{formatDaysAgoCompact(player.last_played_days_ago)}</td>
                            {mainPlayersShowSkill ? <td><SkillTierChip placement={player.skill} /></td> : null}
                          </tr>
                        ))}
                      </tbody>
                    </table>
                    <div className="workflow-pagination-row workflow-pagination-row-centered">
                      <button
                        type="button"
                        className="btn-switch"
                        disabled={mainPlayersPage <= 1 || mainPlayersLoading}
                        onClick={() => setMainPlayersPage((prev) => Math.max(1, prev - 1))}
                        aria-label={t('pagination.previous')}
                  >
                        {'<'}
                      </button>
                      <span>{t('pagination.range', { from: mainPlayersFrom, to: mainPlayersTo, total: mainPlayersTotal })}</span>
                      <button
                        type="button"
                        className="btn-switch"
                        disabled={mainPlayersPage >= mainPlayersTotalPages || mainPlayersLoading}
                        onClick={() => setMainPlayersPage((prev) => Math.min(mainPlayersTotalPages, prev + 1))}
                        aria-label={t('pagination.next')}
                  >
                        {'>'}
                      </button>
                    </div>
                  </>
                )}
              </>
            ) : mainPlayersTab === 'skill' ? (
              <PlayersSkillTab
                data={mainPlayersSkill}
                loading={mainPlayersSkillLoading}
                error={mainPlayersSkillError}
                emptyNotice={libraryLoadingCopy}
                showFeatured={showFeaturedPros}
                featuredToggle={renderFeaturedToggle}
                onOpenPlayer={openMainPlayer}
               
              />
            ) : null}
          </div>
        )}

        {activeView === 'game' && (
          <div className="workflow-panel">
            {mainGameDetailLoading ? (
              <div className="loading">{t('game.loading')}</div>
            ) : mainGame ? (
              <>
                <div className="workflow-title-row workflow-title-row--solo">
                  <h2 className="workflow-game-players-heading">{renderGameTitlePlayers(mainGame)}</h2>
                </div>
                <div className="workflow-game-tab-stack">
                  <div className="workflow-production-tabs workflow-game-main-tabs" role="tablist" aria-label={t('game.sectionsAria')}>
                    <button
                      type="button"
                      role="tab"
                      aria-selected={mainGameTab === 'summary'}
                      className={`workflow-production-tab ${mainGameTab === 'summary' ? 'workflow-production-tab-active' : ''}`}
                      data-tab="summary"
                      onClick={() => setMainGameTab('summary')}
                    >
                      {t('tabs.summary')}
                    </button>
                    <button
                      type="button"
                      role="tab"
                      aria-selected={mainGameTab === 'events'}
                      className={`workflow-production-tab ${mainGameTab === 'events' ? 'workflow-production-tab-active' : ''}`}
                      data-tab="events"
                      onClick={() => setMainGameTab('events')}
                    >
                      {t('game.tabs.events')}
                    </button>
                    {Array.isArray(mainGame?.build_orders) && mainGame.build_orders.length > 0 ? (
                      <button
                        type="button"
                        role="tab"
                        aria-selected={mainGameTab === 'build-orders'}
                        className={`workflow-production-tab ${mainGameTab === 'build-orders' ? 'workflow-production-tab-active' : ''}`}
                        data-tab="build-orders"
                        onClick={() => { setMainGameBuildOrder(''); setMainGameTab('build-orders'); }}
                      >
                        {t('game.tabs.buildOrders')}
                      </button>
                    ) : null}
                    <button
                      type="button"
                      role="tab"
                      aria-selected={mainGameTab === 'timings'}
                      className={`workflow-production-tab ${mainGameTab === 'timings' ? 'workflow-production-tab-active' : ''}`}
                      data-tab="timings"
                      onClick={openTimingsTab}
                    >
                      {t('game.tabs.timings')}
                    </button>
                    {Array.isArray(mainGame?.alliance_timeline) && mainGame.alliance_timeline.length > 0 ? (
                      <button
                        type="button"
                        role="tab"
                        aria-selected={mainGameTab === 'alliances'}
                        className={`workflow-production-tab ${mainGameTab === 'alliances' ? 'workflow-production-tab-active' : ''}`}
                        data-tab="alliances"
                        onClick={() => setMainGameTab('alliances')}
                      >
                        {t('game.tabs.alliances')}{mainGame?.team_stacking ? ' 😈' : ''}
                      </button>
                    ) : null}
                    {mainSupplyFromEngine ? (
                      <button
                        type="button"
                        role="tab"
                        aria-selected={mainGameTab === 'economy'}
                        className={`workflow-production-tab ${mainGameTab === 'economy' ? 'workflow-production-tab-active' : ''}`}
                        data-tab="supply-timeline"
                        onClick={() => setMainGameTab('economy')}
                      >
                        {t('game.tabs.economy')}
                      </button>
                    ) : null}
                    <button
                      type="button"
                      role="tab"
                      aria-selected={mainGameTab === 'hotkeys'}
                      className={`workflow-production-tab ${mainGameTab === 'hotkeys' ? 'workflow-production-tab-active' : ''}`}
                      data-tab="hotkeys"
                      onClick={() => setMainGameTab('hotkeys')}
                    >
                      {t('tabs.hotkeys')}
                    </button>
                    {mainGameHasSkill ? (
                      <button
                        type="button"
                        role="tab"
                        aria-selected={mainGameTab === 'skill'}
                        className={`workflow-production-tab ${mainGameTab === 'skill' ? 'workflow-production-tab-active' : ''}`}
                        data-tab="skill"
                        onClick={() => setMainGameTab('skill')}
                      >
                        {t('game.tabs.skill')}
                      </button>
                    ) : mainGameSkillUnratedReason ? (
                      <button
                        type="button"
                        role="tab"
                        aria-selected={false}
                        aria-disabled="true"
                        className="workflow-production-tab workflow-production-tab-disabled"
                        data-tooltip={t(mainGameSkillUnratedReason)}
                        aria-label={`${t('game.tabs.skill')}: ${t(mainGameSkillUnratedReason)}`}
                      >
                        {t('game.tabs.skill')}
                      </button>
                    ) : null}
                    {mainGame?.complete_copy_unplayable ? (
                      <span className="engine-notice engine-notice--unavailable" role="status">{t('game.completeNotice.unplayable')}</span>
                    ) : mainGame?.complete_copy ? (
                      <span className="engine-notice engine-notice--active">{t('game.completeNotice')}</span>
                    ) : null}
                    {mainGame?.engine_unavailable ? (
                      <span className="engine-notice engine-notice--unavailable" role="status">
                        {t('game.engineNotice.unavailable')}
                      </span>
                    ) : mainGame?.engine_pending || mainEngineReadyFor === mainGame?.replay_id ? (
                      <span className={`engine-notice${mainGame?.engine_pending ? ' engine-notice--running' : ' engine-notice--ready'}`} role="status">
                        {mainGame?.engine_pending ? t('game.engineNotice.running') : t('game.engineNotice.ready')}
                      </span>
                    ) : mainGame?.engine_upgrading ? (
                      <span className="engine-notice engine-notice--running" role="status">{t('game.engineNotice.upgrading')}</span>
                    ) : mainGame?.mode === 'engine' && mainGame?.engine_confidence === 'high' ? (
                      <span className="engine-notice engine-notice--active">{t('game.engineNotice.active')}</span>
                    ) : null}
                  </div>
                </div>
                {mainGameSeeNotice ? (
                  <div className={`workflow-see-notice ${mainGameSeeNoticeError ? 'workflow-see-notice-error' : ''}`}>{mainGameSeeNotice}</div>
                ) : null}

                {mainGameTab === 'summary' && (
                  <>
                    <div className="workflow-summary-map-row">
                      <div className="workflow-summary-map-col">
                        {mainMapVisualAvailable ? (
                          <button
                            type="button"
                            className="workflow-map-thumb-btn workflow-map-thumb-btn--events-link"
                            data-opens-tab="events"
                            onClick={() => setMainGameTab('events')}
                            title={t('game.summary.openEvents')}
                          >
                            <div className="workflow-map-thumb-btn-inner" ref={setSummaryMapEl}>
                              {summaryBaseHover ? (
                                <span className="summary-base-tip" style={{ left: `${summaryBaseHover.x}px`, top: `${summaryBaseHover.y}px` }}>
                                  <span className="workflow-event-map-tooltip-dot" style={{ background: summaryBaseHover.color }} />
                                  {summaryBaseHover.name}
                                </span>
                              ) : null}
                              {renderSummaryMapStack({
                                legendItems: selectedMainGameLegend,
                                showLegend: false,
                                imageUrl: mainMapVisualThumbURL,
                                mapWidth: mainGame.map_width_pixels,
                                mapHeight: mainGame.map_height_pixels,
                                mapAlt: t('game.summary.mapAlt', { map: mainGame.map_name }),
                                bounds: mainEventMapBounds,
                                startPolygons: summaryMapStartPolygons,
                                highlightPlayerID: mainGameHoverPlayerID,
                                maxHeight: `${summaryMapPx}px`,
                                onBaseHover: hoverSummaryBase,
                              })}
                            </div>
                          </button>
                        ) : (
                          <div className="workflow-map-summary-fallback">
                            {t('game.summary.mapUnavailable')}
                            {mainMapVisual?.resolution_note ? ` (${mainMapVisual.resolution_note})` : ''}
                          </div>
                        )}
                        {/* The map name belongs to the picture of the map, so it
                            captions it rather than queueing up with the date and the
                            buttons in the column alongside. */}
                        <div className="workflow-map-caption">
                          {formatMapNameWithKind(mainGame.map_name, mainGame.map_kind)}
                          <div className="workflow-map-caption-when">
                            {formatDuration(mainGame.duration_seconds)} · {formatRelativeReplayDate(mainGame.replay_date)}
                          </div>
                        </div>
                      </div>
                      {/* Beside the map sits the turning point and the buttons that stage the
                          replay to watch it. */}
                      <div className="workflow-summary-features-col">
                        {/* Two buttons share one caption so neither has to repeat
                            "Stage watch replay" to say which recording it stages. A
                            lone button keeps its full label: a heading over a single
                            control is just a longer way of writing the control. */}
                        {(() => {
                          const canStage = Boolean(mainGame?.can_stage);
                          const own = canStage ? stageButton('own', 'game.stage.yourReplay', 'game.stage.tipOwn') : null;
                          const complete = canStage ? stageButton('complete', 'game.stage.completeReplay', 'game.stage.tipComplete') : null;
                          if (!mainGame?.own_copy_file_name) {
                            return renderTurningPointCard('one', 'insight.why', mainGameWhyEvent, canStage ? [stageButton(undefined, 'game.stage.button', 'game.stage.tip')] : []);
                          }
                          if (mainGameYouWhy && mainGameYouWhy === mainGameFinalWhy) {
                            return renderTurningPointCard('both', 'insight.why', mainGameYouWhy, [own, complete]);
                          }
                          return (
                            <>
                              {renderTurningPointCard('you', 'insight.whyYours', mainGameYouWhy, [own], mainGameYouLeftNote)}
                              {renderTurningPointCard('final', 'insight.whyFinal', mainGameFinalWhy, [complete])}
                            </>
                          );
                        })()}
                        {mainGame.starred ? (
                          <div className="game-star-card game-star-card--on">
                            <span className="game-star-glyph game-star-glyph--on" aria-hidden="true">★</span>
                            <StarNoteInput
                              note={mainGame.star_note || ''}
                              onSave={(note) => { void updateGameStar(mainGame.replay_id, true, note); }}
                            />
                            <button
                              type="button"
                              className="game-star-unstar"
                              aria-label={t('games.star.remove')}
                              title={t('games.star.remove')}
                              onClick={() => { void updateGameStar(mainGame.replay_id, false); }}
                            >
                              ×
                            </button>
                          </div>
                        ) : (
                          <div className="game-star-card">
                            <StarButton starred={false} onToggle={() => { void updateGameStar(mainGame.replay_id, true); }} />
                          </div>
                        )}
                      </div>
                      {summaryShowsClip ? (
                        <SummaryClip
                          replayId={mainGame.replay_id}
                          event={mainGameWhyEvent}
                          mapWidth={mainGame.map_width_pixels}
                          mapHeight={mainGame.map_height_pixels}
                          anchor={summaryMapEl}
                          onOpen={() => showInGameEvents(mainGameWhyEvent)}
                        />
                      ) : null}
                    </div>
                    <div className={`workflow-player-table${mainGameShowsSkill ? ' workflow-player-table--skill' : ''}`} style={{ '--workflow-player-name-width': `${mainPlayerNameWidthCh}ch` }}>
                      <div className="wpt-head">{t('common.name')}</div>
                      <div className="wpt-head">APM</div>
                      {mainGameShowsSkill ? <div className="wpt-head">{t('game.tabs.skill')} <SkillExplainerLink model={mainGame?.skill_model} compact /></div> : null}
                      <div className="wpt-head">{t('common.featuring')}</div>
                      <div className="wpt-head wpt-head-comp">
                        <span>{t('game.summary.unitComposition')}</span>
                        <CompositionZonesHeader slim />
                      </div>
                      {(mainGame.players || []).map((player) => {
                        const raceIcon = getRaceIcon(player.race);
                        const playerPhases = Array.isArray(mainGame?.unit_composition_markers)
                          ? mainGame.unit_composition_markers.filter((m) => m.player_id === player.player_id)
                          : [];
                        const hoveredRow = mainGameHoverPlayerID === player.player_id;
                        return (
                          <React.Fragment key={player.player_id}>
                            <div
                              className={`wpt-cell wpt-name${hoveredRow ? ' is-hovered' : ''}`}
                              style={{ borderLeftColor: isTeamGame ? getTeamColor(player.team) : playerColorToCss(player.color) }}
                              onMouseEnter={() => setMainGameHoverPlayerID(player.player_id)}
                              onMouseLeave={() => setMainGameHoverPlayerID(null)}
                            >
                              <span className="wpt-glyphs">
                                <span className="wpt-glyph wpt-glyph-race">
                                  {raceIcon ? <img src={raceIcon} alt={player.race || t('race.alt')} className="unit-icon-inline workflow-summary-race-icon" /> : null}
                                </span>
                                <span className="wpt-glyph wpt-glyph-flag">
                                  <CountryFlag code={player.country_code} playerKey={player.player_key} />
                                </span>
                                <span className="wpt-glyph wpt-glyph-colour">
                                  <PlayerSwatch color={player.color} title={rawName(player)} />
                                </span>
                                <span className="wpt-glyph wpt-glyph-crown">
                                  {player.team_won ? <span className="workflow-crown" title={t('common.winner')}>👑</span> : null}
                                </span>
                              </span>
                              <span className="wpt-name-col">
                                <span className="wpt-name-row">
                                  <button
                                    type="button"
                                    className="workflow-player-name-link workflow-player-name-link--strong"
                                    title={t('player.analyze')}
                                    onClick={() => openMainPlayer(player.player_key)}
                                  >
                                    <PlayerDisplayName name={rawName(player)} />
                                  </button>
                                  <BotBadge isBot={player.is_bot} />
                                </span>
                                {player.primary_badge ? (
                                  <IdentityBadge badge={player.primary_badge} secondaryBadge={player.secondary_badge} />
                                ) : player.fingerprint_match ? (
                                  <FingerprintBadge match={player.fingerprint_match} />
                                ) : null}
                              </span>
                            </div>
                            <div className="wpt-cell wpt-apm">{player.apm}</div>
                            {mainGameShowsSkill ? (
                              <div className="wpt-cell wpt-skill">
                                {player.skill?.combined ? (
                                  <button type="button" className={`wpt-skill-tier wpt-skill-tier--${TIER_KEYS[player.skill.combined.tier]}`} data-opens-tab="skill" onClick={() => setMainGameTab('skill')}>
                                    {tierLabel(t, player.skill)}
                                  </button>
                                ) : player.skill_left_early ? (
                                  <span className="wpt-skill-tier wpt-skill-tier--static wpt-skill-tier--left">{LEFT_EARLY_MARK}</span>
                                ) : null}
                              </div>
                            ) : null}
                            <div className="wpt-cell wpt-featuring">
                              {renderPlayerFeaturingPills(mainGame, player, markerRegistry, {
                                buildOrder: (pattern) => buildOrderLinkFor(player, pattern),
                                openEvent: openMainGameEvent,
                                patternEvent: (pattern) => patternEventLink(player, pattern),
                              })}
                            </div>
                            <div className="wpt-cell wpt-comp">
                              {playerPhases.length > 0 ? (
                                <CompositionZones phases={playerPhases} slim linkFor={armyTimingsLink} />
                              ) : null}
                            </div>
                          </React.Fragment>
                        );
                      })}
                    </div>
                    {mainGame.file_path ? (
                      <div className="workflow-game-footer">
                        <div className="workflow-game-file-row">
                          <code className="workflow-meta-filepath-text" title={mainGame.file_path}>
                            {mainGame.file_path.replace(/\\/g, '/').split('/').pop()}
                          </code>
                          <button
                            type="button"
                            className="btn-switch workflow-meta-filepath-copy"
                            data-tip={t('game.copyPathTip')}
                            onClick={() => {
                              if (navigator.clipboard && navigator.clipboard.writeText) {
                                navigator.clipboard.writeText(mainGame.file_path);
                              }
                            }}
                          >
                            {t('game.copyPath')}
                          </button>
                        </div>
                      </div>
                    ) : null}
                  </>
                )}

                {mainGameTab === 'events' && (
                  <div className="workflow-card workflow-card-recent-games">
                    <div
                      className="workflow-events-layout"
                      ref={setMainEventsLayoutEl}
                      style={mainEventsMapColPx ? { gridTemplateColumns: `${mainEventsMapColPx}px minmax(0, 1fr)` } : undefined}
                    >
                        <div className="workflow-event-map-panel" ref={setMainEventMapPanelEl}>
                          <div className="workflow-event-stage">
                          {mainMapVisualAvailable && (selectedMainGameEvent?.engine || Number.isFinite(mainFreeSecond)) && mainGame?.map_width_pixels ? (
                            <EngineSnapshotMap
                              replayId={mainGame.replay_id}
                              event={selectedMainGameEvent}
                              eventSeconds={mainEngineEventSeconds}
                              mapUrl={mainMapVisualURL}
                              mapWidth={mainGame.map_width_pixels}
                              mapHeight={mainGame.map_height_pixels}
                              colorByPlayerId={new Map(mainGamePlayers.map((p) => [p.player_id, playerColorToCss(p.color)]))}
                              nameByPlayerId={new Map(mainGamePlayers.map((p) => [p.player_id, p.name]))}
                              leaveMarker={selectedLeaveMarker}
                              teamColorByPlayerId={isTeamGame ? new Map(mainGamePlayers.map((p) => [p.player_id, getTeamColor(p.team)])) : null}
                              mapAlt={t('events.mapAlt', { map: mainGame.map_name })}
                              title={stageTitle}
                              titleText={stageTitleText}
                              centerTitle={stageTitleCentered}
                              progress={stageProgress != null ? <GameProgress progress={stageProgress} duration={Number(mainGame?.duration_seconds) || 0} onSeek={featureFlags?.hd_clips ? enterMainFree : undefined} /> : null}
                              hdClips={Boolean(featureFlags?.hd_clips)}
                              screen={mainEngineEventSeconds.length > 0}
                              onClipSecond={setMainClipSecond}
                              onClipCameras={setMainClipCameras}
                              freeSecond={mainFreeSecond}
                              freeFocus={mainFreeFocus}
                              onFree={featureFlags?.hd_clips ? enterMainFree : undefined}
                              durationSeconds={Number(mainGame?.duration_seconds) || 0}
                              maxHeight={mainEngineEventSeconds.length > 0 ? '100cqh' : `100vh - ${EVENT_TIMELINE_PX}px`}
                              loop={!mainMomentsOpen || reviewingPlay}
                              paused={mainPaused}
                              muted={mainMuted}
                              shortClip={mainShort && mainViewMode === 'events'}
                              onClipEnd={advanceMainEvent}
                              nextEvent={mainAutoplay ? mainNextStopEvent : null}
                              autoCam={mainAutoCam}
                              autoZoom={mainAutoZoom}
                              onAutoZoom={zoomMainAutoCam}
                              stage={mainStage}
                              selectedUnit={mainSelectedUnit}
                              onSelectUnit={setMainSelectedUnit}
                            />
                          ) : mainMapVisualAvailable ? (
                            <div
                              className={mainEngineEventSeconds.length > 0 ? 'engine-snapshot-screen' : 'workflow-event-plain-screen'}
                              style={mainEngineEventSeconds.length > 0 && mainScreenBackdrop ? { '--screen-backdrop': mainScreenBackdrop } : undefined}
                            >
                              <GameMap
                                className={`workflow-event-map-frame${selectedEventAnimCategory ? ` workflow-anim-${selectedEventAnimCategory}` : ''}`}
                                mapUrl={mainMapVisualURL}
                                mapWidth={mainGame.map_width_pixels}
                                mapHeight={mainGame.map_height_pixels}
                                maxHeight={mainEngineEventSeconds.length > 0 ? '100cqh' : `100vh - ${EVENT_TIMELINE_PX}px`}
                                alt={t('events.mapAlt', { map: mainGame.map_name })}
                              >
                                {selectedMainGameEvent ? (
                                  <svg
                                    className="workflow-event-map-overlay"
                                    viewBox="0 0 100 100"
                                    preserveAspectRatio="none"
                                    aria-hidden="true"
                                  >
                                    <defs>
                                      <marker
                                        id="workflow-event-arrowhead"
                                        markerWidth="5"
                                        markerHeight="5"
                                        refX="4.5"
                                        refY="2.5"
                                        orient="auto"
                                      >
                                        <polygon points="0 0, 5 2.5, 0 5" fill={selectedMainGameArrow?.color || 'currentColor'} />
                                      </marker>
                                      {/* Marker that inherits the line's stroke color via SVG2 context-stroke,
                                          and auto-flips at markerStart via auto-start-reverse. Used by alliance
                                          overlay arrows so each pair side is colorized to its player. */}
                                      <marker
                                        id="workflow-event-arrowhead-context"
                                        markerWidth="5"
                                        markerHeight="5"
                                        refX="4.5"
                                        refY="2.5"
                                        orient="auto-start-reverse"
                                      >
                                        <polygon points="0 0, 5 2.5, 0 5" fill="context-stroke" />
                                      </marker>
                                    </defs>
                                    {selectedMainGameMapPolygons.map((overlay) => {
                                      const onEnter = (e) => updateMainEventMapHover(e, { ownerName: overlay.ownerName, baseName: overlay.baseName, ownerColor: overlay.ownerColor });
                                      return (
                                        <polygon
                                          key={overlay.key}
                                          points={overlay.points}
                                          className={`workflow-event-map-base-polygon${overlay.engineStroke ? ' engine-base' : ''}`}
                                          style={overlay.engineStroke
                                            ? { fill: overlay.ownerColor, stroke: overlay.teamColor || overlay.ownerColor, strokeWidth: overlay.engineStroke }
                                            : { fill: `${overlay.ownerColor}66`, stroke: overlay.teamColor || overlay.ownerColor, strokeWidth: overlay.strokeWidth || 0.4 }}
                                          onMouseEnter={onEnter}
                                          onMouseMove={onEnter}
                                          onMouseLeave={clearMainEventMapHover}
                                        />
                                      );
                                    })}
                                    {selectedMainGameArrow && !selectedEventFocus?.travel ? (
                                      <line
                                        key={`arrow-${selectedMainGameEventKeyResolved}`}
                                        x1={selectedMainGameArrow.from.x}
                                        y1={selectedMainGameArrow.from.y}
                                        x2={selectedMainGameArrow.to.x}
                                        y2={selectedMainGameArrow.to.y}
                                        className="workflow-event-map-attack-line"
                                        style={{ color: selectedMainGameArrow.color, stroke: selectedMainGameArrow.color }}
                                        markerEnd="url(#workflow-event-arrowhead)"
                                        pathLength="1"
                                      />
                                    ) : null}
                                  </svg>
                                ) : null}
                                {selectedMainGameAllianceOverlay ? (
                                  <svg
                                    className="workflow-event-map-overlay workflow-event-map-overlay-alliance"
                                    viewBox="0 0 100 100"
                                    preserveAspectRatio="none"
                                    aria-hidden="true"
                                  >
                                    <defs>
                                      <marker
                                        id="workflow-event-arrowhead-alliance"
                                        markerWidth="5"
                                        markerHeight="5"
                                        refX="4.5"
                                        refY="2.5"
                                        orient="auto-start-reverse"
                                      >
                                        <polygon points="0 0, 5 2.5, 0 5" fill="context-stroke" />
                                      </marker>
                                    </defs>
                                    {selectedMainGameAllianceOverlay.pairs.flatMap((pair) => ([
                                      <line
                                        key={`alliance-${selectedMainGameEventKeyResolved}-${pair.key}-a`}
                                        x1={pair.a.from.x}
                                        y1={pair.a.from.y}
                                        x2={pair.mid.x}
                                        y2={pair.mid.y}
                                        className="workflow-event-map-alliance-line"
                                        style={{ stroke: pair.a.color }}
                                        markerStart="url(#workflow-event-arrowhead-alliance)"
                                        markerEnd="url(#workflow-event-arrowhead-alliance)"
                                        pathLength="1"
                                      />,
                                      <line
                                        key={`alliance-${selectedMainGameEventKeyResolved}-${pair.key}-b`}
                                        x1={pair.b.from.x}
                                        y1={pair.b.from.y}
                                        x2={pair.mid.x}
                                        y2={pair.mid.y}
                                        className="workflow-event-map-alliance-line"
                                        style={{ stroke: pair.b.color }}
                                        markerStart="url(#workflow-event-arrowhead-alliance)"
                                        markerEnd="url(#workflow-event-arrowhead-alliance)"
                                        pathLength="1"
                                      />,
                                    ]))}
                                  </svg>
                                ) : null}
                                {selectedMainGameTrainedUnitsAnchors.map((entry) => {
                                  // Edge-aware anchoring: the chip extends inward
                                  // toward the map center based on which map
                                  // quadrant the anchor sits in. Prevents the
                                  // chip from clipping the map frame when the
                                  // player's polygon hugs an edge.
                                  const x = entry.point.x;
                                  const y = entry.point.y;
                                  const tx = x < 20 ? '0%' : x > 80 ? '-100%' : '-50%';
                                  const ty = y < 20 ? '0%' : y > 80 ? '-100%' : '-50%';
                                  return (
                                  <div
                                    key={`trained-units-${selectedMainGameEventKeyResolved}-${entry.playerID}`}
                                    className="workflow-event-map-trained-units"
                                    style={{
                                      left: `${x}%`,
                                      top: `${y}%`,
                                      transform: `translate(${tx}, ${ty})`,
                                    }}
                                  >
                                    {entry.items.map((u) => {
                                      const icon = getUnitIcon(u.name);
                                      if (!icon) return null;
                                      return (
                                        <span key={`tu-${entry.playerID}-${u.name}`} className="workflow-event-map-trained-unit">
                                          <img src={icon} alt={t.server(`server.name.${slugKey(u.name)}`, u.name)} title={t('events.unitCount', { unit: t.server(`server.name.${slugKey(u.name)}`, u.name), count: u.count })} />
                                          <span className="workflow-event-map-trained-unit-count">×{u.count}</span>
                                        </span>
                                      );
                                    })}
                                    {entry.more > 0 ? (
                                      <span className="workflow-event-map-trained-unit-more" title={t('events.moreUnits', { count: entry.more })}>+{entry.more}</span>
                                    ) : null}
                                  </div>
                                  );
                                })}
                                {selectedMainGameArrow && selectedMainGameArrowUnits.length > 0 ? (() => {
                                  const cat = selectedEventAnimCategory;
                                  const isRecall = cat === 'recall';
                                  const from = selectedMainGameArrow.from;
                                  const to = selectedMainGameArrow.to;
                                  const travel = cat === 'attack' || cat === 'rush';
                                  // Where the army comes to rest. Attacks/rushes march to the
                                  // target; drops unload at the target; nukes fire from the
                                  // source; recalls pull from the source; otherwise midpoint.
                                  let anchor;
                                  if (travel || cat === 'drop' || isRecall) anchor = to;
                                  else if (cat === 'nuke') anchor = from;
                                  else anchor = { x: (from.x + to.x) / 2, y: (from.y + to.y) / 2 };
                                  return (
                                    <div
                                      key={`unit-overlay-${selectedMainGameEventKeyResolved}`}
                                      className={[
                                        'workflow-event-map-unit-overlay',
                                        selectedMainGameArrowUnits.length > 2 ? 'workflow-event-map-unit-overlay--grid' : '',
                                        isRecall ? 'workflow-event-map-unit-overlay--recall' : '',
                                        travel ? 'workflow-event-map-unit-overlay--travel' : '',
                                      ].filter(Boolean).join(' ')}
                                      style={{
                                        left: `${anchor.x}%`,
                                        top: `${anchor.y}%`,
                                      }}
                                    >
                                      {selectedMainGameArrowUnits.map((unit, unitIdx) => (
                                        <img
                                          key={`${selectedMainGameEventKeyResolved}-${unit.name}-${unitIdx}`}
                                          src={unit.icon}
                                          alt={t.server(`server.name.${slugKey(unit.name)}`, unit.name)}
                                          title={t.server(`server.name.${slugKey(unit.name)}`, unit.name)}
                                          className="workflow-event-map-unit-icon"
                                        />
                                      ))}
                                    </div>
                                  );
                                })() : null}
                                {selectedLeaveInfo ? (
                                  <div
                                    key={`leave-marker-${selectedMainGameEventKeyResolved}`}
                                    className="workflow-event-map-leave-marker"
                                    style={{ left: `${selectedLeaveInfo.point.x}%`, top: `${selectedLeaveInfo.point.y}%` }}
                                  >
                                    <span className="workflow-event-map-leave-emoji" role="img" aria-label={selectedLeaveInfo.emoji === '💤' ? t('events.stoppedPlaying') : t('events.leftGame')}>
                                      {selectedLeaveInfo.emoji}
                                    </span>
                                    <span className="workflow-event-map-leave-name map-pill" style={{ borderColor: selectedLeaveInfo.color }}>
                                      <span className="map-pill-dot" style={{ background: selectedLeaveInfo.color }} />
                                      {selectedLeaveInfo.name}
                                    </span>
                                  </div>
                                ) : null}
                                {selectedMainGameAllianceOverlay
                                  ? selectedMainGameAllianceOverlay.pairs.map((pair) => (
                                    <div
                                      key={`alliance-emoji-${selectedMainGameEventKeyResolved}-${pair.key}`}
                                      className="workflow-event-map-flag-overlay workflow-event-map-alliance-handshake"
                                      style={{ left: `${pair.mid.x}%`, top: `${pair.mid.y}%` }}
                                      title={t('events.allianceFormed')}
                                    >
                                      <span role="img" aria-label={t('events.alliance')}>🤝</span>
                                    </div>
                                  ))
                                  : null}
                                {selectedMainGameExpansionOverlay ? (
                                  <img
                                    key={`expansion-${selectedMainGameEventKeyResolved}`}
                                    src={selectedMainGameExpansionOverlay.icon}
                                    alt={t('events.expansionBuildingAlt')}
                                    className="workflow-event-map-expansion-overlay"
                                    style={{
                                      left: `${selectedMainGameExpansionOverlay.point.x}%`,
                                      top: `${selectedMainGameExpansionOverlay.point.y}%`,
                                    }}
                                  />
                                ) : null}
                                {selectedBecameOverlay ? (
                                  <img
                                    key={`became-${selectedMainGameEventKeyResolved}`}
                                    src={selectedBecameOverlay.icon}
                                    alt={t('events.mindControlAlt')}
                                    title={t('events.mindControlled')}
                                    className="workflow-event-map-expansion-overlay workflow-event-map-became-overlay"
                                    style={{
                                      left: `${selectedBecameOverlay.point.x}%`,
                                      top: `${selectedBecameOverlay.point.y}%`,
                                    }}
                                  />
                                ) : null}
                                {selectedMainGameRecallOverlay ? (
                                  <img
                                    key={`recall-${selectedMainGameEventKeyResolved}`}
                                    src={selectedMainGameRecallOverlay.icon}
                                    alt={t('events.recallDestinationAlt')}
                                    title={selectedMainGameEvent?.target_base ? t('events.recallDestinationInferred') : t('events.recallCastPoint')}
                                    className={`workflow-event-map-expansion-overlay workflow-event-map-expansion-overlay--recall-arbiter${selectedMainGameArrow ? ' workflow-event-map-arbiter--travel' : ''}`}
                                    style={{
                                      left: `${selectedMainGameRecallOverlay.point.x}%`,
                                      top: `${selectedMainGameRecallOverlay.point.y}%`,
                                    }}
                                  />
                                ) : null}
                                {selectedMainGameDropOverlay ? (
                                  <img
                                    key={`drop-${selectedMainGameEventKeyResolved}`}
                                    src={selectedMainGameDropOverlay.icon}
                                    alt={t('events.dropTransportAlt')}
                                    title={t('events.dropLandingPoint')}
                                    className={`workflow-event-map-expansion-overlay workflow-event-map-expansion-overlay--recall-arbiter${selectedMainGameArrow ? ' workflow-event-map-vessel--travel' : ''}`}
                                    style={{
                                      left: `${selectedMainGameDropOverlay.point.x}%`,
                                      top: `${selectedMainGameDropOverlay.point.y}%`,
                                    }}
                                  />
                                ) : null}
                                {selectedMainGameProxyBuildingOverlay ? (
                                  <img
                                    key={`proxy-building-${selectedMainGameEventKeyResolved}`}
                                    src={selectedMainGameProxyBuildingOverlay.icon}
                                    alt={t('events.proxyBuildingAlt')}
                                    title={t('events.proxyBuildingPlacement')}
                                    className="workflow-event-map-expansion-overlay"
                                    style={{
                                      left: `${selectedMainGameProxyBuildingOverlay.point.x}%`,
                                      top: `${selectedMainGameProxyBuildingOverlay.point.y}%`,
                                    }}
                                  />
                                ) : null}
                                {selectedMainGameBOLabels.map((label) => {
                                  const raceIcon = getRaceIcon(label.race);
                                  return (
                                    <div
                                      key={label.key}
                                      className="workflow-event-map-bo-label map-pill map-pill--block"
                                      style={{
                                        left: `${label.x}%`,
                                        top: `${label.y}%`,
                                        transform: `translate(${label.x < 15 ? '0%' : label.x > 85 ? '-100%' : '-50%'}, -50%)`,
                                        borderColor: label.color,
                                      }}
                                    >
                                      <div className="workflow-event-map-bo-label-name">
                                        <span className="map-pill-dot" style={{ background: label.color }} />
                                        {raceIcon ? <img src={raceIcon} alt={label.race || t('race.alt')} className="unit-icon-inline workflow-event-map-bo-label-race" /> : null}
                                        {label.teamWon ? <span className="workflow-crown" title={t('common.winner')}>👑</span> : null}
                                        {label.name}
                                      </div>
                                      {label.boNames.length > 0 ? (
                                        <div className="workflow-event-map-bo-label-bo">{label.boNames.join(' / ')}</div>
                                      ) : null}
                                    </div>
                                  );
                                })}
                                {selectedEventAnimCategory === 'nuke' && selectedMainGameArrow ? (
                                  <span
                                    key={`nuke-ring-${selectedMainGameEventKeyResolved}`}
                                    className="workflow-event-map-shockwave workflow-event-map-shockwave--nuke"
                                    style={{ left: `${selectedMainGameArrow.to.x}%`, top: `${selectedMainGameArrow.to.y}%` }}
                                    aria-hidden="true"
                                  />
                                ) : null}
                                {selectedEventAnimCategory === 'expansion' && selectedMainGameExpansionOverlay ? (
                                  <span
                                    key={`expand-ring-${selectedMainGameEventKeyResolved}`}
                                    className="workflow-event-map-shockwave workflow-event-map-shockwave--expansion"
                                    style={{ left: `${selectedMainGameExpansionOverlay.point.x}%`, top: `${selectedMainGameExpansionOverlay.point.y}%` }}
                                    aria-hidden="true"
                                  />
                                ) : null}
                                {selectedMainGameEvent && !selectedLeaveInfo && normalizeEventType(selectedMainGameEvent?.type) !== 'bo_openers' ? (
                                  <div
                                    key={`event-narration-${selectedMainGameEventKeyResolved}`}
                                    className={[
                                      'workflow-event-map-narration',
                                      'map-pill',
                                      'map-pill--block',
                                      selectedEventFocus ? 'workflow-event-map-narration--located' : 'workflow-event-map-narration--bottom',
                                      selectedEventFocus?.travel ? 'workflow-event-map-narration--travel' : '',
                                      selectedEventFocus && selectedEventFocus.to.y > 78 ? 'workflow-event-map-narration--above' : '',
                                    ].filter(Boolean).join(' ')}
                                    style={{
                                      ...(selectedEventFocus ? { left: `${selectedEventFocus.to.x}%`, top: `${selectedEventFocus.to.y}%` } : {}),
                                      borderColor: playerColorToCss(selectedMainGameEvent?.actor?.color) || undefined,
                                    }}
                                  >
                                    <span className="workflow-event-map-narration-text">
                                      {renderGameEventDescription(selectedMainGameEvent, markerRegistry, mainEventRaceByPlayerID)}
                                    </span>
                                  </div>
                                ) : null}
                              </GameMap>
                              {stageProgress != null ? <GameProgress progress={stageProgress} duration={Number(mainGame?.duration_seconds) || 0} onSeek={featureFlags?.hd_clips && mainEngineEventSeconds.length > 0 ? enterMainFree : undefined} /> : null}
                            </div>
                          ) : (
                            <div className="workflow-map-summary-fallback">
                              {t('events.mapUnavailable')}
                              {mainMapVisual?.resolution_note ? ` (${mainMapVisual.resolution_note})` : ''}
                            </div>
                          )}
                          </div>
                          {stageClipEvent || (featureFlags?.hd_clips && highlights.list.length) ? (
                            <div className="stage-clip-actions">
                              {stageClipEvent ? (
                                <>
                                  <button
                                    type="button"
                                    className={`stage-clip-btn${stageClipStarred ? ' is-on' : ''}`}
                                    aria-pressed={stageClipStarred}
                                    data-tip={t(stageClipStarred ? 'video.unstar' : 'video.star')}
                                    aria-label={t(stageClipStarred ? 'video.unstar' : 'video.star')}
                                    onClick={() => highlights.star(mainGame.replay_id, stageClipEvent, !stageClipStarred).catch(() => {})}
                                  >
                                    <svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true"><path d="M12 3.5l2.6 5.4 5.9.8-4.3 4.1 1 5.9-5.2-2.8-5.2 2.8 1-5.9-4.3-4.1 5.9-.8z" fill={stageClipStarred ? 'currentColor' : 'none'} stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" /></svg>
                                  </button>
                                  <button type="button" className="stage-clip-btn" data-tip={t('video.downloadClip')} aria-label={t('video.downloadClip')} onClick={downloadStageClip}>
                                    <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 4v11M7 10l5 5 5-5M5 19h14" /></svg>
                                  </button>
                                </>
                              ) : null}
                              {highlights.list.length ? (
                                <button type="button" className="stage-clip-btn stage-clip-reel" data-tip={t('video.openReel')} aria-label={t('video.openReel')} onClick={() => { openReel().catch(() => {}); }}>
                                  <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="2" /><path d="M7.5 5v14M16.5 5v14M3.5 9.5h4M3.5 14.5h4M16.5 9.5h4M16.5 14.5h4" /></svg>
                                  <span className="stage-clip-count">{highlights.list.length}</span>
                                </button>
                              ) : null}
                            </div>
                          ) : null}
                          {stageTitle && !Number.isFinite(mainFreeSecond) && !(mainMapVisualAvailable && selectedMainGameEvent?.engine && mainGame?.map_width_pixels) ? (
                            <div className={stageTitleCentered ? 'workflow-event-stage-title workflow-event-stage-title--center' : 'engine-title engine-title--tag'}>{stageTitle}</div>
                          ) : null}
                          <div className="event-timeline-row">
                            {['prev', 'next'].map((dir) => (
                              <button
                                key={dir}
                                type="button"
                                className={`event-step event-step--${dir}${mainEventArrow === dir ? ' event-step--pressed' : ''}`}
                                aria-label={t(dir === 'prev' ? 'events.previous' : 'events.next')}
                                data-tip={t(dir === 'prev' ? 'events.previous' : 'events.next')}
                                onClick={() => stepMainEvent(dir === 'prev' ? -1 : 1)}
                              >
                                <svg viewBox="0 0 12 12" aria-hidden="true"><path d={dir === 'prev' ? 'M8 2 L4 6 L8 10' : 'M4 2 L8 6 L4 10'} /></svg>
                              </button>
                            ))}
                            <EventTimeline
                              stops={mainEventStops}
                              duration={Number(mainGame?.duration_seconds) || 0}
                              selectedKey={selectedMainGameEventKeyResolved}
                              onSelect={selectMainEvent}
                            />
                          </div>
                          {mainEventMapHover ? (
                            <div
                              className="workflow-event-map-tooltip"
                              style={{ left: `${mainEventMapHover.x}px`, top: `${mainEventMapHover.y}px` }}
                            >
                              <span
                                className="workflow-event-map-tooltip-dot"
                                style={{ background: mainEventMapHover.ownerColor }}
                              />
                              <span className="workflow-event-map-tooltip-text">
                                <strong>{mainEventMapHover.ownerName}</strong>
                                {mainEventMapHover.baseName ? (
                                  <span className="workflow-event-map-tooltip-base">{localizeBaseName(mainEventMapHover.baseName, t)}</span>
                                ) : null}
                              </span>
                            </div>
                          ) : null}
                        </div>
                        <aside className="workflow-events-details">
                          <div className="workflow-events-clock">
                            <span className="workflow-events-clock-time">
                              {formatDuration(Number.isFinite(mainClipSecond) ? mainClipSecond : (selectedMainGameEvent?.second ?? 0))}
                            </span>
                          </div>
                          <MomentDetails
                            replayId={mainGame.replay_id}
                            event={selectedMainGameEvent}
                            second={mainClipSecond}
                            cameras={mainClipCameras}
                            span={Number.isFinite(mainFreeSecond) ? freeDetailsWindow(mainFreeSecond, mainClipSecond, Number(mainGame?.duration_seconds) || 0) : null}
                            players={mainMomentPlayers}
                            alliances={mainGame.alliance_timeline}
                            mapWidth={mainGame.map_width_pixels}
                            mapHeight={mainGame.map_height_pixels}
                          />
                          {!hasTeamInfo ? (
                            <div className="workflow-section-warning workflow-events-warning">
                              {t('events.teamWarning', { reason: mainGame?.team_info_incomplete ? t('games.teamInfoIncomplete') : t('games.noTeamInfo') })}
                            </div>
                          ) : null}
                          {mainEngineEventSeconds.length ? null : (
                            <div className="workflow-section-warning workflow-events-warning">
                              {t('events.narrativeWarning')}
                            </div>
                          )}
                          {mainGame?.can_stage ? (
                            <div className="workflow-game-stage-buttons viewer-stage-buttons">
                              {mainGame?.own_copy_file_name
                                ? [stageButton('own', 'game.stage.yourReplay', 'game.stage.tipOwn'), stageButton('complete', 'game.stage.completeReplay', 'game.stage.tipComplete')]
                                : stageButton(undefined, 'game.stage.button', 'game.stage.tip')}
                            </div>
                          ) : null}
                          {mainMomentsOpen ? (
                            <div className="viewer-side">
                              {mainGame?.map_width_pixels ? (
                                <ViewerMinimap
                                  stage={mainStage}
                                  mapUrl={mainMapVisualAvailable ? mainMapVisualURL : null}
                                  mapWidth={mainGame.map_width_pixels}
                                  mapHeight={mainGame.map_height_pixels}
                                  onLook={lookMainMinimap}
                                />
                              ) : <span />}
                              <div className="viewer-side-main">
                                <ViewerUnit stage={mainStage} selected={mainSelectedUnit} players={mainPovPlayers} onGone={clearMainSelectedUnit} />
                                <ViewerControls
                                  mode={mainViewMode}
                                  onMode={(m) => pickMainView(m, m === 'auto' ? (mainAutoPov ?? OBSERVER) : undefined)}
                                  pov={mainAutoPov}
                                  povs={mainPovPlayers}
                                  onPov={(pov) => pickMainView('auto', pov)}
                                  keyLit={mainCycleLit}
                                  paused={mainPaused}
                                  onPause={toggleMainPaused}
                                  muted={mainMuted}
                                  onMute={toggleMainMuted}
                                  music={mainMusic}
                                  onMusic={toggleMainMusic}
                                  short={mainShort}
                                  onShort={() => setMainShort((v) => !v)}
                                  review={mainViewMode === 'auto' ? (
                                    <AutoCamReview
                                      autoCam={mainAutoCam}
                                      replayId={mainGame.replay_id}
                                      fileName={mainGame.file_name}
                                      second={mainClipSecond}
                                      zoom={mainAutoZoom}
                                      players={mainPovPlayers}
                                      paused={mainPaused}
                                      setPaused={setMainPaused}
                                    />
                                  ) : null}
                                />
                              </div>
                            </div>
                          ) : null}
                        </aside>
                      </div>
                  </div>
                )}


                {mainGameTab === 'hotkeys' && (
                  <div className="workflow-card">
                    {mainGameHotkeysLoading ? <div className="chart-empty">{t('hotkeys.loading')}</div> : null}
                    {!mainGameHotkeysLoading && mainGameHotkeysError ? <div className="chart-empty">{mainGameHotkeysError}</div> : null}
                    {!mainGameHotkeysLoading && !mainGameHotkeysError && mainGameHotkeys ? (
                      <>
                        <HotkeyTimeline key={`hk-${selectedReplayId}-${chartFocus?.target || ''}`} payload={mainGameHotkeys} chartFocus={chartFocus?.tab === 'hotkeys' ? chartFocus : null} markSecond={chartMarkSecond(selectedReplayId)} />
                        <HotkeyMaps
                          replayId={selectedReplayId}
                          players={mainGameHotkeys.players || []}
                          mapUrl={mainMapVisualAvailable ? mainMapVisualURL : null}
                          mapWidth={mainGame?.map_width_pixels}
                          mapHeight={mainGame?.map_height_pixels}
                        />
                      </>
                    ) : null}
                  </div>
                )}

                {mainGameTab === 'economy' && mainSupplyFromEngine && (
                  <EconomyTab
                    key={`economy-${selectedReplayId}-${chartFocus?.target || ''}`}
                    chartFocus={chartFocus?.tab === 'economy' ? chartFocus : null}
                    fileName={mainGame?.file_name}
                    markSecond={chartMarkSecond(selectedReplayId)}
                    mapKind={mainGame?.map_kind}
                    players={mainGamePlayers}
                    timeline={mainGame.production_timeline || []}
                    durationSeconds={mainGame.duration_seconds || 0}
                    playerColor={playerColorToCss}
                  />
                )}

                {mainGameTab === 'skill' && (
                  <SkillTab game={mainGame} players={mainGamePlayers} playerColor={playerColorToCss} />
                )}

                {mainGameTab === 'timings' && (
                  <div className="workflow-timing-charts">
                    {mainTimingViews.length > 1 ? (
                      <div className="workflow-section-top-row">
                        <div className="workflow-production-tabs workflow-timing-tabs" role="tablist" aria-label={t('timings.tabsAria')}>
                          {mainTimingViews.map((view) => (
                            <button
                              key={view}
                              type="button"
                              className={`workflow-production-tab ${mainTimingView === view ? 'workflow-production-tab-active' : ''}`}
                              onClick={() => setMainTimingCategory(view)}
                              role="tab"
                              aria-selected={mainTimingView === view}
                            >
                              {t(TIMING_VIEW_LABELS[view])}
                            </button>
                          ))}
                        </div>
                      </div>
                    ) : null}
                    {mainTimingView === 'carrier' ? (
                      <CarrierTimings event={mainCarrierEvent} playerColor={playerColorToCss} eventLink={gameEventLink} />
                    ) : mainTimingView === 'hydra' ? (
                      <HydraBustTimings event={mainHydraEvent} eventLink={gameEventLink} />
                    ) : mainTimingView === 'mutalisk' && mainGame.mutalisk_timing_summary?.engine?.builds?.length ? (
                      <MutaliskWave
                        wave={mainGame.mutalisk_timing_summary.engine}
                        eventLink={gameEventLink}
                        zergName={mainGame.mutalisk_timing_chart.find((s) => (s.feature_key || '').includes('mutalisk'))?.name}
                        terranName={mainGame.mutalisk_timing_chart.find((s) => (s.feature_key || '').includes('turret'))?.name}
                      />
                    ) : mainTimingView === 'mutalisk' ? (
                      <MutaliskTimingChart
                        zSide={mainGame.mutalisk_timing_chart.find((s) => (s.feature_key || '').includes('mutalisk'))}
                        tSide={mainGame.mutalisk_timing_chart.find((s) => (s.feature_key || '').includes('turret'))}
                        summary={mainGame.mutalisk_timing_summary}
                      />
                    ) : mainTimingView === 'supply' ? (
                      <SupplyTimeline
                        players={mainGamePlayers}
                        timeline={mainGame.production_timeline || []}
                        durationSeconds={mainGame.duration_seconds || 0}
                        playerColor={playerColorToCss}
                      />
                    ) : (
                      <TimingExplorer
                        key={`timings-${selectedReplayId}-${mainTimingShow}-${timingFocus?.units || ''}-${timingFocus?.aim || ''}`}
                        game={mainGame}
                        players={mainGamePlayers}
                        playerColor={playerColorToCss}
                        focus={timingFocus}
                        mark={chartMarkSecond(selectedReplayId)}
                        show={mainTimingShow}
                        phase={mainTimingPhase}
                        onPhase={setMainTimingPhase}
                        onMoment={mainMomentsOpen ? openMainMoment : undefined}
                      />
                    )}
                  </div>
                )}
                {mainGameTab === 'build-orders' && (
                  <div className="workflow-timing-charts">
                    {mainBuildOrderView ? (
                      <div id={buildOrderDomId(mainBuildOrderView.key)} className="workflow-card build-order-section">
                        <div className="workflow-section-top-row bo-tabs-row">
                          <div className="workflow-production-tabs" role="tablist">
                            {mainBuildOrderView.players.map((entry) => (
                              <button
                                key={entry.playerId}
                                type="button"
                                role="tab"
                                aria-selected={entry.playerId === mainBuildOrderView.group.player_id}
                                className={`workflow-production-tab ${entry.playerId === mainBuildOrderView.group.player_id ? 'workflow-production-tab-active' : ''}`}
                                onClick={() => openBuildOrder(buildOrderKey(entry.primary))}
                              >
                                {entry.name}
                              </button>
                            ))}
                          </div>
                        </div>
                        {(() => {
                          const me = mainBuildOrderView.group.player_id;
                          const foe = mainGamePlayers.length === 2 ? mainGamePlayers.find((p) => p.player_id !== me) : null;
                          return (
                            <BuildStory
                              key={mainBuildOrderView.key}
                              title={(
                                <>
                                  {buildOrderLabel(mainBuildOrderView.group)}
                                  {featureIsBeta(markerRegistry?.[mainBuildOrderView.group.feature_key]) ? (
                                    <sup className="workflow-beta-tag" data-tip={t('marker.betaTooltip')} aria-label={t('chart.bo.betaAria')}>β</sup>
                                  ) : null}
                                </>
                              )}
                              variants={mainBuildOrderView.groups.filter((bo) => buildOrderKey(bo) !== mainBuildOrderView.key).map((bo) => {
                                const key = buildOrderKey(bo);
                                return (
                                  <a
                                    key={key}
                                    href={buildOrderHref(key)}
                                    className="bo-variant"
                                    onClick={(event) => {
                                      if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
                                      event.preventDefault();
                                      openBuildOrder(key);
                                    }}
                                  >
                                    {buildOrderLabel(bo)}
                                    {featureIsBeta(markerRegistry?.[bo.feature_key]) ? (
                                      <sup className="workflow-beta-tag" data-tip={t('marker.betaTooltip')} aria-label={t('chart.bo.betaAria')}>β</sup>
                                    ) : null}
                                  </a>
                                );
                              })}
                              group={mainBuildOrderView.group}
                              milestones={mainMilestones}
                              foe={foe}
                              foeGroup={mainBuildOrderView.players.find((p) => p.playerId === foe?.player_id)?.primary}
                              foeMilestones={(mainGame?.milestones || []).find((m) => m.player_id === foe?.player_id)}
                              reference={mainBuildOrderShownReference}
                              switcher={mainBuildOrderSwitch}
                              onMoment={mainMomentsOpen ? openMainMoment : undefined}
                              map={{ replayId: selectedReplayId, mapUrl: mainMapVisualAvailable ? mainMapVisualURL : null, mapWidth: mainGame?.map_width_pixels, mapHeight: mainGame?.map_height_pixels, mapAlt: t('events.mapAlt', { map: mainGame?.map_name }) }}
                            />
                          );
                        })()}
                      </div>
                    ) : (
                      <div className="workflow-card">
                        <div className="chart-empty">{t('buildOrders.none')}</div>
                      </div>
                    )}
                  </div>
                )}
                {mainGameTab === 'alliances' && (
                  <div className="workflow-timing-charts">
                    {mainGame?.team_stacking ? (
                      <div className="workflow-section-warning">
                        {t('alliances.stackingWarning', { minutes: Math.round((mainGame.alliance_stacking_threshold_seconds || 300) / 60) })}
                      </div>
                    ) : null}
                    <AllianceTimeline
                      players={Array.isArray(mainGame?.players) ? mainGame.players : []}
                      timeline={Array.isArray(mainGame?.alliance_timeline) ? mainGame.alliance_timeline : []}
                      chat={Array.isArray(mainGame?.alliance_tab_chat) ? mainGame.alliance_tab_chat : []}
                      gameEvents={Array.isArray(mainGame?.game_events) ? mainGame.game_events : []}
                      durationSeconds={mainGame?.duration_seconds || 0}
                      earlyEndsAt={mainGame?.early_game_ends_at_second || 0}
                      midEndsAt={mainGame?.mid_game_ends_at_second || 0}
                      stackingThresholdSeconds={mainGame?.alliance_stacking_threshold_seconds || 300}
                      getRaceIcon={getWorkerIconForRace}
                      getPlayerColor={(p) => playerColorToCss(p?.color)}
                    />
                  </div>
                )}
              </>
            ) : (
              <div className="chart-empty">{t('game.selectPrompt')}</div>
            )}
          </div>
        )}

        {activeView === 'player' && (() => {
          const isFeaturedPlayer = isFeaturedPlayerKey(selectedPlayerKey);
          const featured = mainPlayer?.featured || null;
          return (
          <div className="workflow-panel workflow-panel--player">
            {selectedPlayerKey ? (
              <>
                <div className={`workflow-title-row ${isFeaturedPlayer ? 'workflow-player-title-featured' : ''}`}>
                  {isFeaturedPlayer ? <ProPhoto url={featured?.photo_url} name={t.proName(featured?.label, featured?.name_ko)} credit={featured?.photo_credit} large /> : null}
                  <div className="workflow-player-title-wrap">
                    <h2>
                      <span className="workflow-name-with-flag">
                        <CountryFlag code={mainPlayer?.country_code} playerKey={isFeaturedPlayer ? '' : (mainPlayer?.player_key || selectedPlayerKey)} />
                        <PlayerDisplayName name={isFeaturedPlayer ? t.proName(mainPlayer?.player_name || '', featured?.name_ko) : (mainPlayer?.player_name || selectedPlayerKey)} />
                      </span>
                      {isFeaturedPlayer ? <FeaturedBadge /> : <BotBadge games={mainPlayer?.bot_games} />}
                      {!isFeaturedPlayer && mainPlayer?.primary_badge ? (
                        <IdentityBadge badge={mainPlayer.primary_badge} secondaryBadge={mainPlayer.secondary_badge} showAll />
                      ) : !isFeaturedPlayer && mainPlayer?.fingerprint_match ? (
                        <span className="workflow-fingerprint-match"><FingerprintBadge match={mainPlayer.fingerprint_match} /></span>
                      ) : null}
                    </h2>
                    {isFeaturedPlayer && featured ? (
                      <div className="workflow-featured-links">
                        {featured.main_race ? <span>{raceLabel(featured.main_race)}</span> : null}
                        <span>{t('player.featured.gamesSampled', { count: featured.games_sampled })}</span>
                        {featured.liquipedia ? <a href={featured.liquipedia} target="_blank" rel="noopener noreferrer">Liquipedia</a> : null}
                      </div>
                    ) : null}
                  </div>
                </div>
                {!isFeaturedPlayer ? <YouAlsoPlayAs profiles={mainPlayer?.you_profiles} onOpenPlayer={openMainPlayer} /> : null}
                {mainPlayerLoading ? (
                  <div className="workflow-meta">
                    <span className="workflow-subtle-note">{t('player.loadingOverview')}</span>
                  </div>
                ) : null}
                <div className="workflow-game-tab-stack">
                  <div className="workflow-production-tabs workflow-game-main-tabs" role="tablist" aria-label={t('player.sectionsAria')}>
                    <button type="button" role="tab" aria-selected={mainPlayerTab === 'summary'}
                      className={`workflow-production-tab ${mainPlayerTab === 'summary' ? 'workflow-production-tab-active' : ''}`}
                      onClick={() => { setMainPlayerTab('summary'); setMainPlayerSubtab(''); }}>
                      {t('tabs.summary')}
                    </button>
                    {mainPlayerHasInsights ? (
                      <button type="button" role="tab" aria-selected={mainPlayerTab === 'insights'}
                        className={`workflow-production-tab ${mainPlayerTab === 'insights' ? 'workflow-production-tab-active' : ''}`}
                        onClick={() => { setMainPlayerTab('insights'); setMainPlayerSubtab(''); }}>
                        {t('player.tabs.insights')} <BetaTag />
                      </button>
                    ) : null}
                    {mainPlayerHasHotkeys || mainPlayerTab === 'hotkeys' ? (
                      <button type="button" role="tab" aria-selected={mainPlayerTab === 'hotkeys'}
                        className={`workflow-production-tab ${mainPlayerTab === 'hotkeys' ? 'workflow-production-tab-active' : ''}`}
                        onClick={() => { setMainPlayerTab('hotkeys'); setMainPlayerSubtab(''); }}>
                        {t('tabs.hotkeys')}
                      </button>
                    ) : null}
                    {!isFeaturedPlayer ? (
                      <button type="button" role="tab" aria-selected={mainPlayerTab === 'chat-summary'}
                        className={`workflow-production-tab ${mainPlayerTab === 'chat-summary' ? 'workflow-production-tab-active' : ''}`}
                        onClick={() => { setMainPlayerTab('chat-summary'); setMainPlayerSubtab(''); }}>
                        {t('player.tabs.chatSummary')}
                      </button>
                    ) : null}
                    {mainPlayerShowsPlays ? (
                      <button type="button" role="tab" aria-selected={mainPlayerTab === 'plays'}
                        className={`workflow-production-tab ${mainPlayerTab === 'plays' ? 'workflow-production-tab-active' : ''}`}
                        onClick={() => { setMainPlayerTab('plays'); setMainPlayerSubtab(''); }}>
                        {t('player.tabs.plays')}
                      </button>
                    ) : null}
                  </div>

                </div>

                <div className="workflow-cards">
                  {mainPlayerTab === 'summary' && (() => {
                    const bnet = mainPlayer?.bnet_profile;
                    // A profile is now also sent for a toon Battle.net does not
                    // have, so its presence no longer means there are stats to
                    // show. found is what separates an account from an answer
                    // of "no such account".
                    const bnetHasAnswer = !!bnet && !!bnet.found;
                    const isSBPlayer = isShieldBatteryKey(mainPlayer?.player_key || selectedPlayerKey);
                    const showBnet = !isSBPlayer && (!!bnet || isFeaturedPlayer || Number(mainPlayer?.bnet_games || 0) > 0);
                    // One miss only rules out one gateway. Until the sweep has
                    // covered them all, "not on Battle.net" would be a guess.
                    const bnetSweepDone = !!bnet && !bnet.found
                      && Number(bnet.gateways_total || 0) > 0
                      && Number(bnet.gateways_checked || 0) >= Number(bnet.gateways_total);
                    const bnetAbsenceMessage = bnetSweepDone
                      ? t('player.bnet.noAccount')
                      : (!bnetDisabled && bnetState === 'connected')
                        ? t('player.bnet.fetchingProfile')
                        : t('player.bnet.connectPrompt');
                    const bnetRecent = Array.isArray(bnet?.recent_games) ? bnet.recent_games : [];
                    const bnetLastPlayed = bnet?.last_played_at ? formatRelativeReplayDate(bnet.last_played_at) : '';
                    const bnetLastPlayedFreshness = bnetFreshness(bnet?.fetched_at);
                    const keyOf = (name) => String(name || '').trim().toLowerCase();
                    // player_name carries the "you" marker, so the subject is
                    // matched on the undecorated key instead.
                    const aliasSeen = new Set([keyOf(mainPlayer?.player_key || selectedPlayerKey), keyOf(bnet?.toon)]);
                    const aliases = [];
                    (bnet?.toons || []).forEach((t) => {
                      const key = keyOf(t.toon);
                      if (!key || aliasSeen.has(key)) return;
                      aliasSeen.add(key);
                      aliases.push(t.toon);
                    });
                    const games = Array.isArray(mainPlayerLastGames) ? mainPlayerLastGames : [];
                    const playerName = String(mainPlayer?.player_name || '');
                    const isYou = playerName.endsWith(YOU_MARKER);
                    const skillCard = !isFeaturedPlayer && mainPlayer?.skill ? (
                      <SkillCard
                        summary={mainPlayer.skill}
                        name={isYou ? playerName.slice(0, -YOU_MARKER.length).trimEnd() : playerName}
                        races={cardRaces(mainPlayer.race_breakdown).map((race) => ({ race, icon: getWorkerIconForRace(race) })).filter((r) => r.icon)}
                        apm={mainPlayer.average_apm}
                        onDownload={isYou ? (svg, asOf) => {
                          downloadSvgAsPng(svg, skillCardFileName(playerName.slice(0, -YOU_MARKER.length).trimEnd(), asOf)).catch((err) => console.error('skill card download', err));
                        } : undefined}
                      />
                    ) : null;
                    return (
                      <div className="workflow-card">
                        <div className="wps-top-row">
                        {skillCard}
                        {isSBPlayer || (isFeaturedPlayer && (mainPlayer?.sb_profile || mainPlayer?.sb_refreshing)) ? (
                          <ShieldBatterySection profile={mainPlayer?.sb_profile} refreshing={!!mainPlayer?.sb_refreshing} />
                        ) : null}
                        {showBnet ? (
                          <div className="wps-section">
                            <div className="workflow-card-title wps-section-title wps-section-title--with-notice">
                              <span>{t('player.bnet.title')}</span>
                              {bnetHasAnswer && mainPlayer?.bnet_refreshing ? (
                                <span className="engine-notice engine-notice--running" role="status">{t('player.bnet.refreshing')}</span>
                              ) : null}
                            </div>
                            {!bnetHasAnswer ? (
                              <div className="chart-empty">{bnetAbsenceMessage}</div>
                            ) : (<>
                            {aliases.length && !isYou ? (
                              <div className="wps-aliases">
                                <span className="wps-aliases-label">{t('player.bnet.alsoPlaysAs')}</span>
                                <div className="wps-aliases-list">
                                  {aliases.map((alias) => {
                                    const aliasKey = keyOf(alias);
                                    return mainPlayerKnownAliases[aliasKey] ? (
                                      <button
                                        key={aliasKey}
                                        type="button"
                                        className="wps-alias wps-alias-known"
                                        title={t('player.viewThisPlayer')}
                                        onClick={() => openMainPlayer(aliasKey)}
                                      >
                                        {alias}
                                      </button>
                                    ) : (
                                      <span key={aliasKey} className="wps-alias">{alias}</span>
                                    );
                                  })}
                                </div>
                              </div>
                            ) : null}
                            <div className="wps-stats">
                              <div className="wps-stat">
                                <span className="wps-stat-label">{t('player.bnet.ladder')}</span>
                                <span className="wps-stat-value">
                                  {(() => {
                                    if (bnet.plays_ladder == null) return <NoValue />;
                                    if (!bnet.plays_ladder) return t('player.bnet.unranked');
                                    // A laddering account with a 0 rating is a
                                    // real 0, so it must print as one.
                                    const mmr = bnet.mmr ?? bnet.highest_mmr;
                                    return mmr == null ? t('player.bnet.playsLadder') : t('player.bnet.mmr', { mmr });
                                  })()}
                                </span>
                                {(() => {
                                  if (!bnet.plays_ladder) return null;
                                  const parts = [];
                                  if (bnet.ladder_wins != null || bnet.ladder_losses != null) {
                                    parts.push(`${bnet.ladder_wins ?? 0}-${bnet.ladder_losses ?? 0}`);
                                  }
                                  if (bnet.highest_mmr != null && bnet.highest_mmr > (bnet.mmr ?? 0)) {
                                    parts.push(t('player.bnet.peak', { mmr: bnet.highest_mmr }));
                                  }
                                  return parts.length ? <span className="wps-stat-sub">{parts.join(', ')}</span> : null;
                                })()}
                              </div>
                              <div className="wps-stat">
                                <span className="wps-stat-label">{t('player.stats.games')}</span>
                                <span className="wps-stat-value">
                                  {bnet.lifetime_games == null ? <NoValue /> : bnet.lifetime_games.toLocaleString()}
                                </span>
                              </div>
                              <div className="wps-stat">
                                <span className="wps-stat-label">{t('player.bnet.allTimeApm')}</span>
                                <span className="wps-stat-value">
                                  {bnet.average_apm == null ? <NoValue /> : bnet.average_apm.toFixed(1)}
                                </span>
                              </div>
                              {bnetLastPlayedFreshness === 'expired' ? null : (
                              <div
                                className={`wps-stat${bnetLastPlayedFreshness === 'outdated' ? ' wps-stat--outdated' : ''}`}
                                title={bnetLastPlayedFreshness === 'outdated' ? t('player.bnet.outdated') : undefined}
                              >
                                <span className="wps-stat-label">{t('common.lastPlayed')}</span>
                                <span className="wps-stat-value">{bnetLastPlayed || <NoValue />}</span>
                                <span className="wps-stat-sub">
                                  {bnet.games_last_week == null
                                    ? <NoValue />
                                    : t('player.bnet.gamesLastWeek', { count: bnet.games_last_week })}
                                </span>
                                {bnet.fetched_at ? (
                                  <span className="wps-stat-sub" title={bnet.fetched_at}>
                                    {t('player.bnet.checked', { when: formatDaysAgoCompactWith(t, Math.floor((Date.now() - Date.parse(bnet.fetched_at)) / 86400000)).toLowerCase() })}
                                  </span>
                                ) : null}
                              </div>
                              )}
                            </div>
                            </>)}
                          </div>
                        ) : null}
                        </div>
                        {isFeaturedPlayer ? (() => {
                          const sbRecent = Array.isArray(mainPlayer?.sb_profile?.recent_games) ? mainPlayer.sb_profile.recent_games : [];
                          const recentGames = mergeServerRecentGames(bnetHasAnswer ? bnetRecent : [], sbRecent);
                          const showServer = new Set(recentGames.map((g) => g.server)).size > 1;
                          const showApm = recentGames.some((g) => g.apm);
                          const showDownload = recentGames.some((g) => g.server === 'sb');
                          const rowClass = 'workflow-bnet-game-row';
                          const rowStyle = {
                            gridTemplateColumns: ['26px', '110px', showServer ? '110px' : null, 'minmax(140px, 230px)', '64px', '44px', '34px',
                              showApm ? '44px' : null, 'minmax(0, 1fr)', showDownload ? '150px' : null].filter(Boolean).join(' '),
                          };
                          return (
                          <div className="wps-section">
                            <div className="workflow-card-title wps-section-title"><span>{t('player.bnet.recentGames')}</span></div>
                            {recentGames.length === 0 ? (
                              <div className="chart-empty">{!bnetHasAnswer && !mainPlayer?.sb_profile ? bnetAbsenceMessage : t('player.bnet.noRecentGames')}</div>
                            ) : (
                              <div className="workflow-bnet-games">
                                <div className={`${rowClass} wbg-head`} style={rowStyle}>
                                  <span className="wbg-race" />
                                  <span className="wbg-when">{t('player.bnet.table.when')}</span>
                                  {showServer ? <span className="wbg-server">{t('player.bnet.table.server')}</span> : null}
                                  <span className="wbg-map">{t('common.map')}</span>
                                  <span className="wbg-type">{t('player.lastGames.type')}</span>
                                  <span className="wbg-length">{t('common.time')}</span>
                                  <span className="wbg-result">{t('common.winLoss')}</span>
                                  {showApm ? <span className="wbg-apm">APM</span> : null}
                                  <span className="wbg-opp">{t('player.bnet.table.opponent')}</span>
                                  {showDownload ? <span className="wbg-dl" /> : null}
                                </div>
                                {recentGames.map((g) => {
                                  const raceIcon = getWorkerIconForRace(g.race);
                                  const result = String(g.result || '');
                                  // ❓ for an unknown result, matching the session record. A middle dot
                                  // read as a separator or a rendering fault rather than as
                                  // "nobody knows who won".
                                  const resultEmoji = result === 'win' ? '✅' : result === 'loss' ? '❌' : '❓';
                                  const resultTitle = result === 'win' ? t('player.result.win')
                                    : result === 'loss' ? t('player.result.loss')
                                    : t('player.result.undetermined');
                                  return (
                                    <div key={g.key} className={rowClass} style={rowStyle} {...externalGameRowProps(g.url)}>
                                      <span className="wbg-race">{raceIcon ? <img src={raceIcon} alt={raceLabel(g.race)} title={raceLabel(g.race)} /> : null}</span>
                                      <span className="wbg-when" title={g.playedAt}>{formatRelativeReplayDate(g.playedAt)}</span>
                                      {showServer ? <span className="wbg-server">{t(g.server === 'sb' ? 'player.sb.title' : 'player.bnet.title')}</span> : null}
                                      <span className="wbg-map" title={g.mapName}>
                                        {g.mapName || <NoValue />}
                                        {g.ladder ? <span className="wbg-ladder">{t('player.bnet.ladder')}</span> : null}
                                      </span>
                                      <span className="wbg-type">
                                        {g.type || (g.playerCount ? t('player.bnet.playersCount', { count: g.playerCount }) : '')}
                                      </span>
                                      <span className="wbg-length">{g.durationSeconds ? formatDuration(g.durationSeconds) : ''}</span>
                                      <span className="wbg-result" title={resultTitle}>{resultEmoji}</span>
                                      {showApm ? <span className="wbg-apm">{g.apm || ''}</span> : null}
                                      <span className="wbg-opp">
                                        {g.opponents.map((o, i) => (
                                          <span key={`${o.playerKey || o.name}-${i}`}>
                                            {i > 0 ? ', ' : ''}
                                            {o.local ? (
                                              <button type="button" className="wps-alias wps-alias-known" onClick={() => openMainPlayer(o.playerKey)}>{o.name}</button>
                                            ) : o.name}
                                            {o.race ? ` (${o.race.slice(0, 1)})` : ''}
                                          </span>
                                        ))}
                                      </span>
                                      {showDownload ? (
                                        <span className="wbg-dl">
                                          {g.server === 'sb' ? <SBDownloadButton game={g} onOpen={(replayId) => openMainGame(replayId)} /> : null}
                                        </span>
                                      ) : null}
                                    </div>
                                  );
                                })}
                              </div>
                            )}
                          </div>
                          );
                        })() : null}
                        {!isFeaturedPlayer ? (
                        <div className="wps-section">
                          <div className="workflow-card-title wps-section-title wps-section-title--with-meta">
                            <span>{t('player.localGames')}</span>
                            {mainPlayer ? (
                              <span className="wps-section-meta">{t('player.stats.games')} <strong>{mainPlayer.games_played.toLocaleString()}</strong></span>
                            ) : null}
                          </div>
                        {mainPlayerLastGamesLoading ? <div className="chart-empty">{t('player.lastGames.loading')}</div> : null}
                        {!mainPlayerLastGamesLoading && mainPlayerLastGamesError ? <div className="chart-empty">{mainPlayerLastGamesError}</div> : null}
                        {!mainPlayerLastGamesLoading && !mainPlayerLastGamesError && games.length > 0 ? (
                          <div className="workflow-last-games">
                            <div className="workflow-last-game-row wlg-head">
                              <span className="wlg-race" />
                              <span className="wlg-when">{t('games.table.played')}</span>
                              <span className="wlg-format">{t('player.lastGames.type')}</span>
                              <span className="wlg-len">{t('common.time')}</span>
                              <span className="wlg-map">{t('common.map')}</span>
                              <span className="wlg-result">{t('common.winLoss')}</span>
                              <span className="wlg-apm">APM</span>
                              <span className="wlg-featuring">{t('common.featuring')}</span>
                              <span className="wlg-comp"><CompositionZonesHeader /></span>
                            </div>
                            {games.map((g) => {
                              const cp = g.current_player;
                              const patterns = filterSummaryPillPatterns(cp?.detected_patterns || [], false);
                              const boPatterns = patterns.filter((pt) => isOpenerEventType(pt?.event_type));
                              const phases = Array.isArray(cp?.composition) ? cp.composition : [];
                              const winnerKnown = (g.players || []).some((player) => player.team_won);
                              const resultEmoji = !winnerKnown ? '❓' : (cp?.disconnected ? '🔌' : (cp?.team_won ? '✅' : '❌'));
                              const resultTitle = !winnerKnown ? t('player.result.undetermined') : (cp?.disconnected ? t('player.result.disconnected') : (cp?.team_won ? t('player.result.win') : t('player.result.loss')));
                              const raceIcon = getWorkerIconForRace(cp?.race);
                              const detail = mainPlayerLastGameDetails[g.replay_id];
                              const detailPlayer = (detail?.players || []).find((p) => p.player_id === cp?.player_id);
                              return (
                                <div
                                  key={g.replay_id}
                                  className="workflow-last-game-row"
                                  role="button"
                                  tabIndex={0}
                                  onClick={(e) => { if (!e.target.closest('.workflow-pill-link')) openMainGame(g.replay_id); }}
                                  onKeyDown={(e) => { if (e.key === 'Enter') openMainGame(g.replay_id); }}
                                >
                                  <span className="wlg-race">
                                    {raceIcon ? <img src={raceIcon} alt={raceLabel(cp?.race)} title={raceLabel(cp?.race)} /> : null}
                                  </span>
                                  <span className="wlg-when" title={g.replay_date}>{formatRelativeReplayDate(g.replay_date)}</span>
                                  <span className="wlg-format">
                                    {(() => {
                                      const format = g.team_format || '';
                                      const matchup = String(g.matchup || '');
                                      if (format && format !== '1v1') return format;
                                      if (!matchup) return format;
                                      const mine = String(cp?.race || '').slice(0, 1).toUpperCase();
                                      const sides = matchup.split('v');
                                      if (mine && sides.length === 2 && sides[1] === mine && sides[0] !== mine) {
                                        return `${sides[1]}v${sides[0]}`;
                                      }
                                      return matchup;
                                    })()}
                                  </span>
                                  <span className="wlg-len"><GameLength game={g} /></span>
                                  <span className="wlg-map">{renderMapNameWithKind(g.map_name, g.map_kind)}</span>
                                  <span className="wlg-result" title={resultTitle}>{resultEmoji}</span>
                                  <span className="wlg-apm" title="APM">{cp?.apm ?? ''}</span>
                                  <span className="wlg-featuring">
                                    {detail && detailPlayer ? renderPlayerFeaturingPills(detail, detailPlayer, markerRegistry, {
                                      buildOrder: (pattern) => {
                                        const bo = (detail.build_orders || []).find((b) => b.player_id === detailPlayer.player_id && b.feature_key === pattern?.event_type);
                                        if (!bo) return undefined;
                                        const key = buildOrderKey(bo);
                                        return { href: `?view=game&replay=${g.replay_id}&gameTab=build-orders`, tab: 'build-orders', onOpen: () => openMainGame(g.replay_id, { initialGameTab: 'build-orders', initialBuildOrder: key }) };
                                      },
                                      openEvent: (event) => openMainGame(g.replay_id, { initialEvent: event }),
                                      patternEvent: (pattern) => {
                                        if (opensMutaliskChart(detail, pattern)) {
                                          return { href: `?view=game&replay=${g.replay_id}&gameTab=timings&timing=mutalisk`, tab: 'timings', onOpen: () => openMainGame(g.replay_id, { initialGameTab: 'timings', initialTiming: 'mutalisk' }) };
                                        }
                                        const event = findPatternEvent(detail.game_events, detailPlayer, pattern);
                                        if (!event) return undefined;
                                        const chart = chartOfEvent(event);
                                        const href = chart ? `?view=game&replay=${g.replay_id}&gameTab=timings&timing=${chart}` : `?view=game&replay=${g.replay_id}&gameTab=events`;
                                        return { href, tab: chart ? 'timings' : 'events', onOpen: () => openMainGame(g.replay_id, { initialEvent: event }) };
                                      },
                                    }) : (
                                      <OneRowPills className="workflow-pattern-pills">
                                        {boPatterns.map((pattern, idx) => renderPatternPill(pattern, `lg-${g.replay_id}-bo-${idx}`, undefined, markerRegistry))}
                                      </OneRowPills>
                                    )}
                                  </span>
                                  <span className="wlg-comp">
                                    {phases.length > 0 ? <CompositionZones phases={phases} /> : null}
                                  </span>
                                </div>
                              );
                            })}
                          </div>
                        ) : null}
                        {!mainPlayerLastGamesLoading && !mainPlayerLastGamesError && mainPlayerLastGames && games.length === 0 ? (
                          <div className="chart-empty">{t('player.lastGames.none')}</div>
                        ) : null}
                        </div>
                        ) : null}
                      </div>
                    );
                  })()}

                  {mainPlayerTab === 'insights' && mainPlayerHasInsights ? (
                    <PlayerInsights insights={mainPlayerInsights} />
                  ) : null}

                  {mainPlayerTab === 'hotkeys' && (
                    <div className="workflow-card">
                      {mainPlayerHotkeySigLoading ? <div className="chart-empty">{t('hotkeys.loadingSignature')}</div> : null}
                      {!mainPlayerHotkeySigLoading && mainPlayerHotkeySigError ? <div className="chart-empty">{mainPlayerHotkeySigError}</div> : null}
                      {!mainPlayerHotkeySigLoading && !mainPlayerHotkeySigError && mainPlayerHotkeySig ? (
                        <HotkeySignature payload={mainPlayerHotkeySig} loadingNotice={libraryLoadingCopy} />
                      ) : null}
                    </div>
                  )}

                  {mainPlayerTab === 'plays' && mainPlayerShowsPlays ? (
                    <HighlightVideo
                      playerKey={mainPlayer?.player_key || selectedPlayerKey}
                      highlights={highlights}
                      titleOf={clipTitleOf}
                      onWatch={(p) => window.open(`${window.location.pathname}?${new URLSearchParams({ view: 'game', replay: String(p.game.replay_id), gameTab: 'events', event: `${p.event.type}@${p.event.second}` })}`, '_blank', 'noopener')}
                      onReview={startPlaysReview}
                      onMakeVideo={(sources) => setVideoModal({ reel: true, sources, track: reelTrack(sources) })}
                    />
                  ) : null}
                  {mainPlayerTab === 'chat-summary' && (
                    <div className="workflow-card workflow-card-chat-summary">
                      <div className="workflow-card-title"><span>{t('chat.title')}</span></div>
                      {mainPlayerChatSummaryLoading ? <div className="chart-empty">{t('chat.loading')}</div> : null}
                      {!mainPlayerChatSummaryLoading && mainPlayerChatSummaryError ? <div className="chart-empty">{mainPlayerChatSummaryError}</div> : null}
                      {!mainPlayerChatSummaryLoading && !mainPlayerChatSummaryError && (Number(mainPlayerChatSummary?.total_messages) || 0) === 0 ? (
                        <div className="chart-empty">{libraryLoadingCopy || t('chat.none')}</div>
                      ) : (
                        !mainPlayerChatSummaryLoading && !mainPlayerChatSummaryError && mainPlayerChatSummary ? (
                          <>
                            <div className="workflow-subtle-note">
                              {t('chat.stats', { messages: mainPlayerChatSummary?.total_messages || 0, games: mainPlayerChatSummary?.games_with_chat || 0, terms: mainPlayerChatSummary?.distinct_terms || 0 })}
                            </div>
                            <div className="workflow-card-subtitle"><span>{t('chat.topTerms')}</span></div>
                            {(mainPlayerChatSummary?.top_terms || []).length === 0 ? (
                              <div className="chart-empty">{t('chat.notEnough')}</div>
                            ) : (
                              <div className="workflow-pattern-pills">
                                {(mainPlayerChatSummary?.top_terms || []).map((item) => (
                                  <span key={`player-chat-term-${item.term}`} className="workflow-pattern-pill">
                                    <span>{item.term}</span>
                                    <span>{`x${item.count}`}</span>
                                  </span>
                                ))}
                              </div>
                            )}
                            <div className="workflow-card-subtitle"><span>{t('chat.lastMessages')}</span></div>
                            {(mainPlayerChatSummary?.example_messages || []).map((msg, idx) => (
                              <div key={`player-chat-example-${idx}`} className="workflow-chat-line">
                                <span>{msg}</span>
                              </div>
                            ))}
                          </>
                        ) : null
                      )}
                    </div>
                  )}
                </div>
              </>
            ) : (
              <div className="chart-empty">{t('player.selectPrompt')}</div>
            )}
          </div>
          );
        })()}

      </div>

      {showGlobalReplayFilter && (
        <GlobalReplayFilterModal
          config={globalReplayFilterConfig}
          saving={globalReplayFilterSaving}
          error={globalReplayFilterError}
          onClose={() => setShowGlobalReplayFilter(false)}
          onSave={handleSaveGlobalReplayFilter}
          featureFlags={featureFlags}
          featureFlagsSaving={featureFlagsSaving}
          featureFlagsMessage={featureFlagsMessage}
          featureFlagsMessageIsError={featureFlagsMessageIsError}
          onFeatureFlagToggle={handleFeatureFlagToggle}
          libraryMessage={libraryMessage}
          replayDirInput={replayDirInput}
          savedReplayDir={savedReplayDir}
          librarySettingsLoading={librarySettingsLoading}
          librarySettingsSaving={librarySettingsSaving}
          isSampleSet={isSampleSet}
          detectedReplayDir={detectedReplayDir}
          sampleSetLoading={sampleSetLoading}
          onReplayDirChange={setReplayDirInput}
          onSaveReplayDir={handleSaveReplayDir}
          onLoadSampleSet={handleLoadSampleSet}
          onUseDetectedFolder={handleUseDetectedFolder}
          onDismissMessage={() => setLibraryMessage('')}
          initialTab={settingsInitialTab}
        />
      )}

      {sampleNotice ? (
        <div className="ingest-toast ingest-toast-dismissable" role="status">
          <span>{sampleNotice}</span>
          <button
            type="button"
            className="ingest-toast-dismiss"
            aria-label={t('common.dismiss')}
            onClick={() => setSampleNotice('')}
          >
            ×
          </button>
        </div>
      ) : null}

      <div className="app-footer">
        <div className="footer-left">
          {replayCount !== null ? (
            <>
              {t('footer.replaysInDatabase', { count: replayCount.toLocaleString() })}
              <span className="workflow-meta-sep" aria-hidden="true"> · </span>
              <a href={footerSiteUrl} target="_blank" rel="noopener noreferrer">screpdb</a>
              {t('footer.by')}
              <a href="https://marianogappa.github.io" target="_blank" rel="noopener noreferrer">Mariano Gappa</a>
              {currentVersion ? (
                <>
                  <span className="workflow-meta-sep" aria-hidden="true"> · </span>
                  <span
                    className="footer-version"
                    title={currentCommit ? t('footer.commit', { commit: currentCommit }) : undefined}
                  >
                    {currentVersion}
                    {currentCommit && currentCommit !== 'unknown' ? ` (${currentCommit})` : ''}
                  </span>
                  {update && updateDismissed ? <UpdateNotice update={update} quiet /> : null}
                </>
              ) : null}
              <span className="workflow-meta-sep" aria-hidden="true"> · </span>
              <FeedbackLink />
              <span className="workflow-meta-sep" aria-hidden="true"> · </span>
              <a href={chatUrl()} target="_blank" rel="noopener noreferrer">{t('footer.discord')}</a>
            </>
          ) : (
            t('footer.loadingReplayCount')
          )}
        </div>
        <div className="footer-right">
          <LanguageSwitcher />
        </div>
      </div>
    </div>
    </CountryFlagOverrideContext.Provider>
  );
}

export default App;

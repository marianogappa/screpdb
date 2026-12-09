import React from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { getUnitIcon, getWorkerIconForRace } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import {
  W, LEFT, RIGHT, TOP, BOTTOM, CAPTION, STRIP, NEUTRAL, GOOD, BAD, SUBTLE,
  clock, textWidth, lanes, VLine, Build, timeTicks, TickGrid, badges, FaceoffStrip, Tips, Clickable,
} from './timelineParts';

// Medians from 303 ladder TvP Carrier switches: the Terran first saw the Fleet Beacon or a Carrier 168 seconds
// after the Fleet Beacon was started, and moved on the Protoss 134 seconds after that.
const LADDER_UNSEEN = 168;
const LADDER_ATTACK = 134;
const SEEN_AT_ONCE = 20;

const BEACON_ROW = 28;
const LANE = 24;
const GOLIATH_LANE = 20;
const GOLIATH = 16;
const CARRIER = 20;

const Eyes = ({ x, y }) => (
  <g transform={`translate(${x - 11} ${y - 8})`}>
    {[0, 11].map((dx) => (
      <g key={dx} transform={`translate(${dx} 0)`}>
        <ellipse cx="5.5" cy="8" rx="5" ry="7.5" fill="#fafafa" stroke="#3f3f46" strokeWidth="0.8" />
        <ellipse cx="3.6" cy="8.6" rx="2.6" ry="3.2" fill="#18181b" />
        <circle cx="2.8" cy="7.4" r="0.8" fill="#fafafa" />
      </g>
    ))}
  </g>
);

// A Carrier switch on one timeline: the Fleet Beacon and every Carrier from the moment it was ordered to the
// moment it came out, the Terran's Goliaths the same way, how long the switch went unseen, when the Terran
// attacked, and how many Carriers and Goliaths faced each other at each of those moments.
export default function CarrierTimings({ event, eventLink }) {
  const [tickRef, tickFont] = useTickFont(W);
  const t = useT();
  const r = event?.carrier_reaction;
  if (!r) return <div className="workflow-card"><div className="chart-empty">{t('timings.carrier.none')}</div></div>;
  const beacon = r.beacon_second;
  const beaconDone = r.beacon_done_second >= 0 ? r.beacon_done_second : beacon;
  const seen = r.seen_second >= 0 ? r.seen_second : null;
  const charge = seen != null && r.charge_second >= 0 ? r.charge_second : null;
  const lastCarrier = Math.max(beaconDone, ...(r.carriers || []).map((c) => c.done_second));
  const start = Math.max(0, beacon - 45);
  const end = Math.max(beaconDone, seen ?? 0, charge ?? 0, seen == null || charge == null ? Math.min(r.end_second, lastCarrier + 60) : 0) + 50;
  const plotW = W - LEFT - RIGHT;
  const xAt = (sec) => LEFT + ((Math.max(start, sec) - start) / (end - start)) * plotW;

  const carriers = (r.carriers || []).filter((c) => c.start_second < end);
  const carrierLanes = lanes(carriers.map((c) => [xAt(c.start_second) - 6, xAt(c.done_second) + CARRIER / 2 + 4]));
  const carrierRows = Math.max(1, ...carrierLanes.map((l) => l + 1));
  const goliaths = (r.goliaths_made || []).filter((g) => g.start_second < end);
  const goliathLanes = lanes(goliaths.map((g) => [xAt(g.start_second) - 5, xAt(g.done_second) + GOLIATH / 2 + 2]));
  const goliathRows = Math.max(1, ...goliathLanes.map((l) => l + 1));

  const protossTop = TOP;
  const beaconTop = protossTop + CAPTION;
  const carriersTop = beaconTop + BEACON_ROW;
  const stripTop = carriersTop + carrierRows * LANE + 4;
  const terranTop = stripTop + STRIP + 2;
  const goliathsTop = terranTop + CAPTION;
  const plotBottom = goliathsTop + goliathRows * GOLIATH_LANE + 6;
  const H = plotBottom + BOTTOM;

  const unseen = seen != null ? seen - beacon : null;
  const atOnce = unseen != null && unseen <= SEEN_AT_ONCE;
  const unseenGood = unseen != null && unseen <= LADDER_UNSEEN;
  const unseenColor = unseenGood ? GOOD : BAD;
  const bandEnd = seen ?? end;
  const attackGood = charge != null && charge - seen <= LADDER_ATTACK;

  const unseenLabel = seen == null ? t('timings.carrier.neverSpotted') : atOnce ? t('timings.carrier.spottedAtOnce') : `${t('timings.carrier.bandUnseen')} ${clock(unseen)}`;
  const unseenSub = seen != null && !atOnce ? t(unseenGood ? 'timings.carrier.earlier' : 'timings.carrier.later') : '';
  const unseenW = Math.max(textWidth(unseenLabel, 11, true), textWidth(unseenSub, 10));
  const bandLeft = xAt(beacon);
  const bandRight = seen != null ? xAt(seen) - 14 : xAt(end);
  let unseenAt;
  if (atOnce) unseenAt = { x: xAt(seen) + 16, anchor: 'start' };
  else if (bandRight - bandLeft >= unseenW + 12) unseenAt = { x: (bandLeft + bandRight) / 2, anchor: 'middle' };
  else if (bandLeft - LEFT >= unseenW + 8) unseenAt = { x: bandLeft - 6, anchor: 'end' };
  else unseenAt = { x: xAt(bandEnd) + 16, anchor: 'start' };

  const carrierIcon = getUnitIcon('Carrier');
  const goliathIcon = getUnitIcon('Goliath');
  const beaconIcon = getUnitIcon('Fleet Beacon');
  const switchLink = eventLink?.('carrier_switch') || null;
  const spottedLink = eventLink?.('carrier_spotted') || null;
  const counterLink = eventLink?.('carrier_counter') || null;
  const openTitle = t('timings.openEvent');
  const army = (a) => [{ key: 'goliath', icon: goliathIcon, count: Number(a?.goliaths) || 0 }];
  const faceoffs = badges([
    ...(atOnce ? [] : [{ key: 'beacon', second: beacon, open: switchLink, units: army(r.at_beacon) }]),
    ...(seen != null ? [{ key: 'seen', second: seen, units: army(r.at_seen), open: spottedLink }] : []),
    ...(charge != null ? [{ key: 'charge', second: charge, units: army(r.at_charge), open: counterLink, legend: t('timings.faceoff') }] : []),
  ], xAt);

  return (
    <div className="workflow-card timing-chart-card">
      {r.decided ? <div className="workflow-timing-notice">{t('timings.carrier.decided')}</div> : null}
      <div className="workflow-timing-chart-wrap">
        <svg ref={tickRef} className="workflow-timing-scatter" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="xMinYMin meet">
          <defs>
            <clipPath id="carrier-plot">
              <rect x={0} y={0} width={W - RIGHT + 2} height={H} />
            </clipPath>
          </defs>
          <g clipPath="url(#carrier-plot)">
          <Tips>

          <rect x={bandLeft} y={TOP - 4} width={Math.max(0, xAt(bandEnd) - bandLeft)} height={plotBottom - TOP + 4}
            fill={unseenColor} fillOpacity={unseenGood ? 0.06 : 0.11} />
          <Clickable open={switchLink} title={openTitle} tipAt={{ x: unseenAt.x, y: TOP - 8 }}>
          <g>
            <title>{t('timings.carrier.unseenTip', { median: clock(LADDER_UNSEEN) })}</title>
            <text x={unseenAt.x} y={TOP - 30} textAnchor={unseenAt.anchor} fill={unseenColor} fontSize="11" fontWeight="600">{unseenLabel}</text>
            {unseenSub ? <text x={unseenAt.x} y={TOP - 16} textAnchor={unseenAt.anchor} fill={SUBTLE} fontSize="10">{unseenSub}</text> : null}
          </g>
          </Clickable>

          <TickGrid ticks={timeTicks(start, end)} xAt={xAt} bottom={plotBottom} font={tickFont} />

          <image href={getWorkerIconForRace('Protoss')} x={LEFT} y={protossTop + 3} width="15" height="15" />
          <text x={LEFT + 20} y={protossTop + 15} fill="rgba(255,255,255,0.92)" fontSize="12" fontWeight="600">{event.actor?.name}</text>
          <line x1={LEFT} y1={stripTop + STRIP / 2} x2={W - RIGHT} y2={stripTop + STRIP / 2} stroke="rgba(255,255,255,0.12)" strokeWidth="1" />
          <image href={getWorkerIconForRace('Terran')} x={LEFT} y={terranTop + 3} width="15" height="15" />
          <text x={LEFT + 20} y={terranTop + 15} fill="rgba(255,255,255,0.92)" fontSize="12" fontWeight="600">{event.target?.name}</text>

          <Build from={xAt(beacon)} to={xAt(beaconDone)} y={beaconTop + BEACON_ROW / 2} icon={beaconIcon} size={22}
            ring={beaconDone > beacon} done title={`${t('timings.carrier.beacon')} ${clock(beacon)} → ${clock(beaconDone)}`} />

          {carriers.map((c, i) => (
            <Build key={`c${i}`} from={xAt(c.start_second)} to={xAt(c.done_second)} y={carriersTop + carrierLanes[i] * LANE + LANE / 2}
              icon={carrierIcon} size={CARRIER} ring done={c.done_second < end}
              title={`${t('timings.carrier.carrier')} ${clock(c.start_second)} → ${clock(c.done_second)}`} />
          ))}

          {goliaths.map((g, i) => (
            <Build key={`g${i}`} from={xAt(g.start_second)} to={xAt(g.done_second)} y={goliathsTop + goliathLanes[i] * GOLIATH_LANE + GOLIATH_LANE / 2}
              icon={goliathIcon} size={GOLIATH} ring={g.start_second >= start} done={g.done_second < end}
              title={`${t('timings.carrier.goliath')} ${clock(g.start_second)} → ${clock(g.done_second)}`} />
          ))}

          <VLine x={xAt(beacon)} y1={TOP - 4} y2={plotBottom} color={NEUTRAL} />
          {seen != null ? (
            <g>
              <title>{`${t('timings.carrier.spotted')} ${clock(seen)}`}</title>
              <VLine x={xAt(seen)} y1={TOP - 4} y2={plotBottom} color={NEUTRAL} />
              <Clickable open={spottedLink} title={openTitle} tipAt={{ x: xAt(seen), y: TOP - 8 }}>
                <Eyes x={xAt(seen)} y={TOP - 26} />
              </Clickable>
            </g>
          ) : null}
          {charge != null ? (
            <g>
              <title>{t('timings.carrier.attackTip', { after: clock(charge - seen), median: clock(LADDER_ATTACK) })}</title>
              <VLine x={xAt(charge)} y1={TOP - 4} y2={plotBottom} color={attackGood ? GOOD : BAD} width={1.5} />
              <Clickable open={counterLink} title={openTitle} tipAt={{ x: xAt(charge) + 5, y: TOP - 8 }}>
                <text x={xAt(charge) + 5} y={TOP - 30} fill={attackGood ? GOOD : BAD} fontSize="11" fontWeight="600">{t('timings.carrier.attack', { name: event.target?.name })}</text>
                <text x={xAt(charge) + 5} y={TOP - 16} fill={SUBTLE} fontSize="10">{t(attackGood ? 'timings.carrier.earlier' : 'timings.carrier.later')}</text>
              </Clickable>
            </g>
          ) : null}

          <FaceoffStrip faceoffs={faceoffs} top={stripTop} linkTitle={t('timings.openEvent')} />
          </Tips>
          </g>
        </svg>
      </div>
    </div>
  );
}

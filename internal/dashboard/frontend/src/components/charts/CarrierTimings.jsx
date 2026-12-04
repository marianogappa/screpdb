import React from 'react';
import { getUnitIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';

const SEEN_AT_ONCE = 20;
const MOVED_AT_ONCE = 30;
const LABEL_GAP_PCT = 11;
const JUDGE_AFTER = 120;

const clock = (v) => {
  const r = Math.max(0, Math.round(v));
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

const Step = ({ label, value, detail, tone }) => (
  <div className={`carrier-tl-step ${tone ? `is-${tone}` : ''}`}>
    <div className="carrier-tl-step-label">{label}</div>
    <div className="carrier-tl-step-value">{value}</div>
    {detail ? <div className="carrier-tl-step-detail">{detail}</div> : null}
  </div>
);

// Labels that would overlap drop to a second line.
const stagger = (marks, pct) => {
  let lastAt = -Infinity;
  let lastRow = 1;
  return [...marks].sort((a, b) => a.at - b.at).map((m) => {
    const row = pct(m.at) - lastAt < LABEL_GAP_PCT && lastRow === 0 ? 1 : 0;
    lastAt = pct(m.at);
    lastRow = row;
    return { ...m, row };
  });
};

// A Carrier switch read left to right: how long the switch went unseen, how fast the Terran had ten Goliaths
// after spotting it and how soon their army moved on the Protoss.
export default function CarrierTimings({ event, playerColor }) {
  const t = useT();
  const r = event?.carrier_reaction;
  if (!r) return <div className="workflow-card"><div className="chart-empty">{t('timings.carrier.none')}</div></div>;
  const protoss = event.actor?.name || '';
  const protossColor = playerColor(event.actor?.color);
  const terranColor = playerColor(event.target?.color);
  const beacon = r.beacon_second;
  const seen = r.seen_second >= 0 ? r.seen_second : null;
  const goliath = seen != null && r.goliath_second >= 0 ? r.goliath_second : null;
  const charge = seen != null && r.charge_second >= 0 ? r.charge_second : null;
  const carriers = r.carrier_seconds || [];

  const open = seen == null || goliath == null || charge == null;
  const start = Math.max(0, beacon - 30);
  const end = Math.max(beacon, seen ?? 0, goliath ?? 0, charge ?? 0, open ? r.end_second : 0) + 30;
  const pct = (sec) => ((sec - start) / (end - start)) * 100;
  const left = (sec) => `${pct(sec)}%`;
  const ticks = [];
  const step = end - start > 900 ? 120 : 60;
  for (let s = Math.ceil(start / step) * step; s <= end; s += step) ticks.push(s);

  const unseen = seen != null ? seen - beacon : null;
  const ready = Number(r.carriers_at_seen) || 0;
  const firstStep = seen == null
    ? <Step label={t('timings.carrier.spottedLabel')} value={t('timings.carrier.never')} tone="bad" />
    : (
      <Step
        label={unseen <= SEEN_AT_ONCE ? t('timings.carrier.spottedLabel') : t('timings.carrier.unseen')}
        value={unseen <= SEEN_AT_ONCE ? t('timings.carrier.rightAway') : clock(unseen)}
        detail={[t('timings.carrier.unseenDetail', { beacon: clock(beacon), seen: clock(seen) }), ready === 1 ? t('timings.carrier.carrierOut') : ready > 1 ? t('timings.carrier.carriersOut', { count: ready }) : null].filter(Boolean).join(' · ')}
      />
    );
  const made = (r.goliath_seconds || []).length;
  let goliathStep = null;
  if (seen != null) {
    if (r.goliaths_at_seen >= 10) goliathStep = <Step label={t('timings.carrier.goliaths')} value={t('timings.carrier.goliathsAlready')} detail={t('timings.carrier.goliathsAlreadyDetail', { count: r.goliaths_at_seen })} />;
    else if (goliath != null) goliathStep = <Step label={t('timings.carrier.goliaths')} value={clock(goliath - seen)} detail={t('timings.carrier.goliathsDetail', { time: clock(goliath) })} />;
    else if (r.near_maxed) goliathStep = <Step label={t('timings.carrier.goliaths')} value={t('timings.carrier.nearMaxed')} detail={t('timings.carrier.nearMaxedDetail')} />;
    else if (r.end_second - seen < JUDGE_AFTER) goliathStep = <Step label={t('timings.carrier.goliaths')} value={t('timings.carrier.gameEnded')} />;
    else goliathStep = <Step label={t('timings.carrier.goliaths')} value={t('timings.carrier.never')} detail={t('timings.carrier.goliathsShortDetail', { count: made })} tone="bad" />;
  }
  let moveStep = null;
  if (seen != null) {
    const label = t('timings.carrier.moves');
    if (charge != null) moveStep = <Step label={label} value={charge - seen <= MOVED_AT_ONCE ? t('timings.carrier.rightAway') : clock(charge - seen)} detail={t('timings.carrier.movesDetail', { time: clock(charge) })} />;
    else if (r.end_second - seen < JUDGE_AFTER) moveStep = <Step label={label} value={t('timings.carrier.gameEnded')} />;
    else moveStep = <Step label={label} value={t('timings.carrier.never')} tone="bad" />;
  }

  const terranMarks = stagger([
    seen != null ? { key: 'seen', at: seen, label: `${t('timings.carrier.spotted')} ${clock(seen)}`, kind: 'eye' } : null,
    goliath != null && goliath > seen ? { key: 'goliath', at: goliath, label: `${t('timings.carrier.goliath10')} ${clock(goliath)}`, kind: 'goliath' } : null,
    charge != null ? { key: 'charge', at: charge, label: `${t('timings.carrier.attack')} ${clock(charge)}`, kind: 'charge' } : null,
  ].filter(Boolean), pct);
  const goliathIcon = getUnitIcon('Goliath');
  const carrierIcon = getUnitIcon('Carrier');

  return (
    <div className="workflow-card carrier-tl">
      {r.decided ? <div className="carrier-tl-note">{t('timings.carrier.decided')}</div> : null}
      <div className="carrier-tl-steps">
        {firstStep}
        {goliathStep ? <span className="carrier-tl-arrow" aria-hidden="true">→</span> : null}
        {goliathStep}
        {moveStep ? <span className="carrier-tl-arrow" aria-hidden="true">→</span> : null}
        {moveStep}
      </div>
      <div className="carrier-tl-chart">
        <div className="carrier-tl-names">
          <span style={{ color: protossColor }}>{protoss}</span>
          <span style={{ color: terranColor }}>{event.target?.name}</span>
        </div>
        <div className="carrier-tl-plot">
          <div className="carrier-tl-band is-unseen" style={{ left: left(beacon), width: `${pct(seen ?? end) - pct(beacon)}%` }}>
            {pct(seen ?? end) - pct(beacon) >= 8 ? <span>{t('timings.carrier.bandUnseen')}</span> : null}
          </div>
          {seen != null && charge != null && charge > seen ? (
            <div className="carrier-tl-band is-answer" style={{ left: left(seen), width: `${pct(charge) - pct(seen)}%` }}>
              {pct(charge) - pct(seen) >= 8 ? <span>{t('timings.carrier.bandAnswer')}</span> : null}
            </div>
          ) : null}
          <div className="carrier-tl-row is-protoss">
            {carriers.filter((c) => c <= end).map((c, i) => (
              <img key={`c${i}`} className="carrier-tl-carrier" src={carrierIcon} alt="" title={`${t('timings.carrier.carrier')} ${clock(c)}`} style={{ left: left(c) }} />
            ))}
            <div className="carrier-tl-mark" style={{ left: left(beacon) }}>
              <img src={getUnitIcon('Fleet Beacon')} alt="" />
              <span className="carrier-tl-mark-label">{`${t('timings.carrier.beacon')} ${clock(beacon)}`}</span>
            </div>
          </div>
          <div className="carrier-tl-row is-terran">
            {(r.goliath_seconds || []).filter((g) => g !== goliath).map((g, i) => (
              <img key={`g${i}`} className="carrier-tl-carrier" src={goliathIcon} alt="" title={`${t('timings.carrier.goliath')} ${clock(g)}`} style={{ left: left(g) }} />
            ))}
            {terranMarks.map((m) => (
              <div key={m.key} className={`carrier-tl-mark is-${m.kind} ${m.row ? 'is-low' : ''}`} style={{ left: left(m.at) }}>
                {m.kind === 'goliath' ? <img src={goliathIcon} alt="" /> : <span className="carrier-tl-dot" style={{ borderColor: terranColor, background: m.kind === 'charge' ? terranColor : 'transparent' }} />}
                <span className="carrier-tl-mark-label">{m.label}</span>
              </div>
            ))}
          </div>
          <div className="carrier-tl-axis">
            {ticks.map((s) => <span key={s} style={{ left: left(s) }}>{clock(s)}</span>)}
          </div>
        </div>
      </div>
    </div>
  );
}

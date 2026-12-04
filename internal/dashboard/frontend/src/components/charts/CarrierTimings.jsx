import React from 'react';
import { getUnitIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { CARRIER_REACTION_NORMS } from '../../lib/carrierNorms';

const LANE_H = 46;
const fmt = (v) => {
  const r = Math.max(0, Math.round(v));
  return `${Math.floor(r / 60)}:${String(r % 60).padStart(2, '0')}`;
};

const Marker = ({ left, icon, label, color, faded }) => (
  <div className={`carrier-timings-marker ${faded ? 'is-faded' : ''}`} style={{ left }} title={label}>
    {icon ? <img src={icon} alt="" style={{ borderColor: color }} /> : <span className="carrier-timings-dot" style={{ background: color }} />}
    <span className="carrier-timings-label">{label}</span>
  </div>
);

// A Carrier switch as a timeline: when the Protoss started the Fleet Beacon, when the Terran first saw any of
// the switch, their first Goliath after that and when their army moved into Protoss bases, against how long
// ladder Terrans take for each step.
export default function CarrierTimings({ event, playerColor }) {
  const t = useT();
  const r = event?.carrier_reaction;
  if (!r) return <div className="workflow-card"><div className="chart-empty">{t('timings.carrier.none')}</div></div>;
  const beacon = Number(event.second) || 0;
  const steps = [
    { key: 'seen', at: r.seen_second, icon: null },
    { key: 'goliath', at: r.goliath_second, icon: getUnitIcon('Goliath') },
    { key: 'charge', at: r.charge_second, icon: null },
  ];
  const refs = CARRIER_REACTION_NORMS.bands;
  const refAt = (band, key) => {
    const seen = beacon + band.seen;
    if (key === 'seen') return seen;
    return seen + band[key];
  };
  const times = [beacon, ...steps.filter((s) => s.at >= 0).map((s) => s.at), ...refs.flatMap((b) => ['seen', 'goliath', 'charge'].map((k) => refAt(b, k)))];
  const start = Math.max(0, beacon - 60);
  const end = Math.max(...times) + 60;
  const pct = (sec) => `${((sec - start) / (end - start)) * 100}%`;
  const ticks = [];
  for (let s = Math.ceil(start / 60) * 60; s <= end; s += 60) ticks.push(s);
  const protossColor = playerColor(event.actor?.color);
  const terranColor = playerColor(event.target?.color);
  const stepLabel = (key, at) => `${t(`timings.carrier.${key}`)} ${fmt(at)}`;

  return (
    <div className="workflow-card other-timings carrier-timings">
      {r.decided ? <div className="workflow-section-warning">{t('timings.carrier.decided')}</div> : null}
      {r.seen_second < 0 ? <div className="workflow-section-warning">{t('timings.carrier.neverSeen')}</div> : null}
      <div className="other-timings-plot">
        <div className="other-timings-lane" style={{ height: LANE_H }}>
          <span className="other-timings-name" style={{ color: protossColor }}>{event.actor?.name}</span>
          <div className="other-timings-track">
            <Marker left={pct(beacon)} icon={getUnitIcon('Fleet Beacon')} label={stepLabel('beacon', beacon)} color={protossColor} />
          </div>
        </div>
        <div className="other-timings-lane" style={{ height: LANE_H }}>
          <span className="other-timings-name" style={{ color: terranColor }}>{event.target?.name}</span>
          <div className="other-timings-track">
            {steps.filter((s) => s.at >= 0).map((s) => (
              <Marker key={s.key} left={pct(s.at)} icon={s.icon} label={stepLabel(s.key, s.at)} color={terranColor} />
            ))}
          </div>
        </div>
        {refs.map((band) => (
          <div key={band.key} className="other-timings-lane" style={{ height: LANE_H }}>
            <span className="other-timings-name">{t(`timings.carrier.band.${band.key}`)}</span>
            <div className="other-timings-track">
              {['seen', 'goliath', 'charge'].map((k) => (
                <Marker key={k} left={pct(refAt(band, k))} icon={k === 'goliath' ? getUnitIcon('Goliath') : null} label={stepLabel(k, refAt(band, k))} color="rgba(148, 163, 184, 0.9)" faded />
              ))}
            </div>
          </div>
        ))}
        <div className="other-timings-axis">
          {ticks.map((s) => <span key={s} style={{ left: pct(s) }}>{fmt(s)}</span>)}
        </div>
      </div>
      <div className="carrier-timings-note">{t('timings.carrier.note', { games: CARRIER_REACTION_NORMS.games })}</div>
    </div>
  );
}

import React from 'react';
import { getUnitIcon, getUpgradeIcon } from '../../lib/gameAssets';
import { useT } from '../../lib/i18nContext';
import { slugKey } from '../../lib/i18n';
import { SHOWN_REASONS, armyClusters, finishedRange, reasonStart, reasonUnits, milestoneDomain, milestoneTicks, milestoneName, milestoneVerdict, unitShortName } from '../../lib/milestoneLanes';

const formatTime = (seconds) => {
  const value = Math.max(0, Math.floor(Number(seconds) || 0));
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`;
};

const VERDICT_COLORS = {
  onPace: 'rgba(34, 197, 94, 0.95)',
  earlier: 'rgba(239, 68, 68, 0.95)',
  later: 'rgba(239, 68, 68, 0.95)',
  unjudged: 'rgba(148, 197, 230, 0.95)',
};

const iconOf = (kind, subject, color) => (kind === 'research' ? getUpgradeIcon(subject) : getUnitIcon(subject, { color }));

// Like the build order columns: a dot when it was ordered, a dotted line while it builds, its picture once done.
function Mark({ x, start, build, color, icon, label, tip, small }) {
  const done = start + build;
  return (
    <>
      {build > 0 ? (
        <>
          <span className="ms-start" style={{ left: x(start), background: color }} />
          <span className="ms-build" style={{ left: x(start), width: `calc(${x(done)} - ${x(start)})`, borderColor: color }} />
        </>
      ) : null}
      <span className={`ms-mark${small ? ' is-small' : ''}`} style={{ left: x(done), borderColor: color }} data-tip={tip || undefined}>
        {icon ? <img src={icon} alt="" /> : null}
        <span className="ms-mark-time" style={{ color }}>{label}</span>
      </span>
    </>
  );
}

function ReasonMarks({ reason, x, color, opponentColor, t, unitName }) {
  if (reason.series?.length) {
    const top = Math.max(1, ...reason.series.flatMap((p) => [p[1], p[2]]));
    const y = (v) => 36 - (v / top) * 32;
    const last = reason.series[reason.series.length - 1];
    const line = (i) => reason.series.map((p) => `${x(p[0], true)},${y(p[i])}`).join(' ');
    return (
      <svg
        className="ms-reason-curve"
        viewBox="0 0 100 40"
        preserveAspectRatio="none"
        data-tip={t('chart.milestones.reason.seriesTip', { mine: Math.round(last[1]), pro: Math.round(last[2]), time: formatTime(last[0]) })}
      >
        <polyline className="ms-reason-pro" points={line(2)} />
        <polyline className="ms-reason-mine" points={line(1)} style={{ stroke: color }} />
      </svg>
    );
  }
  return (
    <>
      {(reason.spans || []).map(([from, to]) => (
        <span
          key={`span-${from}`}
          className="ms-reason-span"
          style={{ left: x(from), width: `calc(${x(to)} - ${x(from)} + 2px)` }}
          data-tip={t('chart.milestones.reason.spanTip', { from: formatTime(from), to: formatTime(to) })}
        />
      ))}
      {reasonUnits(reason.events).flatMap((u) => armyClusters([u])).map((c) => (
        <span
          key={`${c.unit}-${c.killed}-${c.opponent}-${c.start}`}
          className={`ms-drift-unit${c.killed ? ' is-killed' : ''}${c.opponent ? ' is-opponent' : ''}`}
          style={{ left: x((c.start + c.end) / 2) }}
          data-tip={`${unitName(c.unit)} ×${c.count}, ${formatTime(c.start)}`}
        >
          <img src={getUnitIcon(c.unit, { color: c.opponent ? opponentColor : color })} alt="" />
          {c.killed ? <span className="ms-drift-killed" aria-hidden="true" /> : null}
          {c.count > 1 ? <span className="ms-drift-count">×{c.count}</span> : null}
        </span>
      ))}
    </>
  );
}

function WhyLate({ drift, reasons, milestone, x, grid, color, opponentColor, t, unitName }) {
  return (
    <div className="ms-why">
      <div className="ms-why-head">
        <span className="ms-why-title">{t('chart.milestones.whyLate')}</span>
        <span className="ms-why-summary">{t('chart.milestones.behind', { milestone })}</span>
      </div>
      {reasons.map((reason) => (
        <div key={reason.kind} className="ms-group is-drift">
          <div className="ms-name is-drift">
            <span>{reason.kind === 'rush' ? t.server(`server.game_event.${reason.rush}.label`, reason.rush) : t(`chart.milestones.reason.${reason.kind}`)}</span>
          </div>
          <div className="ms-track is-drift">
            {grid}
            <ReasonMarks reason={reason} x={x} color={color} opponentColor={opponentColor} t={t} unitName={unitName} />
          </div>
        </div>
      ))}
    </div>
  );
}

export default function MilestoneLanes({ rows, reference, color, opponentColor, opponentName, drift: serverDrift, switcher }) {
  const t = useT();
  const shown = (rows || []).filter((row) => row.reached);
  if (shown.length === 0) return null;
  const rangeOf = (row) => (reference === 'player' ? row.usual : row.pro);
  const drift = reference === 'player' ? null : serverDrift;
  const reasons = (drift?.reasons || []).slice(0, SHOWN_REASONS);
  const [domainLo, hi] = milestoneDomain(shown, rangeOf);
  const lo = Math.min(domainLo, ...reasons.map((r) => Math.floor((reasonStart(r) - 20) / 60) * 60));
  const x = (second, bare) => {
    const pct = ((Math.max(lo, Math.min(hi, second)) - lo) / (hi - lo)) * 100;
    return bare ? pct : `${pct}%`;
  };
  const ticks = milestoneTicks(lo, hi);
  const name = (key, kind, subject) => milestoneName(t, key, kind, subject);
  const lateRow = drift && shown.find((row) => row.key === drift.key);
  const lateName = lateRow ? name(lateRow.key, lateRow.kind, lateRow.subject) : '';
  const grid = ticks.map((tick) => <span key={tick} className="ms-tick" style={{ left: x(tick) }} />);
  return (
    <section className="ms-lanes">
      <div className="ms-head">
        <h3 className="bo-title">{t('chart.milestones.title')}</h3>
        {switcher}
      </div>
      <div className="ms-grid">
        {reasons.length > 0 ? (
          <WhyLate drift={drift} reasons={reasons} milestone={lateName} x={x} grid={grid} color={color} opponentColor={opponentColor} t={t} unitName={(u) => unitShortName(t.server(`server.name.${slugKey(u)}`, u))} />
        ) : null}
        {shown.map((row, index) => {
          const label = name(row.key, row.kind, row.subject);
          const build = Number(row.build_seconds) || 0;
          const range = finishedRange(rangeOf(row), build);
          const verdict = row.reached ? milestoneVerdict(row.second, rangeOf(row)) : null;
          const markColor = VERDICT_COLORS[verdict] || VERDICT_COLORS.unjudged;
          const rangeTip = range
            ? (reference === 'player'
              ? t('chart.bo.playerRange', { from: formatTime(range.low), to: formatTime(range.high) })
              : t('chart.bo.usualRange', { from: formatTime(range.low), to: formatTime(range.high) }))
            : undefined;
          const verdictTip = verdict && verdict !== 'unjudged'
            ? t(reference === 'player' ? `chart.bo.verdict.player.${verdict}` : `chart.bo.verdict.${verdict}`)
            : null;
          const opp = row.opponent;
          const oppBuild = Number(opp?.build_seconds) || 0;
          const oppLabel = opp ? name(opp.kind === 'base' ? row.key : opp.subject, opp.kind, opp.subject) : '';
          return (
            <React.Fragment key={row.key}>
            <div className="ms-group">
              <div className="ms-name">
                <img className="ms-icon" src={iconOf(row.kind, row.subject, color)} alt="" />
                <span>{label}</span>
              </div>
              <div className="ms-track">
                {grid}
                {range ? (
                  <span
                    className={`ms-range is-${reference}`}
                    style={{ left: x(range.low), width: `calc(${x(range.high)} - ${x(range.low)})` }}
                    data-tip={rangeTip}
                  >
                    <span className="ms-median" style={{ left: `${((range.mid - range.low) / Math.max(1, range.high - range.low)) * 100}%` }} />
                  </span>
                ) : null}
                <Mark
                    x={x}
                    start={row.second}
                    build={build}
                    color={markColor}
                    icon={iconOf(row.kind, row.subject, color)}
                    label={formatTime(row.second + build)}
                  tip={[build > 0 ? t('chart.bo.buildDetail', { seconds: build, time: formatTime(row.second + build) }) : null, verdictTip].filter(Boolean).join('. ')}
                />
              </div>
              {opp?.reached ? (
                <>
                  <div className="ms-name is-opponent">
                    <span className="ms-opp-name" style={{ color: opponentColor }}>{opponentName}</span>
                    <span>{oppLabel}</span>
                  </div>
                  <div className="ms-track is-opponent">
                    {grid}
                    <Mark
                        x={x}
                        start={opp.second}
                        build={oppBuild}
                        color={opponentColor}
                        icon={iconOf(opp.kind, opp.subject, opponentColor)}
                        label={formatTime(opp.second + oppBuild)}
                      small
                    />
                  </div>
                </>
              ) : null}
            </div>
            </React.Fragment>
          );
        })}
        <div className="ms-group">
          <div />
          <div className="ms-axis">
            {ticks.map((tick) => <span key={tick} style={{ left: x(tick) }}>{formatTime(tick)}</span>)}
          </div>
        </div>
      </div>
    </section>
  );
}

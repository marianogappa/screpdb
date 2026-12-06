import React, { useMemo, useRef, useState } from 'react';
import { useTickFont } from '../../lib/chartTicks';
import { getUnitIcon } from '../../lib/gameAssets';
import { t, useT } from '../../lib/i18nContext';
import { slugKey } from '../../lib/i18n';

// BuildOrderTimelineRows renders one SVG chart per player, comparing their
// actual build-order milestone timings against the expert ("progamer") template.
//
// Input `group` shape (matches workflowBuildOrderPlayer on the backend):
//   {
//     player_id, player_key, name, race, build_order, feature_key,
//     events: [{
//       key, subject,
//       target_second, tolerance_early_seconds, tolerance_late_seconds,
//       actual_second, found, delta_seconds, within_tolerance,
//     }, ...]
//   }

const ORDINAL_SUBJECT = /^(\d+)(st|nd|rd|th) (.+)$/;

export const subjectName = (t, label) => {
  const text = String(label || '');
  const match = ORDINAL_SUBJECT.exec(text);
  if (!match) return t.server(`server.name.${slugKey(text)}`, text);
  return t('chart.ordinal.unit', {
    n: match[1],
    suffix: t(`chart.ordinal.${match[2]}`),
    unit: t.server(`server.name.${slugKey(match[3])}`, match[3]),
  });
};

const buildOrderLabel = (group) => {
  const label = String(group?.build_order || '');
  if (!group?.feature_key) return t.buildLabel(label);
  return t.buildLabel(t.serverExact(`server.marker.${group.feature_key}.name`, label));
};

const formatTime = (seconds) => {
  const value = Math.max(0, Math.floor(Number(seconds) || 0));
  return `${Math.floor(value / 60)}:${String(value % 60).padStart(2, '0')}`;
};

function BuildOrderTimelineRows({ group, beta, id, href, focused, onOpen }) {
  const [tickRef, tickFont] = useTickFont(980);
  const t = useT();
  const wrapperRef = useRef(null);
  const [hover, setHover] = useState(null);

  const prepared = useMemo(() => {
    const events = Array.isArray(group?.events) ? group.events : [];
    if (events.length === 0) {
      return { events: [], minSecond: 0, maxSecond: 60 };
    }
    let minSecond = Infinity;
    let maxSecond = -Infinity;
    events.forEach((e) => {
      // Expert-backed rows contribute target ± tolerance to the bounds;
      // count-only rows (no_expert) only have an actual timing.
      const buildTime = Number(e.build_time_seconds) || 0;
      if (!e.no_expert) {
        const target = Number(e.target_second) || 0;
        const early = Number(e.tolerance_early_seconds) || 0;
        const late = Number(e.tolerance_late_seconds) || 0;
        minSecond = Math.min(minSecond, target - early);
        // Build-time span extends the right edge to target+late+build_time
        // so the completion marker stays in view.
        maxSecond = Math.max(maxSecond, target + late + buildTime);
      }
      if (e.found) {
        const actual = Number(e.actual_second) || 0;
        minSecond = Math.min(minSecond, actual);
        maxSecond = Math.max(maxSecond, actual + buildTime);
      }
    });
    if (!Number.isFinite(minSecond)) minSecond = 0;
    if (!Number.isFinite(maxSecond)) maxSecond = Math.max(60, minSecond + 10);
    const span = Math.max(1, maxSecond - minSecond);
    const pad = Math.max(6, Math.round(span * 0.15));
    return {
      events,
      minSecond: Math.max(0, minSecond - pad),
      maxSecond: maxSecond + pad,
    };
  }, [group]);

  if (prepared.events.length === 0) return null;

  const chartWidth = 980;
  const leftPadding = 150;
  const rightPadding = 40;
  const topPadding = 34;
  const bottomPadding = 42;
  const rowHeight = 44;
  const iconSize = 22;
  const plotWidth = chartWidth - leftPadding - rightPadding;
  const chartHeight = topPadding + bottomPadding + (prepared.events.length * rowHeight);
  const xAt = (second) => {
    const span = Math.max(1, prepared.maxSecond - prepared.minSecond);
    const bounded = Math.max(prepared.minSecond, Math.min(prepared.maxSecond, Number(second) || prepared.minSecond));
    return leftPadding + (((bounded - prepared.minSecond) / span) * plotWidth);
  };
  const yAt = (idx) => topPadding + idx * rowHeight + (rowHeight / 2);

  const tickCount = 6;
  const ticks = Array.from({ length: tickCount }).map((_, idx) => {
    const span = Math.max(1, prepared.maxSecond - prepared.minSecond);
    return Math.round(prepared.minSecond + ((span * idx) / (tickCount - 1)));
  });

  const updateHover = (event, payload) => {
    if (!wrapperRef.current) return;
    const rect = wrapperRef.current.getBoundingClientRect();
    setHover({
      x: event.clientX - rect.left + 12,
      y: event.clientY - rect.top + 10,
      ...payload,
    });
  };

  return (
    <div id={id} className={`workflow-card timing-chart-card build-order-section${focused ? ' build-order-section--focused' : ''}`}>
      <div className="workflow-first-unit-title" style={{ display: 'flex', alignItems: 'center', width: '100%' }}>
        <a
          className="build-order-permalink"
          href={href}
          onClick={(event) => {
            if (!onOpen || event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return;
            event.preventDefault();
            onOpen();
          }}
        >
          <strong>{group?.name}</strong>
          <span className="workflow-first-unit-title-slash">·</span>
          <span>{buildOrderLabel(group)}</span>
        </a>
        {beta ? (
          <sup
            className="workflow-beta-tag"
            data-tip={t('marker.betaTooltip')}
            aria-label={t('chart.bo.betaAria')}
          >β</sup>
        ) : null}
        <span
          style={{ marginLeft: 'auto', color: 'rgba(251, 191, 36, 1)', cursor: 'help' }}
          title={t('chart.bo.legendTooltip')}
        >
          {t('chart.bo.legend')}
        </span>
      </div>
      <div ref={wrapperRef} className="workflow-timing-chart-wrap">
        <svg ref={tickRef} className="workflow-timing-scatter" viewBox={`0 0 ${chartWidth} ${chartHeight}`} preserveAspectRatio="xMinYMin meet">
          {prepared.events.map((entry, idx) => {
            const noExpert = Boolean(entry.no_expert);
            const target = Number(entry.target_second) || 0;
            const early = Number(entry.tolerance_early_seconds) || 0;
            const late = Number(entry.tolerance_late_seconds) || 0;
            const actual = Number(entry.actual_second) || 0;
            const buildTime = Number(entry.build_time_seconds) || 0;
            const withinTolerance = Boolean(entry.within_tolerance);
            const found = Boolean(entry.found);
            // Plain-language verdict for the hover tooltip. No verdict when there's
            // no progamer range to compare against (count-only rows).
            const actualVerdict = noExpert
              ? null
              : withinTolerance
                ? t('chart.bo.verdict.onPace')
                : (actual < target - early
                  ? t('chart.bo.verdict.earlier')
                  : t('chart.bo.verdict.later'));
            const actualColor = noExpert
              ? 'rgba(148, 197, 230, 0.95)' // neutral blue: no golden range to compare against
              : (found
                ? (withinTolerance ? 'rgba(34, 197, 94, 0.95)' : 'rgba(239, 68, 68, 0.95)')
                : 'rgba(148, 163, 184, 0.6)');
            const iconURL = getUnitIcon(entry.subject || entry.key);
            const rowLabel = subjectName(t, entry.key);
            const expertKind = t('chart.bo.usualTiming');
            const playerKind = t('chart.bo.thisPlayer');
            const expertBuildDetail = t('chart.bo.buildDetail', { seconds: buildTime, time: formatTime(target + buildTime) });
            const actualBuildDetail = t('chart.bo.buildDetail', { seconds: buildTime, time: formatTime(actual + buildTime) });
            const usualRange = t('chart.bo.usualRange', { from: formatTime(target - early), to: formatTime(target + late) });
            const rowY = yAt(idx);
            return (
              <g key={`bo-row-${idx}-${entry.key}`}>
                {/* Row separator */}
                <line
                  x1={leftPadding}
                  y1={rowY}
                  x2={chartWidth - rightPadding}
                  y2={rowY}
                  stroke="rgba(255,255,255,0.1)"
                  strokeWidth="1"
                />
                {/* Row label: icon + key text. Both are shown so ordinal
                    drone rows ("1st Drone", "5th Drone", ...) are
                    legible alongside the unit icon. */}
                {iconURL ? (
                  <>
                    <image
                      href={iconURL}
                      xlinkHref={iconURL}
                      x={leftPadding - iconSize - 6}
                      y={rowY - iconSize / 2}
                      width={iconSize}
                      height={iconSize}
                    >
                      <title>{rowLabel}</title>
                    </image>
                    <text
                      x={leftPadding - iconSize - 12}
                      y={rowY + 4}
                      textAnchor="end"
                      fill="rgba(255,255,255,0.85)"
                      fontSize="11"
                    >
                      {rowLabel}
                    </text>
                  </>
                ) : (
                  <text
                    x={leftPadding - 10}
                    y={rowY + 4}
                    textAnchor="end"
                    fill="rgba(255,255,255,0.9)"
                    fontSize="12"
                  >
                    {rowLabel}
                  </text>
                )}
                {/* Tolerance band + expert target marker — only for rows
                    with a golden Expert target (NoExpert rows render only
                    the actual tick). */}
                {!noExpert ? (
                  <>
                    <line
                      x1={xAt(target - early)}
                      y1={rowY}
                      x2={xAt(target + late)}
                      y2={rowY}
                      stroke="rgba(251, 191, 36, 0.35)"
                      strokeWidth="14"
                      strokeLinecap="round"
                    />
                    {/* Expert build-time span: from target → target+build_time.
                        Visualises that the tick is "build started" while the
                        unit/building is only available at the right edge. */}
                    {buildTime > 0 ? (
                      <g
                        onMouseEnter={(e) => updateHover(e, {
                          pointKind: expertKind,
                          eventKey: rowLabel,
                          time: target,
                          detail: expertBuildDetail,
                        })}
                        onMouseMove={(e) => updateHover(e, {
                          pointKind: expertKind,
                          eventKey: rowLabel,
                          time: target,
                          detail: expertBuildDetail,
                        })}
                        onMouseLeave={() => setHover(null)}
                      >
                        <line
                          x1={xAt(target)}
                          y1={rowY - 4}
                          x2={xAt(target + buildTime)}
                          y2={rowY - 4}
                          stroke="rgba(251, 191, 36, 0.55)"
                          strokeWidth="2"
                          strokeDasharray="2,3"
                        />
                        {/* Completion cap — small vertical tick at start+build_time */}
                        <line
                          x1={xAt(target + buildTime)}
                          y1={rowY - 8}
                          x2={xAt(target + buildTime)}
                          y2={rowY}
                          stroke="rgba(251, 191, 36, 0.85)"
                          strokeWidth="2"
                        />
                        <text
                          x={xAt(target + buildTime)}
                          y={rowY - 11}
                          textAnchor="middle"
                          fill="rgba(251, 191, 36, 0.9)"
                          fontSize="9"
                        >
                          {formatTime(target + buildTime)}
                        </text>
                      </g>
                    ) : null}
                    <g
                      onMouseEnter={(e) => updateHover(e, {
                        pointKind: expertKind,
                        eventKey: rowLabel,
                        time: target,
                        detail: usualRange,
                      })}
                      onMouseMove={(e) => updateHover(e, {
                        pointKind: expertKind,
                        eventKey: rowLabel,
                        time: target,
                        detail: usualRange,
                      })}
                      onMouseLeave={() => setHover(null)}
                    >
                      <line
                        x1={xAt(target)}
                        y1={rowY - 9}
                        x2={xAt(target)}
                        y2={rowY + 9}
                        stroke="rgba(251, 191, 36, 1)"
                        strokeWidth="2"
                      />
                    </g>
                  </>
                ) : null}
                {/* Actual marker: dotted vertical guide + icon + time label */}
                {found ? (
                  <>
                    <line
                      x1={xAt(actual)}
                      y1={topPadding}
                      x2={xAt(actual)}
                      y2={chartHeight - bottomPadding}
                      stroke={actualColor}
                      strokeWidth="1"
                      strokeDasharray="3,3"
                      opacity="0.55"
                    />
                    {/* Actual build-time span: from actual → actual+build_time.
                        Same colour as the actual marker so it visually pairs.
                        Vertical guide also extended to the completion second. */}
                    {buildTime > 0 ? (
                      <g
                        onMouseEnter={(e) => updateHover(e, {
                          pointKind: playerKind,
                          eventKey: rowLabel,
                          time: actual,
                          detail: actualBuildDetail,
                        })}
                        onMouseMove={(e) => updateHover(e, {
                          pointKind: playerKind,
                          eventKey: rowLabel,
                          time: actual,
                          detail: actualBuildDetail,
                        })}
                        onMouseLeave={() => setHover(null)}
                      >
                        <line
                          x1={xAt(actual)}
                          y1={rowY + 4}
                          x2={xAt(actual + buildTime)}
                          y2={rowY + 4}
                          stroke={actualColor}
                          strokeWidth="2"
                          strokeDasharray="2,3"
                          opacity="0.85"
                        />
                        <line
                          x1={xAt(actual + buildTime)}
                          y1={rowY}
                          x2={xAt(actual + buildTime)}
                          y2={rowY + 8}
                          stroke={actualColor}
                          strokeWidth="2"
                        />
                        <text
                          x={xAt(actual + buildTime)}
                          y={rowY + 18}
                          textAnchor="middle"
                          fill={actualColor}
                          fontSize="9"
                        >
                          {formatTime(actual + buildTime)}
                        </text>
                      </g>
                    ) : null}
                    <text
                      x={xAt(actual)}
                      y={topPadding - 8}
                      textAnchor="middle"
                      fill={actualColor}
                      fontSize="10"
                    >
                      {formatTime(actual)}
                    </text>
                    <g
                      onMouseEnter={(e) => updateHover(e, {
                        pointKind: playerKind,
                        eventKey: rowLabel,
                        time: actual,
                        verdict: actualVerdict,
                      })}
                      onMouseMove={(e) => updateHover(e, {
                        pointKind: playerKind,
                        eventKey: rowLabel,
                        time: actual,
                        verdict: actualVerdict,
                      })}
                      onMouseLeave={() => setHover(null)}
                    >
                      {iconURL ? (
                        <>
                          <circle
                            cx={xAt(actual)}
                            cy={rowY}
                            r={iconSize / 2 + 2}
                            fill="rgba(9,10,16,0.9)"
                            stroke={actualColor}
                            strokeWidth="1.5"
                          />
                          <image
                            href={iconURL}
                            xlinkHref={iconURL}
                            x={xAt(actual) - iconSize / 2}
                            y={rowY - iconSize / 2}
                            width={iconSize}
                            height={iconSize}
                          />
                        </>
                      ) : (
                        <circle
                          cx={xAt(actual)}
                          cy={rowY}
                          r="6"
                          fill={actualColor}
                          stroke="rgba(9,10,16,0.95)"
                          strokeWidth="1.25"
                        />
                      )}
                    </g>
                  </>
                ) : (
                  <text
                    x={xAt(target)}
                    y={rowY + 4}
                    textAnchor="middle"
                    fill={actualColor}
                    fontSize="10"
                  >
                    –
                  </text>
                )}
              </g>
            );
          })}
          {/* Bottom ticks */}
          {ticks.map((second) => (
            <g key={`bo-tick-${second}`}>
              <line
                x1={xAt(second)}
                y1={topPadding - 6}
                x2={xAt(second)}
                y2={chartHeight - bottomPadding + 6}
                stroke="rgba(255,255,255,0.14)"
                strokeWidth="1"
              />
              <text
                x={xAt(second)}
                y={chartHeight - bottomPadding + 20}
                textAnchor="middle"
                fill="rgba(255,255,255,0.6)"
                fontSize={tickFont}
              >
                {formatTime(second)}
              </text>
            </g>
          ))}
        </svg>
        {hover ? (
          <div
            className="workflow-timing-tooltip"
            style={{ left: `${hover.x}px`, top: `${hover.y}px` }}
          >
            <div><strong>{hover.eventKey}</strong></div>
            <div>{hover.pointKind} · {formatTime(hover.time)}</div>
            {hover.detail ? <div style={{ opacity: 0.7 }}>{hover.detail}</div> : null}
            {hover.verdict ? <div style={{ marginTop: 2 }}>{hover.verdict}</div> : null}
          </div>
        ) : null}
      </div>
    </div>
  );
}

export default BuildOrderTimelineRows;

import React from 'react';
import { mmss } from '../../lib/boStory';

const AXIS_LABEL = 46;

// hoverTimes places the hovered thing's start and finish on the axis, nudged apart when they would touch.
export const hoverTimes = (hover, x) => {
  if (!hover) return [];
  const end = { second: hover.done, at: x(hover.done), label: x(hover.done) };
  if (hover.done - hover.second < 1) return [end];
  const start = { second: hover.second, at: x(hover.second), label: x(hover.second) };
  const short = Math.max(0, AXIS_LABEL - (end.at - start.at)) / 2;
  return [{ ...start, label: start.label - short }, { ...end, label: end.label + short }];
};

// The hovered thing's start and finish take over the axis, covering any minute label in their way.
export const Axis = ({ ticks, x, times, className }) => (
  <div className={`bst-axis ${className}`}>
    {ticks.filter((s) => times.every((h) => Math.abs(h.label - x(s)) > AXIS_LABEL)).map((s) => <em key={s} style={{ left: x(s) }}>{mmss(s)}</em>)}
    {times.map((h, i) => <b key={i} style={{ left: h.label }}>{mmss(h.second)}</b>)}
  </div>
);

export const HoverLines = ({ times }) => times.map((h, i) => <i key={i} className="bst-hoverline" style={{ left: h.at }} />);

import React from 'react';

export default function Eyes({ x, y }) {
  return (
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
}

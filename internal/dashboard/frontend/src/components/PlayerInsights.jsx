import React from 'react';
import TraitCard from './TraitCard';

export default function PlayerInsights({ insights }) {
  const top = insights.find((i) => i.params?.kind === 'focus');
  return top ? <div className="insight-sections"><TraitCard insight={top} /></div> : null;
}

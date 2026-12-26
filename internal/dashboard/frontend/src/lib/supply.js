// supplyClass colours a player's supply as StarCraft does: red only once it is over what they have
// room for. Merely full is worth a softer colour.
const shown = (halves) => Math.floor((halves || 0) / 2);

export const supplyClass = (p) => {
  if (shown(p.supply_used) > shown(p.supply_max)) return ' moment-supply--over';
  return p.blocked ? ' moment-supply--full' : '';
};

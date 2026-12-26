// Upgrades bought again and again (weapons, armour, shields) say which level they reached.
const LEVELLED = /(Weapons|Armor|Plating|Attacks|Carapace|Shields)$/;
const IN_BRACKETS = /\(([^()]+)\)\s*$/;

// shortUpgradeName is what players call an upgrade: "Singularity Charge (Dragoon Range)" is Dragoon Range, and
// weapons, armour and shields come with their level. name is the English one, shown the reader's.
export function shortUpgradeName({ name, kind, level }, shown = name) {
  const short = IN_BRACKETS.exec(shown)?.[1] || shown;
  return kind === 'upgrade' && level > 0 && LEVELLED.test(name) ? `+${level} ${short}` : short;
}

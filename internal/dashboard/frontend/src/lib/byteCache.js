// createByteCache keeps loaded things by key up to a size in bytes, letting go of the least recently used first.
export function createByteCache(budget, sizeOf) {
  const entries = new Map();
  let total = 0;
  const trim = () => {
    for (const [key, e] of entries) {
      if (total <= budget) return;
      if (!e.loaded) continue;
      entries.delete(key);
      total -= e.size;
    }
  };
  // load is what key holds, made by make (a promise) when it is not here. One that fails is made anew next time.
  const load = (key, make) => {
    const had = entries.get(key);
    if (had) {
      entries.delete(key);
      entries.set(key, had);
      return had.value;
    }
    const e = { value: make(), size: 0, loaded: false };
    entries.set(key, e);
    e.value.then((v) => {
      e.size = sizeOf(v);
      e.loaded = true;
      total += e.size;
      trim();
    }, () => entries.delete(key));
    return e.value;
  };
  return { load, has: (key) => entries.has(key) };
}

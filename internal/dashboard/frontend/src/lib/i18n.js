export const SUPPORTED_LOCALES = Object.freeze(['en', 'ko']);
export const DEFAULT_LOCALE = 'en';
export const LOCALE_STORAGE_KEY = 'dashboard_locale';

export const normalizeLocale = (value) => {
  const tag = String(value || '').trim().toLowerCase();
  if (!tag) return null;
  const base = tag.split(/[-_]/)[0];
  return SUPPORTED_LOCALES.includes(base) ? base : null;
};

export const detectLocale = ({ stored, languages } = {}) => {
  const fromStorage = normalizeLocale(stored);
  if (fromStorage) return fromStorage;
  for (const lang of languages || []) {
    const match = normalizeLocale(lang);
    if (match) return match;
  }
  return DEFAULT_LOCALE;
};

export const slugKey = (text) => String(text || '')
  .toLowerCase()
  .replace(/[^a-z0-9]+/g, '_')
  .replace(/^_+|_+$/g, '');

const HATCH_TECH_LABEL = /^(\d+) Hatch (Muta|Lurker|Hydra|Spire)$/;

export const buildLabelKey = (label) => {
  const text = String(label || '').trim();
  const match = text.match(HATCH_TECH_LABEL);
  if (match) return { key: `server.payload.nhatch.${match[2].toLowerCase()}`, params: { n: match[1] } };
  if (text === 'Hydra') return { key: 'server.payload.plan.hydra' };
  return null;
};

const OPENER_INTO_PLAN = /^(.+) into ((?:\d+ Hatch )?(?:Muta|Lurker|Hydra|Spire))$/;
const OPENER_NAME_KEY = /^server\.marker\.bo_.+\.name$/;

export const interpolate = (template, params) => {
  if (!params || typeof template !== 'string') return template;
  return template.replace(/\{(\w+)\}/g, (whole, name) => (
    params[name] === undefined || params[name] === null ? whole : String(params[name])
  ));
};

export const mergeCatalogModules = (modules) => {
  const merged = {};
  Object.keys(modules).sort().forEach((path) => {
    const entries = modules[path];
    Object.entries(entries || {}).forEach(([key, value]) => {
      merged[key] = value;
    });
  });
  return merged;
};

export const createTranslator = (catalogs, locale) => {
  const primary = catalogs[locale] || {};
  const fallback = catalogs[DEFAULT_LOCALE] || {};
  const translate = (key, params) => {
    const template = primary[key] ?? fallback[key];
    if (template === undefined) return key;
    return interpolate(template, params);
  };
  translate.locale = locale;
  translate.has = (key) => primary[key] !== undefined || fallback[key] !== undefined;
  translate.server = (key, serverText, params) => {
    const template = primary[key];
    if (template === undefined) return interpolate(serverText, params);
    return interpolate(template, params);
  };
  translate.serverExact = (key, serverText, params) => {
    if (fallback[key] !== undefined && fallback[key] !== serverText) return interpolate(serverText, params);
    return translate.server(key, serverText, params);
  };
  const koreanName = (label, nameKo) => (locale === 'ko' && nameKo && nameKo !== label ? nameKo : '');
  translate.proName = (label, nameKo) => {
    const ko = koreanName(label, nameKo);
    return ko ? `${ko} (${label})` : label;
  };
  translate.proNameShort = (label, nameKo) => koreanName(label, nameKo) || label;
  translate.buildLabel = (label) => {
    const into = OPENER_INTO_PLAN.exec(String(label || '').trim());
    if (into) {
      const openerKey = Object.keys(fallback).find((key) => OPENER_NAME_KEY.test(key) && fallback[key] === into[1]);
      const opener = openerKey ? translate.server(openerKey, into[1]) : into[1];
      return translate.server('server.payload.into', '{opener} into {plan}', { opener, plan: translate.buildLabel(into[2]) });
    }
    const resolved = buildLabelKey(label);
    return resolved ? translate.server(resolved.key, label, resolved.params) : label;
  };
  translate.plural = (key, count, params) => {
    const merged = { count, ...params };
    const exact = `${key}.${Number(count) === 1 ? 'one' : 'other'}`;
    for (const catalog of [primary, fallback]) {
      if (catalog[exact] !== undefined) return interpolate(catalog[exact], merged);
      if (catalog[key] !== undefined) return interpolate(catalog[key], merged);
    }
    return key;
  };
  return translate;
};

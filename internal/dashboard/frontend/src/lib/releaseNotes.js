const SITE_URL = 'https://marianogappa.github.io/screpdb/';

// The website's analytics count visits by these tags. The app itself reports nothing.
const taggedSiteUrl = (medium) => `${SITE_URL}?utm_source=app&utm_medium=${medium}`;

export const footerSiteUrl = taggedSiteUrl('footer');

export function releaseNotesUrl(version) {
  const bare = String(version || '').trim().replace(/^v/i, '');
  return `${taggedSiteUrl('release_notes')}#${bare ? `v${bare}` : 'news'}`;
}

// Czech pages keep Czech addresses, English ones live under /en with English names.
const segments: Record<string, string> = {
  'navod': 'manual',
  'stavebnice': 'pictures',
  'dily': 'parts',
  'soukromi': 'privacy',
  'prihlaseni': 'login',
  'registrace': 'signup',
  'zapomenute-heslo': 'forgot-password',
  'nove-heslo': 'new-password',
  'overeni': 'verify',
  'ucet': 'account',
  'vaha': 'scale',
}
const back = Object.fromEntries(Object.entries(segments).map(([cs, en]) => [en, cs]))

function rename(path: string, names: Record<string, string>) {
  const [, pathname = '', rest = ''] = path.match(/^([^?#]*)(.*)$/s) ?? []
  return pathname.split('/').map(s => names[s] ?? s).join('/') + rest
}

export const isEnglishPath = (path: string) => /^\/en(\/|$)/.test(path)
export const toEnglish = (path: string) => `/en${rename(path, segments)}`
export const toCzech = (path: string) => rename(path.replace(/^\/en(?=\/|$)/, ''), back) || '/'

// Switching language always loads a new page, so in the browser this never changes.
export const browserEnglish = typeof location !== 'undefined' && isEnglishPath(location.pathname)

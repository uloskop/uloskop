import type { ScaleStatus } from '~/types/api'
import { browserEnglish } from './lang'

// These run only in the browser. English readers get the date and number style of their own browser.
const locale = !browserEnglish ? 'cs-CZ' : navigator.language.startsWith('en') ? navigator.language : 'en-GB'
const t = (cs: string, english: string) => browserEnglish ? english : cs

const num1 = new Intl.NumberFormat(locale, {
  minimumFractionDigits: 1,
  maximumFractionDigits: 1,
})

const num2 = new Intl.NumberFormat(locale, {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
})

const num0 = new Intl.NumberFormat(locale, {
  maximumFractionDigits: 0,
})

const dtFull = new Intl.DateTimeFormat(locale, {
  day: 'numeric',
  month: 'numeric',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

const dtShort = new Intl.DateTimeFormat(locale, {
  day: 'numeric',
  month: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
})

const dShort = new Intl.DateTimeFormat(locale, {
  day: 'numeric',
  month: 'numeric',
})

const tShort = new Intl.DateTimeFormat(locale, {
  hour: '2-digit',
  minute: '2-digit',
})

export function formatNumber(value: number | null | undefined, decimals: 0 | 1 | 2 = 2): string {
  if (value === null || value === undefined || Number.isNaN(value)) {
    return '–'
  }
  if (decimals === 0) return num0.format(value)
  if (decimals === 1) return num1.format(value)
  return num2.format(value)
}

export function formatKgList(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '–'
  return `${num1.format(value)} kg`
}

export function formatKgDetail(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '–'
  return `${num2.format(value)} kg`
}

export function formatDeltaKg(value: number | null | undefined, decimals: 1 | 2 = 2): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '–'
  const fmt = decimals === 1 ? num1 : num2
  if (value > 0) return `+${fmt.format(value)} kg`
  if (value < 0) return `−${fmt.format(Math.abs(value))} kg`
  return `${fmt.format(0)} kg`
}

export function formatTemp(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '–'
  return `${num1.format(value)} °C`
}

export function formatVolts(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '–'
  return `${num2.format(value)} V`
}

export function formatBatteryPct(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return '–'
  return `${num0.format(value)}${browserEnglish ? '' : ' '}%`
}

export function formatDateTime(unixSec: number | null | undefined): string {
  if (unixSec === null || unixSec === undefined || !Number.isFinite(unixSec)) return '–'
  return dtFull.format(new Date(unixSec * 1000))
}

export function formatShortDateTime(unixSec: number | null | undefined): string {
  if (unixSec === null || unixSec === undefined || !Number.isFinite(unixSec)) return '–'
  return dtShort.format(new Date(unixSec * 1000))
}

const rel = new Intl.RelativeTimeFormat(locale)

// "před 5 minutami", "před 3 hodinami", "před 2 dny": Intl handles the Czech plural forms.
export function formatTimeAgo(unixSec: number | null | undefined, nowSec = Date.now() / 1000): string {
  if (unixSec === null || unixSec === undefined || !Number.isFinite(unixSec)) return '–'
  const min = Math.max(1, Math.round((nowSec - unixSec) / 60))
  if (min < 60) return rel.format(-min, 'minute')
  const h = Math.round(min / 60)
  if (h < 48) return rel.format(-h, 'hour')
  return rel.format(-Math.round(h / 24), 'day')
}

// True when the two series ever differ by more than tol at a point where both have a value.
export function seriesDiffer(a: (number | null)[], b: (number | null)[], tol = 0.01): boolean {
  return a.some((v, i) => {
    const w = b[i]
    return v != null && w != null && Math.abs(v - w) > tol
  })
}

export function formatChartAxisTick(unixSec: number, spanSec: number): string {
  const date = new Date(unixSec * 1000)
  if (spanSec <= 36 * 3600) {
    return tShort.format(date)
  }
  return dShort.format(date)
}

export function statusLabel(status: ScaleStatus): string {
  switch (status) {
    case 'ok':
      return t('měří', 'measuring')
    case 'nehlasi':
      return t('nehlásí se', 'offline')
    case 'ceka':
      return t('čeká na první data', 'waiting for first data')
  }
}

export function statusDotClass(status: ScaleStatus): string {
  switch (status) {
    case 'ok':
      return 'bg-[#2f7a45]'
    case 'nehlasi':
      return 'bg-[#a33a1f]'
    case 'ceka':
      return 'bg-[#b87400]'
  }
}

export function eventKindLabel(kind: string): string {
  switch (kind) {
    case 'manipulace+':
      return t('přidáno', 'added')
    case 'manipulace-':
      return t('odebráno', 'removed')
    case 'roj?':
      return t('možný roj', 'possible swarm')
    default:
      return kind
  }
}

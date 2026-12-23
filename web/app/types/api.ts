export type ScaleStatus = 'ok' | 'nehlasi' | 'ceka'

export interface SparkSeries {
  ts: number[]
  net: (number | null)[]
}

export interface Apiary {
  id: number
  name: string
  lat: number | null
  lon: number | null
}

export interface LatLon {
  lat: number
  lon: number
}

export interface MapApiary {
  id: number
  name: string
  lat: number
  lon: number
  scales: { id: string, name: string, kg: number | null }[]
}

export interface ScaleSummary {
  id: string
  name: string
  apiary: Apiary | null
  shared: boolean
  share_id: string | null
  status: ScaleStatus
  last_seen: number | null
  fw: string | null
  rssi: number | null
  kg: number | null
  t_cell: number | null
  t_box: number | null
  vbat: number | null
  battery_pct: number | null
  change_24h: number | null
  change_7d: number | null
  spark: SparkSeries
}

export interface PublicScaleSummary {
  name: string
  location: string
  shared: boolean
  status: ScaleStatus
  last_seen: number | null
  kg: number | null
  t_cell: number | null
  t_box: number | null
  vbat: number | null
  battery_pct: number | null
  change_24h: number | null
  change_7d: number | null
  spark: SparkSeries
  site: string
}

export interface ScaleEvent {
  ts: number
  delta: number
  kind: string
  label?: string
}

export interface SeriesResponse {
  id: string
  name: string
  days: number
  events: ScaleEvent[]
  ts: number[]
  kg: (number | null)[]
  net: (number | null)[]
  t_cell: (number | null)[]
  t_box: (number | null)[]
  vbat: (number | null)[]
}

export interface PublicSeriesResponse {
  name: string
  days: number
  events: ScaleEvent[]
  ts: number[]
  kg: (number | null)[]
  net: (number | null)[]
  t_cell: (number | null)[]
  t_box: (number | null)[]
  vbat: (number | null)[]
}

export interface CreateScaleResponse {
  id: string
  token: string
}

export interface PatchScaleResponse {
  id: string
  name: string
  apiary: Apiary | null
  shared: boolean
  share_id: string | null
}

export interface AuthUser {
  email: string
  has_password: boolean
}

export interface Weather {
  station: string | null
  distance_km: number
  pending: boolean
  now: { ts: number, t: number | null, hum: number | null, wind: number | null, rain_24h: number | null } | null
  ts: number[]
  t: (number | null)[]
  rain: (number | null)[]
}

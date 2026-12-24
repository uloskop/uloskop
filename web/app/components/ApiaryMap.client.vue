<script setup lang="ts">
import 'leaflet/dist/leaflet.css'
import type { LayerGroup, Map as LeafletMap, Marker } from 'leaflet'
import type { LatLon, MapApiary } from '~/types/api'
import { formatKgList } from '~/utils/format'

const { en, t, lp } = useLang()

const props = defineProps<{
  label: string
  // overview mode: markers with a popup listing the apiary's scales
  apiaries?: MapApiary[]
  // picker mode: click or drag the pin to set v-model:position
  picker?: boolean
}>()
const position = defineModel<LatLon | null>('position', { default: null })

const el = ref<HTMLElement | null>(null)
let L: typeof import('leaflet') | null = null
let map: LeafletMap | null = null
let layer: LayerGroup | null = null
let pin: Marker | null = null
let observer: ResizeObserver | null = null

const czechia: [number, number] = [49.8, 15.5]
const round6 = (v: number) => Math.round(v * 1e6) / 1e6

function pinIcon() {
  return L!.divIcon({
    className: 'apiary-pin',
    html: '<svg viewBox="0 0 32 38" aria-hidden="true"><path d="M16 37 9.5 29.5H4V9l12-7 12 7v20.5h-5.5Z" fill="#ffba32" stroke="#182f26" stroke-width="2.5" stroke-linejoin="round"/><circle cx="16" cy="16" r="4.5" fill="#182f26"/></svg>',
    iconSize: [32, 38],
    iconAnchor: [16, 37],
    popupAnchor: [0, -34],
  })
}

// built from DOM nodes, so names never pass through innerHTML
function popupContent(a: MapApiary): HTMLElement {
  const root = document.createElement('div')
  root.className = 'apiary-popup'
  const title = document.createElement('strong')
  title.textContent = a.name
  root.append(title)
  if (a.scales.length === 0) {
    const p = document.createElement('p')
    p.textContent = t('Zatím bez vah', 'No scales yet')
    root.append(p)
    return root
  }
  const list = document.createElement('ul')
  for (const s of a.scales) {
    const link = document.createElement('a')
    link.href = lp(`/app/vaha/${encodeURIComponent(s.id)}`)
    link.dataset.spa = ''
    const name = document.createElement('span')
    name.textContent = s.name
    const kg = document.createElement('span')
    kg.textContent = formatKgList(s.kg)
    link.append(name, kg)
    const li = document.createElement('li')
    li.append(link)
    list.append(li)
  }
  root.append(list)
  return root
}

function drawApiaries() {
  if (!map || !L || !layer || !props.apiaries) return
  layer.clearLayers()
  const points: [number, number][] = []
  for (const a of props.apiaries) {
    L.marker([a.lat, a.lon], { icon: pinIcon(), title: a.name, alt: a.name })
      .bindPopup(popupContent(a))
      .addTo(layer)
    points.push([a.lat, a.lon])
  }
  if (points.length === 1) map.setView(points[0]!, 13)
  else if (points.length > 1) map.fitBounds(points, { padding: [48, 48], maxZoom: 14 })
}

function syncPin() {
  if (!map || !L) return
  const p = position.value
  if (!p) {
    pin?.remove()
    pin = null
    return
  }
  if (!pin) {
    pin = L.marker([p.lat, p.lon], { icon: pinIcon(), draggable: true, title: t('Poloha stanoviště, lze přetáhnout', 'Apiary location, can be dragged'), alt: t('Poloha stanoviště', 'Apiary location') }).addTo(map)
    pin.on('dragend', () => {
      const ll = pin!.getLatLng()
      position.value = { lat: round6(ll.lat), lon: round6(ll.lng) }
    })
  }
  else {
    pin.setLatLng([p.lat, p.lon])
  }
  // zoom in on a point that came from GPS or typing; a click or drag is already in view
  if (map.getZoom() < 13 || !map.getBounds().contains([p.lat, p.lon])) {
    map.setView([p.lat, p.lon], Math.max(map.getZoom(), 16))
  }
}

function onClick(e: MouseEvent) {
  const link = (e.target as HTMLElement).closest<HTMLAnchorElement>('a[data-spa]')
  if (!link) return
  e.preventDefault()
  void navigateTo(link.getAttribute('href')!)
}

onMounted(async () => {
  L = await import('leaflet')
  if (!el.value) return
  map = L.map(el.value, { center: en ? [50, 10] : czechia, zoom: en ? 4 : 7, scrollWheelZoom: !!props.picker })
  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">' + t('přispěvatelé OpenStreetMap', 'OpenStreetMap contributors') + '</a>',
  }).addTo(map)
  layer = L.layerGroup().addTo(map)
  if (props.picker) {
    map.on('click', (e) => {
      position.value = { lat: round6(e.latlng.lat), lon: round6(e.latlng.lng) }
    })
    syncPin()
  }
  drawApiaries()
  // the map is often laid out inside an opening dialog; recompute its size once it settles
  observer = new ResizeObserver(() => map?.invalidateSize())
  observer.observe(el.value)
})

watch(() => props.apiaries, drawApiaries, { deep: true })
watch(position, syncPin)

onBeforeUnmount(() => {
  observer?.disconnect()
  map?.remove()
  map = null
})
</script>

<template>
  <div
    ref="el"
    class="apiary-map"
    :class="{ 'cursor-crosshair': picker }"
    role="region"
    :aria-label="label"
    @click="onClick"
  />
</template>

<style>
.apiary-map {
  isolation: isolate;
  min-height: 14rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--muted);
  font: inherit;
}
.apiary-map.cursor-crosshair { cursor: crosshair; }
.apiary-map .leaflet-control-attribution { font-size: .8rem; }
.apiary-map .leaflet-control-zoom a {
  width: 2.75rem;
  height: 2.75rem;
  line-height: 2.75rem;
  font-size: 1.4rem;
  color: var(--foreground);
}
.apiary-pin { background: none; border: 0; }
.apiary-pin svg { width: 32px; height: 38px; filter: drop-shadow(0 2px 3px rgb(24 47 38 / .35)); }
.apiary-map .leaflet-popup-content-wrapper { border-radius: var(--radius); }
.apiary-map .leaflet-popup-content { margin: .85rem 1rem; font-size: 1rem; line-height: 1.4; min-width: 12rem; }
.apiary-popup strong { display: block; font-size: 1.1rem; margin-bottom: .35rem; }
.apiary-popup p { margin: 0; color: var(--muted-foreground); }
.apiary-popup ul { display: grid; gap: .1rem; }
.apiary-map .apiary-popup a {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  min-height: 2.75rem;
  align-items: center;
  color: var(--primary);
  font-weight: 700;
  text-decoration: none;
}
.apiary-map .apiary-popup a span:first-child { text-decoration: underline; text-underline-offset: 3px; }
.apiary-map .apiary-popup a:hover span:first-child { text-decoration-thickness: 2px; }
.apiary-map .apiary-popup a span:last-child { font-variant-numeric: tabular-nums; color: var(--foreground); }
</style>

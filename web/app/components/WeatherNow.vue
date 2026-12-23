<script setup lang="ts">
import { CloudRain, Droplets, Thermometer, Wind } from 'lucide-vue-next'
import type { Apiary, Weather } from '~/types/api'
import { formatNumber, formatShortDateTime, formatTemp } from '~/utils/format'

defineProps<{ apiary: Apiary, weather: Weather | null }>()
</script>

<template>
  <p v-if="apiary.lat === null" class="text-base text-muted-foreground">
    Zadejte polohu stanoviště a ukážeme tu počasí.
  </p>
  <p v-else-if="weather?.pending" class="text-base text-muted-foreground">
    Počasí se poprvé načítá, objeví se tu během několika minut.
  </p>
  <div v-else-if="weather?.station" class="space-y-1">
    <dl v-if="weather.now" class="flex flex-wrap items-center gap-x-6 gap-y-1" :aria-label="`Počasí, ${apiary.name}`">
      <div class="weather-item">
        <dt><Thermometer aria-hidden="true" />Venku</dt>
        <dd>{{ formatTemp(weather.now.t) }}</dd>
      </div>
      <div v-if="weather.now.rain_24h !== null" class="weather-item">
        <dt><CloudRain aria-hidden="true" />Srážky za 24 h</dt>
        <dd>{{ formatNumber(weather.now.rain_24h, 1) }} mm</dd>
      </div>
      <div v-if="weather.now.wind !== null" class="weather-item">
        <dt><Wind aria-hidden="true" />Vítr</dt>
        <dd>{{ formatNumber(weather.now.wind, 1) }} m/s</dd>
      </div>
      <div v-if="weather.now.hum !== null" class="weather-item">
        <dt><Droplets aria-hidden="true" />Vlhkost</dt>
        <dd>{{ formatNumber(weather.now.hum, 0) }} %</dd>
      </div>
    </dl>
    <p class="text-sm text-muted-foreground">
      <template v-if="weather.now">Měřeno {{ formatShortDateTime(weather.now.ts) }}, stanice</template>
      <template v-else>Aktuální počasí není k dispozici, stanice</template>
      {{ weather.station }} ({{ formatNumber(weather.distance_km, 0) }} km). Data:
      <a class="underline underline-offset-3" href="https://opendata.chmi.cz/" target="_blank" rel="noopener">ČHMÚ</a>,
      <a class="underline underline-offset-3" href="https://creativecommons.org/licenses/by/4.0/deed.cs" target="_blank" rel="noopener">CC BY 4.0</a>, upraveno.
    </p>
  </div>
  <p v-else-if="weather" class="text-base text-muted-foreground">
    V okolí stanoviště není meteostanice ČHMÚ, počasí proto neukazujeme.
  </p>
</template>

<style scoped>
.weather-item { display: flex; align-items: center; gap: .5rem; }
dt { display: flex; align-items: center; gap: .35rem; color: var(--muted-foreground); }
dt svg { width: 1.2rem; height: 1.2rem; }
dd { font-weight: 700; font-variant-numeric: tabular-nums; }
</style>

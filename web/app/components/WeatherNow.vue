<script setup lang="ts">
import { CloudRain, Droplets, Thermometer, Wind } from 'lucide-vue-next'
import type { Apiary, Weather } from '~/types/api'
import { formatNumber, formatShortDateTime, formatTemp } from '~/utils/format'

const { t } = useLang()

defineProps<{ apiary: Apiary, weather: Weather | null }>()
</script>

<template>
  <p v-if="apiary.lat === null" class="text-base text-muted-foreground">
    {{ t('Zadejte polohu stanoviště a ukážeme tu počasí.', 'Set the apiary location and we will show the weather here. It works in Czechia only for now.') }}
  </p>
  <p v-else-if="weather?.pending" class="text-base text-muted-foreground">
    {{ t('Počasí se poprvé načítá, objeví se tu během několika minut.', 'The weather is loading for the first time and will appear within a few minutes.') }}
  </p>
  <div v-else-if="weather?.station" class="space-y-1">
    <dl v-if="weather.now" class="flex flex-wrap items-center gap-x-6 gap-y-1" :aria-label="`${t('Počasí', 'Weather')}, ${apiary.name}`">
      <div class="weather-item">
        <dt><Thermometer aria-hidden="true" />{{ t('Venku', 'Outside') }}</dt>
        <dd>{{ formatTemp(weather.now.t) }}</dd>
      </div>
      <div v-if="weather.now.rain_24h !== null" class="weather-item">
        <dt><CloudRain aria-hidden="true" />{{ t('Srážky za 24 h', 'Rain in 24 h') }}</dt>
        <dd>{{ formatNumber(weather.now.rain_24h, 1) }} mm</dd>
      </div>
      <div v-if="weather.now.wind !== null" class="weather-item">
        <dt><Wind aria-hidden="true" />{{ t('Vítr', 'Wind') }}</dt>
        <dd>{{ formatNumber(weather.now.wind, 1) }} m/s</dd>
      </div>
      <div v-if="weather.now.hum !== null" class="weather-item">
        <dt><Droplets aria-hidden="true" />{{ t('Vlhkost', 'Humidity') }}</dt>
        <dd>{{ formatNumber(weather.now.hum, 0) }} %</dd>
      </div>
    </dl>
    <p class="text-sm text-muted-foreground">
      <template v-if="weather.now">{{ t('Měřeno', 'Measured') }} {{ formatShortDateTime(weather.now.ts) }}, {{ t('stanice', 'station') }}</template>
      <template v-else>{{ t('Aktuální počasí není k dispozici, stanice', 'Current weather is not available, station') }}</template>
      {{ weather.station }} ({{ formatNumber(weather.distance_km, 0) }} km). Data:
      <a class="underline underline-offset-3" href="https://opendata.chmi.cz/" target="_blank" rel="noopener">ČHMÚ</a>,
      <a class="underline underline-offset-3" href="https://creativecommons.org/licenses/by/4.0/" target="_blank" rel="noopener">CC BY 4.0</a>, {{ t('upraveno', 'modified') }}.
    </p>
  </div>
  <p v-else-if="weather" class="text-base text-muted-foreground">
    {{ t('V okolí stanoviště není meteostanice ČHMÚ, počasí proto neukazujeme.', 'There is no Czech weather station (ČHMÚ) near this apiary, so we cannot show the weather.') }}
  </p>
</template>

<style scoped>
.weather-item { display: flex; align-items: center; gap: .5rem; }
dt { display: flex; align-items: center; gap: .35rem; color: var(--muted-foreground); }
dt svg { width: 1.2rem; height: 1.2rem; }
dd { font-weight: 700; font-variant-numeric: tabular-nums; }
</style>

<script setup lang="ts">
import type { PublicSeriesResponse, SeriesResponse, Weather } from '~/types/api'
import type { ChartSeriesSpec } from '~/components/WeightChart.client.vue'
import { Card, CardContent, CardHeader, CardTitle } from '~/components/ui/card'
import { Skeleton } from '~/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '~/components/ui/tabs'
import { Badge } from '~/components/ui/badge'
import { eventKindLabel, formatDateTime, formatDeltaKg, formatNumber, seriesDiffer } from '~/utils/format'
import { mergeOutdoor, rainColumns } from '~/utils/weather'

const { t } = useLang()

const props = defineProps<{
  seriesData: SeriesResponse | PublicSeriesResponse | null
  loading: boolean
  days: number
  weather?: Weather | null
  weatherOnly?: boolean
}>()

const emit = defineEmits<{
  'update:days': [value: number]
}>()

const ranges = [
  { value: '1', label: '24 h', days: 1 },
  { value: '7', label: t('7 dní', '7 days'), days: 7 },
  { value: '30', label: t('30 dní', '30 days'), days: 30 },
  { value: '365', label: t('1 rok', '1 year'), days: 365 },
]

const selectedTab = computed({
  get: () => String(props.days),
  set: (v: string) => {
    const parsed = Number(v)
    if (Number.isFinite(parsed) && parsed > 0) {
      emit('update:days', parsed)
    }
  },
})

const weightSeries = computed<ChartSeriesSpec[]>(() => {
  if (!props.seriesData) return []
  const list: ChartSeriesSpec[] = [
    {
      label: t('Naměřená hmotnost', 'Measured weight'),
      values: props.seriesData.kg,
      color: chartColors.green,
      width: 2,
      unit: 'kg',
      decimals: 2,
    },
  ]
  // Without any beekeeper intervention the dashed line would just cover the measured one.
  if (seriesDiffer(props.seriesData.kg, props.seriesData.net)) {
    list.push({
      label: t('bez zásahů včelaře', 'without beekeeper changes'),
      values: props.seriesData.net,
      color: chartColors.orange,
      width: 2,
      dash: [6, 4],
      unit: 'kg',
      decimals: 2,
    })
  }
  return list
})

const hasWeather = computed(() => !!props.weather?.t.some(v => v !== null))

const hasTempData = computed(() => {
  if (hasWeather.value) return true
  if (!props.seriesData) return false
  const hasCell = props.seriesData.t_cell.some(v => v !== null && v !== undefined)
  const hasBox = props.seriesData.t_box.some(v => v !== null && v !== undefined)
  return hasCell || hasBox
})

const tempChart = computed(() => mergeOutdoor(
  props.seriesData?.ts ?? [],
  props.seriesData?.t_cell ?? [],
  props.seriesData?.t_box ?? [],
  hasWeather.value ? props.weather! : null,
))

const rain = computed(() => props.weather ? rainColumns(props.weather, props.days) : null)

const tempSeries = computed<ChartSeriesSpec[]>(() => {
  const list: ChartSeriesSpec[] = []
  if (hasWeather.value) {
    list.push({
      label: t('venku', 'outside'),
      values: tempChart.value.outdoor,
      color: chartColors.blue,
      width: 2,
      unit: '°C',
      decimals: 1,
    })
  }
  if (!props.seriesData) return list
  if (props.seriesData.t_cell.some(v => v !== null && v !== undefined)) {
    list.push({
      label: t('pod úlem', 'under the hive'),
      values: tempChart.value.cell,
      color: chartColors.red,
      width: 2,
      unit: '°C',
      decimals: 1,
    })
  }
  if (props.seriesData.t_box.some(v => v !== null && v !== undefined)) {
    list.push({
      label: t('v krabici', 'in the box'),
      values: tempChart.value.box,
      color: chartColors.green,
      width: 2,
      dash: [5, 4],
      unit: '°C',
      decimals: 1,
    })
  }
  return list
})

const batterySeries = computed<ChartSeriesSpec[]>(() => {
  if (!props.seriesData) return []
  return [
    {
      label: t('Napětí baterie', 'Battery voltage'),
      values: props.seriesData.vbat,
      color: chartColors.blue,
      width: 2,
      unit: 'V',
      decimals: 2,
    },
  ]
})
</script>

<template>
  <div class="grid min-w-0 grid-cols-1 gap-5 lg:grid-cols-2" :aria-busy="loading">
    <div class="flex flex-wrap items-center justify-between gap-3 pt-3 lg:col-span-2">
      <h2 class="text-3xl">{{ weatherOnly ? t('Průběh počasí', 'Weather') : t('Průběh měření', 'Measurements') }}</h2>
      <Tabs v-model="selectedTab" class="max-sm:w-full">
        <TabsList :aria-label="t('Období grafu', 'Chart period')" class="w-full border border-border bg-card p-1">
          <TabsTrigger
            v-for="r in ranges"
            :key="r.value"
            :value="r.value"
            class="min-h-11 px-2 sm:px-5"
          >
            {{ r.label }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </div>

    <Card v-if="!weatherOnly" class="lg:col-span-2">
      <CardHeader>
        <CardTitle><h3>{{ t('Hmotnost', 'Weight') }}</h3></CardTitle>
      </CardHeader>
      <CardContent class="space-y-4 max-sm:px-3">
        <Skeleton v-if="loading && !seriesData" class="h-[280px] w-full" />
        <ClientOnly v-else>
          <WeightChart
            :timestamps="seriesData?.ts ?? []"
            :series="weightSeries"
            :events="seriesData?.events ?? []"
            :range-days="days"
            :height="280"
            :aria-label="t('Graf hmotnosti úlu', 'Hive weight chart')"
          />
          <template #fallback>
            <Skeleton class="h-[280px] w-full" />
          </template>
        </ClientOnly>

        <div
          v-if="seriesData && seriesData.events.length > 0"
          class="rounded-xl bg-muted p-4"
        >
          <h3 class="mb-2 text-base font-bold text-foreground">
            {{ t('Zaznamenané události', 'Recorded events') }}
          </h3>
          <ul class="space-y-2">
            <li
              v-for="(ev, idx) in seriesData.events"
              :key="`${ev.ts}-${idx}`"
              class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm"
            >
              <Badge :variant="ev.kind === 'roj?' ? 'destructive' : 'secondary'">
                {{ eventKindLabel(ev.kind) }}
              </Badge>
              <span class="font-bold tabular-nums">{{ formatDeltaKg(ev.delta, 2) }}</span>
              <span class="text-muted-foreground tabular-nums">{{ formatDateTime(ev.ts) }}</span>
            </li>
          </ul>
        </div>
      </CardContent>
    </Card>

    <Card v-if="hasTempData">
      <CardHeader>
        <CardTitle><h3>{{ t('Teplota', 'Temperature') }}</h3></CardTitle>
      </CardHeader>
      <CardContent class="max-sm:px-3">
        <ClientOnly>
          <WeightChart
            :timestamps="tempChart.ts"
            :series="tempSeries"
            :range-days="days"
            :height="230"
            :aria-label="t('Graf teploty', 'Temperature chart')"
          />
          <template #fallback>
            <Skeleton class="h-[230px] w-full" />
          </template>
        </ClientOnly>
      </CardContent>
    </Card>

    <Card v-if="rain">
      <CardHeader>
        <CardTitle><h3>{{ t('Srážky', 'Rain') }}</h3></CardTitle>
        <p class="text-base text-muted-foreground">
          {{ rain.total > 0 ? `${t('Celkem za zvolené období:', 'Total in this period:')} ${formatNumber(rain.total, 1)} mm` : t('Za zvolené období nepršelo.', 'No rain in this period.') }}
        </p>
      </CardHeader>
      <CardContent v-if="rain.total > 0" class="max-sm:px-3">
        <ClientOnly>
          <WeightChart
            :timestamps="rain.ts"
            :series="[{ label: rain.daily ? t('Srážky za den', 'Rain per day') : t('Srážky za hodinu', 'Rain per hour'), values: rain.mm, color: chartColors.blue, unit: 'mm', decimals: 1, bars: true }]"
            :range-days="days"
            :height="200"
            :aria-label="t('Graf srážek', 'Rain chart')"
          />
          <template #fallback>
            <Skeleton class="h-[200px] w-full" />
          </template>
        </ClientOnly>
      </CardContent>
    </Card>

    <Card v-if="!weatherOnly" :class="{ 'lg:col-span-2': hasTempData === !!rain }">
      <CardHeader>
        <CardTitle><h3>{{ t('Baterie', 'Battery') }}</h3></CardTitle>
        <p class="text-base text-muted-foreground text-pretty">
          {{ t('Napětí ve voltech. Nabitá baterie má kolem 4,2 V, pod 3,5 V je skoro vybitá.', 'Voltage in volts. A full battery is at about 4.2 V; below 3.5 V it is almost empty.') }}
        </p>
      </CardHeader>
      <CardContent class="max-sm:px-3">
        <Skeleton v-if="loading && !seriesData" class="h-[210px] w-full" />
        <ClientOnly v-else>
          <WeightChart
            :timestamps="seriesData?.ts ?? []"
            :series="batterySeries"
            :range-days="days"
            :height="210"
            :aria-label="t('Graf napětí baterie', 'Battery voltage chart')"
          />
          <template #fallback>
            <Skeleton class="h-[210px] w-full" />
          </template>
        </ClientOnly>
      </CardContent>
    </Card>
  </div>
</template>

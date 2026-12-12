<script setup lang="ts">
import type { PublicSeriesResponse, SeriesResponse } from '~/types/api'
import type { ChartSeriesSpec } from '~/components/WeightChart.client.vue'
import { Card, CardContent, CardHeader, CardTitle } from '~/components/ui/card'
import { Skeleton } from '~/components/ui/skeleton'
import { Tabs, TabsList, TabsTrigger } from '~/components/ui/tabs'
import { Badge } from '~/components/ui/badge'
import { eventKindLabel, formatDateTime, formatDeltaKg } from '~/utils/format'

const props = defineProps<{
  seriesData: SeriesResponse | PublicSeriesResponse | null
  loading: boolean
  days: number
}>()

const emit = defineEmits<{
  'update:days': [value: number]
}>()

const ranges = [
  { value: '1', label: '24 h', days: 1 },
  { value: '7', label: '7 dní', days: 7 },
  { value: '30', label: '30 dní', days: 30 },
  { value: '365', label: '1 rok', days: 365 },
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
  return [
    {
      label: 'Naměřená hmotnost',
      values: props.seriesData.kg,
      color: '#7d4c00',
      width: 2,
      unit: 'kg',
      decimals: 2,
    },
    {
      label: 'bez zásahů včelaře',
      values: props.seriesData.net,
      color: '#2b2008',
      width: 2,
      dash: [6, 4],
      unit: 'kg',
      decimals: 2,
    },
  ]
})

const hasTempData = computed(() => {
  if (!props.seriesData) return false
  const hasCell = props.seriesData.t_cell.some(v => v !== null && v !== undefined)
  const hasBox = props.seriesData.t_box.some(v => v !== null && v !== undefined)
  return hasCell || hasBox
})

const tempSeries = computed<ChartSeriesSpec[]>(() => {
  if (!props.seriesData) return []
  const list: ChartSeriesSpec[] = []
  if (props.seriesData.t_cell.some(v => v !== null && v !== undefined)) {
    list.push({
      label: 'pod úlem',
      values: props.seriesData.t_cell,
      color: '#a33a1f',
      width: 2,
      unit: '°C',
      decimals: 1,
    })
  }
  if (props.seriesData.t_box.some(v => v !== null && v !== undefined)) {
    list.push({
      label: 'v krabici',
      values: props.seriesData.t_box,
      color: '#7d4c00',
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
      label: 'Napětí baterie',
      values: props.seriesData.vbat,
      color: '#2f7a45',
      width: 2,
      unit: 'V',
      decimals: 2,
    },
  ]
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <Tabs v-model="selectedTab">
        <TabsList aria-label="Období grafu">
          <TabsTrigger
            v-for="r in ranges"
            :key="r.value"
            :value="r.value"
          >
            {{ r.label }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </div>

    <Card>
      <CardHeader>
        <CardTitle>Hmotnost</CardTitle>
      </CardHeader>
      <CardContent class="space-y-4">
        <Skeleton v-if="loading && !seriesData" class="h-[280px] w-full" />
        <ClientOnly v-else>
          <WeightChart
            :timestamps="seriesData?.ts ?? []"
            :series="weightSeries"
            :events="seriesData?.events ?? []"
            :height="280"
            aria-label="Graf hmotnosti úlu"
          />
          <template #fallback>
            <Skeleton class="h-[280px] w-full" />
          </template>
        </ClientOnly>

        <div
          v-if="seriesData && seriesData.events.length > 0"
          class="border-t border-border pt-4"
        >
          <h3 class="mb-2 text-base font-bold text-foreground">
            Zaznamenané události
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
        <CardTitle>Teplota</CardTitle>
      </CardHeader>
      <CardContent>
        <ClientOnly>
          <WeightChart
            :timestamps="seriesData?.ts ?? []"
            :series="tempSeries"
            :height="230"
            aria-label="Graf teploty"
          />
          <template #fallback>
            <Skeleton class="h-[230px] w-full" />
          </template>
        </ClientOnly>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle>Baterie</CardTitle>
      </CardHeader>
      <CardContent>
        <Skeleton v-if="loading && !seriesData" class="h-[210px] w-full" />
        <ClientOnly v-else>
          <WeightChart
            :timestamps="seriesData?.ts ?? []"
            :series="batterySeries"
            :height="210"
            aria-label="Graf napětí baterie"
          />
          <template #fallback>
            <Skeleton class="h-[210px] w-full" />
          </template>
        </ClientOnly>
      </CardContent>
    </Card>
  </div>
</template>

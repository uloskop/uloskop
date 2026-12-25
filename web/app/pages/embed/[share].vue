<script setup lang="ts">
import type { PublicScaleSummary, PublicSeriesResponse } from '~/types/api'
import type { ChartSeriesSpec } from '~/components/WeightChart.client.vue'
import { Card } from '~/components/ui/card'
import { Skeleton } from '~/components/ui/skeleton'
import { formatDeltaKg, formatKgDetail, seriesDiffer } from '~/utils/format'

const { t, lp } = useLang()

definePageMeta({
  layout: 'embed',
})

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()

const shareId = computed(() => String(route.params.share ?? ''))
const siteName = computed(() => config.public.siteName)

const days = computed(() => {
  const raw = Number(route.query.days)
  if (!Number.isFinite(raw) || raw < 1 || raw > 365) return 7
  return Math.round(raw)
})

const summary = ref<PublicScaleSummary | null>(null)
const seriesData = ref<PublicSeriesResponse | null>(null)
const loading = ref(true)
const invalid = ref(false)
const originHref = ref('/')

useHead(() => ({
  title: summary.value ? `${summary.value.name} – ${siteName.value}` : siteName.value,
  meta: [
    { name: 'robots', content: 'noindex' },
  ],
}))

const weightSeries = computed<ChartSeriesSpec[]>(() => {
  if (!seriesData.value) return []
  const list: ChartSeriesSpec[] = [
    {
      label: t('Hmotnost', 'Weight'),
      values: seriesData.value.kg,
      color: chartColors.green,
      width: 2,
      unit: 'kg',
      decimals: 2,
    },
  ]
  if (!seriesDiffer(seriesData.value.kg, seriesData.value.net)) return list
  return [
    ...list,
    {
      label: t('bez zásahů včelaře', 'without beekeeper changes'),
      values: seriesData.value.net,
      color: chartColors.orange,
      width: 2,
      dash: [5, 4],
      unit: 'kg',
      decimals: 2,
    },
  ]
})

onMounted(async () => {
  if (typeof window !== 'undefined' && window.location?.origin) {
    originHref.value = window.location.origin + lp('/')
  }
  loading.value = true
  invalid.value = false
  try {
    const [sum, ser] = await Promise.all([
      request<PublicScaleSummary>(`/public/${encodeURIComponent(shareId.value)}`),
      request<PublicSeriesResponse>(`/public/${encodeURIComponent(shareId.value)}/series`, {
        query: { days: days.value },
      }),
    ])
    summary.value = sum
    seriesData.value = ser
  }
  catch {
    invalid.value = true
  }
  finally {
    loading.value = false
  }
})
</script>

<template>
  <main>
    <Card class="w-full p-3 sm:p-4">
      <p v-if="invalid" class="py-6 text-center text-base text-muted-foreground">
        {{ t('Graf není dostupný.', 'The chart is not available.') }}
      </p>

      <div v-else-if="loading" class="space-y-2">
        <Skeleton class="h-6 w-40" />
        <Skeleton class="h-9 w-28" />
        <Skeleton class="h-[220px] w-full" />
      </div>

      <div v-else-if="summary" class="space-y-2">
        <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
          <div class="min-w-0">
            <h1 class="truncate text-xl font-bold leading-snug">
              {{ summary.name }}
            </h1>
            <p v-if="summary.location" class="truncate text-sm text-muted-foreground">
              {{ summary.location }}
            </p>
          </div>

          <div class="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 tabular-nums">
            <span class="text-2xl font-bold text-primary">{{ formatKgDetail(summary.kg) }}</span>
            <span class="text-sm text-muted-foreground">
              24 h: <strong class="text-foreground">{{ formatDeltaKg(summary.change_24h, 1) }}</strong>
            </span>
            <span class="text-sm text-muted-foreground">
              {{ t('7 dní', '7 days') }}: <strong class="text-foreground">{{ formatDeltaKg(summary.change_7d, 1) }}</strong>
            </span>
          </div>
        </div>

        <ClientOnly>
          <WeightChart
            :timestamps="seriesData?.ts ?? []"
            :series="weightSeries"
            :events="seriesData?.events ?? []"
            :height="220"
            :range-days="days"
            :compact="true"
            :aria-label="`${t('Graf hmotnosti', 'Weight chart')} – ${summary.name}`"
          />
        </ClientOnly>

        <ul v-if="seriesData?.ts.length && weightSeries.length > 1" class="flex flex-wrap gap-x-4 gap-y-1 text-sm">
          <li v-for="line in weightSeries" :key="line.label" class="flex items-center gap-1.5">
            <span
              class="w-5 border-t-[3px]"
              :class="{ 'border-dashed': line.dash }"
              :style="{ borderColor: line.color }"
              aria-hidden="true"
            />
            {{ line.label }}
          </li>
        </ul>

        <div class="flex items-center justify-between border-t border-border pt-2 text-sm text-muted-foreground">
          <a
            :href="originHref"
            target="_blank"
            rel="noopener"
            class="inline-flex min-h-11 items-center gap-1.5 font-bold text-primary underline-offset-2 hover:underline"
          >
            {{ siteName }}
          </a>
          <span class="tabular-nums">{{ days === 1 ? '24 h' : `${days} ${t('dní', 'days')}` }}</span>
        </div>
      </div>
    </Card>
  </main>
</template>

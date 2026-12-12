<script setup lang="ts">
import type { PublicScaleSummary, PublicSeriesResponse } from '~/types/api'
import type { ChartSeriesSpec } from '~/components/WeightChart.client.vue'
import { formatDeltaKg, formatKgDetail } from '~/utils/format'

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
  return [
    {
      label: 'Hmotnost',
      values: seriesData.value.kg,
      color: '#7d4c00',
      width: 2,
      unit: 'kg',
      decimals: 2,
    },
    {
      label: 'bez zásahů včelaře',
      values: seriesData.value.net,
      color: '#2b2008',
      width: 2,
      dash: [5, 4],
      unit: 'kg',
      decimals: 2,
    },
  ]
})

onMounted(async () => {
  if (typeof window !== 'undefined' && window.location?.origin) {
    originHref.value = window.location.origin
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
  <div class="w-full min-w-[280px] rounded-md border-2 border-border bg-background p-3 text-foreground sm:p-4">
    <p v-if="invalid" class="py-6 text-center text-base text-muted-foreground">
      Graf není dostupný.
    </p>

    <div v-else-if="loading" class="space-y-3">
      <div class="h-6 w-40 rounded bg-secondary" />
      <div class="h-9 w-28 rounded bg-secondary" />
      <div class="h-[220px] w-full rounded bg-secondary" />
    </div>

    <div v-else-if="summary" class="space-y-3">
      <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <div class="min-w-0">
          <h1 class="truncate text-lg font-bold leading-snug">
            {{ summary.name }}
          </h1>
          <p v-if="summary.location" class="truncate text-sm text-muted-foreground">
            {{ summary.location }}
          </p>
        </div>

        <div class="flex flex-wrap items-baseline gap-x-3 gap-y-0.5 tabular-nums">
          <span class="text-2xl font-bold">{{ formatKgDetail(summary.kg) }}</span>
          <span class="text-sm text-muted-foreground">
            24 h: <strong class="text-foreground">{{ formatDeltaKg(summary.change_24h, 1) }}</strong>
          </span>
          <span class="text-sm text-muted-foreground">
            7 d: <strong class="text-foreground">{{ formatDeltaKg(summary.change_7d, 1) }}</strong>
          </span>
        </div>
      </div>

      <ClientOnly>
        <WeightChart
          :timestamps="seriesData?.ts ?? []"
          :series="weightSeries"
          :events="seriesData?.events ?? []"
          :height="220"
          :compact="true"
          :aria-label="`Graf hmotnosti – ${summary.name}`"
        />
      </ClientOnly>

      <div class="flex items-center justify-between border-t border-border pt-2 text-xs text-muted-foreground">
        <a
          :href="originHref"
          target="_blank"
          rel="noopener"
          class="inline-flex items-center gap-1.5 font-bold text-[#7d4c00] underline underline-offset-2 hover:text-foreground"
        >
          <span class="hex-step size-4 border border-foreground" aria-hidden="true" />
          <span>Měřeno váhou {{ siteName }}</span>
        </a>
        <span class="tabular-nums">{{ days === 1 ? '24 h' : `${days} dní` }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { PublicScaleSummary, PublicSeriesResponse } from '~/types/api'
import { Card, CardContent } from '~/components/ui/card'
import { Skeleton } from '~/components/ui/skeleton'
import {
  formatBatteryPct,
  formatDateTime,
  formatDeltaKg,
  formatKgDetail,
  formatVolts,
  statusDotClass,
  statusLabel,
} from '~/utils/format'

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()

const shareId = computed(() => String(route.params.share ?? ''))
const days = ref(7)
const summary = ref<PublicScaleSummary | null>(null)
const seriesData = ref<PublicSeriesResponse | null>(null)
const loadingSummary = ref(true)
const loadingSeries = ref(true)
const notFound = ref(false)
const errorMessage = ref('')

useHead(() => ({
  title: summary.value
    ? `${summary.value.name} – ${config.public.siteName}`
    : config.public.siteName,
  meta: [
    { name: 'robots', content: 'noindex' },
  ],
}))

async function loadSummary() {
  loadingSummary.value = true
  notFound.value = false
  errorMessage.value = ''
  try {
    summary.value = await request<PublicScaleSummary>(`/public/${encodeURIComponent(shareId.value)}`)
  }
  catch {
    notFound.value = true
  }
  finally {
    loadingSummary.value = false
  }
}

async function loadSeries() {
  loadingSeries.value = true
  try {
    seriesData.value = await request<PublicSeriesResponse>(
      `/public/${encodeURIComponent(shareId.value)}/series`,
      { query: { days: days.value } },
    )
  }
  catch (err) {
    if (!notFound.value) {
      errorMessage.value = err instanceof Error ? err.message : 'Nepodařilo se načíst graf.'
    }
  }
  finally {
    loadingSeries.value = false
  }
}

onMounted(async () => {
  await loadSummary()
  if (!notFound.value) {
    await loadSeries()
  }
  else {
    loadingSeries.value = false
  }
})

watch(days, () => {
  if (!notFound.value) {
    void loadSeries()
  }
})
</script>

<template>
  <div class="mx-auto w-full max-w-5xl space-y-6 px-4 py-8 sm:px-6">
    <div v-if="loadingSummary" class="space-y-4">
      <Skeleton class="h-10 w-64" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-[280px] w-full" />
    </div>

    <Card v-else-if="notFound">
      <CardContent class="py-8 text-center">
        <p class="text-lg font-bold text-foreground">
          Tento odkaz neplatí. Majitel váhy sdílení vypnul.
        </p>
      </CardContent>
    </Card>

    <template v-else-if="summary">
      <div class="space-y-2">
        <div class="flex flex-wrap items-baseline justify-between gap-3">
          <div>
            <h1 class="text-3xl font-bold tracking-tight">
              {{ summary.name }}
            </h1>
            <p v-if="summary.location" class="text-base text-muted-foreground">
              {{ summary.location }}
            </p>
          </div>
          <div class="flex flex-wrap items-center gap-3 text-sm">
            <span class="inline-flex items-center gap-2 font-bold">
              <span class="size-2.5 rounded-full" :class="statusDotClass(summary.status)" aria-hidden="true" />
              <span>{{ statusLabel(summary.status) }}</span>
            </span>
            <span v-if="summary.last_seen" class="text-muted-foreground tabular-nums">
              Poslední měření: {{ formatDateTime(summary.last_seen) }}
            </span>
          </div>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Aktuální hmotnost
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatKgDetail(summary.kg) }}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Změna za 24 h
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatDeltaKg(summary.change_24h, 2) }}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Změna za 7 dní
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatDeltaKg(summary.change_7d, 2) }}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Baterie
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatBatteryPct(summary.battery_pct) }}
              <span v-if="summary.vbat !== null" class="text-sm font-normal text-muted-foreground">
                ({{ formatVolts(summary.vbat) }})
              </span>
            </div>
          </CardContent>
        </Card>
      </div>

      <p
        v-if="errorMessage"
        role="alert"
        class="rounded-md border-2 border-destructive bg-[#fdf2ef] p-3 text-base text-destructive"
      >
        {{ errorMessage }}
      </p>

      <ScaleCharts
        v-model:days="days"
        :series-data="seriesData"
        :loading="loadingSeries"
      />
    </template>
  </div>
</template>

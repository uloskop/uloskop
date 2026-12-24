<script setup lang="ts">
import { ArrowRight } from 'lucide-vue-next'
import type { PublicScaleSummary, PublicSeriesResponse } from '~/types/api'
import { Card, CardContent } from '~/components/ui/card'
import { Skeleton } from '~/components/ui/skeleton'

const { t, lp } = useLang()

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()
const { user, initialized } = useAuth()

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
      errorMessage.value = err instanceof Error ? err.message : t('Nepodařilo se načíst graf.', 'Could not load the chart.')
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
  <div class="shell space-y-6 py-7 sm:pb-16">
    <div v-if="loadingSummary" class="space-y-4">
      <Skeleton class="h-10 w-64" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-[280px] w-full" />
    </div>

    <Card v-else-if="notFound">
      <CardContent class="py-8 text-center">
        <p class="text-lg font-bold text-foreground">
          {{ t('Tento odkaz neplatí. Majitel váhy sdílení vypnul.', 'This link no longer works. The owner has turned sharing off.') }}
        </p>
      </CardContent>
    </Card>

    <template v-else-if="summary">
      <ScaleOverview :scale="summary" shared-view />

      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <ScaleCharts
        v-model:days="days"
        :series-data="seriesData"
        :loading="loadingSeries"
      />

      <p v-if="initialized && !user" class="flex flex-wrap items-center gap-x-3 border-t pt-6 text-base">
        {{ t('Chcete taky takovou váhu?', 'Want a scale like this?') }}
        <NuxtLink :to="lp('/')" class="text-link">{{ t('Postavte si ji', 'Build your own') }} <ArrowRight class="size-5" aria-hidden="true" /></NuxtLink>
      </p>
    </template>
  </div>
</template>

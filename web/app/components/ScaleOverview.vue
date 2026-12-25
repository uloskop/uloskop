<script setup lang="ts">
import { BatteryMedium, MapPin, Scale, TrendingUp } from 'lucide-vue-next'
import type { PublicScaleSummary, ScaleSummary } from '~/types/api'
import { Card, CardContent } from '~/components/ui/card'
import { formatBatteryPct, formatDateTime, formatDeltaKg, formatKgDetail, formatVolts } from '~/utils/format'

const { t } = useLang()

const props = defineProps<{ scale: ScaleSummary | PublicScaleSummary, sharedView?: boolean, hideReadings?: boolean }>()
const place = computed(() => ('apiary' in props.scale ? props.scale.apiary?.name : props.scale.location) ?? '')
</script>

<template>
  <header class="flex flex-wrap items-end justify-between gap-4">
    <div class="min-w-0 space-y-2 wrap-anywhere">
      <h1>{{ scale.name }}</h1>
      <p v-if="place" class="flex items-center gap-2 text-muted-foreground">
        <MapPin class="size-5 shrink-0" aria-hidden="true" />{{ place }}
      </p>
      <p v-if="sharedView" class="text-base text-muted-foreground">{{ t('Graf sdílený majitelem váhy', 'Chart shared by the owner of the scale') }}</p>
    </div>
    <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-base text-muted-foreground">
      <ScaleStatusBadge :status="scale.status" />
      <span v-if="scale.last_seen">{{ t('Poslední měření', 'Last measurement') }} {{ formatDateTime(scale.last_seen) }}</span>
    </div>
  </header>

  <slot />

  <Card v-if="!hideReadings" class="overflow-hidden py-0">
    <CardContent class="px-0">
      <dl class="readings">
        <div class="bg-primary text-primary-foreground">
          <dt><Scale aria-hidden="true" />{{ t('Hmotnost', 'Weight') }}</dt>
          <dd>{{ formatKgDetail(scale.kg) }}</dd>
        </div>
        <div>
          <dt><TrendingUp aria-hidden="true" />{{ t('Změna za 24 h', 'Change in 24 h') }}</dt>
          <dd v-if="scale.change_24h !== null">{{ formatDeltaKg(scale.change_24h, 2) }}</dd>
          <dd v-else class="no-data">{{ t('zatím málo dat', 'not enough data yet') }}</dd>
        </div>
        <div>
          <dt><TrendingUp aria-hidden="true" />{{ t('Změna za 7 dní', 'Change in 7 days') }}</dt>
          <dd v-if="scale.change_7d !== null">{{ formatDeltaKg(scale.change_7d, 2) }}</dd>
          <dd v-else class="no-data">{{ t('zatím málo dat', 'not enough data yet') }}</dd>
        </div>
        <div>
          <dt><BatteryMedium aria-hidden="true" />{{ t('Baterie', 'Battery') }}</dt>
          <dd>
            {{ formatBatteryPct(scale.battery_pct) }}
            <span v-if="scale.vbat !== null" class="inline-block text-sm font-normal text-muted-foreground">
              ({{ formatVolts(scale.vbat) }})
            </span>
          </dd>
        </div>
      </dl>
    </CardContent>
  </Card>
</template>

<style scoped>
.readings {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1px;
  background: var(--border);
}
.readings > div { padding: clamp(.85rem, 2vw, 2rem); }
.readings > div:not(:first-child) { background: var(--card); }
dt {
  display: flex;
  align-items: center;
  gap: .4rem;
  font-size: 1rem;
}
dt svg { width: 1.2rem; color: var(--muted-foreground); }
.readings > div:first-child svg { color: var(--color-honey); }
dd {
  margin-top: .35rem;
  font-size: clamp(1.3rem, 2.45vw, 2rem);
  font-weight: 700;
  letter-spacing: -.025em;
  font-variant-numeric: tabular-nums;
}
dd.no-data {
  font-size: 1rem;
  font-weight: 400;
  letter-spacing: 0;
  color: var(--muted-foreground);
}
@media (max-width: 32rem) {
  dt svg { display: none; }
}
@media (min-width: 52rem) {
  .readings { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
</style>

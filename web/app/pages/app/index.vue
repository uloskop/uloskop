<script setup lang="ts">
import { ChevronRight, MapPin, Pencil, Plus, User } from 'lucide-vue-next'
import type { Apiary, CreateScaleResponse, MapApiary, ScaleSummary, Weather } from '~/types/api'
import { Button } from '~/components/ui/button'
import { Card, CardContent } from '~/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '~/components/ui/dialog'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'
import { Skeleton } from '~/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '~/components/ui/table'
import {
  formatBatteryPct,
  formatDeltaKg,
  formatKgList,
} from '~/utils/format'

const { en, t, lp } = useLang()

definePageMeta({
  middleware: 'auth',
})

const config = useRuntimeConfig()
const { request } = useApi()

useHead(() => ({
  title: `${t('Moje váhy', 'My scales')} – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const scales = ref<ScaleSummary[]>([])
const apiaries = ref<Apiary[]>([])
const weather = ref<Record<number, Weather>>({})
const loading = ref(true)
const errorMessage = ref('')

const createOpen = ref(false)
const newName = ref('')
const newApiaryId = ref<number | null>(null)

const apiaryDialogOpen = ref(false)
const editedApiary = ref<Apiary | null>(null)

const groups = computed(() => {
  const known = new Set(apiaries.value.map(a => a.id))
  const out: { apiary: Apiary | null, scales: ScaleSummary[] }[] = apiaries.value.map(a => ({
    apiary: a,
    scales: scales.value.filter(s => s.apiary?.id === a.id),
  }))
  const rest = scales.value.filter(s => !s.apiary || !known.has(s.apiary.id))
  if (rest.length) out.push({ apiary: null, scales: rest })
  return out
})

const mapApiaries = computed<MapApiary[]>(() => groups.value.flatMap(g =>
  g.apiary && g.apiary.lat !== null && g.apiary.lon !== null
    ? [{ id: g.apiary.id, name: g.apiary.name, lat: g.apiary.lat, lon: g.apiary.lon, scales: g.scales.map(s => ({ id: s.id, name: s.name, kg: s.kg })) }]
    : [],
))

function scaleCount(n: number) {
  if (en) return n === 1 ? '1 scale' : `${n} scales`
  if (n === 1) return '1 váha'
  if (n >= 2 && n <= 4) return `${n} váhy`
  return `${n} vah`
}

function openApiaryDialog(a: Apiary | null) {
  editedApiary.value = a
  apiaryDialogOpen.value = true
}
const creating = ref(false)
const createError = ref('')
async function loadScales() {
  loading.value = true
  errorMessage.value = ''
  try {
    const [s, a] = await Promise.all([
      request<ScaleSummary[]>('/scales'),
      request<Apiary[]>('/apiaries'),
    ])
    scales.value = s
    apiaries.value = a
    a.filter(x => x.lat !== null).forEach(x => void loadWeather(x.id))
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('Nepodařilo se načíst seznam vah.', 'Could not load your scales.')
  }
  finally {
    loading.value = false
  }
}

// Weather is an extra: when it fails, the page works without it.
async function loadWeather(id: number) {
  try {
    weather.value[id] = await request<Weather>(`/apiaries/${id}/weather`, { query: { days: 1 } })
  }
  catch {}
}

function openCreateDialog() {
  newName.value = ''
  newApiaryId.value = null
  createError.value = ''
  createOpen.value = true
}

async function onCreateSubmit() {
  createError.value = ''
  const trimmedName = newName.value.trim()
  if (!trimmedName) {
    createError.value = t('Zadejte prosím název váhy.', 'Please enter a name for the scale.')
    focusField('scale-name')
    return
  }

  creating.value = true
  try {
    const res = await request<CreateScaleResponse>('/scales', {
      method: 'POST',
      body: {
        name: trimmedName,
        apiary_id: newApiaryId.value,
      },
    })
    // the setup page writes the ID and a fresh token into the scale by itself
    await navigateTo(`${lp('/flash/')}#id=${encodeURIComponent(res.id)}`, { external: true })
  }
  catch (err) {
    createError.value = err instanceof Error ? err.message : t('Váhu se nepodařilo přidat.', 'Could not add the scale.')
    focusField('scale-name')
  }
  finally {
    creating.value = false
  }
}

function openScale(id: string) {
  void navigateTo(lp(`/app/vaha/${encodeURIComponent(id)}`))
}

onMounted(() => {
  void loadScales()
})
</script>

<template>
  <div class="shell space-y-7 py-9 md:py-14">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1>{{ t('Moje váhy', 'My scales') }}</h1>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <Button as-child variant="outline">
          <NuxtLink :to="lp('/app/ucet')">
            <User class="size-5" aria-hidden="true" /> {{ t('Můj účet', 'My account') }}
          </NuxtLink>
        </Button>
        <Button variant="outline" @click="openApiaryDialog(null)">
          <MapPin class="size-5" aria-hidden="true" /> {{ t('Přidat stanoviště', 'Add apiary') }}
        </Button>
        <Button @click="openCreateDialog">
          <Plus class="size-4" aria-hidden="true" />
          <span>{{ t('Přidat váhu', 'Add scale') }}</span>
        </Button>
      </div>
    </div>

    <p
      v-if="errorMessage"
      role="alert"
      class="form-error"
    >
      {{ errorMessage }}
    </p>

    <Card v-if="loading">
      <CardContent class="space-y-3 py-2">
        <Skeleton class="h-12 w-full" />
        <Skeleton class="h-12 w-full" />
        <Skeleton class="h-12 w-full" />
      </CardContent>
    </Card>

    <Card v-else-if="scales.length === 0 && apiaries.length === 0">
      <CardContent class="flex flex-col items-center gap-4 py-10 text-center">
        <FeatureIcon name="weight" class="w-16" />
        <h2 class="text-2xl">{{ t('Zatím tu nemáte žádnou váhu.', 'You have no scales yet.') }}</h2>
        <p class="max-w-md text-muted-foreground">{{ t('Přidejte svou první váhu a hned ji nastavíte přes USB z prohlížeče.', 'Add your first scale and set it up over USB from your browser.') }}</p>
        <Button @click="openCreateDialog">
          <Plus class="size-4" aria-hidden="true" />
          <span>{{ t('Přidat váhu', 'Add scale') }}</span>
        </Button>
      </CardContent>
    </Card>

    <template v-else>
      <section v-if="mapApiaries.length" :aria-label="t('Mapa stanovišť', 'Map of apiaries')">
        <ApiaryMap :apiaries="mapApiaries" :label="t('Mapa stanovišť', 'Map of apiaries')" class="h-72 sm:h-[26rem]" />
      </section>

      <section
        v-for="group in groups"
        :key="group.apiary?.id ?? 'none'"
        class="space-y-4"
        :aria-labelledby="apiaries.length ? `group-${group.apiary?.id ?? 'none'}` : undefined"
      >
        <div v-if="apiaries.length" class="group-head">
          <div class="min-w-0">
            <h2 :id="`group-${group.apiary?.id ?? 'none'}`" class="text-2xl wrap-anywhere">
              {{ group.apiary?.name ?? t('Bez stanoviště', 'No apiary') }}
            </h2>
            <p class="text-base text-muted-foreground">
              {{ scaleCount(group.scales.length) }}<template v-if="group.apiary">
                · {{ group.apiary.lat !== null ? t('poloha na mapě', 'shown on the map') : t('poloha nezadaná', 'no location set') }}
              </template>
            </p>
          </div>
          <Button v-if="group.apiary" variant="outline" size="sm" @click="openApiaryDialog(group.apiary)">
            <Pencil class="size-4" aria-hidden="true" /> {{ t('Upravit', 'Edit') }}<span class="sr-only"> {{ t('stanoviště', 'apiary') }} {{ group.apiary.name }}</span>
          </Button>
        </div>
        <WeatherNow v-if="group.apiary" :apiary="group.apiary" :weather="weather[group.apiary.id] ?? null" />
        <p v-if="!group.scales.length" class="text-base text-muted-foreground">
          {{ t('Na tomto stanovišti zatím nejsou žádné váhy. Přiřadíte je při přidání váhy nebo v jejím nastavení.', 'This apiary has no scales yet. You can assign them when adding a scale or in its settings.') }}
        </p>
        <div v-if="group.scales.length" class="scales">
          <Table :aria-label="group.apiary ? `${t('Váhy na stanovišti', 'Scales at')} ${group.apiary.name}` : t('Přehled vah', 'Scales overview')">
            <TableHeader>
              <TableRow class="bg-secondary hover:bg-secondary">
                <TableHead>{{ t('Váha', 'Scale') }}</TableHead>
                <TableHead>{{ t('Stav', 'Status') }}</TableHead>
                <TableHead class="text-right">
                  {{ t('Hmotnost', 'Weight') }}
                </TableHead>
                <TableHead class="text-right">
                  24 h
                </TableHead>
                <TableHead class="text-right">
                  {{ t('7 dní', '7 days') }}
                </TableHead>
                <TableHead class="text-right">
                  {{ t('Baterie', 'Battery') }}
                </TableHead>
                <TableHead class="text-right">
                  {{ t('Průběh', 'Trend') }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="scale in group.scales"
                :key="scale.id"
                class="cursor-pointer hover:bg-muted"
                @click="openScale(scale.id)"
              >
                <TableCell>
                  <NuxtLink
                    :to="lp(`/app/vaha/${encodeURIComponent(scale.id)}`)"
                    class="block rounded-sm text-lg font-bold wrap-anywhere hover:underline lg:max-w-64"
                    @click.stop
                  >
                    {{ scale.name }}
                  </NuxtLink>
                </TableCell>
                <TableCell class="whitespace-nowrap">
                  <ScaleStatusBadge :status="scale.status" />
                </TableCell>
                <TableCell class="text-right font-bold tabular-nums whitespace-nowrap">
                  <span class="mobile-label">{{ t('Hmotnost', 'Weight') }}</span>
                  {{ formatKgList(scale.kg) }}
                </TableCell>
                <TableCell class="text-right tabular-nums whitespace-nowrap">
                  <span class="mobile-label">{{ t('Za 24 h', 'In 24 h') }}</span>
                  {{ formatDeltaKg(scale.change_24h, 1) }}
                </TableCell>
                <TableCell class="text-right tabular-nums whitespace-nowrap">
                  <span class="mobile-label">{{ t('Za 7 dní', 'In 7 days') }}</span>
                  {{ formatDeltaKg(scale.change_7d, 1) }}
                </TableCell>
                <TableCell class="text-right tabular-nums whitespace-nowrap">
                  <span class="mobile-label">{{ t('Baterie', 'Battery') }}</span>
                  {{ formatBatteryPct(scale.battery_pct) }}
                </TableCell>
                <TableCell class="text-right">
                  <div class="flex items-center justify-between gap-2 lg:justify-end">
                    <Sparkline :values="scale.spark.net" />
                    <ChevronRight class="size-5" aria-hidden="true" />
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </section>
    </template>

    <Dialog v-model:open="createOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="text-xl font-bold">
            {{ t('Přidat váhu', 'Add scale') }}
          </DialogTitle>
          <DialogDescription>
            {{ t('Pojmenujte váhu tak, abyste ji snadno poznali. Stanoviště můžete kdykoli změnit později.', 'Give the scale a name you will recognize. You can change the apiary at any time.') }}
          </DialogDescription>
        </DialogHeader>

        <form class="space-y-4" @submit.prevent="onCreateSubmit">
          <p
            v-if="createError"
            role="alert"
            class="form-error"
          >
            {{ createError }}
          </p>

          <div class="space-y-1.5">
            <Label for="scale-name">{{ t('Název', 'Name') }}</Label>
            <Input
              id="scale-name"
              v-model="newName"
              type="text"
              maxlength="60"
              required
              :placeholder="t('Např. Úl č. 3', 'e.g. Hive 3')"
              :readonly="creating"
            />
          </div>

          <ApiaryPicker
            id="scale-apiary"
            v-model="newApiaryId"
            :apiaries="apiaries"
            :disabled="creating"
            @created="a => apiaries.push(a)"
          />

          <DialogFooter class="gap-2">
            <Button type="button" variant="secondary" :disabled="creating" @click="createOpen = false">
              {{ t('Zrušit', 'Cancel') }}
            </Button>
            <Button type="submit" :disabled="creating">
              {{ creating ? t('Vytvářím…', 'Creating…') : t('Pokračovat k nastavení', 'Continue to setup') }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <ApiaryDialog
      v-model:open="apiaryDialogOpen"
      :apiary="editedApiary"
      @saved="loadScales"
      @deleted="loadScales"
    />
  </div>
</template>

<style scoped>
.group-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: .5rem 1rem;
  padding-top: 1rem;
}
.mobile-label { display: none; }
@media (min-width: 64rem) {
  .scales {
    background: var(--card);
    border: 1px solid var(--border);
    border-radius: 1rem;
    overflow: hidden;
  }
  .scales :deep(td) { padding-block: 1.3rem; }
  /* fixed columns so the tables of all apiaries line up */
  .scales :deep(table) { table-layout: fixed; }
  .scales :deep(th:nth-child(1)) { width: 26%; }
  .scales :deep(th:nth-child(2)) { width: 17%; }
  .scales :deep(th:is(:nth-child(3),:nth-child(4),:nth-child(5),:nth-child(6))) { width: 10%; }
  .scales :deep(th:first-child), .scales :deep(td:first-child) { padding-left: 1.5rem; }
}
@media (max-width: 63.999rem) {
  .scales :deep(table) { display: block; }
  .scales :deep(thead) { display: none; }
  .scales :deep(tbody) {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr));
    gap: 1rem;
  }
  .scales :deep(tr) {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: 1rem;
    background: var(--card);
    border: 1px solid var(--border);
    border-radius: 1rem;
  }
  .scales :deep(td) { text-align: left; padding: .3rem; }
  .scales :deep(td:is(:first-child,:nth-child(2),:last-child)) { grid-column: span 2; }
  .scales :deep(td:last-child) { border-top: 1px solid var(--border); margin-top: .5rem; padding-top: .8rem; }
  .mobile-label { display: block; font-size: .925rem; font-weight: 400; color: var(--muted-foreground); }
}
</style>

<script setup lang="ts">
import { ChevronRight, Copy, Plus, User } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import type { CreateScaleResponse, ScaleSummary } from '~/types/api'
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

definePageMeta({
  middleware: 'auth',
})

const config = useRuntimeConfig()
const { request } = useApi()

useHead(() => ({
  title: `Moje váhy – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const scales = ref<ScaleSummary[]>([])
const loading = ref(true)
const errorMessage = ref('')

const createOpen = ref(false)
const newName = ref('')
const newLocation = ref('')
const creating = ref(false)
const createError = ref('')
const createdScale = ref<CreateScaleResponse | null>(null)

const flashHref = computed(() => {
  if (!createdScale.value) return '/flash/'
  return `/flash/#id=${encodeURIComponent(createdScale.value.id)}&token=${encodeURIComponent(createdScale.value.token)}`
})

async function loadScales() {
  loading.value = true
  errorMessage.value = ''
  try {
    scales.value = await request<ScaleSummary[]>('/scales')
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Nepodařilo se načíst seznam vah.'
  }
  finally {
    loading.value = false
  }
}

function openCreateDialog() {
  newName.value = ''
  newLocation.value = ''
  createError.value = ''
  createdScale.value = null
  createOpen.value = true
}

function onDialogOpenChange(open: boolean) {
  createOpen.value = open
  if (!open) {
    createdScale.value = null
  }
}

async function onCreateSubmit() {
  createError.value = ''
  const trimmedName = newName.value.trim()
  if (!trimmedName) {
    createError.value = 'Zadejte prosím název váhy.'
    return
  }

  creating.value = true
  try {
    const res = await request<CreateScaleResponse>('/scales', {
      method: 'POST',
      body: {
        name: trimmedName,
        location: newLocation.value.trim(),
      },
    })
    createdScale.value = res
    toast.success('Váha byla přidána.')
    await loadScales()
  }
  catch (err) {
    createError.value = err instanceof Error ? err.message : 'Váhu se nepodařilo přidat.'
  }
  finally {
    creating.value = false
  }
}

async function copyText(value: string, label: string) {
  try {
    await navigator.clipboard.writeText(value)
    toast.success(`${label} bylo zkopírováno.`)
  }
  catch {
    toast.error('Nepodařilo se zkopírovat do schránky.')
  }
}

function openScale(id: string) {
  void navigateTo(`/app/vaha/${encodeURIComponent(id)}`)
}

onMounted(() => {
  void loadScales()
})
</script>

<template>
  <div class="shell space-y-7 py-9 md:py-14">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <p class="eyebrow mb-2">Přehled včelnice</p>
        <h1>Moje váhy</h1>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <Button as-child variant="outline">
          <NuxtLink to="/app/ucet">
            <User class="size-5" aria-hidden="true" /> Můj účet
          </NuxtLink>
        </Button>
        <Button @click="openCreateDialog">
          <Plus class="size-4" aria-hidden="true" />
          <span>Přidat váhu</span>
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

    <Card v-else-if="scales.length === 0">
      <CardContent class="flex flex-col items-center gap-4 py-10 text-center">
        <FeatureIcon name="weight" class="w-16" />
        <h2 class="text-2xl">Zatím tu nemáte žádnou váhu.</h2>
        <p class="max-w-md text-muted-foreground">Přidejte svou první váhu. Dostanete ID a tajný token, které budete potřebovat při nastavení.</p>
        <Button @click="openCreateDialog">
          <Plus class="size-4" aria-hidden="true" />
          <span>Přidat váhu</span>
        </Button>
      </CardContent>
    </Card>

    <div v-else class="scales">
      <Table aria-label="Přehled vah">
        <TableHeader>
          <TableRow class="bg-secondary hover:bg-secondary">
            <TableHead>Váha</TableHead>
            <TableHead>Stav</TableHead>
            <TableHead class="text-right">
              Hmotnost
            </TableHead>
            <TableHead class="text-right">
              24 h
            </TableHead>
            <TableHead class="text-right">
              7 dní
            </TableHead>
            <TableHead class="text-right">
              Baterie
            </TableHead>
            <TableHead class="text-right">
              Průběh
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="scale in scales"
            :key="scale.id"
            class="cursor-pointer hover:bg-muted"
            @click="openScale(scale.id)"
          >
            <TableCell>
              <NuxtLink
                :to="`/app/vaha/${encodeURIComponent(scale.id)}`"
                class="block rounded-sm text-lg font-bold wrap-anywhere hover:underline lg:max-w-64"
                @click.stop
              >
                <div>{{ scale.name }}</div>
                <div v-if="scale.location" class="text-sm font-normal text-muted-foreground">
                  {{ scale.location }}
                </div>
              </NuxtLink>
            </TableCell>
            <TableCell class="whitespace-nowrap">
              <ScaleStatusBadge :status="scale.status" />
            </TableCell>
            <TableCell class="text-right font-bold tabular-nums whitespace-nowrap">
              <span class="mobile-label">Hmotnost</span>
              {{ formatKgList(scale.kg) }}
            </TableCell>
            <TableCell class="text-right tabular-nums whitespace-nowrap">
              <span class="mobile-label">Za 24 h</span>
              {{ formatDeltaKg(scale.change_24h, 1) }}
            </TableCell>
            <TableCell class="text-right tabular-nums whitespace-nowrap">
              <span class="mobile-label">Za 7 dní</span>
              {{ formatDeltaKg(scale.change_7d, 1) }}
            </TableCell>
            <TableCell class="text-right tabular-nums whitespace-nowrap">
              <span class="mobile-label">Baterie</span>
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

    <Dialog :open="createOpen" @update:open="onDialogOpenChange">
      <DialogContent class="sm:max-w-lg">
        <template v-if="!createdScale">
          <DialogHeader>
            <DialogTitle class="text-xl font-bold">
              Přidat váhu
            </DialogTitle>
            <DialogDescription>
              Pojmenujte váhu tak, abyste ji snadno poznali. Stanoviště můžete kdykoli doplnit později.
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
              <Label for="scale-name">Název</Label>
              <Input
                id="scale-name"
                v-model="newName"
                type="text"
                maxlength="60"
                required
                placeholder="Např. Úl č. 3"
                :disabled="creating"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="scale-location">Stanoviště (volitelné)</Label>
              <Input
                id="scale-location"
                v-model="newLocation"
                type="text"
                maxlength="80"
                placeholder="Např. Zahrada za stodolou"
                :disabled="creating"
              />
            </div>

            <DialogFooter class="gap-2 pt-2">
              <Button type="button" variant="secondary" :disabled="creating" @click="createOpen = false">
                Zrušit
              </Button>
              <Button type="submit" :disabled="creating">
                {{ creating ? 'Vytvářím…' : 'Vytvořit váhu' }}
              </Button>
            </DialogFooter>
          </form>
        </template>

        <template v-else>
          <DialogHeader>
            <DialogTitle class="text-xl font-bold">
              Váha je připravena
            </DialogTitle>
            <DialogDescription>Do váhy uložte ID a token.</DialogDescription>
          </DialogHeader>

          <div class="space-y-4">
            <p
              role="alert"
              class="notice font-bold"
            >
              Token je tajný a už ho znovu neukážeme. Uložte ho do váhy hned teď.
            </p>

            <div class="space-y-1.5">
              <Label for="created-scale-id">ID váhy</Label>
              <div class="flex gap-2">
                <Input
                  id="created-scale-id"
                  :model-value="createdScale.id"
                  readonly
                  class="font-mono text-sm"
                />
                <Button
                  type="button"
                  variant="secondary"
                  aria-label="Kopírovat ID váhy"
                  @click="copyText(createdScale.id, 'ID váhy')"
                >
                  <Copy class="size-4" aria-hidden="true" />
                  <span>Kopírovat</span>
                </Button>
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="created-scale-token">Token váhy</Label>
              <div class="flex gap-2">
                <Input
                  id="created-scale-token"
                  :model-value="createdScale.token"
                  readonly
                  class="font-mono text-sm"
                />
                <Button
                  type="button"
                  variant="secondary"
                  aria-label="Kopírovat token váhy"
                  @click="copyText(createdScale.token, 'Token')"
                >
                  <Copy class="size-4" aria-hidden="true" />
                  <span>Kopírovat</span>
                </Button>
              </div>
            </div>

            <DialogFooter class="flex-col gap-2 pt-2 sm:flex-row sm:justify-between">
              <Button type="button" variant="secondary" @click="onDialogOpenChange(false)">
                Zavřít
              </Button>
              <Button as-child>
                <a :href="flashHref">Pokračovat k nastavení váhy</a>
              </Button>
            </DialogFooter>
          </div>
        </template>
      </DialogContent>
    </Dialog>
  </div>
</template>

<style scoped>
.mobile-label { display: none; }
@media (min-width: 64rem) {
  .scales {
    background: var(--card);
    border: 1px solid var(--border);
    border-radius: 1rem;
    overflow: hidden;
  }
  .scales :deep(td) { padding-block: 1.3rem; }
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

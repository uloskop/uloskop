<script setup lang="ts">
import { ArrowLeft, Copy, Download, KeyRound, Trash2 } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import type {
  PatchScaleResponse,
  RotateTokenResponse,
  ScaleSummary,
  SeriesResponse,
} from '~/types/api'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '~/components/ui/alert-dialog'
import { Button, buttonVariants } from '~/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '~/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '~/components/ui/dialog'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '~/components/ui/select'
import { Skeleton } from '~/components/ui/skeleton'
import { Switch } from '~/components/ui/switch'
import { Textarea } from '~/components/ui/textarea'
import {
  formatBatteryPct,
  formatDateTime,
  formatDeltaKg,
  formatKgDetail,
  formatVolts,
  statusDotClass,
  statusLabel,
} from '~/utils/format'

definePageMeta({
  middleware: 'auth',
})

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()

const scaleId = computed(() => String(route.params.id ?? ''))

const scale = ref<ScaleSummary | null>(null)
const seriesData = ref<SeriesResponse | null>(null)
const loadingScale = ref(true)
const loadingSeries = ref(true)
const notFound = ref(false)
const errorMessage = ref('')

const days = ref(7)
const csvDays = ref('30')

const editName = ref('')
const editLocation = ref('')
const savingSettings = ref(false)
const settingsError = ref('')

const togglingShare = ref(false)
const origin = ref('')

const rotateConfirmOpen = ref(false)
const rotatingToken = ref(false)
const rotatedToken = ref<string | null>(null)

const deleteConfirmOpen = ref(false)
const deletingScale = ref(false)

useHead(() => ({
  title: scale.value
    ? `${scale.value.name} – ${config.public.siteName}`
    : `Detail váhy – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const csvHref = computed(() => {
  return `/api/v1/scales/${encodeURIComponent(scaleId.value)}/csv?days=${encodeURIComponent(csvDays.value)}`
})

const shareUrl = computed(() => {
  if (!scale.value?.share_id) return ''
  return `${origin.value}/s/${scale.value.share_id}`
})

const embedCode = computed(() => {
  if (!scale.value?.share_id) return ''
  return `<iframe src="${origin.value}/embed/${scale.value.share_id}" width="100%" height="460" style="border:0" loading="lazy" title="Váha úlu"></iframe>`
})

const rotatedFlashHref = computed(() => {
  if (!rotatedToken.value) return '/flash/'
  return `/flash/#id=${encodeURIComponent(scaleId.value)}&token=${encodeURIComponent(rotatedToken.value)}`
})

async function loadScale() {
  loadingScale.value = true
  notFound.value = false
  errorMessage.value = ''
  try {
    const list = await request<ScaleSummary[]>('/scales')
    const found = list.find(s => s.id === scaleId.value) ?? null
    if (!found) {
      notFound.value = true
      scale.value = null
      return
    }
    scale.value = found
    editName.value = found.name
    editLocation.value = found.location
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Nepodařilo se načíst údaje váhy.'
  }
  finally {
    loadingScale.value = false
  }
}

async function loadSeries() {
  loadingSeries.value = true
  try {
    seriesData.value = await request<SeriesResponse>(
      `/scales/${encodeURIComponent(scaleId.value)}/series`,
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

async function onShareChange(nextShared: boolean) {
  if (!scale.value || togglingShare.value) return
  togglingShare.value = true
  try {
    const updated = await request<PatchScaleResponse>(
      `/scales/${encodeURIComponent(scaleId.value)}`,
      {
        method: 'PATCH',
        body: { shared: nextShared },
      },
    )
    scale.value = {
      ...scale.value,
      shared: updated.shared,
      share_id: updated.share_id,
    }
    toast.success(updated.shared ? 'Veřejný odkaz byl zapnut.' : 'Veřejný odkaz byl vypnut.')
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : 'Nepodařilo se změnit nastavení sdílení.')
  }
  finally {
    togglingShare.value = false
  }
}

async function onSaveSettings() {
  if (!scale.value) return
  settingsError.value = ''
  const trimmedName = editName.value.trim()
  if (!trimmedName) {
    settingsError.value = 'Název váhy nesmí být prázdný.'
    return
  }

  savingSettings.value = true
  try {
    const updated = await request<PatchScaleResponse>(
      `/scales/${encodeURIComponent(scaleId.value)}`,
      {
        method: 'PATCH',
        body: {
          name: trimmedName,
          location: editLocation.value.trim(),
        },
      },
    )
    scale.value = {
      ...scale.value,
      name: updated.name,
      location: updated.location,
    }
    editName.value = updated.name
    editLocation.value = updated.location
    toast.success('Změny byly uloženy.')
  }
  catch (err) {
    settingsError.value = err instanceof Error ? err.message : 'Změny se nepodařilo uložit.'
  }
  finally {
    savingSettings.value = false
  }
}

async function onConfirmRotateToken() {
  rotatingToken.value = true
  try {
    const res = await request<RotateTokenResponse>(
      `/scales/${encodeURIComponent(scaleId.value)}/token`,
      { method: 'POST' },
    )
    rotateConfirmOpen.value = false
    rotatedToken.value = res.token
    toast.success('Nový token byl vytvořen.')
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : 'Nepodařilo se vytvořit nový token.')
  }
  finally {
    rotatingToken.value = false
  }
}

async function onConfirmDelete() {
  deletingScale.value = true
  try {
    await request<{ ok: boolean }>(
      `/scales/${encodeURIComponent(scaleId.value)}`,
      { method: 'DELETE' },
    )
    deleteConfirmOpen.value = false
    toast.success('Váha byla smazána.')
    await navigateTo('/app', { replace: true })
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : 'Váhu se nepodařilo smazat.')
  }
  finally {
    deletingScale.value = false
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

onMounted(async () => {
  if (typeof window !== 'undefined') {
    origin.value = window.location.origin
  }
  await loadScale()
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
    <div>
      <NuxtLink
        to="/app"
        class="text-link inline-flex min-h-11 items-center gap-1.5 font-bold"
      >
        <ArrowLeft class="size-4" aria-hidden="true" />
        <span>Zpět na Moje váhy</span>
      </NuxtLink>
    </div>

    <div v-if="loadingScale" class="space-y-4">
      <Skeleton class="h-10 w-64" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-[280px] w-full" />
    </div>

    <Card v-else-if="notFound">
      <CardContent class="py-8 text-center">
        <p class="text-lg font-bold">
          Váha nebyla nalezena.
        </p>
      </CardContent>
    </Card>

    <template v-else-if="scale">
      <!-- Header -->
      <div class="flex flex-wrap items-baseline justify-between gap-4">
        <div>
          <h1 class="text-3xl font-bold tracking-tight">
            {{ scale.name }}
          </h1>
          <p v-if="scale.location" class="text-base text-muted-foreground">
            {{ scale.location }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-4 text-sm">
          <span class="inline-flex items-center gap-2 font-bold">
            <span class="size-2.5 rounded-full" :class="statusDotClass(scale.status)" aria-hidden="true" />
            <span>{{ statusLabel(scale.status) }}</span>
          </span>
          <span class="text-muted-foreground tabular-nums">
            Poslední měření: {{ formatDateTime(scale.last_seen) }}
          </span>
        </div>
      </div>

      <!-- Key figures -->
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Aktuální hmotnost
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatKgDetail(scale.kg) }}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Změna za 24 h
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatDeltaKg(scale.change_24h, 2) }}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Změna za 7 dní
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatDeltaKg(scale.change_7d, 2) }}
            </div>
          </CardContent>
        </Card>
        <Card>
          <CardContent class="space-y-1">
            <div class="text-sm text-muted-foreground">
              Baterie
            </div>
            <div class="text-2xl font-bold tabular-nums">
              {{ formatBatteryPct(scale.battery_pct) }}
              <span v-if="scale.vbat !== null" class="text-sm font-normal text-muted-foreground">
                ({{ formatVolts(scale.vbat) }})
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

      <!-- Charts -->
      <ScaleCharts
        v-model:days="days"
        :series-data="seriesData"
        :loading="loadingSeries"
      />

      <!-- Card: Data -->
      <Card>
        <CardHeader>
          <CardTitle>Data</CardTitle>
        </CardHeader>
        <CardContent class="space-y-4">
          <div class="flex flex-wrap items-end gap-4">
            <div class="space-y-1.5">
              <Label for="csv-range">Období</Label>
              <Select v-model="csvDays">
                <SelectTrigger id="csv-range" class="w-44">
                  <SelectValue placeholder="Vyberte období" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="30">
                    30 dní
                  </SelectItem>
                  <SelectItem value="365">
                    1 rok
                  </SelectItem>
                  <SelectItem value="3650">
                    všechno
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <a
              :href="csvHref"
              download
              :class="buttonVariants({ variant: 'default', size: 'lg' })"
            >
              <Download class="size-4" aria-hidden="true" />
              <span>Stáhnout data (CSV)</span>
            </a>
          </div>
          <p class="text-sm text-muted-foreground">
            Soubor otevřete v Excelu nebo LibreOffice. Časy jsou v UTC.
          </p>
        </CardContent>
      </Card>

      <!-- Card: Sdílení -->
      <Card>
        <CardHeader>
          <CardTitle>Sdílení</CardTitle>
        </CardHeader>
        <CardContent class="space-y-5">
          <div class="flex items-center gap-3">
            <Switch
              id="share-toggle"
              :model-value="scale.shared"
              :disabled="togglingShare"
              @update:model-value="onShareChange"
            />
            <Label for="share-toggle" class="cursor-pointer">
              Veřejný odkaz
            </Label>
          </div>

          <div v-if="scale.shared && scale.share_id" class="space-y-4">
            <div class="space-y-1.5">
              <Label for="share-url-input">Veřejný odkaz</Label>
              <div class="flex flex-wrap gap-2">
                <Input
                  id="share-url-input"
                  :model-value="shareUrl"
                  readonly
                  class="min-w-0 flex-1 font-mono text-sm"
                />
                <Button
                  type="button"
                  variant="secondary"
                  @click="copyText(shareUrl, 'Veřejný odkaz')"
                >
                  <Copy class="size-4" aria-hidden="true" />
                  <span>Kopírovat</span>
                </Button>
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="embed-code-textarea">Kód pro vložení na web</Label>
              <div class="space-y-2">
                <Textarea
                  id="embed-code-textarea"
                  :model-value="embedCode"
                  readonly
                  rows="3"
                  class="font-mono text-sm"
                />
                <Button
                  type="button"
                  variant="secondary"
                  @click="copyText(embedCode, 'Kód pro vložení')"
                >
                  <Copy class="size-4" aria-hidden="true" />
                  <span>Kopírovat kód</span>
                </Button>
              </div>
            </div>

            <p class="text-sm text-muted-foreground">
              Kdokoli s odkazem uvidí hmotnost, teplotu a stav baterie této váhy. Vypnutím přestane starý odkaz fungovat.
            </p>
          </div>
        </CardContent>
      </Card>

      <!-- Card: Nastavení -->
      <Card>
        <CardHeader>
          <CardTitle>Nastavení</CardTitle>
        </CardHeader>
        <CardContent class="space-y-6">
          <form class="max-w-lg space-y-4" @submit.prevent="onSaveSettings">
            <p
              v-if="settingsError"
              role="alert"
              class="rounded-md border-2 border-destructive bg-[#fdf2ef] p-3 text-base text-destructive"
            >
              {{ settingsError }}
            </p>

            <div class="space-y-1.5">
              <Label for="edit-scale-name">Název</Label>
              <Input
                id="edit-scale-name"
                v-model="editName"
                type="text"
                maxlength="60"
                required
                :disabled="savingSettings"
              />
            </div>

            <div class="space-y-1.5">
              <Label for="edit-scale-location">Stanoviště</Label>
              <Input
                id="edit-scale-location"
                v-model="editLocation"
                type="text"
                maxlength="80"
                :disabled="savingSettings"
              />
            </div>

            <Button type="submit" :disabled="savingSettings">
              {{ savingSettings ? 'Ukládám…' : 'Uložit změny' }}
            </Button>
          </form>

          <div class="flex flex-wrap gap-3 border-t border-border pt-5">
            <Button
              type="button"
              variant="secondary"
              @click="rotateConfirmOpen = true"
            >
              <KeyRound class="size-4" aria-hidden="true" />
              <span>Nový token</span>
            </Button>

            <Button
              type="button"
              variant="destructive-outline"
              @click="deleteConfirmOpen = true"
            >
              <Trash2 class="size-4" aria-hidden="true" />
              <span>Smazat váhu</span>
            </Button>
          </div>
        </CardContent>
      </Card>
    </template>

    <!-- Rotate token confirm -->
    <AlertDialog :open="rotateConfirmOpen" @update:open="rotateConfirmOpen = $event">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle class="text-xl font-bold">
            Vytvořit nový token?
          </AlertDialogTitle>
          <AlertDialogDescription class="text-base text-foreground/90">
            Starý token přestane platit a váha přestane posílat data, dokud do ní neuložíte nový.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter class="gap-2">
          <AlertDialogCancel :disabled="rotatingToken">
            Zrušit
          </AlertDialogCancel>
          <AlertDialogAction :disabled="rotatingToken" @click.prevent="onConfirmRotateToken">
            {{ rotatingToken ? 'Vytvářím…' : 'Vytvořit nový token' }}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>

    <!-- Show rotated token once -->
    <Dialog :open="rotatedToken !== null" @update:open="open => { if (!open) rotatedToken = null }">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="text-xl font-bold">
            Nový token váhy
          </DialogTitle>
        </DialogHeader>

        <div v-if="rotatedToken" class="space-y-4">
          <p
            role="alert"
            class="rounded-md border-2 border-foreground bg-secondary p-3 text-base font-bold text-foreground"
          >
            Token je tajný a už ho znovu neukážeme. Uložte ho do váhy hned teď.
          </p>

          <div class="space-y-1.5">
            <Label for="rotated-scale-id">ID váhy</Label>
            <div class="flex gap-2">
              <Input
                id="rotated-scale-id"
                :model-value="scaleId"
                readonly
                class="font-mono text-sm"
              />
              <Button
                type="button"
                variant="secondary"
                @click="copyText(scaleId, 'ID váhy')"
              >
                <Copy class="size-4" aria-hidden="true" />
                <span>Kopírovat</span>
              </Button>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="rotated-scale-token">Nový token</Label>
            <div class="flex gap-2">
              <Input
                id="rotated-scale-token"
                :model-value="rotatedToken"
                readonly
                class="font-mono text-sm"
              />
              <Button
                type="button"
                variant="secondary"
                @click="copyText(rotatedToken, 'Nový token')"
              >
                <Copy class="size-4" aria-hidden="true" />
                <span>Kopírovat</span>
              </Button>
            </div>
          </div>

          <DialogFooter class="flex-col gap-2 pt-2 sm:flex-row sm:justify-between">
            <Button type="button" variant="secondary" @click="rotatedToken = null">
              Zavřít
            </Button>
            <a
              :href="rotatedFlashHref"
              :class="buttonVariants({ variant: 'default' })"
            >
              Pokračovat k nastavení váhy
            </a>
          </DialogFooter>
        </div>
      </DialogContent>
    </Dialog>

    <!-- Delete scale confirm -->
    <AlertDialog :open="deleteConfirmOpen" @update:open="deleteConfirmOpen = $event">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle class="text-xl font-bold">
            Smazat váhu?
          </AlertDialogTitle>
          <AlertDialogDescription class="text-base text-foreground/90">
            Váha i všechna její naměřená data budou nenávratně smazána. Tuto akci nelze vrátit zpět.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter class="gap-2">
          <AlertDialogCancel :disabled="deletingScale">
            Zrušit
          </AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            :disabled="deletingScale"
            @click.prevent="onConfirmDelete"
          >
            {{ deletingScale ? 'Mažu…' : 'Smazat váhu' }}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>

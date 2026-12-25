<script setup lang="ts">
import { ArrowLeft, ArrowRight, Code, Copy, Cpu, Download, Settings, Share2, Trash2 } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import type {
  Apiary,
  PatchScaleResponse,
  ScaleSummary,
  SeriesResponse,
  Weather,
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
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '~/components/ui/accordion'
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '~/components/ui/card'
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

const { t, lp } = useLang()

definePageMeta({
  middleware: 'auth',
})

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()

const scaleId = computed(() => String(route.params.id ?? ''))

const scale = ref<ScaleSummary | null>(null)
const seriesData = ref<SeriesResponse | null>(null)
const weather = ref<Weather | null>(null)
const loadingScale = ref(true)
const loadingSeries = ref(true)
const notFound = ref(false)
const errorMessage = ref('')

const days = ref(7)
const csvDays = ref('30')

const editName = ref('')
const editApiaryId = ref<number | null>(null)
const apiaries = ref<Apiary[]>([])
const savingSettings = ref(false)
const settingsError = ref('')

const togglingShare = ref(false)
const showEmbed = ref(false)
const origin = ref('')


const deleteConfirmOpen = ref(false)
const deletingScale = ref(false)

useHead(() => ({
  title: scale.value
    ? `${scale.value.name} – ${config.public.siteName}`
    : `${t('Detail váhy', 'Scale')} – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const csvHref = computed(() => {
  return `/api/v1/scales/${encodeURIComponent(scaleId.value)}/csv?days=${encodeURIComponent(csvDays.value)}`
})

const shareUrl = computed(() => {
  if (!scale.value?.share_id) return ''
  return `${origin.value}${lp('/s/')}${scale.value.share_id}`
})

const embedCode = computed(() => {
  if (!scale.value?.share_id) return ''
  return `<iframe src="${origin.value}${lp('/embed/')}${scale.value.share_id}" width="100%" height="460" style="border:0" loading="lazy" title="${t('Váha úlu', 'Beehive scale')}"></iframe>`
})

const setupHref = computed(() => `${lp('/flash/')}#id=${encodeURIComponent(scaleId.value)}`)

async function loadScale() {
  loadingScale.value = true
  notFound.value = false
  errorMessage.value = ''
  try {
    const [list, aps] = await Promise.all([
      request<ScaleSummary[]>('/scales'),
      request<Apiary[]>('/apiaries'),
    ])
    apiaries.value = aps
    const found = list.find(s => s.id === scaleId.value) ?? null
    if (!found) {
      notFound.value = true
      scale.value = null
      return
    }
    scale.value = found
    editName.value = found.name
    editApiaryId.value = found.apiary?.id ?? null
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('Nepodařilo se načíst údaje váhy.', 'Could not load the scale.')
  }
  finally {
    loadingScale.value = false
  }
}

// Weather is an extra: when it fails, the page works without it.
async function loadWeather() {
  const id = scale.value?.apiary?.id
  if (!id || scale.value?.apiary?.lat == null) {
    weather.value = null
    return
  }
  try {
    weather.value = await request<Weather>(`/apiaries/${id}/weather`, { query: { days: days.value } })
  }
  catch {
    weather.value = null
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
      errorMessage.value = err instanceof Error ? err.message : t('Nepodařilo se načíst graf.', 'Could not load the chart.')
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
    toast.success(updated.shared ? t('Veřejný odkaz byl zapnut.', 'The public link is on.') : t('Veřejný odkaz byl vypnut.', 'The public link is off.'))
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : t('Nepodařilo se změnit nastavení sdílení.', 'Could not change the sharing setting.'))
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
    settingsError.value = t('Název váhy nesmí být prázdný.', 'The name cannot be empty.')
    focusField('edit-scale-name')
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
          apiary_id: editApiaryId.value,
        },
      },
    )
    scale.value = {
      ...scale.value,
      name: updated.name,
      apiary: updated.apiary,
    }
    editName.value = updated.name
    editApiaryId.value = updated.apiary?.id ?? null
    void loadWeather()
    toast.success(t('Změny byly uloženy.', 'Changes saved.'))
  }
  catch (err) {
    settingsError.value = err instanceof Error ? err.message : t('Změny se nepodařilo uložit.', 'Could not save the changes.')
    focusField('edit-scale-name')
  }
  finally {
    savingSettings.value = false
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
    toast.success(t('Váha byla smazána.', 'The scale has been deleted.'))
    await navigateTo(lp('/app'), { replace: true })
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : t('Váhu se nepodařilo smazat.', 'Could not delete the scale.'))
  }
  finally {
    deletingScale.value = false
  }
}

async function copyText(value: string, label: string) {
  try {
    await navigator.clipboard.writeText(value)
    toast.success(`${label}: ${t('zkopírováno', 'copied')}`)
  }
  catch {
    toast.error(t('Nepodařilo se zkopírovat do schránky.', 'Could not copy to the clipboard.'))
  }
}

onMounted(async () => {
  if (typeof window !== 'undefined') {
    origin.value = window.location.origin
  }
  await loadScale()
  if (!notFound.value) {
    await Promise.all([loadSeries(), loadWeather()])
  }
  else {
    loadingSeries.value = false
  }
})

watch(days, () => {
  if (!notFound.value) {
    void loadSeries()
    void loadWeather()
  }
})
</script>

<template>
  <div class="shell space-y-6 py-7 sm:pb-16">
    <div>
      <NuxtLink
        :to="lp('/app')"
        class="text-link inline-flex min-h-11 items-center gap-1.5 font-bold"
      >
        <ArrowLeft class="size-4" aria-hidden="true" />
        <span>{{ t('Zpět na Moje váhy', 'Back to My scales') }}</span>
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
          {{ t('Váha nebyla nalezena.', 'Scale not found.') }}
        </p>
      </CardContent>
    </Card>

    <p v-else-if="!scale && errorMessage" role="alert" class="form-error">{{ errorMessage }}</p>

    <template v-else-if="scale">
      <ScaleOverview :scale="scale" :hide-readings="scale.status === 'ceka'">
        <Card v-if="scale.status === 'ceka'">
          <CardContent class="space-y-5 sm:px-8">
            <h2 class="text-2xl">{{ t('Váha zatím neposlala žádné měření', 'The scale has not sent any data yet') }}</h2>
            <ol class="checklist">
              <li><span>{{ t('Váha je sestavená a zapojená podle', 'The scale is built and wired according to the') }} <a class="underline underline-offset-3" :href="lp('/navod/')">{{ t('návodu', 'manual') }}</a>.</span></li>
              <li>{{ t('Nahrajte do ní firmware a nastavte Wi-Fi přes „Nastavení váhy“ na počítači s Chrome nebo Edge.', 'Install the firmware and set up Wi-Fi in “Scale setup” on a computer with Chrome or Edge.') }}</li>
              <li>{{ t('První měření dorazí do 15 minut. Pak tuto stránku obnovte.', 'The first measurement arrives within 15 minutes. Then reload this page.') }}</li>
            </ol>
            <div class="flex flex-wrap items-center gap-x-5 gap-y-3">
              <Button as-child size="lg">
                <a :href="setupHref"><Cpu class="size-5" aria-hidden="true" />{{ t('Otevřít Nastavení váhy', 'Open Scale setup') }}</a>
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card v-else-if="scale.status === 'nehlasi'" class="bg-accent">
          <CardContent class="space-y-3 sm:px-8">
            <h2 class="text-2xl">{{ t('Váha se nehlásí', 'The scale is offline') }}</h2>
            <p>
              <template v-if="scale.last_seen">{{ t('Naposledy se ozvala', 'Last heard from') }} {{ formatTimeAgo(scale.last_seen) }}. </template>{{ t('Nejčastější příčiny:', 'The most common causes:') }}
            </p>
            <ul class="list-disc space-y-1 pl-6">
              <li>{{ t('vybitá baterie, v zimě má solární panel málo slunce,', 'an empty battery; the solar panel gets little sun in winter,') }}</li>
              <li>{{ t('výpadek Wi-Fi nebo změněné heslo k síti,', 'a Wi-Fi outage or a changed network password,') }}</li>
              <li>{{ t('odpojený nebo poškozený kabel.', 'an unplugged or damaged cable.') }}</li>
            </ul>
            <a class="text-link" :href="t('/navod/#:~:text=Když%20něco%20nefunguje', '/en/manual/#TROUBLE')">
              {{ t('Co dělat, když něco nefunguje', 'What to do when something does not work') }} <ArrowRight class="size-5" aria-hidden="true" />
            </a>
          </CardContent>
        </Card>
      </ScaleOverview>

      <WeatherNow v-if="scale.apiary" :apiary="scale.apiary" :weather="weather" />

      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <ScaleCharts
        v-if="scale.status !== 'ceka' || weather?.ts.length"
        v-model:days="days"
        :weather="weather"
        :weather-only="scale.status === 'ceka'"
        :series-data="seriesData"
        :loading="loadingSeries"
      />

      <section aria-labelledby="sprava" class="space-y-4 pt-4">
        <h2 id="sprava" class="text-3xl">{{ t('Správa váhy', 'Manage scale') }}</h2>
        <Card class="py-2">
          <CardContent class="px-4 sm:px-7">
            <Accordion type="multiple">
              <AccordionItem value="data">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Download class="size-6 text-muted-foreground" aria-hidden="true" />{{ t('Stažení dat', 'Download data') }}</span>
                </AccordionTrigger>
                <AccordionContent class="space-y-4">
                  <div class="flex flex-wrap items-end gap-4">
                    <div class="space-y-1.5">
                      <Label for="csv-range">{{ t('Období', 'Period') }}</Label>
                      <Select v-model="csvDays">
                        <SelectTrigger id="csv-range" class="w-36">
                          <SelectValue :placeholder="t('Vyberte období', 'Choose a period')" />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectItem value="30">
                            {{ t('30 dní', '30 days') }}
                          </SelectItem>
                          <SelectItem value="365">
                            {{ t('1 rok', '1 year') }}
                          </SelectItem>
                          <SelectItem value="3650">
                            {{ t('všechno', 'everything') }}
                          </SelectItem>
                        </SelectContent>
                      </Select>
                    </div>

                    <Button as-child size="lg">
                      <a :href="csvHref" download>
                        <Download class="size-4" aria-hidden="true" /> {{ t('Stáhnout data (CSV)', 'Download data (CSV)') }}
                      </a>
                    </Button>
                  </div>
                  <p class="text-base text-muted-foreground">
                    {{ t('Soubor otevřete v Excelu nebo LibreOffice. Časy jsou v UTC.', 'Open the file in Excel or LibreOffice. Times are in UTC.') }}
                  </p>
                </AccordionContent>
              </AccordionItem>

              <AccordionItem value="share">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Share2 class="size-6 text-muted-foreground" aria-hidden="true" />{{ t('Sdílení grafu', 'Share the chart') }}</span>
                </AccordionTrigger>
                <AccordionContent class="space-y-5">
                  <p class="text-base text-muted-foreground">{{ t('Po zapnutí uvidí měření každý, kdo má odkaz. Vypnutím přestane starý odkaz fungovat.', 'When this is on, anyone with the link can see the measurements. Turning it off makes the old link stop working.') }}</p>
                  <div class="flex min-h-11 items-center gap-3">
                    <Switch
                      id="share-toggle"
                      :model-value="scale.shared"
                      :disabled="togglingShare"
                      @update:model-value="onShareChange"
                    />
                    <Label for="share-toggle" class="cursor-pointer">
                      {{ t('Veřejný odkaz', 'Public link') }}
                    </Label>
                  </div>

                  <div v-if="scale.shared && scale.share_id" class="space-y-4">
                    <div class="space-y-1.5">
                      <Label for="share-url-input">{{ t('Adresa grafu', 'Chart address') }}</Label>
                      <div class="flex flex-wrap gap-2">
                        <Input
                          id="share-url-input"
                          :model-value="shareUrl"
                          readonly
                          class="min-w-0 grow basis-56 font-mono"
                        />
                        <Button
                          type="button"
                          variant="secondary"
                          @click="copyText(shareUrl, t('Veřejný odkaz', 'Public link'))"
                        >
                          <Copy class="size-4" aria-hidden="true" />
                          <span>{{ t('Kopírovat', 'Copy') }}</span>
                        </Button>
                      </div>
                    </div>

                    <Button
                      type="button"
                      variant="secondary"
                      :aria-expanded="showEmbed"
                      aria-controls="embed-code"
                      @click="showEmbed = !showEmbed"
                    >
                      <Code class="size-4" aria-hidden="true" />
                      <span>{{ t('Vložit na web', 'Embed on a website') }}</span>
                    </Button>

                    <div v-if="showEmbed" id="embed-code" class="space-y-2">
                      <Label for="embed-code-textarea">{{ t('Kód pro vložení na web', 'Code to embed on a website') }}</Label>
                      <Textarea
                        id="embed-code-textarea"
                        :model-value="embedCode"
                        readonly
                        rows="3"
                        class="font-mono"
                      />
                      <Button
                        type="button"
                        variant="secondary"
                        @click="copyText(embedCode, t('Kód pro vložení', 'Embed code'))"
                      >
                        <Copy class="size-4" aria-hidden="true" />
                        <span>{{ t('Kopírovat kód', 'Copy code') }}</span>
                      </Button>
                    </div>
                  </div>
                </AccordionContent>
              </AccordionItem>

              <AccordionItem value="settings">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Settings class="size-6 text-muted-foreground" aria-hidden="true" />{{ t('Název a stanoviště', 'Name and apiary') }}</span>
                </AccordionTrigger>
                <AccordionContent>
                  <form class="max-w-lg space-y-4" @submit.prevent="onSaveSettings">
                    <p
                      v-if="settingsError"
                      role="alert"
                      class="form-error"
                    >
                      {{ settingsError }}
                    </p>

                    <div class="space-y-1.5">
                      <Label for="edit-scale-name">{{ t('Název', 'Name') }}</Label>
                      <Input
                        id="edit-scale-name"
                        v-model="editName"
                        type="text"
                        maxlength="60"
                        required
                        :readonly="savingSettings"
                      />
                    </div>

                    <ApiaryPicker
                      id="edit-scale-apiary"
                      v-model="editApiaryId"
                      :apiaries="apiaries"
                      :disabled="savingSettings"
                      @created="a => apiaries.push(a)"
                    />

                    <Button type="submit" :disabled="savingSettings">
                      {{ savingSettings ? t('Ukládám…', 'Saving…') : t('Uložit změny', 'Save changes') }}
                    </Button>
                  </form>
                </AccordionContent>
              </AccordionItem>

              <AccordionItem value="pair">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Cpu class="size-6 text-muted-foreground" aria-hidden="true" />{{ t('Nastavit váhu znovu', 'Set the scale up again') }}</span>
                </AccordionTrigger>
                <AccordionContent class="space-y-4">
                  <p class="max-w-prose text-base">
                    {{ t('Když měníte desku ve váze nebo Wi-Fi. Naměřená data zůstanou. Původní deska přestane data posílat, jakmile nastavení uložíte do nové.', 'For when you replace the board or change your Wi-Fi. Your measurements stay. The old board stops sending data once you save the setup to the new one.') }}
                  </p>
                  <Button as-child variant="secondary">
                    <a :href="setupHref"><Cpu class="size-4" aria-hidden="true" />{{ t('Otevřít Nastavení váhy', 'Open Scale setup') }}</a>
                  </Button>
                </AccordionContent>
              </AccordionItem>
            </Accordion>
          </CardContent>
        </Card>

        <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 pt-4">
          <p class="text-base text-muted-foreground">{{ t('Smazáním váhy přijdete i o všechna její měření.', 'Deleting a scale also deletes all its measurements.') }}</p>
          <Button
            type="button"
            variant="destructive-outline"
            @click="deleteConfirmOpen = true"
          >
            <Trash2 class="size-4" aria-hidden="true" />
            <span>{{ t('Smazat váhu', 'Delete scale') }}</span>
          </Button>
        </div>
      </section>
    </template>

    <!-- Delete scale confirm -->
    <AlertDialog :open="deleteConfirmOpen" @update:open="deleteConfirmOpen = $event">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle class="text-xl font-bold">
            {{ t('Smazat váhu?', 'Delete scale?') }}
          </AlertDialogTitle>
          <AlertDialogDescription class="text-base text-foreground/90">
            {{ t('Váha i všechna její naměřená data budou nenávratně smazána. Tuto akci nelze vrátit zpět.', 'The scale and all its measurements will be permanently deleted. This cannot be undone.') }}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter class="gap-2">
          <AlertDialogCancel :disabled="deletingScale">
            {{ t('Zrušit', 'Cancel') }}
          </AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            :disabled="deletingScale"
            @click.prevent="onConfirmDelete"
          >
            {{ deletingScale ? t('Mažu…', 'Deleting…') : t('Smazat váhu', 'Delete scale') }}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>

<style scoped>
.checklist {
  counter-reset: step;
  display: grid;
  gap: .9rem;
  max-width: 40rem;
}
.checklist li {
  counter-increment: step;
  display: grid;
  grid-template-columns: 2.25rem 1fr;
  gap: .75rem;
  align-items: baseline;
}
.checklist li::before {
  content: counter(step);
  display: grid;
  place-items: center;
  width: 2.25rem;
  height: 2.25rem;
  border-radius: 50%;
  background: var(--secondary);
  color: var(--primary);
  font-weight: 700;
}
</style>

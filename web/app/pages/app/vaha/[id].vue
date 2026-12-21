<script setup lang="ts">
import { ArrowLeft, ArrowRight, Code, Copy, Cpu, Download, KeyRound, Settings, Share2, Trash2 } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import type {
  Apiary,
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
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '~/components/ui/accordion'
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '~/components/ui/card'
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
const editApiaryId = ref<number | null>(null)
const apiaries = ref<Apiary[]>([])
const savingSettings = ref(false)
const settingsError = ref('')

const togglingShare = ref(false)
const showEmbed = ref(false)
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
  <div class="shell space-y-6 py-7 sm:pb-16">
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

    <p v-else-if="!scale && errorMessage" role="alert" class="form-error">{{ errorMessage }}</p>

    <template v-else-if="scale">
      <ScaleOverview :scale="scale" :hide-readings="scale.status === 'ceka'">
        <Card v-if="scale.status === 'ceka'">
          <CardContent class="space-y-5 sm:px-8">
            <h2 class="text-2xl">Váha zatím neposlala žádné měření</h2>
            <ol class="checklist">
              <li><span>Váha je sestavená a zapojená podle <a class="underline underline-offset-3" href="/navod/">návodu</a>.</span></li>
              <li>Nahrajte do ní firmware a nastavte Wi-Fi přes „Nastavení váhy“ na počítači s Chrome nebo Edge.</li>
              <li>První měření dorazí do 15 minut. Pak tuto stránku obnovte.</li>
            </ol>
            <div class="flex flex-wrap items-center gap-x-5 gap-y-3">
              <Button as-child size="lg">
                <a :href="rotatedFlashHref"><Cpu class="size-5" aria-hidden="true" />Otevřít Nastavení váhy</a>
              </Button>
              <Button type="button" variant="link" class="px-0" @click="rotateConfirmOpen = true">
                Nemáte token? Znovu spárovat váhu
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card v-else-if="scale.status === 'nehlasi'" class="bg-accent">
          <CardContent class="space-y-3 sm:px-8">
            <h2 class="text-2xl">Váha se nehlásí</h2>
            <p>
              <template v-if="scale.last_seen">Naposledy se ozvala {{ formatTimeAgo(scale.last_seen) }}. </template>Nejčastější příčiny:
            </p>
            <ul class="list-disc space-y-1 pl-6">
              <li>vybitá baterie, v zimě má solární panel málo slunce,</li>
              <li>výpadek Wi-Fi nebo změněné heslo k síti,</li>
              <li>odpojený nebo poškozený kabel.</li>
            </ul>
            <a class="text-link" href="/navod/#:~:text=Když%20něco%20nefunguje">
              Co dělat, když něco nefunguje <ArrowRight class="size-5" aria-hidden="true" />
            </a>
          </CardContent>
        </Card>
      </ScaleOverview>

      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <ScaleCharts
        v-if="scale.status !== 'ceka'"
        v-model:days="days"
        :series-data="seriesData"
        :loading="loadingSeries"
      />

      <section aria-labelledby="sprava" class="space-y-4 pt-4">
        <h2 id="sprava" class="text-3xl">Správa váhy</h2>
        <Card class="py-2">
          <CardContent class="px-4 sm:px-7">
            <Accordion type="multiple">
              <AccordionItem value="data">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Download class="size-6 text-muted-foreground" aria-hidden="true" />Stažení dat</span>
                </AccordionTrigger>
                <AccordionContent class="space-y-4">
                  <div class="flex flex-wrap items-end gap-4">
                    <div class="space-y-1.5">
                      <Label for="csv-range">Období</Label>
                      <Select v-model="csvDays">
                        <SelectTrigger id="csv-range" class="w-36">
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

                    <Button as-child size="lg">
                      <a :href="csvHref" download>
                        <Download class="size-4" aria-hidden="true" /> Stáhnout data (CSV)
                      </a>
                    </Button>
                  </div>
                  <p class="text-base text-muted-foreground">
                    Soubor otevřete v Excelu nebo LibreOffice. Časy jsou v UTC.
                  </p>
                </AccordionContent>
              </AccordionItem>

              <AccordionItem value="share">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Share2 class="size-6 text-muted-foreground" aria-hidden="true" />Sdílení grafu</span>
                </AccordionTrigger>
                <AccordionContent class="space-y-5">
                  <p class="text-base text-muted-foreground">Po zapnutí uvidí měření každý, kdo má odkaz. Vypnutím přestane starý odkaz fungovat.</p>
                  <div class="flex min-h-11 items-center gap-3">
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
                      <Label for="share-url-input">Adresa grafu</Label>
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
                          @click="copyText(shareUrl, 'Veřejný odkaz')"
                        >
                          <Copy class="size-4" aria-hidden="true" />
                          <span>Kopírovat</span>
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
                      <span>Vložit na web</span>
                    </Button>

                    <div v-if="showEmbed" id="embed-code" class="space-y-2">
                      <Label for="embed-code-textarea">Kód pro vložení na web</Label>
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
                        @click="copyText(embedCode, 'Kód pro vložení')"
                      >
                        <Copy class="size-4" aria-hidden="true" />
                        <span>Kopírovat kód</span>
                      </Button>
                    </div>
                  </div>
                </AccordionContent>
              </AccordionItem>

              <AccordionItem value="settings">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><Settings class="size-6 text-muted-foreground" aria-hidden="true" />Název a stanoviště</span>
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

                    <ApiaryPicker
                      id="edit-scale-apiary"
                      v-model="editApiaryId"
                      :apiaries="apiaries"
                      :disabled="savingSettings"
                      @created="a => apiaries.push(a)"
                    />

                    <Button type="submit" :disabled="savingSettings">
                      {{ savingSettings ? 'Ukládám…' : 'Uložit změny' }}
                    </Button>
                  </form>
                </AccordionContent>
              </AccordionItem>

              <AccordionItem value="pair">
                <AccordionTrigger class="text-xl">
                  <span class="flex items-center gap-3"><KeyRound class="size-6 text-muted-foreground" aria-hidden="true" />Znovu spárovat váhu</span>
                </AccordionTrigger>
                <AccordionContent class="space-y-4">
                  <p class="max-w-prose text-base">
                    Token je tajné heslo, kterým se váha prokazuje serveru. Nový vytvořte, když jste ho ztratili nebo měníte desku ve váze; starý tím přestane platit.
                  </p>
                  <Button
                    type="button"
                    variant="secondary"
                    @click="rotateConfirmOpen = true"
                  >
                    <KeyRound class="size-4" aria-hidden="true" />
                    <span>Znovu spárovat váhu</span>
                  </Button>
                </AccordionContent>
              </AccordionItem>
            </Accordion>
          </CardContent>
        </Card>

        <div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 pt-4">
          <p class="text-base text-muted-foreground">Smazáním váhy přijdete i o všechna její měření.</p>
          <Button
            type="button"
            variant="destructive-outline"
            @click="deleteConfirmOpen = true"
          >
            <Trash2 class="size-4" aria-hidden="true" />
            <span>Smazat váhu</span>
          </Button>
        </div>
      </section>
    </template>

    <!-- Rotate token confirm -->
    <AlertDialog :open="rotateConfirmOpen" @update:open="rotateConfirmOpen = $event">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle class="text-xl font-bold">
            Znovu spárovat váhu?
          </AlertDialogTitle>
          <AlertDialogDescription class="text-base text-foreground/90">
            Vytvoříme nový token. Starý přestane platit a váha přestane posílat data, dokud do ní nový neuložíte v Nastavení váhy.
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
          <DialogDescription>Do váhy uložte nový token místo původního.</DialogDescription>
        </DialogHeader>

        <div v-if="rotatedToken" class="space-y-4">
          <p
            role="alert"
            class="notice font-bold"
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
                class="font-mono"
              />
              <Button
                type="button"
                variant="secondary"
                aria-label="Kopírovat ID váhy"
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
                class="font-mono"
              />
              <Button
                type="button"
                variant="secondary"
                aria-label="Kopírovat nový token"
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
            <Button as-child>
              <a :href="rotatedFlashHref">Pokračovat k nastavení váhy</a>
            </Button>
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

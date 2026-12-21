<script setup lang="ts">
import { LocateFixed, Trash2, X } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import type { Apiary, LatLon } from '~/types/api'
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
import { Button } from '~/components/ui/button'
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

// apiary null = create a new one
const props = defineProps<{ apiary: Apiary | null }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ saved: [Apiary], deleted: [number] }>()

const { request } = useApi()

const name = ref('')
const latText = ref('')
const lonText = ref('')
const saving = ref(false)
const error = ref('')
const locating = ref(false)
const geoError = ref('')
const accuracy = ref<number | null>(null)
const deleteOpen = ref(false)
const deleting = ref(false)

watch(open, (isOpen) => {
  if (!isOpen) return
  name.value = props.apiary?.name ?? ''
  latText.value = props.apiary?.lat?.toString() ?? ''
  lonText.value = props.apiary?.lon?.toString() ?? ''
  error.value = ''
  geoError.value = ''
  accuracy.value = null
}, { immediate: true })

// Czech keyboards type a decimal comma
const parse = (s: string) => (s.trim() === '' ? null : Number(s.trim().replace(',', '.')))
const validLat = (v: number | null) => v !== null && Number.isFinite(v) && v >= -90 && v <= 90
const validLon = (v: number | null) => v !== null && Number.isFinite(v) && v >= -180 && v <= 180

const position = computed<LatLon | null>({
  get() {
    const lat = parse(latText.value)
    const lon = parse(lonText.value)
    return validLat(lat) && validLon(lon) ? { lat: lat!, lon: lon! } : null
  },
  set(p) {
    latText.value = p ? p.lat.toFixed(6) : ''
    lonText.value = p ? p.lon.toFixed(6) : ''
    accuracy.value = null
  },
})
const hasCoords = computed(() => latText.value.trim() !== '' || lonText.value.trim() !== '')

function useMyLocation() {
  geoError.value = ''
  if (!window.isSecureContext || !('geolocation' in navigator)) {
    geoError.value = 'Na této adrese prohlížeč polohu nezjistí, funguje jen přes zabezpečené spojení (https). Vyberte místo na mapě.'
    return
  }
  locating.value = true
  navigator.geolocation.getCurrentPosition(
    (p) => {
      locating.value = false
      position.value = { lat: p.coords.latitude, lon: p.coords.longitude }
      accuracy.value = Math.round(p.coords.accuracy)
    },
    (err) => {
      locating.value = false
      geoError.value = {
        1: 'Prohlížeč nemá povolení zjistit polohu. Povolte ji v nastavení prohlížeče pro tuto stránku, nebo vyberte místo na mapě.',
        2: 'Polohu se nepodařilo zjistit. Zapněte v telefonu určování polohy (GPS), nebo vyberte místo na mapě.',
        3: 'Zjišťování polohy trvalo příliš dlouho. Zkuste to znovu pod širým nebem, nebo vyberte místo na mapě.',
      }[err.code] ?? 'Polohu se nepodařilo zjistit. Vyberte místo na mapě.'
    },
    { enableHighAccuracy: true, timeout: 20000, maximumAge: 0 },
  )
}

async function onSubmit() {
  error.value = ''
  const trimmed = name.value.trim()
  if (!trimmed) {
    error.value = 'Zadejte prosím název stanoviště.'
    return
  }
  if (hasCoords.value && !position.value) {
    error.value = 'Souřadnice nejsou platné. Šířka musí být mezi −90 a 90, délka mezi −180 a 180, např. 49,195 a 16,608.'
    return
  }
  saving.value = true
  try {
    const body = { name: trimmed, lat: position.value?.lat ?? null, lon: position.value?.lon ?? null }
    const saved = props.apiary
      ? await request<Apiary>(`/apiaries/${props.apiary.id}`, { method: 'PATCH', body })
      : await request<Apiary>('/apiaries', { method: 'POST', body })
    toast.success(props.apiary ? 'Stanoviště bylo uloženo.' : 'Stanoviště bylo přidáno.')
    emit('saved', saved)
    open.value = false
  }
  catch (err) {
    error.value = err instanceof Error ? err.message : 'Stanoviště se nepodařilo uložit.'
  }
  finally {
    saving.value = false
  }
}

async function onConfirmDelete() {
  if (!props.apiary) return
  deleting.value = true
  try {
    await request(`/apiaries/${props.apiary.id}`, { method: 'DELETE' })
    toast.success('Stanoviště bylo smazáno.')
    deleteOpen.value = false
    open.value = false
    emit('deleted', props.apiary.id)
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : 'Stanoviště se nepodařilo smazat.')
  }
  finally {
    deleting.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[92dvh] overflow-y-auto sm:max-w-xl">
      <DialogHeader>
        <DialogTitle class="text-xl font-bold">
          {{ apiary ? 'Upravit stanoviště' : 'Nové stanoviště' }}
        </DialogTitle>
        <DialogDescription>
          Stanoviště je místo, kde stojí vaše úly. Poloha je jen pro vás, ve sdílených grafech se nezobrazuje.
        </DialogDescription>
      </DialogHeader>

      <form class="space-y-5" novalidate @submit.prevent="onSubmit">
        <p v-if="error" role="alert" class="form-error">
          {{ error }}
        </p>

        <div class="space-y-1.5">
          <Label for="apiary-name">Název</Label>
          <Input
            id="apiary-name"
            v-model="name"
            type="text"
            maxlength="80"
            required
            placeholder="Např. Zahrada za stodolou"
            :disabled="saving"
          />
        </div>

        <fieldset class="space-y-3">
          <legend class="mb-1.5 font-bold">
            Poloha (volitelné)
          </legend>
          <div class="space-y-2">
            <Button type="button" variant="secondary" :disabled="locating || saving" @click="useMyLocation">
              <LocateFixed class="size-5" aria-hidden="true" />
              {{ locating ? 'Zjišťuji polohu…' : 'Použít moji polohu' }}
            </Button>
            <p class="text-base text-muted-foreground">
              Nejpřesnější je v telefonu přímo na stanovišti. Funguje jen přes zabezpečené spojení (https).
            </p>
            <p v-if="geoError" role="alert" class="form-error">
              {{ geoError }}
            </p>
            <p v-else-if="accuracy !== null" role="status" class="text-base">
              Poloha zjištěna s přesností asi {{ accuracy }} m. Případně ji upravte přetažením špendlíku.
            </p>
          </div>

          <p class="text-base">
            Nebo klepněte na mapu do místa stanoviště, špendlík pak můžete přetáhnout.
          </p>
          <ApiaryMap
            v-if="open"
            v-model:position="position"
            picker
            label="Mapa pro výběr polohy stanoviště"
            class="h-64 sm:h-72"
          />

          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label for="apiary-lat">Zeměpisná šířka</Label>
              <Input id="apiary-lat" v-model="latText" inputmode="decimal" autocomplete="off" placeholder="např. 49,19506" :disabled="saving" />
            </div>
            <div class="space-y-1.5">
              <Label for="apiary-lon">Zeměpisná délka</Label>
              <Input id="apiary-lon" v-model="lonText" inputmode="decimal" autocomplete="off" placeholder="např. 16,60684" :disabled="saving" />
            </div>
          </div>
          <Button v-if="hasCoords" type="button" variant="ghost" class="-ml-3" :disabled="saving" @click="position = null">
            <X class="size-5" aria-hidden="true" /> Odebrat polohu
          </Button>
        </fieldset>

        <DialogFooter class="flex-col-reverse gap-3 pt-2 sm:flex-row sm:items-center sm:justify-between">
          <Button
            v-if="apiary"
            type="button"
            variant="destructive-outline"
            :disabled="saving"
            @click="deleteOpen = true"
          >
            <Trash2 class="size-4" aria-hidden="true" /> Smazat stanoviště
          </Button>
          <div class="flex flex-col-reverse gap-2 sm:ml-auto sm:flex-row">
            <Button type="button" variant="secondary" :disabled="saving" @click="open = false">
              Zrušit
            </Button>
            <Button type="submit" :disabled="saving">
              {{ saving ? 'Ukládám…' : (apiary ? 'Uložit stanoviště' : 'Vytvořit stanoviště') }}
            </Button>
          </div>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <AlertDialog v-model:open="deleteOpen">
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle class="text-xl font-bold">
          Smazat stanoviště „{{ apiary?.name }}“?
        </AlertDialogTitle>
        <AlertDialogDescription class="text-base text-foreground/90">
          Váhy z tohoto stanoviště zůstanou i se všemi měřeními, jen nebudou zařazené k žádnému stanovišti.
        </AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter class="gap-2">
        <AlertDialogCancel :disabled="deleting">
          Zrušit
        </AlertDialogCancel>
        <AlertDialogAction variant="destructive" :disabled="deleting" @click.prevent="onConfirmDelete">
          {{ deleting ? 'Mažu…' : 'Smazat stanoviště' }}
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>

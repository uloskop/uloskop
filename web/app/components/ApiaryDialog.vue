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

const { t } = useLang()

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
    geoError.value = t('Na této adrese prohlížeč polohu nezjistí, funguje jen přes zabezpečené spojení (https). Vyberte místo na mapě.', 'The browser cannot find your location at this address; it needs a secure connection (https). Choose the place on the map.')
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
        1: t('Prohlížeč nemá povolení zjistit polohu. Povolte ji v nastavení prohlížeče pro tuto stránku, nebo vyberte místo na mapě.', 'The browser is not allowed to use your location. Allow it for this page in the browser settings, or choose the place on the map.'),
        2: t('Polohu se nepodařilo zjistit. Zapněte v telefonu určování polohy (GPS), nebo vyberte místo na mapě.', 'Could not find your location. Turn on location (GPS) on your phone, or choose the place on the map.'),
        3: t('Zjišťování polohy trvalo příliš dlouho. Zkuste to znovu pod širým nebem, nebo vyberte místo na mapě.', 'Finding your location took too long. Try again outdoors, or choose the place on the map.'),
      }[err.code] ?? t('Polohu se nepodařilo zjistit. Vyberte místo na mapě.', 'Could not find your location. Choose the place on the map.')
    },
    { enableHighAccuracy: true, timeout: 20000, maximumAge: 0 },
  )
}

async function onSubmit() {
  error.value = ''
  const trimmed = name.value.trim()
  if (!trimmed) {
    error.value = t('Zadejte prosím název stanoviště.', 'Please enter a name for the apiary.')
    focusField('apiary-name')
    return
  }
  if (hasCoords.value && !position.value) {
    error.value = t('Souřadnice nejsou platné. Šířka musí být mezi −90 a 90, délka mezi −180 a 180, např. 49,195 a 16,608.', 'The coordinates are not valid. Latitude must be between −90 and 90, longitude between −180 and 180, e.g. 49.195 and 16.608.')
    return
  }
  saving.value = true
  try {
    const body = { name: trimmed, lat: position.value?.lat ?? null, lon: position.value?.lon ?? null }
    const saved = props.apiary
      ? await request<Apiary>(`/apiaries/${props.apiary.id}`, { method: 'PATCH', body })
      : await request<Apiary>('/apiaries', { method: 'POST', body })
    toast.success(props.apiary ? t('Stanoviště bylo uloženo.', 'Apiary saved.') : t('Stanoviště bylo přidáno.', 'Apiary added.'))
    emit('saved', saved)
    open.value = false
  }
  catch (err) {
    error.value = err instanceof Error ? err.message : t('Stanoviště se nepodařilo uložit.', 'Could not save the apiary.')
    focusField('apiary-name')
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
    toast.success(t('Stanoviště bylo smazáno.', 'Apiary deleted.'))
    deleteOpen.value = false
    open.value = false
    emit('deleted', props.apiary.id)
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : t('Stanoviště se nepodařilo smazat.', 'Could not delete the apiary.'))
  }
  finally {
    deleting.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-xl">
      <DialogHeader>
        <DialogTitle class="text-xl font-bold">
          {{ apiary ? t('Upravit stanoviště', 'Edit apiary') : t('Nové stanoviště', 'New apiary') }}
        </DialogTitle>
        <DialogDescription>
          {{ t('Stanoviště je místo, kde stojí vaše úly. Poloha je jen pro vás, ve sdílených grafech se nezobrazuje.', 'An apiary is the place where your hives stand. Only you can see its location; shared charts never show it.') }}
        </DialogDescription>
      </DialogHeader>

      <form class="space-y-5" novalidate @submit.prevent="onSubmit">
        <div class="space-y-1.5">
          <Label for="apiary-name">{{ t('Název', 'Name') }}</Label>
          <Input
            id="apiary-name"
            v-model="name"
            type="text"
            maxlength="80"
            required
            :placeholder="t('Např. Zahrada za stodolou', 'e.g. Garden behind the barn')"
            :readonly="saving"
          />
        </div>

        <fieldset class="space-y-3">
          <legend class="mb-1.5 font-bold">
            {{ t('Poloha (volitelné)', 'Location (optional)') }}
          </legend>
          <div class="space-y-2">
            <Button type="button" variant="secondary" :disabled="locating || saving" @click="useMyLocation">
              <LocateFixed class="size-5" aria-hidden="true" />
              {{ locating ? t('Zjišťuji polohu…', 'Finding your location…') : t('Použít moji polohu', 'Use my location') }}
            </Button>
            <p class="text-base text-muted-foreground">
              {{ t('Nejpřesnější je v telefonu přímo na stanovišti. Funguje jen přes zabezpečené spojení (https).', 'Most accurate on a phone, right at the apiary. Works only over a secure connection (https).') }}
            </p>
            <p v-if="geoError" role="alert" class="form-error">
              {{ geoError }}
            </p>
            <p v-else-if="accuracy !== null" role="status" class="text-base">
              {{ t(`Poloha zjištěna s přesností asi ${accuracy} m. Případně ji upravte přetažením špendlíku.`, `Location found, accurate to about ${accuracy} m. Drag the pin to adjust it.`) }}
            </p>
          </div>

          <p class="text-base">
            {{ t('Nebo klepněte na mapu do místa stanoviště, špendlík pak můžete přetáhnout.', 'Or tap the apiary on the map. You can then drag the pin.') }}
          </p>
          <ApiaryMap
            v-if="open"
            v-model:position="position"
            picker
            :label="t('Mapa pro výběr polohy stanoviště', 'Map for choosing the apiary location')"
            class="h-64 sm:h-72"
          />

          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label for="apiary-lat">{{ t('Zeměpisná šířka', 'Latitude') }}</Label>
              <Input id="apiary-lat" v-model="latText" inputmode="decimal" autocomplete="off" :placeholder="t('např. 49,19506', 'e.g. 49.19506')" :readonly="saving" />
            </div>
            <div class="space-y-1.5">
              <Label for="apiary-lon">{{ t('Zeměpisná délka', 'Longitude') }}</Label>
              <Input id="apiary-lon" v-model="lonText" inputmode="decimal" autocomplete="off" :placeholder="t('např. 16,60684', 'e.g. 16.60684')" :readonly="saving" />
            </div>
          </div>
          <Button v-if="hasCoords" type="button" variant="ghost" class="-ml-3" :disabled="saving" @click="position = null">
            <X class="size-5" aria-hidden="true" /> {{ t('Odebrat polohu', 'Remove location') }}
          </Button>
        </fieldset>

        <DialogFooter class="flex-row flex-wrap items-center justify-end gap-2">
          <p v-if="error" role="alert" class="form-error basis-full">
            {{ error }}
          </p>
          <Button
            v-if="apiary"
            type="button"
            variant="destructive-outline"
            class="mr-auto"
            :disabled="saving"
            @click="deleteOpen = true"
          >
            <Trash2 class="size-4" aria-hidden="true" /> {{ t('Smazat stanoviště', 'Delete apiary') }}
          </Button>
          <div class="flex gap-2">
            <Button type="button" variant="secondary" :disabled="saving" @click="open = false">
              {{ t('Zrušit', 'Cancel') }}
            </Button>
            <Button type="submit" :disabled="saving">
              {{ saving ? t('Ukládám…', 'Saving…') : (apiary ? t('Uložit stanoviště', 'Save apiary') : t('Vytvořit stanoviště', 'Create apiary')) }}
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
          {{ t(`Smazat stanoviště „${apiary?.name}“?`, `Delete the apiary “${apiary?.name}”?`) }}
        </AlertDialogTitle>
        <AlertDialogDescription class="text-base text-foreground/90">
          {{ t('Váhy z tohoto stanoviště zůstanou i se všemi měřeními, jen nebudou zařazené k žádnému stanovišti.', 'The scales from this apiary stay, with all their measurements. They just will not belong to any apiary.') }}
        </AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter class="gap-2">
        <AlertDialogCancel :disabled="deleting">
          {{ t('Zrušit', 'Cancel') }}
        </AlertDialogCancel>
        <AlertDialogAction variant="destructive" :disabled="deleting" @click.prevent="onConfirmDelete">
          {{ deleting ? t('Mažu…', 'Deleting…') : t('Smazat stanoviště', 'Delete apiary') }}
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>

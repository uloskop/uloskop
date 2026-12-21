<script setup lang="ts">
import { Plus } from 'lucide-vue-next'
import type { Apiary } from '~/types/api'
import { Label } from '~/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectSeparator,
  SelectTrigger,
  SelectValue,
} from '~/components/ui/select'

const props = defineProps<{ apiaries: Apiary[], id: string, disabled?: boolean }>()
const model = defineModel<number | null>({ required: true })
const emit = defineEmits<{ created: [Apiary] }>()

const dialogOpen = ref(false)

// reka-ui Select needs non-empty string values
const selected = computed({
  get: () => (model.value === null ? 'none' : String(model.value)),
  set: (v: string) => {
    if (v === 'new') dialogOpen.value = true
    else model.value = v === 'none' ? null : Number(v)
  },
})

function onCreated(a: Apiary) {
  emit('created', a)
  model.value = a.id
}
</script>

<template>
  <div class="space-y-1.5">
    <Label :for="props.id">Stanoviště</Label>
    <Select v-model="selected" :disabled="disabled">
      <SelectTrigger :id="props.id" class="w-full">
        <SelectValue placeholder="Vyberte stanoviště" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="none">
          Bez stanoviště
        </SelectItem>
        <SelectItem v-for="a in apiaries" :key="a.id" :value="String(a.id)">
          {{ a.name }}
        </SelectItem>
        <SelectSeparator />
        <SelectItem value="new" class="font-bold">
          <span class="inline-flex items-center gap-2"><Plus class="size-4" aria-hidden="true" />Nové stanoviště…</span>
        </SelectItem>
      </SelectContent>
    </Select>
    <ApiaryDialog v-model:open="dialogOpen" :apiary="null" @saved="onCreated" />
  </div>
</template>

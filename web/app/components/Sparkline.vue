<script setup lang="ts">
const props = defineProps<{
  values: (number | null)[]
}>()

const points = computed(() => {
  const valid: Array<{ idx: number, val: number }> = []
  for (let i = 0; i < props.values.length; i++) {
    const v = props.values[i]
    if (v !== null && v !== undefined && Number.isFinite(v)) {
      valid.push({ idx: i, val: v })
    }
  }
  if (valid.length < 2) return ''

  const minVal = Math.min(...valid.map(p => p.val))
  const maxVal = Math.max(...valid.map(p => p.val))
  const range = maxVal - minVal || 1
  const maxIdx = Math.max(1, props.values.length - 1)

  const w = 108
  const h = 28
  const pad = 3

  return valid
    .map((p) => {
      const x = pad + (p.idx / maxIdx) * (w - pad * 2)
      const y = h - pad - ((p.val - minVal) / range) * (h - pad * 2)
      return `${x.toFixed(1)},${y.toFixed(1)}`
    })
    .join(' ')
})
</script>

<template>
  <svg
    v-if="points"
    width="108"
    height="28"
    viewBox="0 0 108 28"
    aria-hidden="true"
    class="shrink-0"
  >
    <polyline
      :points="points"
      fill="none"
      :stroke="chartColors.green"
      stroke-width="2"
      stroke-linecap="round"
      stroke-linejoin="round"
    />
  </svg>
  <span v-else class="inline-block w-[108px] text-center text-sm text-muted-foreground">–</span>
</template>

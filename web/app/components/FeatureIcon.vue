<script setup lang="ts">
defineProps<{ name: string }>()
</script>

<template>
  <svg viewBox="0 0 64 58" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <g v-if="name === 'weight'">
      <path d="M25 19a8 8 0 1 1 14 0m-10 0a5 5 0 1 1 6 0" />
      <path fill="#ffbf3e" d="M18 19h28q3 0 4 4l7 25q1 4-4 4H11q-5 0-4-4l7-25q1-4 4-4Z" />
      <path d="m15 43 4-17" stroke="#fff9dc" stroke-width="3" />
      <path d="M26 30v12m7-9-7 5 7 4m12-8q-8-3-8 4 0 6 8 3m0-7v10q0 5-7 3" />
    </g>
    <g v-else-if="name === 'sun'">
      <circle cx="32" cy="29" r="15" fill="#ffbe30" />
      <path d="M32 2v6m0 42v6M5 29h6m42 0h6M13 10l4 4m30 30 4 4M13 48l4-4m30-30 4-4M7 19l4 2m42 16 4 2M22 4l2 4m16 42 2 4M7 39l4-2m42-16 4-2M22 54l2-4M40 8l2-4" />
      <path d="M23 27q1-5 6-7" stroke="#fff9dc" stroke-width="3" />
    </g>
    <g v-else-if="name === 'wifi'">
      <path d="M4 20a43 43 0 0 1 56 0M12 30a31 31 0 0 1 40 0M21 39a17 17 0 0 1 22 0" stroke-width="3.8" />
      <circle cx="32" cy="48" r="5.5" fill="#ffb628" />
    </g>
    <g v-else>
      <path d="M7 6v45h51" />
      <path d="M15 44v-8l13-10 9 5 17-17v30" fill="#ffc143" stroke="none" />
      <path d="m14 33 14-12 9 5 18-18m-12 0h12v12" stroke-width="3.5" />
      <path d="M21 44v-6m10 6V33m10 11V33m10 11V25" />
    </g>
  </svg>
</template>

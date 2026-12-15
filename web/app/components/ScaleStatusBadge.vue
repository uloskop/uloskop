<script setup lang="ts">
import type { ScaleStatus } from '~/types/api'
import { Badge } from '~/components/ui/badge'
import { statusDotClass, statusLabel } from '~/utils/format'

defineProps<{ status: ScaleStatus }>()
</script>

<template>
  <Badge :variant="status === 'nehlasi' ? 'destructive' : 'secondary'"
    class="gap-2 rounded-full border-0 py-1" :class="{ 'bg-accent text-accent-foreground': status === 'ceka' }">
    <span class="size-2.5 rounded-full" :class="statusDotClass(status)" aria-hidden="true" />
    {{ statusLabel(status) }}
  </Badge>
</template>

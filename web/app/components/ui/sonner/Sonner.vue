<script lang="ts" setup>
import type { ToasterProps } from 'vue-sonner'

import {
  CircleCheckIcon,
  InfoIcon,
  Loader2Icon,
  OctagonXIcon,
  TriangleAlertIcon,
  XIcon,
} from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { Toaster as Sonner } from 'vue-sonner'

const props = defineProps<ToasterProps>()
const delegatedProps = reactiveOmit(props, 'class', 'toastOptions')
</script>

<template>
  <Sonner
    :class="cn('toaster group', props.class)"
    :style="{
      '--normal-bg': '#ffffff',
      '--normal-text': '#2b2008',
      '--normal-border': '#2b2008',
      '--border-radius': '0.375rem',
    }"
    :toast-options="props.toastOptions ?? {
      classes: {
        toast: 'rounded-md border-2 border-foreground bg-background text-foreground text-base shadow-none',
      },
    }"
    v-bind="delegatedProps"
  >
    <template #success-icon>
      <CircleCheckIcon class="size-4 text-[#2f7a45]" />
    </template>
    <template #info-icon>
      <InfoIcon class="size-4 text-[#7d4c00]" />
    </template>
    <template #warning-icon>
      <TriangleAlertIcon class="size-4 text-[#7d4c00]" />
    </template>
    <template #error-icon>
      <OctagonXIcon class="size-4 text-destructive" />
    </template>
    <template #loading-icon>
      <Loader2Icon class="size-4" />
    </template>
    <template #close-icon>
      <XIcon class="size-4" />
    </template>
  </Sonner>
</template>

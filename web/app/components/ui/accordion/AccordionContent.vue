<script setup lang="ts">
import type { AccordionContentProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'
import { AccordionContent } from 'reka-ui'

const props = defineProps<AccordionContentProps & { class?: HTMLAttributes['class'] }>()

const delegatedProps = reactiveOmit(props, 'class')
</script>

<template>
  <AccordionContent
    data-slot="accordion-content"
    v-bind="delegatedProps"
    class="text-base text-foreground/90 overflow-hidden"
  >
    <div
      :class="cn(
        'pt-0 pb-4 leading-relaxed',
        props.class,
      )"
    >
      <slot />
    </div>
  </AccordionContent>
</template>

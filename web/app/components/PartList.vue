<script setup lang="ts">
import { ExternalLink } from 'lucide-vue-next'
import { Badge } from '~/components/ui/badge'
import { Button } from '~/components/ui/button'
import type { Part } from '~/data/parts'

defineProps<{ items: Part[] }>()
</script>

<template>
  <ul class="divide-y border-y">
    <li v-for="part in items" :id="part.id" :key="part.id"
      class="flex scroll-mt-6 flex-wrap items-center gap-x-6 gap-y-3 py-5 target:bg-accent sm:flex-nowrap">
      <img :src="`/img/dily/${part.id}.svg`" alt="" width="112" height="84" loading="lazy" class="shrink-0">
      <div class="min-w-0 flex-1 basis-48">
        <h3 class="text-lg leading-snug">{{ part.name }}</h3>
        <p class="text-base text-muted-foreground">{{ part.qty }} ks · {{ part.use }}</p>
      </div>
      <div v-if="part.links" class="flex shrink-0 flex-wrap items-center gap-2 sm:justify-end">
        <template v-for="link in part.links" :key="link.url">
          <Badge v-if="link.affiliate" variant="secondary">Affiliate</Badge>
          <Button as-child :variant="link.label ? 'outline' : 'default'">
            <a :href="link.url" target="_blank" :rel="link.affiliate ? 'sponsored noopener' : 'noopener'"
              :aria-label="`${part.name}${link.label ? `, ${link.label.toLowerCase()}` : ''}: otevřít obchod ${link.shop}`">
              {{ link.label ?? link.shop }} <ExternalLink class="size-4" aria-hidden="true" />
            </a>
          </Button>
        </template>
      </div>
    </li>
  </ul>
</template>

<script setup lang="ts">
import { ExternalLink } from 'lucide-vue-next'
import { Badge } from '~/components/ui/badge'
import { Button } from '~/components/ui/button'
import { localParts, type Part, priceText } from '~/data/parts'

const props = defineProps<{ items: Part[], heading?: 'h4' }>()
const { en, t } = useLang()
const list = localParts(props.items, en)
</script>

<template>
  <ul class="divide-y border-y">
    <li v-for="part in list" :id="part.id" :key="part.id"
      class="flex scroll-mt-6 flex-wrap items-center gap-x-6 gap-y-3 py-5 target:bg-accent sm:flex-nowrap">
      <img :src="`/img/dily/${part.img ?? `${part.id}.svg`}`" alt="" width="112" height="112" loading="lazy" class="size-28 shrink-0 rounded-lg object-contain">
      <div class="min-w-0 flex-1 basis-48 space-y-3">
        <div>
          <component :is="heading ?? 'h3'" class="text-lg leading-snug">{{ part.name }}</component>
          <p class="text-base text-muted-foreground">{{ part.qty }}{{ t(' ks', '×') }} · {{ part.use }}</p>
        </div>
        <div v-if="part.links?.length" class="flex flex-wrap gap-2">
          <Button v-for="link in part.links" :key="link.url" as-child class="h-auto min-h-11 max-w-full whitespace-normal"
            :variant="link.shop === part.links[0]!.shop ? 'default' : 'outline'">
            <a :href="link.url" target="_blank" :rel="link.affiliate ? 'sponsored noopener' : 'noopener'">
              <span class="sr-only">{{ part.name }}: </span>
              <span>{{ link.shop }}{{ link.label ? `: ${link.label}` : '' }}<template v-if="link.price"> · {{ priceText(link, en) }}</template></span>
              <Badge v-if="link.affiliate" variant="secondary">Affiliate</Badge>
              <ExternalLink class="size-4" aria-hidden="true" />
            </a>
          </Button>
        </div>
      </div>
    </li>
  </ul>
</template>

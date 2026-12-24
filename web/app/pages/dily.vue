<script setup lang="ts">
import { ExternalLink } from 'lucide-vue-next'
import { Badge } from '~/components/ui/badge'
import { Button } from '~/components/ui/button'
import { hasAffiliate, parts } from '~/data/parts'

const config = useRuntimeConfig()
const description = 'Seznam dílů na jednu solární úlovou váhu s odkazy do obchodů.'

useHead({
  title: `Díly na váhu – ${config.public.siteName}`,
  meta: [{ name: 'description', content: description }],
})
</script>

<template>
  <div class="shell max-w-4xl space-y-7 py-12 md:py-18">
    <header class="space-y-4">
      <h1>Díly na váhu</h1>
      <p class="max-w-prose text-lg">
        Co koupit na jednu váhu a kde to seženete. Šrouby a spotřební materiál najdete v&nbsp;<a href="/navod/" class="font-bold underline underline-offset-4">návodu</a>.
      </p>
      <p v-if="hasAffiliate" id="affiliate" class="notice">
        <strong>Reklama:</strong> odkazy označené „Affiliate“ jsou partnerské. Když přes ně nakoupíte, obchod nám zaplatí provizi a tím projekt podpoří. Vás to nestojí nic navíc.
      </p>
    </header>

    <ul class="divide-y border-y">
      <li v-for="part in parts" :id="part.id" :key="part.id"
        class="flex scroll-mt-6 flex-wrap items-center justify-between gap-x-8 gap-y-3 py-5 target:bg-accent sm:flex-nowrap">
        <div>
          <h2 class="text-lg leading-snug">{{ part.name }}</h2>
          <p class="text-base text-muted-foreground">{{ part.qty }} ks · {{ part.use }}</p>
        </div>
        <div class="flex shrink-0 flex-wrap items-center gap-2 sm:justify-end">
          <template v-for="link in part.links" :key="link.url">
            <Badge v-if="link.affiliate" variant="secondary">Affiliate</Badge>
            <Button as-child :variant="link.label ? 'outline' : 'default'">
              <a :href="link.url" target="_blank" :rel="link.affiliate ? 'sponsored noopener' : 'noopener'"
                :aria-label="`${part.name}${link.label ? `, ${link.label.toLowerCase()}` : ''}: otevřít obchod ${link.shop}`">
                {{ link.label ?? link.shop }} <ExternalLink class="size-4" aria-hidden="true" />
              </a>
            </Button>
          </template>
          <span v-if="!part.links" class="text-base text-muted-foreground">{{ part.hint ?? 'Hledejte podle názvu' }}</span>
        </div>
      </li>
    </ul>
    <p class="text-base text-muted-foreground">
      Před nákupem porovnejte typ a rozměry s&nbsp;názvem v&nbsp;seznamu, obchody nabídku mění.
    </p>
  </div>
</template>

<script setup lang="ts">
import { toCzech, toEnglish } from '~/utils/lang'

const { en } = useLang()
const route = useRoute()

// Same address with a trailing slash as in the static manual; self-hosted copies point to the original site.
const url = (path: string) => `https://uloskop.cz${path.replace(/\/?$/, '/')}`
const cs = en ? toCzech(route.path) : route.path
const english = en ? route.path : toEnglish(route.path)

useHead({
  htmlAttrs: { lang: en ? 'en' : 'cs' },
  // Facebook needs a full address for the preview picture
  meta: [
    { property: 'og:image', content: 'https://uloskop.cz/img/vcelnice-og.jpg' },
    { property: 'og:image:width', content: '1200' },
    { property: 'og:image:height', content: '630' },
    { property: 'og:image:alt', content: en ? 'Úloskop – a solar scale for your beehive' : 'Úloskop – solární váha pro váš úl' },
    { property: 'og:type', content: 'website' },
    { name: 'twitter:card', content: 'summary_large_image' },
  ],
  link: [
    { rel: 'alternate', hreflang: 'cs', href: url(cs) },
    { rel: 'alternate', hreflang: 'en', href: url(english) },
    { rel: 'alternate', hreflang: 'x-default', href: url(english) },
  ],
})
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

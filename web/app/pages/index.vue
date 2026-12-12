<script setup lang="ts">
import { BookOpen, Download } from 'lucide-vue-next'
import type { ScaleEvent } from '~/types/api'
import type { ChartSeriesSpec } from '~/components/WeightChart.client.vue'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '~/components/ui/accordion'
import { buttonVariants } from '~/components/ui/button'
import { Card, CardContent } from '~/components/ui/card'

const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)

const metaDescription = 'Návod na stavbu úlové váhy s Wi-Fi a bezplatné místo pro vaše data.'
const heroImageSrc = '/img/hero.webp'

useHead(() => ({
  title: siteName.value,
  meta: [
    { name: 'description', content: metaDescription },
    { property: 'og:title', content: siteName.value },
    { property: 'og:description', content: metaDescription },
    { property: 'og:image', content: '/img/og.png' },
  ],
}))

const features = [
  {
    title: 'Měří po 15 minutách',
    text: 'Hmotnost do 150 kg s rozlišením v desítkách gramů, k tomu napětí baterie.',
  },
  {
    title: 'Běží ze slunce',
    text: 'Solární panel 6 W a akumulátor ji udrží v provozu i přes zimu. Stačí dosah Wi-Fi 2,4 GHz.',
  },
  {
    title: 'Pozná zásah včelaře',
    text: 'Skok po přidání nástavku nebo medobraní odliší od práce včel, takže křivka snůšky zůstane čitelná.',
  },
  {
    title: 'Data jsou vaše',
    text: 'Kdykoli si je stáhnete jako tabulku CSV, třeba do Excelu. Účet i s daty můžete smazat.',
  },
]

const steps = [
  {
    num: 1,
    title: 'Postavte váhu',
    text: 'Podle návodu přestavíte běžnou plošinovou váhu. První zabere asi 3–4 hodiny, pájí se jen 4 spoje.',
    linkLabel: 'Návod k sestavení',
    href: '/navod/',
    external: true,
  },
  {
    num: 2,
    title: 'Nahrajte firmware',
    text: 'Z prohlížeče přes USB kabel, bez instalace programů. Na stejné stránce zadáte Wi-Fi a váhu zkalibrujete.',
    linkLabel: 'Nastavení váhy',
    href: '/flash/',
    external: true,
  },
  {
    num: 3,
    title: 'Sledujte úl',
    text: 'Po přihlášení vidíte graf hmotnosti, změnu za den a za týden a stav baterie. Graf můžete sdílet odkazem nebo vložit na web spolku.',
    linkLabel: 'Založit účet',
    href: '/registrace',
    external: false,
  },
]

const faqs = [
  {
    value: 'faq-1',
    q: 'Musím umět programovat?',
    a: 'Ne. Firmware se nahrává z prohlížeče Chrome nebo Edge na počítači a všechno se nastavuje ve formuláři.',
  },
  {
    value: 'faq-2',
    q: 'Co když u včelnice není Wi-Fi?',
    a: 'Váha potřebuje síť Wi-Fi v pásmu 2,4 GHz. Kde není, pomůže LTE router nebo telefon v režimu hotspotu se solárním napájením. Bez připojení si váha měření pamatuje a odešle je, až se síť vrátí.',
  },
  {
    value: 'faq-3',
    q: 'Kdo uvidí moje data?',
    a: 'Jen vy. Každou váhu můžete sami zveřejnit odkazem a sdílení zase kdykoli vypnout.',
  },
  {
    value: 'faq-4',
    q: 'Můžu si data posílat na vlastní server?',
    a: 'Ano. Server je otevřený stejně jako firmware a adresu serveru si ve váze nastavíte sami.',
  },
  {
    value: 'faq-5',
    q: 'Kolik to stojí?',
    a: 'Účet a ukládání dat jsou zdarma. Díly na váhu si kupujete sami, jejich seznam je v návodu.',
  },
]

// Deterministic 14-day nectar flow sample: ~38 kg start, daily daytime gain 0.5–1.5 kg,
// slight night loss, and a +11 kg super added on day 9.
function buildDemoData() {
  const days = 14
  const stepSec = 1800 // 30-minute intervals
  const totalSteps = days * 48
  const startUnix = Math.floor(Date.UTC(2026, 4, 1, 0, 0, 0) / 1000)

  const dailyGains = [0.7, 0.9, 1.2, 0.6, 1.4, 1.1, 0.8, 1.3, 1.0, 1.5, 1.2, 0.9, 0.7, 1.1]
  const superStepIndex = 8 * 48 + 21 // Day 9 at 10:30
  const superDelta = 11.0

  const ts: number[] = []
  const kg: number[] = []
  const netRaw: number[] = []

  let baseWeight = 38.0
  let superOffset = 0

  for (let i = 0; i <= totalSteps; i++) {
    const t = startUnix + i * stepSec
    const dayIdx = Math.min(days - 1, Math.floor(i / 48))
    const halfHour = i % 48
    const hour = halfHour / 2
    const dayGain = dailyGains[dayIdx] ?? 1.0

    if (i === superStepIndex) {
      superOffset = superDelta
    }

    // Foraging gain between 07:00 and 19:00, gentle moisture evaporation overnight.
    if (i > 0) {
      if (hour >= 7 && hour < 19) {
        const morningDip = hour >= 7 && hour < 9 ? -0.04 : 0
        const middayBoost = Math.sin(((hour - 7) / 12) * Math.PI)
        baseWeight += (dayGain / 15.2) * middayBoost + morningDip
      }
      else {
        baseWeight -= 0.012
      }
    }

    // Subtle deterministic measurement ripple (~20 g)
    const ripple = Math.sin(i * 0.7) * 0.02
    const rawVal = Number((baseWeight + superOffset + ripple).toFixed(2))
    const netVal = Number((baseWeight + superDelta + ripple).toFixed(2))

    ts.push(t)
    kg.push(rawVal)
    netRaw.push(netVal)
  }

  const events: ScaleEvent[] = [
    {
      ts: startUnix + superStepIndex * stepSec,
      delta: superDelta,
      kind: 'manipulace+',
      label: 'přidaný nástavek (+11 kg)',
    },
  ]

  const series: ChartSeriesSpec[] = [
    {
      label: 'Naměřená hmotnost',
      values: kg,
      color: '#7d4c00',
      width: 2,
      unit: 'kg',
      decimals: 2,
    },
    {
      label: 'bez zásahů včelaře',
      values: netRaw,
      color: '#2b2008',
      width: 2,
      dash: [6, 4],
      unit: 'kg',
      decimals: 2,
    },
  ]

  return { ts, series, events }
}

const demo = buildDemoData()
</script>

<template>
  <div class="mx-auto w-full max-w-5xl space-y-16 px-4 py-10 sm:px-6 md:py-14">
    <!-- 1. Hero -->
    <section class="grid items-center gap-8 md:grid-cols-12 md:gap-10">
      <div class="space-y-5 md:col-span-6">
        <h1 class="text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
          Váha pod úlem, kterou si postavíte sami
        </h1>
        <p class="text-base leading-relaxed text-foreground/90">
          Každých 15 minut změří hmotnost úlu a pošle ji přes Wi-Fi. Uvidíte snůšku, úbytek zásob i odebraný nástavek, aniž byste úl otevřeli. Návod, firmware i místo pro vaše data jsou zdarma.
        </p>
        <div class="flex flex-wrap gap-3 pt-1">
          <a
            href="/navod/"
            :class="buttonVariants({ variant: 'default', size: 'lg' })"
          >
            Otevřít návod
          </a>
          <NuxtLink
            to="/registrace"
            :class="buttonVariants({ variant: 'secondary', size: 'lg' })"
          >
            Založit účet
          </NuxtLink>
        </div>
      </div>

      <div class="md:col-span-6">
        <div class="overflow-hidden rounded-md border-2 border-foreground bg-secondary/40 aspect-[4/3]">
          <img
            :src="heroImageSrc"
            width="1200"
            height="900"
            alt="Úl stojící na nerezové váze se solárním panelem vedle"
            class="h-full w-full object-cover"
          >
        </div>
      </div>
    </section>

    <!-- 2. Co váha umí -->
    <section class="space-y-6">
      <h2 class="text-2xl font-bold tracking-tight">
        Co váha umí
      </h2>
      <div class="grid gap-4 sm:grid-cols-2">
        <Card v-for="item in features" :key="item.title">
          <CardContent class="space-y-1.5">
            <h3 class="text-lg font-bold text-foreground">
              {{ item.title }}
            </h3>
            <p class="text-base text-foreground/90">
              {{ item.text }}
            </p>
          </CardContent>
        </Card>
      </div>
    </section>

    <!-- 3. Jak na to -->
    <section class="space-y-6">
      <h2 class="text-2xl font-bold tracking-tight">
        Jak na to
      </h2>
      <ol class="grid gap-5 md:grid-cols-3">
        <li v-for="step in steps" :key="step.num" class="flex flex-col">
          <Card class="h-full">
            <CardContent class="flex h-full flex-col gap-3">
              <div class="flex items-center gap-3">
                <span class="hex-step h-11 w-10 text-lg" aria-hidden="true">{{ step.num }}</span>
                <h3 class="text-lg font-bold text-foreground">
                  {{ step.title }}
                </h3>
              </div>
              <p class="flex-1 text-base text-foreground/90">
                {{ step.text }}
              </p>
              <div class="pt-1">
                <a
                  v-if="step.external"
                  :href="step.href"
                  class="text-link inline-flex min-h-11 items-center font-bold"
                >
                  {{ step.linkLabel }}
                </a>
                <NuxtLink
                  v-else
                  :to="step.href"
                  class="text-link inline-flex min-h-11 items-center font-bold"
                >
                  {{ step.linkLabel }}
                </NuxtLink>
              </div>
            </CardContent>
          </Card>
        </li>
      </ol>
    </section>

    <!-- 4. Ukázka -->
    <section class="space-y-4">
      <h2 class="text-2xl font-bold tracking-tight">
        Ukázka
      </h2>
      <Card>
        <CardContent class="space-y-3">
          <ClientOnly>
            <WeightChart
              :timestamps="demo.ts"
              :series="demo.series"
              :events="demo.events"
              :height="300"
              aria-label="Ukázkový graf hmotnosti úlu za dva týdny snůšky"
            />
            <template #fallback>
              <div class="h-[300px] w-full rounded-md bg-secondary" />
            </template>
          </ClientOnly>
          <p class="text-sm text-muted-foreground">
            Ukázková data: dva týdny snůšky, devátý den přidaný nástavek.
          </p>
        </CardContent>
      </Card>
    </section>

    <!-- 5. Návod ke stažení -->
    <section class="space-y-4">
      <h2 class="text-2xl font-bold tracking-tight">
        Návod ke stažení
      </h2>
      <Card>
        <CardContent class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <p class="max-w-xl text-base text-foreground">
            Montážní návod má 13 kroků, seznam dílů, tabulky spojů a schéma zapojení.
          </p>
          <div class="flex flex-wrap gap-3">
            <a
              href="/navod/"
              :class="buttonVariants({ variant: 'default' })"
            >
              <BookOpen class="size-4" aria-hidden="true" />
              <span>Číst na webu</span>
            </a>
            <a
              href="/navod/navod-sestaveni-ulove-vahy.pdf"
              download
              :class="buttonVariants({ variant: 'secondary' })"
            >
              <Download class="size-4" aria-hidden="true" />
              <span>Stáhnout PDF</span>
            </a>
          </div>
        </CardContent>
      </Card>
    </section>

    <!-- 6. Časté otázky -->
    <section class="space-y-4">
      <h2 class="text-2xl font-bold tracking-tight">
        Časté otázky
      </h2>
      <Card>
        <CardContent>
          <Accordion type="single" collapsible class="w-full">
            <AccordionItem
              v-for="item in faqs"
              :key="item.value"
              :value="item.value"
              class="border-b border-border last:border-b-0"
            >
              <AccordionTrigger>{{ item.q }}</AccordionTrigger>
              <AccordionContent>{{ item.a }}</AccordionContent>
            </AccordionItem>
          </Accordion>
        </CardContent>
      </Card>
    </section>
  </div>
</template>

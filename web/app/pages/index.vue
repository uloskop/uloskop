<script setup lang="ts">
import { ArrowRight, BookOpen, Download, FileSpreadsheet, Share2, Cloud, Cpu, Hammer, ChartSpline, Server } from 'lucide-vue-next'
import type { ScaleEvent } from '~/types/api'
import type { ChartSeriesSpec } from '~/components/WeightChart.client.vue'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '~/components/ui/accordion'
import { Button } from '~/components/ui/button'
import { Skeleton } from '~/components/ui/skeleton'
import { Card, CardContent } from '~/components/ui/card'
import { hasAffiliate } from '~/data/parts'

const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)
const selfHostUrl = computed(() => config.public.repoUrl ? `${config.public.repoUrl}#spuštění-na-vlastním-serveru` : '')

const metaDescription = 'Návod na stavbu úlové váhy s Wi-Fi a bezplatné místo pro vaše data.'
const heroImageSrc = '/img/vcelnice.webp'

useHead(() => ({
  title: siteName.value,
  meta: [
    { name: 'description', content: metaDescription },
    { property: 'og:title', content: siteName.value },
    { property: 'og:description', content: metaDescription },
    { property: 'og:image', content: '/img/vcelnice-og.jpg' },
    { property: 'og:image:alt', content: 'Úloskop – solární váha pro váš úl' },
  ],
}))

const features = [
  { icon: 'weight', title: 'Váží až 150 kg', text: 'Každých 15 minut změří hmotnost úlu s rozlišením v desítkách gramů.' },
  { icon: 'sun', title: 'Energie ze slunce', text: 'Baterii dobíjí solární panel o výkonu 6 W.' },
  { icon: 'wifi', title: 'Přenos přes Wi-Fi', text: 'Stačí síť 2,4 GHz. Po výpadku váha odešle uložená měření.' },
  { icon: 'chart', title: 'Přehled o snůšce', text: 'V grafu rozlišíte práci včel od přidání nástavku nebo medobraní.' },
]

const steps = [
  {
    icon: Hammer,
    title: 'Postavte váhu',
    text: 'Běžnou plošinovou váhu přestavíte za 4 až 5 hodin. Budete potřebovat páječku a multimetr. V návodu najdete seznam dílů i schéma zapojení.',
    linkLabel: 'Návod k sestavení',
    href: '/navod/',
    external: true,
  },
  {
    icon: Cpu,
    title: 'Nahrajte firmware',
    text: 'Přihlaste se a připojte váhu k počítači kabelem USB. V prohlížeči Chrome nebo Edge nahrajete firmware, nastavíte Wi-Fi a váhu zkalibrujete. Do vašeho účtu se přidá sama.',
    linkLabel: 'Nastavení váhy',
    href: '/flash/',
    external: true,
  },
  {
    icon: ChartSpline,
    title: 'Sledujte úl',
    text: 'Založte si bezplatný účet a přidejte váhu. Na telefonu uvidíte aktuální hmotnost, změnu za den i týden a stav baterie.',
    linkLabel: 'Založit účet',
    href: '/registrace',
    external: false,
  },
]

const faqs = [
  {
    value: 'faq-0',
    q: 'Je váha už hotová a vyzkoušená?',
    a: 'Ještě ne, je v rané fázi vývoje. Zatím jsme ji zkoušeli krátce a jen uvnitř. Dlouhodobý provoz venku se solárním panelem a teploměry ještě ověřený není, proto počítejte s možnými chybami. Stavíte a používáte ji na vlastní odpovědnost. Za případné škody neodpovídáme v rozsahu, v jakém to zákon dovoluje.',
  },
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
    a: 'Ano. Server je otevřený stejně jako firmware. Spustíte ho na vlastním počítači nebo serveru podle návodu ve zdrojovém kódu a váhu pak nastavíte na jeho stránce Nastavení váhy. Náš server používat nemusíte.',
  },
  {
    value: 'faq-5',
    q: 'Kolik to stojí?',
    a: 'Účet a ukládání dat jsou zdarma. Díly na váhu si kupujete sami, jejich seznam s odkazy do obchodů je na stránce Díly.',
  },
  {
    value: 'faq-6',
    q: 'Proč je to zdarma?',
    a: 'Protože provoz stojí skoro nic. Jedna váha pošle za den jen pár desítek kilobajtů, takže se nám nevyplatí za ukládání dat účtovat.'
      + (hasAffiliate ? ' Projekt podpoříte i nákupem dílů přes odkazy označené Affiliate, ze kterých dostáváme provizi.' : ''),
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
      color: '#146347',
      width: 2,
      unit: 'kg',
      decimals: 2,
    },
    {
      label: 'bez zásahů včelaře',
      values: netRaw,
      color: '#ac4c12',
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
  <div class="bg-paper">
    <section class="meadow">
      <div class="shell">
        <div class="intro">
          <h1>
            Solární váha<br>pro <span class="relative whitespace-nowrap">váš úl<svg class="absolute inset-x-0 top-[92%] w-full" viewBox="0 0 225 16" aria-hidden="true">
              <path d="M1 12Q76 -6 201 5L224 10 169 9 182 12Q98 8 5 16Z" fill="#efa31a" />
            </svg></span>
          </h1>
          <p class="intro-copy">
            Postavte si vlastní úlovou váhu a sledujte snůšku i úbytek zásob z telefonu. Návod, firmware i ukládání dat jsou zdarma.
          </p>
          <div class="flex flex-wrap gap-3">
            <Button as-child size="lg" class="honey">
              <a href="/navod/stavebnice/">
                <BookOpen class="size-5" aria-hidden="true" />
                Otevřít návod
              </a>
            </Button>
            <Button as-child variant="outline" size="lg">
              <NuxtLink to="/registrace">
                Založit účet
                <ArrowRight class="size-5" aria-hidden="true" />
              </NuxtLink>
            </Button>
          </div>
        </div>
      </div>
      <img :src="heroImageSrc" alt="Dřevěný úl na plošinové váze se solárním panelem na rozkvetlé louce"
        width="1983" height="793" fetchpriority="high">
    </section>

    <section id="funkce" class="shell py-10 lg:py-13">
      <h2 class="sr-only">Jak váha funguje</h2>
      <ul class="grid gap-y-8 sm:grid-cols-2 lg:grid-cols-4">
        <li v-for="feature in features" :key="feature.icon"
          class="flex gap-4 sm:flex-col sm:items-center sm:px-6 sm:text-center sm:even:border-l lg:not-first:border-l">
          <FeatureIcon class="w-13 shrink-0 self-start sm:self-center" :name="feature.icon" />
          <div>
            <h3 class="mb-2">{{ feature.title }}</h3>
            <p class="text-[1.0625rem] leading-snug text-muted-foreground">{{ feature.text }}</p>
          </div>
        </li>
      </ul>
    </section>

    <section class="bg-secondary/75 py-14 md:py-20">
      <div class="shell">
        <h2 class="mb-4">Od součástek k prvnímu měření</h2>
        <p class="mb-8 max-w-prose"><strong>Váha je v rané fázi vývoje.</strong> Než začnete stavět, přečtěte si, <a href="#otazky" class="font-bold underline underline-offset-4">co zatím není ověřené</a>.</p>
        <ol class="grid gap-5 md:grid-cols-3">
          <li v-for="(step, i) in steps" :key="step.href">
            <Card class="h-full py-7">
              <CardContent class="flex grow flex-col px-6 lg:px-8">
                <div class="mb-6 flex items-center justify-between text-primary">
                  <component :is="step.icon" class="size-9" :stroke-width="1.7" aria-hidden="true" />
                  <span class="text-base font-bold">Krok {{ i + 1 }}</span>
                </div>
                <h3>{{ step.title }}</h3>
                <p class="mt-3 mb-5 grow text-muted-foreground">{{ step.text }}</p>
                <div class="flex flex-wrap items-center gap-x-5">
                  <NuxtLink :to="step.href" :external="step.external" class="text-link">
                    {{ step.linkLabel }} <ArrowRight class="size-5" aria-hidden="true" />
                  </NuxtLink>
                  <NuxtLink v-if="i === 0" to="/dily" class="text-link">Koupit díly</NuxtLink>
                  <a v-if="i === 0" class="text-link" href="/navod/stavebnice/ulova-vaha-v-obrazcich.pdf" download aria-label="Stáhnout návod v PDF">
                    <Download class="size-4" aria-hidden="true" /> PDF
                  </a>
                </div>
              </CardContent>
            </Card>
          </li>
        </ol>
      </div>
    </section>

    <section id="ukazka" class="shell grid items-center gap-8 py-14 md:py-20 lg:grid-cols-[1fr_2fr] lg:gap-14">
      <div>
        <h2 class="mb-4">Dva týdny snůšky</h2>
        <p>Devátý den přidal včelař nástavek. Váha rázem ukázala o 11 kg víc. Přerušovaná čára ukazuje, jak se hmotnost měnila bez tohoto zásahu.</p>
      </div>
      <Card>
        <CardContent class="px-3 sm:px-6">
          <h3 class="mb-3">Hmotnost úlu</h3>
          <ClientOnly>
            <WeightChart
              :timestamps="demo.ts"
              :series="demo.series"
              :events="demo.events"
              :height="300"
              aria-label="Ukázkový graf hmotnosti úlu za dva týdny snůšky"
            />
            <template #fallback>
              <Skeleton class="h-[300px] w-full" />
            </template>
          </ClientOnly>
        </CardContent>
      </Card>
    </section>

    <section class="bg-primary py-14 text-primary-foreground md:py-18">
      <div class="shell grid items-start gap-8 lg:grid-cols-2">
        <div>
          <h2 class="mb-6">Vaše data máte v rukou</h2>
          <div class="flex flex-wrap gap-3">
            <Button as-child class="honey" size="lg">
              <NuxtLink to="/registrace">Založit účet zdarma <ArrowRight class="size-5" aria-hidden="true" /></NuxtLink>
            </Button>
            <Button v-if="selfHostUrl" as-child variant="outline" size="lg" class="border-primary-foreground/60 bg-transparent text-primary-foreground hover:bg-primary-foreground/10 hover:text-primary-foreground">
              <a :href="selfHostUrl" target="_blank" rel="noopener">Spustit na vlastním serveru</a>
            </Button>
          </div>
        </div>
        <ul class="grid gap-5 [&_li]:flex [&_li]:gap-4 [&_svg]:mt-1 [&_svg]:shrink-0 [&_svg]:text-honey">
          <li><Cloud aria-hidden="true" />Měření ukládáme na našem serveru zdarma. Uvidíte je jen vy, dokud sami nezapnete sdílení.</li>
          <li><FileSpreadsheet aria-hidden="true" />Data si kdykoli stáhnete v souboru CSV pro Excel nebo LibreOffice. Účet i s daty můžete smazat.</li>
          <li><Share2 aria-hidden="true" />Graf můžete poslat ostatním včelařům odkazem nebo ho vložit na web svého spolku.</li>
          <li><Server aria-hidden="true" />Náš server je jen nabídka. Celý systém je otevřený, takže si ho můžete spustit u sebe a data posílat tam.</li>
        </ul>
      </div>
    </section>

    <section id="otazky" class="shell grid items-start gap-6 py-14 md:py-20 lg:grid-cols-[1fr_2fr]">
      <h2>Časté otázky</h2>
      <Accordion type="single" collapsible>
        <AccordionItem v-for="item in faqs" :key="item.value" :value="item.value" class="first:border-t last:border-b">
          <AccordionTrigger class="py-5 text-xl">{{ item.q }}</AccordionTrigger>
          <AccordionContent class="max-w-prose text-lg">{{ item.a }}</AccordionContent>
        </AccordionItem>
      </Accordion>
    </section>
  </div>
</template>

<style scoped>
.meadow {
  position: relative;
  isolation: isolate;
  background: #ffefd2;
}
.meadow img {
  position: absolute;
  inset: 0;
  z-index: -1;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 54% bottom;
}
.intro {
  display: grid;
  justify-items: start;
  gap: clamp(1rem, 1.55vw, 1.6rem);
  width: 46%;
  min-height: min(43vw, 46rem);
  align-content: center;
  padding-block: 3.2vw 10vw;
}
.intro h1 {
  font-size: clamp(3.4rem, 5.85vw, 5.7rem);
  line-height: .96;
  letter-spacing: -.041em;
}
.intro-copy {
  max-width: 24em;
  font-size: clamp(1.125rem, 1.5vw, 1.375rem);
  line-height: 1.45;
  margin-top: .35rem;
}
.intro a[data-variant="outline"]:not(:hover) { background: #fff7e7; }
.intro a { font-size: 1.125rem; min-height: 3.375rem; }
@media (min-width: 107rem) {
  .intro { min-height: 40vw; padding-block: 4rem 12vw; }
}
@media (max-width: 64rem) {
  .intro a { padding-inline: .85rem; font-size: 1rem; }
}
@media (max-width: 54rem) {
  .intro {
    width: 100%;
    padding-block: 2.25rem 1rem;
    min-height: auto;
  }
  .intro h1 { font-size: clamp(3.2rem, 10vw, 4.25rem); }
  .intro-copy { max-width: 32rem; }
  .meadow img {
    position: relative;
    height: min(72vw, 24rem);
    object-position: right bottom;
    mask-image: linear-gradient(transparent, black 12%);
  }
}
@media (max-width: 25rem) {
  .intro a { padding-inline: .65rem; min-height: 3rem; }
}
</style>

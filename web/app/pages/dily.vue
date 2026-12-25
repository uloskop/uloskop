<script setup lang="ts">
import { Copy } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { cheapTools, hasAffiliate, localParts, parts, pricesChecked, priceText, proTools, setPrice, sharedTools } from '~/data/parts'

const { en, t, lp } = useLang()
const config = useRuntimeConfig()
const description = t('Seznam dílů na jednu solární úlovou váhu s odkazy do obchodů.', 'Parts for one solar beehive scale, with links to shops.')

useHead({
  title: `${t('Díly na váhu', 'Parts for the scale')} – ${config.public.siteName}`,
  meta: [{ name: 'description', content: description }],
})

// The prompt is pasted elsewhere, so our Amazon and Allegro tracking codes stay out of it.
const plainUrl = (url: string) => url.replace(/\?tag=.*|&utm_.*/, '')
const line = (p: typeof parts[number]) => `- ${p.qty}${t(' ks', '×')}: ${p.name} (${p.use})${(p.links ?? []).map(l => `\n  ${l.shop}${l.label ? `, ${l.label}` : ''}${l.price ? `, ${priceText(l, en)}` : ''}: ${plainUrl(l.url)}${l.affiliate && plainUrl(l.url) === l.url ? ' (affiliate odkaz)' : ''}`).join('')}`
const partLines = localParts(parts, en).map(line).join('\n')
const toolLines = [[t('Co nářadí musí umět, s příkladem', 'What the tools must do, with an example'), cheapTools], [t('Výběr autora, zatím nevyzkoušený', 'The author’s pick, not tested yet'), proTools], [t('K tomu vždy', 'Always needed'), sharedTools]]
  .map(([name, list]) => `${name}:\n${localParts(list as typeof parts, en).map(line).join('\n')}`).join('\n')
const prompt = t(`Stavím solární úlovou váhu podle návodu https://uloskop.cz/navod/ a potřebuji nakoupit díly s doručením do Česka.

Díly na jednu váhu:
${partLines}

Nářadí (zeptej se mě, co už mám, a ověř, že to požadavky splňuje):
${toolLines}

Udělej pro mě prosím toto:
1. Otevři odkazy a ověř cenu a dostupnost.
2. Co chybí nebo nemá odkaz, najdi jinde a dej mi přímý odkaz a obrázek nebo stránku s obrázkem. Náhrada musí mít stejné napětí, rozměry, typ konektoru a počet pinů. Pokud si nejsi jistý, napiš to.
3. Sestav nákupní seznam podle obchodů s cenami, poštovným a součtem.
Nic neobjednávej, nákup dokončím sám.`, `I am building a solar beehive scale from the manual at https://uloskop.cz/en/manual/ and need to buy the parts. Ask me first which country they should be delivered to.

Parts for one scale:
${partLines}

Tools (ask me what I already have and check that it meets the requirements):
${toolLines}

Please do this for me:
1. Open the links and check the price, availability and delivery to my country.
2. If something is unavailable or has no link, find it elsewhere and give me a direct link and a picture or a page with a picture. A substitute must have the same voltage, dimensions, connector type and number of pins. If you are not sure, say so.
3. Make a shopping list by shop with prices, postage and a total.
Do not order anything. I will complete the purchase myself.`)

const checked = t(pricesChecked.split('-').reverse().map(Number).join('. '), new Date(pricesChecked).toLocaleDateString('en-US', { dateStyle: 'long', timeZone: 'UTC' }))

async function copyPrompt() {
  try {
    await navigator.clipboard.writeText(prompt)
    toast.success(t('Zadání je zkopírované.', 'Prompt copied.'))
  }
  catch { toast.error(t('Kopírování nefunguje. Označte text zadání a zkopírujte ho ručně.', 'Copying does not work. Select the prompt text and copy it by hand.')) }
}
</script>

<template>
  <div class="shell max-w-4xl space-y-7 py-12 md:py-18">
    <header class="space-y-4">
      <h1>{{ t('Díly na váhu', 'Parts for the scale') }}</h1>
      <p class="max-w-prose text-lg">
        {{ t('Co koupit na jednu váhu a kde to seženete. Šrouby a spotřební materiál najdete v', 'What to buy for one scale, and where. Screws and consumables are listed in the') }}&nbsp;<a :href="lp('/navod/')" class="font-bold underline underline-offset-4">{{ t('návodu', 'manual') }}</a>.
      </p>
      <p v-if="hasAffiliate(en)" id="affiliate" class="notice">
        <strong>{{ t('Reklama:', 'Advertising:') }}</strong> {{ t('odkazy označené „Affiliate“ jsou partnerské. Když přes ně nakoupíte, obchod nám zaplatí provizi a tím projekt podpoří. Vás to nestojí nic navíc.', 'when you buy through links marked “Affiliate”, the shop pays us a commission, which supports the project. It costs you nothing extra.') }}
        {{ t('Jako partner Amazonu získávám provizi z kvalifikovaných nákupů. Odkaz na Allegro je partnerský odkaz programu Allegro Share: pokud přes něj nakoupíte, mohu získat body a slevové kupóny.', 'As an Amazon partner I earn from qualifying purchases.') }}
      </p>
      <p v-else class="text-base text-muted-foreground">{{ t('Některé odkazy mohou být partnerské (affiliate). Každý, ze kterého máme provizi, u tlačítka označíme.', 'Some links may be affiliate links. We label every link that pays us a commission.') }}</p>
      <p class="text-base text-muted-foreground">
        <template v-if="en">
          Shops with a price are listed from the cheapest. Commission never changes the order. Prices exclude postage; we last checked them on {{ checked }}. LaskaKit is a Czech shop with an English site that <a href="https://www.laskakit.cz/en/shipping-and-payment/" class="font-bold underline underline-offset-4">ships to most EU countries</a>, but not to the UK or the US at the moment. It has most of the parts, so one larger order may save you postage.
        </template>
        <template v-else>
          Obchody s uvedenou cenou řadíme od nejlevnějšího. Provize pořadí neovlivňuje. Ceny jsou s&nbsp;DPH a bez poštovného, naposledy jsme je kontrolovali {{ checked }}. Většinu dílů má LaskaKit, takže kvůli poštovnému může vyjít levněji jedna větší objednávka.
        </template>
      </p>
      <p class="text-base text-muted-foreground">
        {{ t('AliExpress otevře výsledky hledání. Prodejce vybírejte podle hodnocení a počtu prodejů, zkontrolujte počet pinů a počítejte s delším dodáním a dovozním poplatkem.', 'AliExpress links open search results. Choose sellers by rating and number of sales, check the number of pins, and allow for longer delivery and import fees.') }}
      </p>
      <p class="notice">
        <strong>{{ t('Váha je v rané fázi vývoje.', 'The scale is in early development.') }}</strong> {{ t('Zatím jsme ji zkoušeli krátce a jen uvnitř. Dlouhodobý provoz venku se solárním panelem a teploměry ještě ověřený není, proto počítejte s možnými chybami. Stavíte a používáte ji na vlastní odpovědnost. Za případné škody neodpovídáme v rozsahu, v jakém to zákon dovoluje.', 'So far we have tested it only briefly and only indoors. Long-term use outdoors with the solar panel and thermometers is not proven yet, so expect possible faults. You build and use it at your own risk. To the extent the law allows, we are not liable for any damage.') }}
      </p>
    </header>

    <section class="space-y-4">
      <h2>{{ t('Díly', 'Parts') }}</h2>
      <PartList :items="parts" />
    </section>
    <section class="space-y-4">
      <h2>{{ t('Nářadí, bez kterého to nepůjde', 'Tools you cannot do without') }}</h2>
      <p class="max-w-prose">{{ t('Možná už máte všechno doma. Porovnejte svoje nářadí s požadavky, na značce nezáleží. Konkrétní výrobky jsou jen příklady, se stavbou váhy jsme je nevyzkoušeli a výběr je na vás.', 'You may already have everything at home. Compare your tools with the requirements; the brand does not matter. The products are only examples. We have not tested them on a scale build, and the choice is yours.') }}</p>
      <h3 class="pt-3 text-xl">{{ t(`Co musí nářadí umět (příklady za asi ${setPrice(cheapTools).toLocaleString('cs-CZ')} Kč)`, 'What the tools must do') }}</h3>
      <PartList :items="cheapTools" heading="h4" />
      <h3 class="pt-3 text-xl">{{ t('Co si chci pořídit já', 'What I plan to buy myself') }}</h3>
      <p class="max-w-prose">{{ t(`Na jednu váhu to potřeba není. Vybírám podle parametrů a sestavu ještě vyzkoušenou nemám. Vyjde asi na ${setPrice(proTools).toLocaleString('cs-CZ')} Kč. Dobrá páječka a multimetr vydrží roky a využijete je i jinde.`, 'You do not need this for one scale. I am choosing by specifications and have not tested the set yet. A good soldering iron and multimeter last for years and are useful for other jobs too.') }}</p>
      <PartList :items="proTools" heading="h4" />
      <h3 class="pt-3 text-xl">{{ t('K tomu vždy', 'Always needed') }}</h3>
      <PartList :items="sharedTools" heading="h4" />
      <p class="text-base text-muted-foreground">{{ t('Drobné nářadí, jako štípačky a šroubováky, je vypsané v', 'Small tools such as side cutters and screwdrivers are listed in the') }}&nbsp;<a :href="lp('/navod/')" class="font-bold underline underline-offset-4">{{ t('návodu', 'manual') }}</a>.</p>
    </section>
    <section class="space-y-4">
      <h2>{{ t('Nechte si nákup připravit od Claude', 'Let Claude prepare your shopping') }}</h2>
      <p class="max-w-prose">{{ t('Zkopírujte zadání a vložte ho do Claude nebo jiného AI asistenta s přístupem na web. Ověří dostupnost, najde náhrady a sestaví nákupní seznam.', 'Copy the prompt into Claude or another AI assistant with web access. It checks availability, finds substitutes and makes a shopping list.') }}</p>
      <Button type="button" @click="copyPrompt"><Copy class="size-4" aria-hidden="true" /> {{ t('Zkopírovat zadání', 'Copy the prompt') }}</Button>
      <details>
        <summary class="cursor-pointer font-bold">{{ t('Zobrazit text zadání', 'Show the prompt') }}</summary>
        <pre class="mt-3 max-h-96 overflow-auto rounded-lg border bg-card p-4 text-sm whitespace-pre-wrap break-words">{{ prompt }}</pre>
      </details>
    </section>
    <p class="text-base text-muted-foreground">
      {{ t('Obrázky jsou ilustrační, fotky vytvořila AI. Před nákupem porovnejte typ a rozměry s názvem v seznamu, obchody nabídku mění.', 'The pictures are illustrations and the photos were made with AI. Before you buy, compare the type and dimensions with the name in the list, because shops change what they sell.') }}
    </p>
  </div>
</template>

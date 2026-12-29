<script setup lang="ts">
import { Copy } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { cheapTools, localParts, parts, pricesChecked, priceText, promptUrl, proTools, sharedTools } from '~/data/parts'

const { en, t, lp } = useLang()
const config = useRuntimeConfig()
const description = t('Seznam dílů na jednu solární úlovou váhu s odkazy do obchodů.', 'Parts for one solar beehive scale, with links to shops.')

useHead({
  title: `${t('Díly na váhu', 'Parts for the scale')} – ${config.public.siteName}`,
  meta: [{ name: 'description', content: description }],
})

const line = (p: typeof parts[number]) => `- ${p.qty}${t(' ks', '×')}: ${p.name} (${p.use})${(p.links ?? []).map(l => `\n  ${l.shop}${l.label ? `, ${l.label}` : ''}${l.price ? `, ${priceText(l, en)}` : ''}: ${promptUrl(l, en)}`).join('')}`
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
4. Kde je uvedený affiliate odkaz, ověřuj cenu na běžné adrese. Pokud ten obchod vyjde pro mě nejlépe, dej do seznamu affiliate odkaz a označ ho: autor návodu z něj má provizi a mě to nestojí nic navíc. Výběr obchodu podle provize neměň.
Nic neobjednávej, nákup dokončím sám.`, `I am building a solar beehive scale from the manual at https://uloskop.cz/en/manual/ and need to buy the parts. Ask me first which country they should be delivered to.

Parts for one scale:
${partLines}

Tools (ask me what I already have and check that it meets the requirements):
${toolLines}

Please do this for me:
1. Open the links and check the price, availability and delivery to my country.
2. If something is unavailable or has no link, find it elsewhere and give me a direct link and a picture or a page with a picture. A substitute must have the same voltage, dimensions, connector type and number of pins. If you are not sure, say so.
3. Make a shopping list by shop with prices, postage and a total.
4. Where an affiliate link is given, check the price at the plain address. If that shop is the best choice for me, put the affiliate link in the list and label it: the author of the manual earns a commission and it costs me nothing extra. Do not let the commission change which shop you choose.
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
        {{ t(`Všechno na jednu váhu. U každého dílu je nejlevnější obchod, který jsme našli. Ceny jsou bez poštovného, zkontrolované ${checked}.`, `Everything for one scale, each part from the cheapest shop we found. Prices exclude postage and were checked on ${checked}.`) }}
        <template v-if="en">LaskaKit <a href="https://www.laskakit.cz/en/shipping-and-payment/" class="font-bold underline underline-offset-4">ships to most EU countries</a>, but not to the UK or the US.</template>
      </p>
      <p id="affiliate" class="max-w-prose text-base text-muted-foreground">
        {{ t('Některé odkazy mohou být affiliate: když přes ně nakoupíte, dostaneme provizi a vás to nestojí nic navíc. Jako partner Amazonu získávám provizi z kvalifikovaných nákupů.', 'Some links may be affiliate links: if you buy through them, we earn a commission at no extra cost to you. As an Amazon Associate I earn from qualifying purchases.') }}
      </p>
      <p class="notice">
        <strong>{{ t('Váha je v rané fázi vývoje.', 'The scale is in early development.') }}</strong> {{ t('Dlouhodobě venku ještě vyzkoušená není. Stavíte ji na vlastní odpovědnost a za škody neodpovídáme v rozsahu, v jakém to zákon dovoluje.', 'It has not been tested outdoors long-term. You build it at your own risk and, to the extent the law allows, we are not liable for any damage.') }}
      </p>
    </header>

    <section class="space-y-4">
      <h2>{{ t('Díly', 'Parts') }}</h2>
      <PartList :items="parts" />
    </section>
    <section class="space-y-4">
      <h2>{{ t('Nářadí', 'Tools') }}</h2>
      <p class="max-w-prose">{{ t('Možná už ho máte doma, na značce nezáleží. Drobné nářadí, šrouby a spotřební materiál jsou v', 'You may already have it at home; the brand does not matter. Small tools, screws and consumables are in the') }}&nbsp;<a :href="lp('/navod/')" class="font-bold underline underline-offset-4">{{ t('návodu', 'manual') }}</a>.</p>
      <PartList :items="[...cheapTools, ...sharedTools]" />
      <h3 class="pt-3 text-xl">{{ t('Lepší nářadí, které si chci koupit já', 'Better tools I plan to buy myself') }}</h3>
      <p class="max-w-prose">{{ t('Na jednu váhu ho nepotřebujete a zatím ho nemám vyzkoušené.', 'You do not need them for one scale, and I have not tested them yet.') }}</p>
      <PartList :items="proTools" heading="h4" />
    </section>
    <section class="space-y-4">
      <h2>{{ t('Nechte si nákup připravit od Claude', 'Let Claude prepare your shopping') }}</h2>
      <p class="max-w-prose">{{ t('Vložte zadání do Claude nebo jiného AI asistenta. Ověří dostupnost, najde náhrady a sestaví nákupní seznam.', 'Paste the prompt into Claude or another AI assistant. It checks availability, finds substitutes and makes a shopping list.') }}</p>
      <Button type="button" @click="copyPrompt"><Copy class="size-4" aria-hidden="true" /> {{ t('Zkopírovat zadání', 'Copy the prompt') }}</Button>
      <details>
        <summary class="cursor-pointer font-bold">{{ t('Zobrazit text zadání', 'Show the prompt') }}</summary>
        <pre class="mt-3 max-h-96 overflow-auto rounded-lg border bg-card p-4 text-sm whitespace-pre-wrap break-words">{{ prompt }}</pre>
      </details>
    </section>
    <p class="text-base text-muted-foreground">
      {{ t('Obrázky jsou ilustrační, fotky vytvořila AI. Před nákupem zkontrolujte typ a rozměry.', 'Pictures are illustrative and the photos were made with AI. Check the type and dimensions before you buy.') }}
    </p>
  </div>
</template>

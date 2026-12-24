<script setup lang="ts">
import { Copy } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { hasAffiliate, parts, pricesChecked, priceText, tools } from '~/data/parts'

const config = useRuntimeConfig()
const description = 'Seznam dílů na jednu solární úlovou váhu s odkazy do obchodů.'

useHead({
  title: `Díly na váhu – ${config.public.siteName}`,
  meta: [{ name: 'description', content: description }],
})

const line = (p: typeof parts[number]) => `- ${p.qty} ks: ${p.name} (${p.use})${(p.links ?? []).map(l => `\n  ${l.shop}${l.label ? `, ${l.label}` : ''}${l.price ? `, ${priceText(l)}` : ''}: ${l.url}${l.affiliate ? ' (affiliate odkaz)' : ''}`).join('')}`
const prompt = `Stavím solární úlovou váhu podle návodu https://uloskop.cz/navod/ a potřebuji nakoupit díly s doručením do Česka.

Díly na jednu váhu:
${parts.map(line).join('\n')}

Nářadí (zeptej se mě, co už mám):
${tools.map(line).join('\n')}

Udělej pro mě prosím toto:
1. Otevři odkazy a ověř cenu a dostupnost.
2. Co chybí nebo nemá odkaz, najdi jinde a dej mi přímý odkaz a obrázek nebo stránku s obrázkem. Náhrada musí mít stejné napětí, rozměry, typ konektoru a počet pinů. Pokud si nejsi jistý, napiš to.
3. Sestav nákupní seznam podle obchodů s cenami, poštovným a součtem.
Nic neobjednávej, nákup dokončím sám.`

const checked = pricesChecked.split('-').reverse().map(Number).join('. ')

async function copyPrompt() {
  try {
    await navigator.clipboard.writeText(prompt)
    toast.success('Zadání je zkopírované.')
  }
  catch { toast.error('Kopírování nefunguje. Označte text zadání a zkopírujte ho ručně.') }
}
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
      <p v-else class="text-base text-muted-foreground">Některé odkazy mohou být partnerské (affiliate). Každý, ze kterého máme provizi, u tlačítka označíme.</p>
      <p class="text-base text-muted-foreground">
        Obchody s uvedenou cenou řadíme od nejlevnějšího. Provize pořadí neovlivňuje. Ceny jsou s&nbsp;DPH a bez poštovného, naposledy jsme je kontrolovali {{ checked }}. Většinu dílů má LaskaKit, takže kvůli poštovnému může vyjít levněji jedna větší objednávka.
      </p>
      <p class="text-base text-muted-foreground">
        AliExpress otevře výsledky hledání. Prodejce vybírejte podle hodnocení a počtu prodejů, zkontrolujte počet pinů a počítejte s&nbsp;delším dodáním a dovozním poplatkem.
      </p>
      <p class="notice">
        <strong>Váha je v rané fázi vývoje.</strong> Zatím jsme ji zkoušeli krátce a jen uvnitř. Dlouhodobý provoz venku se solárním panelem a teploměry ještě ověřený není, proto počítejte s možnými chybami. Stavíte a používáte ji na vlastní odpovědnost. Za případné škody neodpovídáme v rozsahu, v jakém to zákon dovoluje.
      </p>
    </header>

    <section class="space-y-4">
      <h2>Díly</h2>
      <PartList :items="parts" />
    </section>
    <section class="space-y-4">
      <h2>Nářadí, bez kterého to nepůjde</h2>
      <PartList :items="tools" />
      <p class="text-base text-muted-foreground">Drobné nářadí, jako štípačky a šroubováky, je vypsané v&nbsp;<a href="/navod/" class="font-bold underline underline-offset-4">návodu</a>.</p>
    </section>
    <section class="space-y-4">
      <h2>Nechte si nákup připravit od Claude</h2>
      <p class="max-w-prose">Zkopírujte zadání a vložte ho do Claude nebo jiného AI asistenta s&nbsp;přístupem na web. Ověří dostupnost, najde náhrady a sestaví nákupní seznam.</p>
      <Button type="button" @click="copyPrompt"><Copy class="size-4" aria-hidden="true" /> Zkopírovat zadání</Button>
      <details>
        <summary class="cursor-pointer font-bold">Zobrazit text zadání</summary>
        <pre class="mt-3 max-h-96 overflow-auto rounded-lg border bg-card p-4 text-sm whitespace-pre-wrap break-words">{{ prompt }}</pre>
      </details>
    </section>
    <p class="text-base text-muted-foreground">
      Obrázky jsou ilustrační kresby. Před nákupem porovnejte typ a rozměry s&nbsp;názvem v&nbsp;seznamu, obchody nabídku mění.
    </p>
  </div>
</template>

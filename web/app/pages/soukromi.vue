<script setup lang="ts">
const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)
const operatorName = config.public.operatorName
const operatorEmail = config.public.operatorEmail

useHead(() => ({
  title: `Ochrana údajů – ${siteName.value}`,
}))
</script>

<template>
  <div class="shell max-w-3xl space-y-8 py-12 md:py-18">
    <h1>
      Ochrana osobních údajů
    </h1>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">
        Provozovatel služby
      </h2>
      <p v-if="operatorName">
        Službu provozuje {{ operatorName }}<template v-if="operatorEmail">, kontakt:
          <a :href="`mailto:${operatorEmail}`" class="font-bold underline underline-offset-4">{{ operatorEmail }}</a></template>.
      </p>
      <!-- set OPERATOR_NAME / OPERATOR_EMAIL at build time (GDPR: the controller must be named) -->
      <p v-else class="notice">
        Provozovatel tohoto serveru zatím nevyplnil své jméno a kontakt.
      </p>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">
        Jaké údaje ukládáme
      </h2>
      <p>
        Pro provoz služby {{ siteName }} ukládáme pouze údaje nezbytné k jejímu fungování:
      </p>
      <ul class="list-disc space-y-2 pl-6 marker:text-primary">
        <li>vaši e-mailovou adresu (pro přihlášení, ověření účtu a obnovu hesla),</li>
        <li>kryptografický otisk (hash) vašeho hesla — samotné heslo neukládáme,</li>
        <li>pokud se přihlašujete přes Google, trvalý identifikátor vašeho účtu Google; jméno, fotku ani heslo od Googlu nedostáváme,</li>
        <li>naměřená data z vašich vah (hmotnost, případně teplota a napětí baterie),</li>
        <li>technické údaje ze zařízení: MAC adresu váhy, verzi firmwaru a sílu signálu Wi-Fi,</li>
        <li>názvy vašich stanovišť a jejich zeměpisné souřadnice, pokud je zadáte,</li>
        <li>historii polohy vah: kdy a na kterých souřadnicích váha stála, aby starší měření šlo přiřadit ke správnému místu a počasí. Smaže se spolu s váhou nebo účtem, ne se stanovištěm.</li>
      </ul>
      <p>
        Souřadnice stanovišť vidíte jen vy po přihlášení, historie polohy se na webu nezobrazuje. Ve sdíleném grafu ani v grafu vloženém na jiný web se nikdy nezobrazují, nejvýše název stanoviště.
      </p>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">
        K čemu údaje používáme
      </h2>
      <p>
        Všechny údaje slouží výhradně k provozu této služby — tedy k ukládání a zobrazování měření vašich úlových vah a správě vašeho účtu. Na webu nejsou reklamní bannery ani analytické nebo sledovací nástroje třetích stran.
      </p>
      <p>
        Na stránce <NuxtLink to="/dily" class="font-bold underline underline-offset-4">Díly</NuxtLink> odkazujeme do obchodů. Partnerské (affiliate) odkazy jsou tam vždy označené. Po kliknutí na ně může obchod nebo jeho partnerská síť uložit do prohlížeče cookie, podle které pozná, že jste přišli od nás. Údaje z vašeho účtu jim nepředáváme.
      </p>
      <p>
        Transakční e-maily (ověření registrace a obnova zapomenutého hesla) odesíláme prostřednictvím služby Resend.
      </p>
      <p>
        Počasí u stanovišť bereme z otevřených dat Českého hydrometeorologického ústavu. Náš server si stahuje měření stanic a nejbližší z nich vybírá sám, poloha vašeho stanoviště se nikam neposílá.
      </p>
      <p>
        Mapa stanovišť načítá mapové podklady ze serverů projektu OpenStreetMap. Při zobrazení mapy proto OpenStreetMap uvidí IP adresu vašeho zařízení a které části mapy se načítají, ne však vaše údaje z této služby. Poloha z telefonu se zjišťuje jen po stisknutí tlačítka „Použít moji polohu“ a s vaším svolením v prohlížeči.
      </p>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">
        Stažení dat a smazání účtu
      </h2>
      <p>
        Naměřená data jednotlivých vah si můžete kdykoli stáhnout jako tabulku CSV v detailu váhy. Celý účet včetně všech vah a jejich naměřených dat můžete kdykoli nenávratně smazat na stránce
        <NuxtLink to="/app/ucet" class="text-link">Můj účet</NuxtLink>.
      </p>
    </section>
  </div>
</template>

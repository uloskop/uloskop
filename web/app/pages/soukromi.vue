<script setup lang="ts">
const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)

useHead(() => ({
  title: `Ochrana údajů – ${siteName.value}`,
}))
</script>

<template>
  <div class="shell max-w-3xl space-y-8 py-12 md:py-18">
    <p class="eyebrow mb-3">{{ siteName }}</p>
    <h1>
      Ochrana osobních údajů
    </h1>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">
        Provozovatel služby
      </h2>
      <p class="notice">
        TODO(provozovatel): doplnit jméno / název provozovatele a kontaktní e-mail.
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
        <li>naměřená data z vašich vah (hmotnost, případně teplota a napětí baterie),</li>
        <li>technické údaje ze zařízení: MAC adresu váhy, verzi firmwaru a sílu signálu Wi-Fi.</li>
      </ul>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">
        K čemu údaje používáme
      </h2>
      <p>
        Všechny údaje slouží výhradně k provozu této služby — tedy k ukládání a zobrazování měření vašich úlových vah a správě vašeho účtu. Na webu nejsou žádné reklamy ani analytické nebo sledovací nástroje třetích stran.
      </p>
      <p>
        Transakční e-maily (ověření registrace a obnova zapomenutého hesla) odesíláme prostřednictvím služby Resend.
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

<script setup lang="ts">
const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)

useHead(() => ({
  title: `Ochrana údajů – ${siteName.value}`,
}))
</script>

<template>
  <div class="mx-auto w-full max-w-3xl space-y-6 px-4 py-10 sm:px-6">
    <h1 class="text-3xl font-bold tracking-tight">
      Ochrana osobních údajů
    </h1>

    <section class="space-y-3">
      <h2 class="text-xl font-bold">
        Provozovatel služby
      </h2>
      <p class="rounded-md border-2 border-border bg-secondary/50 p-4 text-base">
        TODO(provozovatel): doplnit jméno / název provozovatele a kontaktní e-mail.
      </p>
    </section>

    <section class="space-y-3">
      <h2 class="text-xl font-bold">
        Jaké údaje ukládáme
      </h2>
      <p>
        Pro provoz služby {{ siteName }} ukládáme pouze údaje nezbytné k jejímu fungování:
      </p>
      <ul class="list-disc space-y-1.5 pl-6">
        <li>vaši e-mailovou adresu (pro přihlášení, ověření účtu a obnovu hesla),</li>
        <li>kryptografický otisk (hash) vašeho hesla — samotné heslo neukládáme,</li>
        <li>naměřená data z vašich vah (hmotnost, případně teplota a napětí baterie),</li>
        <li>technické údaje ze zařízení: MAC adresu váhy, verzi firmwaru a sílu signálu Wi-Fi.</li>
      </ul>
    </section>

    <section class="space-y-3">
      <h2 class="text-xl font-bold">
        K čemu údaje používáme
      </h2>
      <p>
        Všechny údaje slouží výhradně k provozu této služby — tedy k ukládání a zobrazování měření vašich úlových vah a správě vašeho účtu. Na webu nejsou žádné reklamy ani analytické nebo sledovací nástroje třetích stran.
      </p>
      <p>
        Transakční e-maily (ověření registrace a obnova zapomenutého hesla) odesíláme prostřednictvím služby Resend.
      </p>
    </section>

    <section class="space-y-3">
      <h2 class="text-xl font-bold">
        Stažení dat a smazání účtu
      </h2>
      <p>
        Naměřená data jednotlivých vah si můžete kdykoli stáhnout jako tabulku CSV v detailu váhy. Celý účet včetně všech vah a jejich naměřených dat můžete kdykoli nenávratně smazat na stránce
        <NuxtLink to="/app/ucet" class="text-link">Můj účet</NuxtLink>.
      </p>
    </section>
  </div>
</template>

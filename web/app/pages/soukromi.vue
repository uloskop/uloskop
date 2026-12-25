<script setup lang="ts">
const { en, t } = useLang()
const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)
const operatorName = config.public.operatorName
const operatorEmail = config.public.operatorEmail
const umami = config.public.umamiUrl

useHead(() => ({
  title: `${t('Ochrana údajů', 'Privacy')} – ${siteName.value}`,
}))
</script>

<template>
  <div v-if="!en" class="shell max-w-3xl space-y-8 py-12 md:py-18">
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
        <li>v prohlížeči dvě technické cookies: jedna vás drží přihlášené (30 dní), podle druhé poznáme prohlížeč, ze kterého jste se už přihlásili, aby vás cizí pokusy o uhodnutí hesla nezablokovaly (1 rok),</li>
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
      <p v-if="umami">
        Návštěvnost počítáme nástrojem Umami, který běží na serveru provozovatele, bez cookies a bez ukládání čehokoli do vašeho prohlížeče. Zaznamenáme navštívenou stránku, tlačítka a odkazy, na které kliknete (u obchodů i vybraný díl), web, ze kterého jste přišli, typ prohlížeče a zařízení, jazyk, velikost obrazovky a přibližné místo podle IP adresy. Samotnou IP adresu, váš e-mail, název ani ID váhy neukládáme. Kdo má v prohlížeči zapnuté „Do Not Track“ nebo Global Privacy Control, toho nepočítáme.
      </p>
      <p>
        Na stránce <NuxtLink to="/dily" class="font-bold underline underline-offset-4">Díly</NuxtLink> odkazujeme do obchodů. Některé mohou být partnerské (affiliate), upozorňujeme na to na začátku té stránky. Po kliknutí na ně může obchod nebo jeho partnerská síť uložit do prohlížeče cookie, podle které pozná, že jste přišli od nás. Údaje z vašeho účtu jim nepředáváme.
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
        <NuxtLink to="/app/ucet" class="text-link">Můj účet</NuxtLink>. V denních zálohách databáze smazané údaje zůstanou ještě nejvýše týden.
      </p>
    </section>
  </div>
  <div v-else class="shell max-w-3xl space-y-8 py-12 md:py-18">
    <h1>Privacy</h1>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">Who runs the service</h2>
      <p v-if="operatorName">
        The service is run by {{ operatorName }}<template v-if="operatorEmail">, contact:
          <a :href="`mailto:${operatorEmail}`" class="font-bold underline underline-offset-4">{{ operatorEmail }}</a></template>.
      </p>
      <p v-else class="notice">The operator of this server has not filled in their name and contact yet.</p>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">What we store</h2>
      <p>We store only the data {{ siteName }} needs to work:</p>
      <ul class="list-disc space-y-2 pl-6 marker:text-primary">
        <li>your e-mail address (for signing in, confirming the account and resetting the password),</li>
        <li>a cryptographic hash of your password; we do not store the password itself,</li>
        <li>if you sign in with Google, the permanent identifier of your Google account; Google does not give us your name, photo or password,</li>
        <li>two technical cookies in your browser: one keeps you signed in (30 days), the other recognizes a browser you have signed in from before, so that someone guessing your password cannot lock you out (1 year),</li>
        <li>the measurements from your scales (weight and, if available, temperature and battery voltage),</li>
        <li>technical data from the device: the MAC address of the scale, the firmware version and the Wi-Fi signal strength,</li>
        <li>the names of your apiaries and their coordinates, if you enter them,</li>
        <li>the location history of your scales: when and at which coordinates a scale stood, so that older measurements can be matched to the right place and weather. It is deleted together with the scale or the account, not with the apiary.</li>
      </ul>
      <p>Only you can see the coordinates of your apiaries, after signing in. The location history is not shown on the website. Shared and embedded charts never show coordinates, at most the name of the apiary.</p>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">What we use the data for</h2>
      <p>All data is used only to run this service: to store and show the measurements of your beehive scales and to manage your account. The website has no advertising banners and no third-party analytics or tracking tools.</p>
      <p v-if="umami">We count visits with Umami, which runs on the operator’s server, without cookies and without storing anything in your browser. It records the page visited, the buttons and links you click (for shops also the part), the website you came from, the type of browser and device, the language, the screen size and the approximate location derived from the IP address. It does not store the IP address itself, your e-mail, or the name or ID of a scale. Visitors with “Do Not Track” or Global Privacy Control turned on are not counted.</p>
      <p>
        The <NuxtLink to="/en/parts" class="font-bold underline underline-offset-4">Parts</NuxtLink> page links to shops. Some may be affiliate links, as noted at the top of that page. When you click one, the shop or its affiliate network may store a cookie in your browser to recognize that you came from us. We do not give them any data from your account.
      </p>
      <p>We send service e-mails (confirming a sign-up and resetting a forgotten password) through Resend.</p>
      <p>Weather comes from the open data of the Czech Hydrometeorological Institute. Our server downloads the station measurements and picks the nearest station itself, so the location of your apiary is not sent anywhere.</p>
      <p>The map of apiaries loads map images from OpenStreetMap servers. When you view the map, OpenStreetMap therefore sees the IP address of your device and which parts of the map are loaded, but not your data from this service. The location of your phone is read only after you press “Use my location” and allow it in the browser.</p>
    </section>

    <section class="space-y-4 border-t pt-7">
      <h2 class="text-2xl">Downloading data and deleting the account</h2>
      <p>
        You can download the measurements of each scale at any time as a CSV table on the page of the scale. You can permanently delete the whole account, with all scales and their measurements, on the page
        <NuxtLink to="/en/app/account" class="text-link">My account</NuxtLink>. Deleted data stays in the daily database backups for up to one more week.
      </p>
    </section>
  </div>
</template>

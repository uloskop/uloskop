<script setup lang="ts">
import { LogOut, Menu, UserRound } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { Dialog, DialogClose, DialogContent, DialogTitle, DialogTrigger } from '~/components/ui/dialog'
import { Toaster } from '~/components/ui/sonner'

const { en, t, lp } = useLang()

const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)
const repoUrl = computed(() => config.public.repoUrl)

const route = useRoute()
// The static host may serve pages with a trailing slash.
const path = computed(() => route.path.replace(/\/$/, '') || '/')
// A plain link: the new page then loads in the other language.
const otherLang = computed(() => en ? toCzech(route.fullPath) : toEnglish(route.fullPath))
const { user, initialized, fetchMe, logout } = useAuth()

onMounted(() => {
  if (!initialized.value) {
    void fetchMe()
  }
})

const marketingLinks = [
  { href: lp('/#funkce'), label: t('Jak to funguje', 'How it works') },
  { href: lp('/navod/'), label: t('Návod', 'Manual'), external: true },
  { href: lp('/flash/'), label: t('Nastavení váhy', 'Scale setup'), external: true },
  { href: lp('/#ukazka'), label: t('Ukázka', 'Example') },
  { href: lp('/#otazky'), label: t('Časté otázky', 'FAQ') },
]
const appLinks = [
  { href: lp('/app'), label: t('Moje váhy', 'My scales') },
  { href: lp('/flash/'), label: t('Nastavení váhy', 'Scale setup'), external: true },
  { href: lp('/navod/'), label: t('Návod', 'Manual'), external: true },
  { href: lp('/app/ucet'), label: t('Můj účet', 'My account') },
]
const links = computed(() => (user.value ? appLinks : marketingLinks))

// Scale detail pages count as "Moje váhy".
function isCurrent(href: string) {
  if (href === lp('/app')) return path.value === href || path.value.startsWith(lp('/app/vaha'))
  return path.value === href
}

const loginHidden = computed(() => path.value === lp('/prihlaseni'))

const loggingOut = ref(false)
async function onLogout() {
  loggingOut.value = true
  try {
    await logout()
    await navigateTo(lp('/'), { replace: true })
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : t('Odhlášení se nepodařilo.', 'Could not sign out.'))
  }
  finally {
    loggingOut.value = false
  }
}
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <a href="#obsah" class="sr-only z-50 bg-card focus:not-sr-only focus:absolute focus:p-4">{{ t('Přejít na obsah', 'Skip to content') }}</a>
    <header class="border-b border-foreground/10 bg-paper">
      <div class="shell flex min-h-18 items-center justify-between gap-2 lg:min-h-21">
        <NuxtLink :to="lp('/')" class="wordmark">{{ siteName }}</NuxtLink>
        <nav :aria-label="t('Hlavní navigace', 'Main navigation')" class="hidden items-center gap-6 font-bold lg:flex xl:gap-9">
          <NuxtLink v-for="link in links" :key="link.href" :to="link.href" :external="link.external"
            :aria-current="isCurrent(link.href) ? 'page' : undefined"
            class="py-3 underline-offset-6 hover:underline aria-[current=page]:underline aria-[current=page]:decoration-honey aria-[current=page]:decoration-3">
            {{ link.label }}
          </NuxtLink>
        </nav>

        <div class="flex items-center gap-1">
          <a :href="otherLang" :hreflang="en ? 'cs' : 'en'" :lang="en ? 'cs' : 'en'"
            class="px-2 py-3 font-bold underline-offset-6 hover:underline max-lg:hidden">{{ t('English', 'Česky') }}</a>
          <Button v-if="user" variant="ghost" class="max-lg:hidden" :disabled="loggingOut" @click="onLogout">
            <LogOut class="size-5" aria-hidden="true" />
            {{ loggingOut ? t('Odhlašuji…', 'Signing out…') : t('Odhlásit', 'Sign out') }}
          </Button>
          <Button v-else-if="!loginHidden" as-child class="max-sm:px-3">
            <NuxtLink :to="lp('/prihlaseni')">
              <UserRound class="size-5 max-sm:hidden" aria-hidden="true" />
              {{ t('Přihlásit se', 'Sign in') }}
            </NuxtLink>
          </Button>

          <Dialog>
            <DialogTrigger as-child>
              <Button variant="ghost" class="px-2 lg:hidden">
                <Menu class="size-6" aria-hidden="true" />
                <span :class="{ 'max-sm:sr-only': !user }">{{ t('Nabídka', 'Menu') }}</span>
              </Button>
            </DialogTrigger>
            <DialogContent :aria-describedby="undefined" class="sm:max-w-sm">
              <DialogTitle class="text-xl font-bold">{{ t('Nabídka', 'Menu') }}</DialogTitle>
              <nav :aria-label="t('Hlavní navigace', 'Main navigation')" class="grid divide-y font-bold">
                <DialogClose v-for="link in links" :key="link.href" as-child>
                  <NuxtLink :to="link.href" :external="link.external"
                    :aria-current="isCurrent(link.href) ? 'page' : undefined"
                    class="py-3 aria-[current=page]:underline aria-[current=page]:decoration-honey aria-[current=page]:decoration-3 aria-[current=page]:underline-offset-6">{{ link.label }}</NuxtLink>
                </DialogClose>
                <a :href="otherLang" :hreflang="en ? 'cs' : 'en'" :lang="en ? 'cs' : 'en'" class="py-3">{{ t('English', 'Česky') }}</a>
                <DialogClose v-if="user" as-child>
                  <button type="button" class="flex items-center gap-2 py-3 text-left" :disabled="loggingOut" @click="onLogout">
                    <LogOut class="size-5" aria-hidden="true" />{{ t('Odhlásit', 'Sign out') }}
                  </button>
                </DialogClose>
              </nav>
            </DialogContent>
          </Dialog>
        </div>
      </div>
    </header>

    <main id="obsah" class="flex flex-1 flex-col" tabindex="-1">
      <slot />
    </main>

    <footer class="bg-primary text-primary-foreground">
      <div class="shell flex flex-wrap items-center justify-between gap-x-10 gap-y-4 py-9">
        <div>
          <NuxtLink :to="lp('/')" class="wordmark">{{ siteName }}</NuxtLink>
          <p class="mt-1 text-base">{{ t('Otevřený projekt pod licencí MIT.', 'An open project under the MIT license.') }}</p>
        </div>
        <nav class="flex flex-wrap gap-x-6 text-base font-bold underline-offset-4 [&>a]:py-3 hover:[&>a]:underline" :aria-label="t('Zápatí', 'Footer')">
          <a v-if="repoUrl" :href="repoUrl" target="_blank" rel="noopener">{{ t('Zdrojový kód', 'Source code') }}</a>
          <a :href="lp('/navod/')">{{ t('Návod', 'Manual') }}</a>
          <NuxtLink :to="lp('/dily')">{{ t('Díly', 'Parts') }}</NuxtLink>
          <a :href="lp('/flash/')">{{ t('Nastavení váhy', 'Scale setup') }}</a>
          <NuxtLink :to="lp('/soukromi')">{{ t('Ochrana údajů', 'Privacy') }}</NuxtLink>
        </nav>
      </div>
    </footer>
    <ClientOnly>
      <Toaster position="bottom-right" />
    </ClientOnly>
  </div>
</template>

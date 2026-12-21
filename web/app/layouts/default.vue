<script setup lang="ts">
import { LogOut, Menu, UserRound } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { Dialog, DialogClose, DialogContent, DialogTitle, DialogTrigger } from '~/components/ui/dialog'
import { Toaster } from '~/components/ui/sonner'

const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)
const repoUrl = computed(() => config.public.repoUrl)

const route = useRoute()
// The static host may serve pages with a trailing slash.
const path = computed(() => route.path.replace(/\/$/, '') || '/')
const { user, initialized, fetchMe, logout } = useAuth()

onMounted(() => {
  if (!initialized.value) {
    void fetchMe()
  }
})

const marketingLinks = [
  { href: '/#funkce', label: 'Jak to funguje' },
  { href: '/navod/', label: 'Návod', external: true },
  { href: '/flash/', label: 'Nastavení váhy', external: true },
  { href: '/#ukazka', label: 'Ukázka' },
  { href: '/#otazky', label: 'Časté otázky' },
]
const appLinks = [
  { href: '/app', label: 'Moje váhy' },
  { href: '/flash/', label: 'Nastavení váhy', external: true },
  { href: '/navod/', label: 'Návod', external: true },
  { href: '/app/ucet', label: 'Můj účet' },
]
const links = computed(() => (user.value ? appLinks : marketingLinks))

// Scale detail pages count as "Moje váhy".
function isCurrent(href: string) {
  if (href === '/app') return path.value === '/app' || path.value.startsWith('/app/vaha')
  return path.value === href
}

const loginHidden = computed(() => path.value === '/prihlaseni')

const loggingOut = ref(false)
async function onLogout() {
  loggingOut.value = true
  try {
    await logout()
    await navigateTo('/', { replace: true })
  }
  catch (err) {
    toast.error(err instanceof Error ? err.message : 'Odhlášení se nepodařilo.')
  }
  finally {
    loggingOut.value = false
  }
}
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <a href="#obsah" class="sr-only z-50 bg-card focus:not-sr-only focus:absolute focus:p-4">Přejít na obsah</a>
    <header class="border-b border-foreground/10 bg-paper">
      <div class="shell flex min-h-18 items-center justify-between gap-2 lg:min-h-21">
        <NuxtLink to="/" class="wordmark">
          <BeeMark class="w-10 sm:w-12" />
          {{ siteName }}
        </NuxtLink>
        <nav aria-label="Hlavní navigace" class="hidden items-center gap-6 font-bold lg:flex xl:gap-9">
          <NuxtLink v-for="link in links" :key="link.href" :to="link.href" :external="link.external"
            :aria-current="isCurrent(link.href) ? 'page' : undefined"
            class="py-3 underline-offset-6 hover:underline aria-[current=page]:underline aria-[current=page]:decoration-honey aria-[current=page]:decoration-3">
            {{ link.label }}
          </NuxtLink>
        </nav>

        <div class="flex items-center gap-1">
          <Button v-if="user" variant="ghost" class="max-lg:hidden" :disabled="loggingOut" @click="onLogout">
            <LogOut class="size-5" aria-hidden="true" />
            {{ loggingOut ? 'Odhlašuji…' : 'Odhlásit' }}
          </Button>
          <Button v-else-if="!loginHidden" as-child class="max-sm:px-3">
            <NuxtLink to="/prihlaseni">
              <UserRound class="size-5 max-sm:hidden" aria-hidden="true" />
              Přihlásit se
            </NuxtLink>
          </Button>

          <Dialog>
            <DialogTrigger as-child>
              <Button variant="ghost" class="px-2 lg:hidden">
                <Menu class="size-6" aria-hidden="true" />
                <span :class="{ 'max-sm:sr-only': !user }">Nabídka</span>
              </Button>
            </DialogTrigger>
            <DialogContent :aria-describedby="undefined" class="sm:max-w-sm">
              <DialogTitle class="text-xl font-bold">Nabídka</DialogTitle>
              <nav aria-label="Hlavní navigace" class="grid divide-y font-bold">
                <DialogClose v-for="link in links" :key="link.href" as-child>
                  <NuxtLink :to="link.href" :external="link.external"
                    :aria-current="isCurrent(link.href) ? 'page' : undefined"
                    class="py-3 aria-[current=page]:underline aria-[current=page]:decoration-honey aria-[current=page]:decoration-3 aria-[current=page]:underline-offset-6">{{ link.label }}</NuxtLink>
                </DialogClose>
                <DialogClose v-if="user" as-child>
                  <button type="button" class="flex items-center gap-2 py-3 text-left" :disabled="loggingOut" @click="onLogout">
                    <LogOut class="size-5" aria-hidden="true" />Odhlásit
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
          <NuxtLink to="/" class="wordmark"><BeeMark class="w-10 text-paper" />{{ siteName }}</NuxtLink>
          <p class="mt-1 text-base">Otevřený projekt pod licencí MIT.</p>
        </div>
        <nav class="flex flex-wrap gap-x-6 text-base font-bold underline-offset-4 [&>a]:py-3 hover:[&>a]:underline" aria-label="Zápatí">
          <a v-if="repoUrl" :href="repoUrl" target="_blank" rel="noopener">Zdrojový kód</a>
          <a href="/navod/">Návod</a>
          <a href="/flash/">Nastavení váhy</a>
          <NuxtLink to="/soukromi">Ochrana údajů</NuxtLink>
        </nav>
      </div>
    </footer>
    <ClientOnly>
      <Toaster position="bottom-right" />
    </ClientOnly>
  </div>
</template>

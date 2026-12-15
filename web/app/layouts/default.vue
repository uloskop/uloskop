<script setup lang="ts">
import { Menu, UserRound } from 'lucide-vue-next'
import { Button } from '~/components/ui/button'
import { Dialog, DialogClose, DialogContent, DialogTitle, DialogTrigger } from '~/components/ui/dialog'
import { Toaster } from '~/components/ui/sonner'

const config = useRuntimeConfig()
const siteName = computed(() => config.public.siteName)
const repoUrl = computed(() => config.public.repoUrl)

const { user, initialized, fetchMe } = useAuth()

onMounted(() => {
  if (!initialized.value) {
    void fetchMe()
  }
})

const links = [
  { href: '/#funkce', label: 'Jak to funguje' },
  { href: '/navod/', label: 'Návod', external: true },
  { href: '/flash/', label: 'Nastavení váhy', external: true },
  { href: '/#ukazka', label: 'Ukázka' },
  { href: '/#otazky', label: 'Časté otázky' },
]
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
            class="py-3 underline-offset-6 hover:underline">
            {{ link.label }}
          </NuxtLink>
        </nav>

        <div class="flex items-center gap-1">
          <ClientOnly>
            <Button as-child class="max-sm:px-2">
              <NuxtLink :to="user ? '/app' : '/prihlaseni'">
                <UserRound class="size-5 max-sm:hidden" aria-hidden="true" />
                {{ user ? 'Moje váhy' : 'Přihlásit se' }}
              </NuxtLink>
            </Button>
            <template #fallback>
              <Button as-child class="max-sm:px-2">
                <NuxtLink to="/prihlaseni">
                  <UserRound class="size-5 max-sm:hidden" aria-hidden="true" />
                  Přihlásit se
                </NuxtLink>
              </Button>
            </template>
          </ClientOnly>

          <Dialog>
            <DialogTrigger as-child>
              <Button variant="ghost" size="icon" class="lg:hidden" aria-label="Otevřít nabídku">
                <Menu class="size-6" aria-hidden="true" />
              </Button>
            </DialogTrigger>
            <DialogContent :aria-describedby="undefined" class="sm:max-w-sm">
              <DialogTitle class="text-xl font-bold">Nabídka</DialogTitle>
              <nav aria-label="Hlavní navigace" class="grid divide-y font-bold">
                <DialogClose v-for="link in links" :key="link.href" as-child>
                  <NuxtLink :to="link.href" :external="link.external" class="py-3">{{ link.label }}</NuxtLink>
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

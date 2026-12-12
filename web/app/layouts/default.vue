<script setup lang="ts">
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
</script>

<template>
  <div class="min-h-screen flex flex-col bg-background text-foreground">
    <header class="border-b-2 border-border bg-background">
      <div class="mx-auto flex w-full max-w-5xl flex-wrap items-center justify-between gap-x-6 gap-y-2 px-4 py-3 sm:px-6">
        <NuxtLink
          to="/"
          class="inline-flex min-h-11 items-center gap-2.5 text-lg font-bold tracking-tight text-foreground no-underline hover:text-[#7d4c00]"
        >
          <span
            class="hex-step size-7 border border-foreground text-xs"
            aria-hidden="true"
          />
          <span>{{ siteName }}</span>
        </NuxtLink>

        <nav aria-label="Hlavní navigace" class="flex flex-wrap items-center gap-x-5 gap-y-1">
          <a
            href="/navod/"
            class="inline-flex min-h-11 items-center text-base font-bold text-[#7d4c00] underline underline-offset-3 hover:text-foreground"
          >
            Návod
          </a>
          <a
            href="/flash/"
            class="inline-flex min-h-11 items-center text-base font-bold text-[#7d4c00] underline underline-offset-3 hover:text-foreground"
          >
            Nastavení váhy
          </a>
          <ClientOnly>
            <NuxtLink
              v-if="user"
              to="/app"
              class="inline-flex min-h-11 items-center rounded-md border-2 border-foreground bg-primary px-3.5 py-1.5 text-base font-bold text-primary-foreground no-underline hover:bg-[#ffd966]"
            >
              Moje váhy
            </NuxtLink>
            <NuxtLink
              v-else
              to="/prihlaseni"
              class="inline-flex min-h-11 items-center rounded-md border-2 border-foreground bg-background px-3.5 py-1.5 text-base font-bold text-foreground no-underline hover:bg-secondary"
            >
              Přihlásit
            </NuxtLink>
            <template #fallback>
              <NuxtLink
                to="/prihlaseni"
                class="inline-flex min-h-11 items-center rounded-md border-2 border-foreground bg-background px-3.5 py-1.5 text-base font-bold text-foreground no-underline hover:bg-secondary"
              >
                Přihlásit
              </NuxtLink>
            </template>
          </ClientOnly>
        </nav>
      </div>
    </header>

    <main class="flex-1">
      <slot />
    </main>

    <footer class="mt-12 border-t-2 border-border bg-background">
      <div class="mx-auto flex w-full max-w-5xl flex-wrap items-center gap-x-3 gap-y-2 px-4 py-6 text-sm text-muted-foreground sm:px-6">
        <span>Otevřený projekt pod licencí MIT.</span>
        <template v-if="repoUrl">
          <span aria-hidden="true">·</span>
          <a :href="repoUrl" class="text-link inline-flex min-h-11 items-center" target="_blank" rel="noopener">
            Zdrojový kód
          </a>
        </template>
        <span aria-hidden="true">·</span>
        <a href="/navod/" class="text-link inline-flex min-h-11 items-center">
          Návod
        </a>
        <span aria-hidden="true">·</span>
        <NuxtLink to="/soukromi" class="text-link inline-flex min-h-11 items-center">
          Ochrana údajů
        </NuxtLink>
      </div>
    </footer>

    <ClientOnly>
      <Toaster position="bottom-right" />
    </ClientOnly>
  </div>
</template>

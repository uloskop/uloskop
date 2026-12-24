<script setup lang="ts">
import type { NuxtError } from '#app'
import { Button } from '~/components/ui/button'

const { en, t, lp } = useLang()

const props = defineProps<{ error: NuxtError }>()
const notFound = computed(() => props.error.statusCode === 404)
const title = computed(() => notFound.value ? t('Stránka nenalezena', 'Page not found') : t('Něco se pokazilo', 'Something went wrong'))
useHead({ title, htmlAttrs: { lang: en ? 'en' : 'cs' } })
</script>

<template>
  <NuxtLayout>
    <div class="shell flex flex-1 flex-col items-start justify-center gap-6 py-18">
      <h1>{{ title }}</h1>
      <p class="max-w-prose text-lg">
        {{ notFound ? t('Na této adrese nic není. Odkaz může být starý nebo v něm chybí část adresy.', 'There is nothing at this address. The link may be old or incomplete.') : t('Stránku se nepodařilo zobrazit. Zkuste ji načíst znovu.', 'The page could not be shown. Try loading it again.') }}
      </p>
      <Button size="lg" @click="clearError({ redirect: lp('/') })">{{ t('Zpět na úvodní stránku', 'Back to the home page') }}</Button>
    </div>
  </NuxtLayout>
</template>

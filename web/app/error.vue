<script setup lang="ts">
import type { NuxtError } from '#app'
import { Button } from '~/components/ui/button'

const props = defineProps<{ error: NuxtError }>()
const notFound = computed(() => props.error.statusCode === 404)
const title = computed(() => notFound.value ? 'Stránka nenalezena' : 'Něco se pokazilo')
useHead({ title })
</script>

<template>
  <NuxtLayout>
    <div class="shell flex flex-1 flex-col items-start justify-center gap-6 py-18">
      <h1>{{ title }}</h1>
      <p class="max-w-prose text-lg">
        {{ notFound ? 'Na této adrese nic není. Odkaz může být starý nebo v něm chybí část adresy.' : 'Stránku se nepodařilo zobrazit. Zkuste ji načíst znovu.' }}
      </p>
      <Button size="lg" @click="clearError({ redirect: '/' })">Zpět na úvodní stránku</Button>
    </div>
  </NuxtLayout>
</template>

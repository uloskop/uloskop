<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const config = useRuntimeConfig()
const { request } = useApi()

useHead(() => ({
  title: `Zapomenuté heslo – ${config.public.siteName}`,
}))

const email = ref('')
const submitting = ref(false)
const submitted = ref(false)
const errorMessage = ref('')

async function onSubmit() {
  errorMessage.value = ''
  submitting.value = true
  try {
    await request<{ ok: boolean }>('/auth/forgot', {
      method: 'POST',
      body: { email: email.value.trim() },
    })
    submitted.value = true
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Požadavek se nepodařilo odeslat.'
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel title="Zapomenuté heslo">
    <div v-if="submitted" role="status" class="space-y-4">
      <h2 class="text-xl">Zkontrolujte e-mail</h2>
      <p class="rounded-xl bg-secondary p-4">
        Pokud účet existuje, poslali jsme odkaz pro nastavení nového hesla. Platí 1 hodinu.
      </p>
      <p class="text-base">
        <NuxtLink to="/prihlaseni" class="text-link inline-flex min-h-11 items-center font-bold">
          Zpět na přihlášení
        </NuxtLink>
      </p>
    </div>

    <form v-else class="space-y-5" @submit.prevent="onSubmit">
      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <p>Na e-mail vám pošleme odkaz pro nastavení nového hesla.</p>

      <div class="space-y-1.5">
        <Label for="forgot-email">E-mail</Label>
        <Input
          id="forgot-email"
          v-model="email"
          type="email"
          name="email"
          autocomplete="email"
          required
          :disabled="submitting"
        />
      </div>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? 'Odesílám…' : 'Poslat odkaz pro obnovu' }}
      </Button>

      <p class="pt-1 text-base">
        <NuxtLink to="/prihlaseni" class="text-link inline-flex min-h-11 items-center">
          Zpět na přihlášení
        </NuxtLink>
      </p>
    </form>
  </AuthPanel>
</template>

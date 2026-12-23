<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const config = useRuntimeConfig()
const { login } = useAuth()
const route = useRoute()

useHead(() => ({
  title: `Přihlášení – ${config.public.siteName}`,
}))

const email = ref('')
const password = ref('')
const submitting = ref(false)
const errorMessage = ref('')
const toFlash = computed(() => route.query.dal === '/flash/')

onMounted(() => {
  if (route.query.chyba === 'google') errorMessage.value = 'Přihlášení přes Google se nezdařilo. Zkuste to znovu.'
  if (route.query.chyba === 'google-heslo') errorMessage.value = 'Účet s tímto e-mailem už existuje. Přihlaste se k němu heslem.'
})

async function onSubmit() {
  errorMessage.value = ''
  submitting.value = true
  try {
    await login(email.value.trim(), password.value)
    // Only this one known page may be returned to, never an address from the link.
    if (toFlash.value) await navigateTo('/flash/', { external: true })
    else await navigateTo('/app')
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Přihlášení se nezdařilo.'
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel title="Přihlášení">
    <form class="space-y-5" @submit.prevent="onSubmit">
      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <div class="space-y-1.5">
        <Label for="login-email">E-mail</Label>
        <Input
          id="login-email"
          v-model="email"
          type="email"
          name="email"
          autocomplete="email"
          required
          :disabled="submitting"
        />
      </div>

      <div class="space-y-1.5">
        <Label for="login-password">Heslo</Label>
        <Input
          id="login-password"
          v-model="password"
          type="password"
          name="password"
          autocomplete="current-password"
          required
          :disabled="submitting"
        />
      </div>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? 'Přihlašuji…' : 'Přihlásit' }}
      </Button>

      <div class="flex flex-wrap items-center justify-between gap-x-3 border-t pt-3 text-base">
        <NuxtLink to="/zapomenute-heslo" class="text-link inline-flex min-h-11 items-center">
          Zapomenuté heslo
        </NuxtLink>
        <NuxtLink to="/registrace" class="text-link inline-flex min-h-11 items-center font-bold">
          Založit účet
        </NuxtLink>
      </div>
    </form>
    <GoogleLogin :to-flash="toFlash" />
  </AuthPanel>
</template>

<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const { t, lp } = useLang()

const config = useRuntimeConfig()
const { login } = useAuth()
const route = useRoute()

useHead(() => ({
  title: `${t('Přihlášení', 'Sign in')} – ${config.public.siteName}`,
}))

const email = ref('')
const password = ref('')
const submitting = ref(false)
const errorMessage = ref('')
const toFlash = computed(() => route.query.dal === lp('/flash/'))

onMounted(() => {
  if (route.query.chyba === 'google') errorMessage.value = t('Přihlášení přes Google se nezdařilo. Zkuste to znovu.', 'Google sign-in failed. Please try again.')
  if (route.query.chyba === 'google-heslo') errorMessage.value = t('Účet s tímto e-mailem už existuje. Přihlaste se k němu heslem.', 'An account with this e-mail already exists. Sign in with its password.')
})

async function onSubmit() {
  errorMessage.value = ''
  submitting.value = true
  try {
    await login(email.value.trim(), password.value)
    // Only this one known page may be returned to, never an address from the link.
    if (toFlash.value) await navigateTo(lp('/flash/'), { external: true })
    else await navigateTo(lp('/app'))
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('Přihlášení se nezdařilo.', 'Sign-in failed.')
    focusField('login-password')
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel :title="t('Přihlášení', 'Sign in')">
    <form class="space-y-5" @submit.prevent="onSubmit">
      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <div class="space-y-1.5">
        <Label for="login-email">{{ t('E-mail', 'E-mail') }}</Label>
        <Input
          id="login-email"
          v-model="email"
          type="email"
          name="email"
          autocomplete="email"
          required
          :readonly="submitting"
        />
      </div>

      <div class="space-y-1.5">
        <Label for="login-password">{{ t('Heslo', 'Password') }}</Label>
        <Input
          id="login-password"
          v-model="password"
          type="password"
          name="password"
          autocomplete="current-password"
          required
          :readonly="submitting"
        />
      </div>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? t('Přihlašuji…', 'Signing in…') : t('Přihlásit', 'Sign in') }}
      </Button>

      <div class="flex flex-wrap items-center justify-between gap-x-3 border-t pt-3 text-base">
        <NuxtLink :to="lp('/zapomenute-heslo')" class="text-link inline-flex min-h-11 items-center">
          {{ t('Zapomenuté heslo', 'Forgot password') }}
        </NuxtLink>
        <NuxtLink :to="lp('/registrace')" class="text-link inline-flex min-h-11 items-center font-bold">
          {{ t('Založit účet', 'Create account') }}
        </NuxtLink>
      </div>
    </form>
    <GoogleLogin :to-flash="toFlash" />
  </AuthPanel>
</template>

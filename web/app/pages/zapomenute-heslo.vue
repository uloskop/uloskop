<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const { t, lp } = useLang()

const config = useRuntimeConfig()
const { request } = useApi()

useHead(() => ({
  title: `${t('Zapomenuté heslo', 'Forgot password')} – ${config.public.siteName}`,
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
    errorMessage.value = err instanceof Error ? err.message : t('Požadavek se nepodařilo odeslat.', 'Could not send the request.')
    focusField('forgot-email')
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel :title="t('Zapomenuté heslo', 'Forgot password')">
    <div v-if="submitted" role="status" class="space-y-4">
      <h2 class="text-xl">{{ t('Zkontrolujte e-mail', 'Check your e-mail') }}</h2>
      <p class="rounded-xl bg-secondary p-4">
        {{ t('Pokud účet existuje, poslali jsme odkaz pro nastavení nového hesla. Platí 1 hodinu.', 'If the account exists, we have sent a link to set a new password. The link works for 1 hour.') }}
      </p>
      <p class="text-base">
        <NuxtLink :to="lp('/prihlaseni')" class="text-link inline-flex min-h-11 items-center font-bold">
          {{ t('Zpět na přihlášení', 'Back to sign-in') }}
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

      <p>{{ t('Na e-mail vám pošleme odkaz pro nastavení nového hesla.', 'We will e-mail you a link to set a new password.') }}</p>

      <div class="space-y-1.5">
        <Label for="forgot-email">{{ t('E-mail', 'E-mail') }}</Label>
        <Input
          id="forgot-email"
          v-model="email"
          type="email"
          name="email"
          autocomplete="email"
          required
          :readonly="submitting"
        />
      </div>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? t('Odesílám…', 'Sending…') : t('Poslat odkaz pro obnovu', 'Send reset link') }}
      </Button>

      <p class="pt-1 text-base">
        <NuxtLink :to="lp('/prihlaseni')" class="text-link inline-flex min-h-11 items-center">
          {{ t('Zpět na přihlášení', 'Back to sign-in') }}
        </NuxtLink>
      </p>
    </form>
  </AuthPanel>
</template>

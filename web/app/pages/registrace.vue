<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const { t, lp } = useLang()

const config = useRuntimeConfig()
const { request } = useApi()

useHead(() => ({
  title: `${t('Registrace', 'Sign up')} – ${config.public.siteName}`,
}))

const email = ref('')
const submitting = ref(false)
const submitted = ref(false)
const errorMessage = ref('')

async function onSubmit() {
  errorMessage.value = ''
  submitting.value = true
  try {
    await request<{ ok: boolean }>('/auth/register', {
      method: 'POST',
      body: {
        email: email.value.trim(),
      },
    })
    submitted.value = true
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('Registraci se nepodařilo dokončit.', 'Could not finish the sign-up.')
    focusField('reg-email')
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel :title="t('Založit účet', 'Create account')">
    <div
      v-if="submitted"
      role="status"
      class="space-y-4"
    >
      <h2 class="text-xl">{{ t('Zkontrolujte e-mail', 'Check your e-mail') }}</h2>
      <p class="rounded-xl bg-secondary p-4">
        {{ t('Pokud tento e-mail ještě nemá účet, poslali jsme na něj odkaz pro potvrzení a volbu hesla. Platí 48 hodin.', 'If this address has no account yet, we have sent it a link to confirm it and choose a password. The link works for 48 hours.') }}
      </p>
      <p class="text-base">
        <NuxtLink :to="lp('/prihlaseni')" class="text-link inline-flex min-h-11 items-center font-bold">
          {{ t('Přejít na přihlášení', 'Go to sign-in') }}
        </NuxtLink>
      </p>
    </div>

    <template v-else>
    <form class="space-y-5" @submit.prevent="onSubmit">
      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <div class="space-y-1.5">
        <Label for="reg-email">{{ t('E-mail', 'E-mail') }}</Label>
        <Input
          id="reg-email"
          v-model="email"
          type="email"
          name="email"
          autocomplete="email"
          required
          :readonly="submitting"
        />
      </div>

      <p class="text-sm text-muted-foreground">
        {{ t('Pošleme vám odkaz, kterým adresu potvrdíte a zvolíte si heslo.', 'We will send you a link to confirm your address and choose a password.') }}
      </p>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? t('Odesílám…', 'Sending…') : t('Poslat odkaz', 'Send link') }}
      </Button>

      <p class="pt-1 text-base text-muted-foreground">
        {{ t('Už máte účet?', 'Already have an account?') }}
        <NuxtLink :to="lp('/prihlaseni')" class="text-link font-bold">
          {{ t('Přihlásit se', 'Sign in') }}
        </NuxtLink>
      </p>
    </form>
    <GoogleLogin />
    </template>
  </AuthPanel>
</template>

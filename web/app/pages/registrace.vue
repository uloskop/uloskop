<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const config = useRuntimeConfig()
const { request } = useApi()

useHead(() => ({
  title: `Registrace – ${config.public.siteName}`,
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
    errorMessage.value = err instanceof Error ? err.message : 'Registraci se nepodařilo dokončit.'
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel title="Založit účet">
    <div
      v-if="submitted"
      role="status"
      class="space-y-4"
    >
      <h2 class="text-xl">Zkontrolujte e-mail</h2>
      <p class="rounded-xl bg-secondary p-4">
        Pokud tento e-mail ještě nemá účet, poslali jsme na něj odkaz pro potvrzení a volbu hesla. Platí 48 hodin.
      </p>
      <p class="text-base">
        <NuxtLink to="/prihlaseni" class="text-link inline-flex min-h-11 items-center font-bold">
          Přejít na přihlášení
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
        <Label for="reg-email">E-mail</Label>
        <Input
          id="reg-email"
          v-model="email"
          type="email"
          name="email"
          autocomplete="email"
          required
          :disabled="submitting"
        />
      </div>

      <p class="text-sm text-muted-foreground">
        Pošleme vám odkaz, kterým adresu potvrdíte a zvolíte si heslo.
      </p>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? 'Odesílám…' : 'Poslat odkaz' }}
      </Button>

      <p class="pt-1 text-base text-muted-foreground">
        Už máte účet?
        <NuxtLink to="/prihlaseni" class="text-link font-bold">
          Přihlásit se
        </NuxtLink>
      </p>
    </form>
    <GoogleLogin />
    </template>
  </AuthPanel>
</template>

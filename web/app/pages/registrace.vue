<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader } from '~/components/ui/card'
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
  <div class="mx-auto w-full max-w-[26rem] px-4 py-12">
    <Card>
      <CardHeader>
        <h1 class="text-2xl font-bold tracking-tight">
          Založit účet
        </h1>
      </CardHeader>
      <CardContent class="space-y-5">
        <div
          v-if="submitted"
          role="status"
          class="space-y-4"
        >
          <p class="rounded-md border-2 border-border bg-secondary p-4 text-base text-foreground">
            Pokud tento e-mail ještě nemá účet, poslali jsme na něj odkaz pro potvrzení a volbu hesla. Platí 48 hodin.
          </p>
          <p class="text-base">
            <NuxtLink to="/prihlaseni" class="text-link inline-flex min-h-11 items-center font-bold">
              Přejít na přihlášení
            </NuxtLink>
          </p>
        </div>

        <form v-else class="space-y-4" @submit.prevent="onSubmit">
          <p
            v-if="errorMessage"
            role="alert"
            class="rounded-md border-2 border-destructive bg-[#fdf2ef] p-3 text-base text-destructive"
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

          <Button type="submit" class="w-full" :disabled="submitting">
            {{ submitting ? 'Odesílám…' : 'Poslat odkaz' }}
          </Button>

          <p class="pt-1 text-base text-muted-foreground">
            Už máte účet?
            <NuxtLink to="/prihlaseni" class="text-link font-bold">
              Přihlásit se
            </NuxtLink>
          </p>
        </form>
      </CardContent>
    </Card>
  </div>
</template>

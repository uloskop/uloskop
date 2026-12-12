<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader } from '~/components/ui/card'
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
  <div class="mx-auto w-full max-w-[26rem] px-4 py-12">
    <Card>
      <CardHeader>
        <h1 class="text-2xl font-bold tracking-tight">
          Zapomenuté heslo
        </h1>
      </CardHeader>
      <CardContent class="space-y-4">
        <div v-if="submitted" role="status" class="space-y-4">
          <p class="rounded-md border-2 border-border bg-secondary p-4 text-base text-foreground">
            Pokud účet existuje, poslali jsme odkaz pro nastavení nového hesla. Platí 1 hodinu.
          </p>
          <p class="text-base">
            <NuxtLink to="/prihlaseni" class="text-link inline-flex min-h-11 items-center font-bold">
              Zpět na přihlášení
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

          <Button type="submit" class="w-full" :disabled="submitting">
            {{ submitting ? 'Odesílám…' : 'Poslat odkaz pro obnovu' }}
          </Button>

          <p class="pt-1 text-base">
            <NuxtLink to="/prihlaseni" class="text-link inline-flex min-h-11 items-center">
              Zpět na přihlášení
            </NuxtLink>
          </p>
        </form>
      </CardContent>
    </Card>
  </div>
</template>

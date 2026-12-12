<script setup lang="ts">
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader } from '~/components/ui/card'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const config = useRuntimeConfig()
const { login } = useAuth()

useHead(() => ({
  title: `Přihlášení – ${config.public.siteName}`,
}))

const email = ref('')
const password = ref('')
const submitting = ref(false)
const errorMessage = ref('')

async function onSubmit() {
  errorMessage.value = ''
  submitting.value = true
  try {
    await login(email.value.trim(), password.value)
    await navigateTo('/app')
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
  <div class="mx-auto w-full max-w-[26rem] px-4 py-12">
    <Card>
      <CardHeader>
        <h1 class="text-2xl font-bold tracking-tight">
          Přihlášení
        </h1>
      </CardHeader>
      <CardContent>
        <form class="space-y-4" @submit.prevent="onSubmit">
          <p
            v-if="errorMessage"
            role="alert"
            class="rounded-md border-2 border-destructive bg-[#fdf2ef] p-3 text-base text-destructive"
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

          <Button type="submit" class="w-full" :disabled="submitting">
            {{ submitting ? 'Přihlašuji…' : 'Přihlásit' }}
          </Button>

          <div class="flex flex-wrap items-center justify-between gap-2 pt-2 text-base">
            <NuxtLink to="/zapomenute-heslo" class="text-link inline-flex min-h-11 items-center">
              Zapomenuté heslo
            </NuxtLink>
            <NuxtLink to="/registrace" class="text-link inline-flex min-h-11 items-center font-bold">
              Založit účet
            </NuxtLink>
          </div>
        </form>
      </CardContent>
    </Card>
  </div>
</template>

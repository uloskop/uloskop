<script setup lang="ts">
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader } from '~/components/ui/card'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()
const { clearUser } = useAuth()

useHead(() => ({
  title: `Dokončení registrace – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))
const password = ref('')
const submitting = ref(false)
const errorMessage = ref('')

async function onSubmit() {
  errorMessage.value = ''
  if (!token.value) {
    errorMessage.value = 'Chybí ověřovací token. Otevřete znovu odkaz z e-mailu.'
    return
  }
  if (password.value.length < 10) {
    errorMessage.value = 'Heslo musí mít alespoň 10 znaků.'
    return
  }

  submitting.value = true
  try {
    await request<{ ok: boolean }>('/auth/verify', {
      method: 'POST',
      body: {
        token: token.value,
        password: password.value,
      },
    })
    clearUser()
    toast.success('Účet je založený. Teď se přihlaste.')
    await navigateTo('/prihlaseni', { replace: true })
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
          Dokončit registraci
        </h1>
      </CardHeader>
      <CardContent>
        <div v-if="!token" class="space-y-4">
          <p
            role="alert"
            class="rounded-md border-2 border-destructive bg-[#fdf2ef] p-3 text-base text-destructive"
          >
            Neplatný nebo neúplný ověřovací odkaz.
          </p>
          <p class="text-base">
            <NuxtLink to="/registrace" class="text-link inline-flex min-h-11 items-center font-bold">
              Zaregistrovat se znovu
            </NuxtLink>
          </p>
        </div>

        <p v-if="token" class="mb-4 text-base">
          E-mail je potvrzený. Zbývá zvolit heslo, kterým se budete přihlašovat.
        </p>
        <form v-if="token" class="space-y-4" @submit.prevent="onSubmit">
          <p
            v-if="errorMessage"
            role="alert"
            class="rounded-md border-2 border-destructive bg-[#fdf2ef] p-3 text-base text-destructive"
          >
            {{ errorMessage }}
          </p>

          <div class="space-y-1.5">
            <Label for="new-password">Zvolte si heslo</Label>
            <Input
              id="new-password"
              v-model="password"
              type="password"
              name="password"
              autocomplete="new-password"
              minlength="10"
              maxlength="200"
              required
              aria-describedby="new-password-hint"
              :disabled="submitting"
            />
            <p id="new-password-hint" class="text-sm text-muted-foreground">
              Heslo musí mít alespoň 10 znaků.
            </p>
          </div>

          <Button type="submit" class="w-full" :disabled="submitting">
            {{ submitting ? 'Ukládám…' : 'Uložit heslo' }}
          </Button>
        </form>
      </CardContent>
    </Card>
  </div>
</template>

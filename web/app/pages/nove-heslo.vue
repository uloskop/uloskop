<script setup lang="ts">
import { toast } from 'vue-sonner'
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const { t, lp } = useLang()

const route = useRoute()
const config = useRuntimeConfig()
const { request } = useApi()
const { clearUser } = useAuth()

useHead(() => ({
  title: `${t('Nové heslo', 'New password')} – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))
const password = ref('')
const submitting = ref(false)
const errorMessage = ref('')

async function onSubmit() {
  errorMessage.value = ''
  if (!token.value) {
    errorMessage.value = t('Chybí token pro obnovu hesla.', 'The reset token is missing.')
    return
  }
  if (password.value.length < 10) {
    errorMessage.value = t('Heslo musí mít alespoň 10 znaků.', 'The password must have at least 10 characters.')
    focusField('new-password')
    return
  }

  submitting.value = true
  try {
    await request<{ ok: boolean }>('/auth/reset', {
      method: 'POST',
      body: {
        token: token.value,
        password: password.value,
      },
    })
    clearUser()
    toast.success(t('Nové heslo bylo uloženo. Můžete se přihlásit.', 'Your new password is saved. You can sign in now.'))
    await navigateTo(lp('/prihlaseni'), { replace: true })
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('Heslo se nepodařilo změnit.', 'Could not change the password.')
    focusField('new-password')
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel :title="t('Nastavit nové heslo', 'Set a new password')">
    <div v-if="!token" class="space-y-4">
      <p
        role="alert"
        class="form-error"
      >
        {{ t('Neplatný nebo neúplný odkaz pro obnovu hesla.', 'The password reset link is invalid or incomplete.') }}
      </p>
      <p class="text-base">
        <NuxtLink :to="lp('/zapomenute-heslo')" class="text-link inline-flex min-h-11 items-center font-bold">
          {{ t('Vyžádat nový odkaz', 'Request a new link') }}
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

      <div class="space-y-1.5">
        <Label for="new-password">{{ t('Nové heslo', 'New password') }}</Label>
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
          :readonly="submitting"
        />
        <p id="new-password-hint" class="text-sm text-muted-foreground">
          {{ t('Heslo musí mít alespoň 10 znaků.', 'The password must have at least 10 characters.') }}
        </p>
      </div>

      <Button type="submit" class="w-full text-lg" size="lg" :disabled="submitting">
        {{ submitting ? t('Ukládám…', 'Saving…') : t('Uložit nové heslo', 'Save new password') }}
      </Button>
    </form>
  </AuthPanel>
</template>

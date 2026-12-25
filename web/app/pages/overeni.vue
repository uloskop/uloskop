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
  title: `${t('Dokončení registrace', 'Finish signing up')} – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))
const password = ref('')
const submitting = ref(false)
const errorMessage = ref('')

async function onSubmit() {
  errorMessage.value = ''
  if (!token.value) {
    errorMessage.value = t('Chybí ověřovací token. Otevřete znovu odkaz z e-mailu.', 'The confirmation token is missing. Open the link from the e-mail again.')
    return
  }
  if (password.value.length < 10) {
    errorMessage.value = t('Heslo musí mít alespoň 10 znaků.', 'The password must have at least 10 characters.')
    focusField('new-password')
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
    toast.success(t('Účet je založený. Teď se přihlaste.', 'Your account is ready. Now sign in.'))
    await navigateTo(lp('/prihlaseni'), { replace: true })
  }
  catch (err) {
    errorMessage.value = err instanceof Error ? err.message : t('Registraci se nepodařilo dokončit.', 'Could not finish the sign-up.')
    focusField('new-password')
  }
  finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthPanel :title="t('Dokončit registraci', 'Finish signing up')">
    <div v-if="!token" class="space-y-4">
      <p
        role="alert"
        class="form-error"
      >
        {{ t('Neplatný nebo neúplný ověřovací odkaz.', 'The confirmation link is invalid or incomplete.') }}
      </p>
      <p class="text-base">
        <NuxtLink :to="lp('/registrace')" class="text-link inline-flex min-h-11 items-center font-bold">
          {{ t('Zaregistrovat se znovu', 'Sign up again') }}
        </NuxtLink>
      </p>
    </div>

    <p v-if="token" class="mb-4 text-base">
      {{ t('E-mail je potvrzený. Zbývá zvolit heslo, kterým se budete přihlašovat.', 'Your e-mail is confirmed. Now choose the password you will sign in with.') }}
    </p>
    <form v-if="token" class="space-y-5" @submit.prevent="onSubmit">
      <p
        v-if="errorMessage"
        role="alert"
        class="form-error"
      >
        {{ errorMessage }}
      </p>

      <div class="space-y-1.5">
        <Label for="new-password">{{ t('Zvolte si heslo', 'Choose a password') }}</Label>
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
        {{ submitting ? t('Ukládám…', 'Saving…') : t('Uložit heslo', 'Save password') }}
      </Button>
    </form>
  </AuthPanel>
</template>

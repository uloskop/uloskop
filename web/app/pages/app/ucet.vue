<script setup lang="ts">
import { ArrowLeft, LogOut, Trash2, UserRound } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '~/components/ui/alert-dialog'
import { Button } from '~/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '~/components/ui/card'
import { Input } from '~/components/ui/input'
import { Label } from '~/components/ui/label'

const { t, lp } = useLang()

definePageMeta({
  middleware: 'auth',
})

const config = useRuntimeConfig()
const { request } = useApi()
const { user, logout, clearUser } = useAuth()

useHead(() => ({
  title: `${t('Můj účet', 'My account')} – ${config.public.siteName}`,
  meta: [{ name: 'robots', content: 'noindex' }],
}))

const loggingOut = ref(false)
const deleteOpen = ref(false)
const deletePassword = ref('')
const deleting = ref(false)
const deleteError = ref('')

async function onLogout() {
  loggingOut.value = true
  try {
    await logout()
    await navigateTo(lp('/'), { replace: true })
  }
  finally {
    loggingOut.value = false
  }
}

function openDeleteDialog() {
  deletePassword.value = ''
  deleteError.value = ''
  deleteOpen.value = true
}

async function onDeleteAccount() {
  deleteError.value = ''
  if (user.value?.has_password && !deletePassword.value) {
    deleteError.value = t('Zadejte své aktuální heslo.', 'Enter your current password.')
    focusField('delete-account-password')
    return
  }

  deleting.value = true
  try {
    await request<{ ok: boolean }>('/me/delete', {
      method: 'POST',
      body: { password: deletePassword.value },
    })
    clearUser()
    deleteOpen.value = false
    toast.success(t('Účet i všechna data byly smazány.', 'The account and all its data have been deleted.'))
    await navigateTo(lp('/'), { replace: true })
  }
  catch (err) {
    deleteError.value = err instanceof Error ? err.message : t('Účet se nepodařilo smazat.', 'Could not delete the account.')
    focusField('delete-account-password')
  }
  finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="shell max-w-2xl space-y-6 py-8 md:pb-16">
    <div>
      <NuxtLink
        :to="lp('/app')"
        class="text-link inline-flex min-h-11 items-center gap-1.5 font-bold"
      >
        <ArrowLeft class="size-4" aria-hidden="true" />
        <span>{{ t('Zpět na Moje váhy', 'Back to My scales') }}</span>
      </NuxtLink>
    </div>

    <h1 class="pb-2">
      {{ t('Můj účet', 'My account') }}
    </h1>

    <Card>
      <CardHeader>
        <CardTitle><h2 class="flex items-center gap-3 text-2xl"><UserRound aria-hidden="true" />{{ t('Přihlášení', 'Sign in') }}</h2></CardTitle>
      </CardHeader>
      <CardContent class="flex flex-wrap items-center justify-between gap-5">
        <div class="space-y-1">
          <div class="text-sm text-muted-foreground">
            {{ t('E-mail', 'E-mail') }}
          </div>
          <div class="text-lg font-bold wrap-anywhere">
            {{ user?.email }}
          </div>
        </div>

        <Button
          type="button"
          variant="secondary"
          :disabled="loggingOut"
          @click="onLogout"
        >
          <LogOut class="size-4" aria-hidden="true" />
          <span>{{ loggingOut ? t('Odhlašuji…', 'Signing out…') : t('Odhlásit', 'Sign out') }}</span>
        </Button>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle><h2 class="text-2xl text-destructive">{{ t('Smazání účtu', 'Delete account') }}</h2></CardTitle>
      </CardHeader>
      <CardContent class="space-y-4">
        <p class="text-base text-foreground/90">
          {{ t('Smazáním účtu nenávratně odstraníte všechny své váhy i všechna jejich naměřená data.', 'Deleting your account permanently removes all your scales and all their measurements.') }}
        </p>
        <Button
          type="button"
          variant="destructive-outline"
          @click="openDeleteDialog"
        >
          <Trash2 class="size-4" aria-hidden="true" />
          <span>{{ t('Smazat účet', 'Delete account') }}</span>
        </Button>
      </CardContent>
    </Card>

    <AlertDialog :open="deleteOpen" @update:open="deleteOpen = $event">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle class="text-xl font-bold">
            {{ t('Smazat účet?', 'Delete account?') }}
          </AlertDialogTitle>
          <AlertDialogDescription class="text-base text-foreground/90">
            {{ t('Všechny vaše váhy a všechna naměřená data budou nenávratně smazána.', 'All your scales and all measurements will be permanently deleted.') }}<template v-if="user?.has_password"> {{ t('Pro potvrzení zadejte své heslo.', 'Enter your password to confirm.') }}</template>
          </AlertDialogDescription>
        </AlertDialogHeader>

        <form class="space-y-4" @submit.prevent="onDeleteAccount">
          <p
            v-if="deleteError"
            role="alert"
            class="form-error"
          >
            {{ deleteError }}
          </p>

          <div v-if="user?.has_password" class="space-y-1.5">
            <Label for="delete-account-password">{{ t('Heslo', 'Password') }}</Label>
            <Input
              id="delete-account-password"
              v-model="deletePassword"
              type="password"
              name="password"
              autocomplete="current-password"
              required
              :readonly="deleting"
            />
          </div>

          <AlertDialogFooter class="gap-2">
            <AlertDialogCancel type="button" :disabled="deleting">
              {{ t('Zrušit', 'Cancel') }}
            </AlertDialogCancel>
            <Button type="submit" variant="destructive" :disabled="deleting">
              {{ deleting ? t('Mažu účet…', 'Deleting account…') : t('Smazat účet', 'Delete account') }}
            </Button>
          </AlertDialogFooter>
        </form>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>

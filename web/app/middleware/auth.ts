import { browserEnglish } from '~/utils/lang'

export default defineNuxtRouteMiddleware(async () => {
  if (import.meta.server) return

  const { user, initialized, fetchMe } = useAuth()
  if (!initialized.value) {
    await fetchMe()
  }
  if (!user.value) {
    return navigateTo(browserEnglish ? '/en/login' : '/prihlaseni')
  }
})

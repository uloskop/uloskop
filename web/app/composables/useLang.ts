import { browserEnglish, isEnglishPath, toEnglish } from '~/utils/lang'

/** t('česky', 'English') picks the text, lp('/dily') the address in the language of the page. */
export function useLang() {
  const en = import.meta.server ? isEnglishPath(useRoute().path) : browserEnglish
  return {
    en,
    t: (cs: string, english: string) => en ? english : cs,
    lp: (path: string) => en ? toEnglish(path) : path,
  }
}

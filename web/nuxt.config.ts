import tailwindcss from '@tailwindcss/vite'
import { toEnglish } from './app/utils/lang'

const prerendered = ['/', '/prihlaseni', '/registrace', '/zapomenute-heslo', '/soukromi', '/dily']
const browserOnly = ['/app', '/app/**', '/s/**', '/embed/**', '/overeni', '/nove-heslo']
const bothLanguages = (paths: string[]) => paths.flatMap(p => [p, toEnglish(p)])

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  telemetry: false,

  modules: ['shadcn-nuxt'],

  build: {
    transpile: ['reka-ui', '@lucide/vue', 'lucide-vue-next'],
  },

  css: ['~/assets/css/tailwind.css'],

  vite: {
    plugins: [tailwindcss()],
  },

  shadcn: {
    prefix: '',
    componentDir: './app/components/ui',
  },

  runtimeConfig: {
    public: {
      siteName: 'Úloskop',
      repoUrl: 'https://github.com/uloskop/uloskop',
      operatorName: '',
      operatorEmail: '',
      umamiUrl: '',
    },
  },

  routeRules: Object.fromEntries([
    ...bothLanguages(prerendered).map(p => [p, { prerender: true }]),
    ...bothLanguages(browserOnly).map(p => [p, { ssr: false }]),
  ]),

  hooks: {
    'pages:extend'(pages) {
      pages.push(...pages.map(p => ({ ...p, name: `en-${p.name}`, path: toEnglish(p.path) })))
    },
  },

  nitro: {
    devProxy: {
      '/api': {
        target: 'http://localhost:8000/api',
        changeOrigin: true,
      },
    },
    prerender: {
      routes: bothLanguages(prerendered),
      crawlLinks: false,
    },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'cs' },
      charset: 'utf-8',
      viewport: 'width=device-width, initial-scale=1',
      script: [{ src: '/stats.js', defer: true }], // from the Go server, empty unless Umami is set up
      link: [
        {
          rel: 'icon',
          type: 'image/svg+xml',
          href: `data:image/svg+xml,${encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><polygon points="16,2 28,9 28,23 16,30 4,23 4,9" fill="#f7c948" stroke="#2b2008" stroke-width="2.5"/></svg>')}`,
        },
      ],
    },
  },
})

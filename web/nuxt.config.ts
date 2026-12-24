import tailwindcss from '@tailwindcss/vite'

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
    },
  },

  routeRules: {
    '/': { prerender: true },
    '/prihlaseni': { prerender: true },
    '/registrace': { prerender: true },
    '/zapomenute-heslo': { prerender: true },
    '/soukromi': { prerender: true },
    '/dily': { prerender: true },
    '/app': { ssr: false },
    '/app/**': { ssr: false },
    '/s/**': { ssr: false },
    '/embed/**': { ssr: false },
    '/overeni': { ssr: false },
    '/nove-heslo': { ssr: false },
  },

  nitro: {
    devProxy: {
      '/api': {
        target: 'http://localhost:8000/api',
        changeOrigin: true,
      },
    },
    prerender: {
      routes: ['/', '/prihlaseni', '/registrace', '/zapomenute-heslo', '/soukromi', '/dily'],
      crawlLinks: false,
    },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'cs' },
      charset: 'utf-8',
      viewport: 'width=device-width, initial-scale=1',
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

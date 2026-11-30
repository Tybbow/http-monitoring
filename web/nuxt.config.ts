// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2026-11-01',
  devtools: { enabled: false },
  css: ['~/assets/css/main.css'],
  vite: {
    optimizeDeps: {
      include: ['echarts/charts', 'echarts/components', 'echarts/core', 'echarts/renderers', 'vue-echarts'],
    },
  },
  runtimeConfig: {
    // Côté serveur uniquement : jamais envoyé au navigateur.
    // Surchargés par NUXT_API_BASE et NUXT_API_KEY.
    apiBase: 'http://localhost:8080',
    apiKey: '',
  },
  app: {
    head: {
      htmlAttrs: { lang: 'fr' },
      title: 'Monitoring',
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' },
        // Police principale préchargée (latin) ; les fichiers sont dans public/fonts.
        { rel: 'preload', href: '/fonts/ibm-plex-sans-latin.woff2', as: 'font', type: 'font/woff2', crossorigin: '' },
      ],
    },
  },
})

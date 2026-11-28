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
      titleTemplate: '[A] %s', // variante A « Veille » (test d'interface)
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' },
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
        {
          rel: 'stylesheet',
          href: 'https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:ital,wght@0,400;0,500;0,600;0,700;1,400&family=JetBrains+Mono:wght@400;500;600;700&display=swap',
        },
      ],
    },
  },
})

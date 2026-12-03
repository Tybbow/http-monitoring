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
    // Surchargés par NUXT_API_BASE, NUXT_API_KEY, NUXT_ADMIN_PATH et NUXT_ADMIN_PASSWORD.
    apiBase: 'http://localhost:8080',
    apiKey: '',
    adminPath: '', // adresse secrète de l'espace d'administration (ADMIN_PATH) : jamais dans une page publique
    adminPassword: '', // mot de passe de l'espace d'administration (ADMIN_PASSWORD)
    public: {
      siteUrl: '', // adresse publique du site (PUBLIC_URL) : balises SEO, robots.txt, sitemap.xml
    },
  },
  app: {
    head: {
      htmlAttrs: { lang: 'fr' },
      title: 'ntwrkperf',
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' },
        // Police principale préchargée (latin) ; les fichiers sont dans public/fonts.
        { rel: 'preload', href: '/fonts/ibm-plex-sans-latin.woff2', as: 'font', type: 'font/woff2', crossorigin: '' },
      ],
    },
  },
})

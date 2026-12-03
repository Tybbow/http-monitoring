import type { MaybeRefOrGetter } from 'vue'

/**
 * Balises de référencement d'une page publique : titre, description, adresse canonique (sans les paramètres d'affichage
 * ?vue=, ?range=, ?page=… qui créeraient des doublons) et aperçu de partage (Open Graph, Twitter).
 * L'adresse absolue vient de PUBLIC_URL ; sans adresse publique (essai local), canonique et adresses de partage sont omises.
 */
export function useSeoPage(page: { title: MaybeRefOrGetter<string>; description: MaybeRefOrGetter<string>; path: MaybeRefOrGetter<string> }) {
  // Lue ici, au démarrage du composant : les balises <head> sont évaluées plus tard, hors du contexte de Nuxt.
  const config = useRuntimeConfig()
  const origin = computed(() => {
    const u = String(config.public.siteUrl ?? '').trim().replace(/\/+$/, '')
    return /^https?:\/\//.test(u) && !/localhost|127\.0\.0\.1/.test(u) ? u : ''
  })
  const abs = (p: string) => (origin.value ? `${origin.value}${p}` : undefined)
  const title = () => toValue(page.title)
  const description = () => toValue(page.description)
  useSeoMeta({
    title, description,
    ogTitle: title, ogDescription: description, ogType: 'website', ogSiteName: 'ntwrkperf', ogLocale: 'fr_FR',
    ogUrl: () => abs(toValue(page.path)), ogImage: () => abs('/og.png'),
    twitterCard: 'summary_large_image', twitterTitle: title, twitterDescription: description, twitterImage: () => abs('/og.png'),
  })
  useHead(() => ({ link: origin.value ? [{ rel: 'canonical', href: abs(toValue(page.path))! }] : [] }))
}

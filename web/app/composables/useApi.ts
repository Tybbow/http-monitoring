// Lecture de l'API depuis le navigateur : la page s'affiche tout de suite, puis les données arrivent.
// `pending` vaut true tant que la première réponse n'est pas là (voir LoadingSpinner).
//
// Plusieurs composants lisent la même adresse (/api/overview : bandeau, barre de gauche et page) et chacun l'actualise.
// Par défaut, une actualisation ANNULE la requête identique encore en cours, ce que le navigateur signale par
// NS_BINDING_ABORTED. Avec `dedupe: 'defer'`, la requête en cours est réutilisée : une seule requête, aucune annulation.
export function useApi<T>(request: any, options: Record<string, any> = {}) {
  return useFetch<T>(request, { server: false, lazy: true, dedupe: 'defer', ...options } as any)
}

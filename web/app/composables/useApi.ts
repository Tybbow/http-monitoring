// Lecture de l'API depuis le navigateur : la page s'affiche tout de suite, puis les données arrivent.
// `pending` vaut true tant que la première réponse n'est pas là (voir LoadingSpinner).
export function useApi<T>(request: any, options: Record<string, any> = {}) {
  return useFetch<T>(request, { server: false, lazy: true, ...options } as any)
}

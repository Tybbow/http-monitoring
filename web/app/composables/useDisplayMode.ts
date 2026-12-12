// Affichage de la liste : par domaine ou par groupe. Le choix est dans l'adresse (?affichage=groupes) pour pouvoir partager
// un lien, et le dernier choix est repris (cookie) quand l'adresse n'en porte pas. Sans groupe créé, la page montre les domaines.
export type DisplayMode = 'domaines' | 'groupes'

export function useDisplayMode() {
  const route = useRoute()
  const router = useRouter()
  const saved = useCookie<DisplayMode>('monitoring-affichage', { default: () => 'domaines', maxAge: 60 * 60 * 24 * 365 })
  const mode = computed<DisplayMode>(() => {
    const q = route.query.affichage
    return q === 'groupes' || q === 'domaines' ? q : saved.value === 'groupes' ? 'groupes' : 'domaines'
  })
  function setMode(v: DisplayMode) {
    saved.value = v
    // En quittant l'affichage par groupe, le filtre d'un groupe reste : on peut aller voir ses domaines.
    router.replace({ query: { ...route.query, affichage: v === 'groupes' ? 'groupes' : undefined, page: undefined } })
  }
  return { mode, setMode }
}

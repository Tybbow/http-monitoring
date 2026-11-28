// Période d'affichage, conservée dans l'URL (?range=24h) pour pouvoir partager un lien.
export const RANGES = [
  { value: '1h', label: '1 h' },
  { value: '6h', label: '6 h' },
  { value: '24h', label: '24 h' },
  { value: '7d', label: '7 j' },
  { value: '30d', label: '30 j' },
] as const

export function useRange() {
  const route = useRoute()
  const router = useRouter()
  const range = computed<string>(() => {
    const q = route.query.range
    return typeof q === 'string' && RANGES.some(r => r.value === q) ? q : '24h'
  })
  const label = computed(() => RANGES.find(r => r.value === range.value)?.label ?? range.value)
  function setRange(value: string) {
    router.replace({ query: { ...route.query, range: value === '24h' ? undefined : value } })
  }
  return { range, label, setRange }
}

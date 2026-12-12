// Notifications : les petites fenêtres en haut à droite (voir ToastStack). Celles des incidents (cloche) et celles de
// l'administration (enregistré, URL ajoutée, erreur) passent par la même pile et ont la même apparence.
export interface Toast {
  id: string
  kind: 'down' | 'slow' | 'ok' | 'error' // rouge, jaune, vert, rouge
  title: string
  text?: string
  to?: string // lien : la fenêtre mène à cette page au clic
  onOpen?: () => void // appelé quand on clique sur le lien
  ms?: number // durée d'affichage
}

let counter = 1
export const TOAST_MS = 8000
const SHOWN = 3 // fenêtres affichées en même temps

export function useToasts() {
  const toasts = useState<Toast[]>('toasts', () => [])
  /** Affiche une notification. Même `id` : elle est renouvelée. */
  function toast(t: Omit<Toast, 'id'> & { id?: string }) {
    const id = t.id ?? `t${counter++}`
    toasts.value = [...toasts.value.filter(x => x.id !== id), { ...t, id }].slice(-SHOWN)
  }
  const dismiss = (id: string) => { toasts.value = toasts.value.filter(t => t.id !== id) }
  return { toasts, toast, dismiss }
}

/**
 * Les formulaires gardent leurs variables `message` et `failed` : écrire un message affiche une notification (verte, ou
 * rouge si `failed`), au lieu d'un texte à côté du bouton. `skip` écarte un message qui a déjà sa place dans la page.
 */
export function useFeedback(skip?: (message: string) => boolean) {
  const { toast } = useToasts()
  const message = ref('')
  const failed = ref(false)
  watch(message, (m) => {
    if (m && !skip?.(m)) toast(failed.value ? { kind: 'error', title: m } : { kind: 'ok', title: m, ms: 5000 })
  })
  return { message, failed }
}

// Espace d'administration, côté navigateur : l'état de la session et les appels à l'API d'administration
// (/<adresse secrète>/_api/…). La session est un cookie que le navigateur garde et que les scripts de la page ne lisent
// pas ; ici on ne fait que demander au serveur si elle est ouverte.
export type AdminState = 'unknown' | 'in' | 'out'

// $fetch est typé d'après les routes connues de Nitro : avec une adresse calculée (l'adresse secrète n'existe pas à la
// compilation), TypeScript s'y perd. On l'appelle sans ces types.
const call = $fetch as unknown as <T>(url: string, options?: Record<string, any>) => Promise<T>

export function useAdmin() {
  const route = useRoute()
  const state = useState<AdminState>('admin-state', () => 'unknown')
  const expired = useState('admin-expired', () => false)
  const base = computed(() => `/${String(route.params.espace ?? '')}/_api`)

  /** Appel à l'API d'administration. Une session expirée (401) renvoie à l'écran de connexion. */
  async function api<T = unknown>(path: string, options: Record<string, any> = {}): Promise<T> {
    try {
      return await call<T>(`${base.value}/${path}`, options)
    } catch (e: any) {
      if ((e?.statusCode ?? e?.response?.status) === 401 && state.value === 'in') {
        state.value = 'out'
        expired.value = true
      }
      throw e
    }
  }

  /** Demande au serveur si la session est ouverte (404 : l'adresse n'est pas celle de l'espace d'administration). */
  async function check() {
    try {
      const r = await call<{ authenticated: boolean }>(`${base.value}/session`)
      state.value = r.authenticated ? 'in' : 'out'
    } catch (e: any) {
      if ((e?.statusCode ?? e?.response?.status) === 404) { showError({ statusCode: 404, statusMessage: 'Page introuvable' }); return }
      state.value = 'out'
    }
  }

  async function logout() {
    try { await call(`${base.value}/logout`, { method: 'POST' }) } finally {
      state.value = 'out'
      expired.value = false
    }
  }

  return { state, expired, base, api, check, logout }
}

/** Lecture de l'API d'administration, comme useApi : la page s'affiche, puis les données arrivent. */
export function useAdminData<T>(path: string | (() => string), options: Record<string, any> = {}) {
  const { base, state, expired } = useAdmin()
  return useFetch<T>(() => `${base.value}/${typeof path === 'function' ? path() : path}`, {
    server: false, lazy: true, dedupe: 'defer',
    onResponseError({ response }: { response: { status: number } }) {
      if (response.status === 401 && state.value === 'in') { state.value = 'out'; expired.value = true }
    },
    ...options,
  } as any)
}

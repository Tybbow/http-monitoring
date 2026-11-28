// Rafraîchissement automatique (30 s) partagé par toutes les pages, avec pause.
const INTERVAL = 30_000

export function useLiveState() {
  const paused = useState('live-paused', () => false)
  const lastUpdate = useState<number>('live-last', () => Date.now())
  const now = useState<number>('live-now', () => Date.now())
  return { paused, lastUpdate, now, interval: INTERVAL }
}

/** Rafraîchit `refreshers` toutes les 30 s (sauf en pause ou onglet masqué). */
export function useLive(...refreshers: Array<() => Promise<unknown>>) {
  const { paused, lastUpdate, now } = useLiveState()
  let timer: ReturnType<typeof setInterval> | undefined
  let clock: ReturnType<typeof setInterval> | undefined

  async function refreshAll() {
    await Promise.all(refreshers.map(r => r()))
    lastUpdate.value = Date.now()
  }

  onMounted(() => {
    lastUpdate.value = Date.now()
    timer = setInterval(() => {
      if (!paused.value && document.visibilityState === 'visible') refreshAll()
    }, INTERVAL)
    clock = setInterval(() => { now.value = Date.now() }, 1000)
  })
  onBeforeUnmount(() => {
    clearInterval(timer)
    clearInterval(clock)
  })
  return { refreshAll }
}

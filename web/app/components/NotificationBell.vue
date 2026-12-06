<script setup lang="ts">
// Cloche de notifications : les incidents ouverts, avec lu / non lu, et une fenêtre qui s'affiche
// quelques secondes quand un nouvel incident apparaît (rouge pour une panne, jaune pour une lenteur).
// L'état « lu » est gardé dans ce navigateur (localStorage) : il n'y a pas de compte utilisateur.
import type { Incident } from '~/utils/types'

const TOAST_MS = 8000 // durée d'affichage de la fenêtre
const SHOWN = 10 // notifications listées dans la cloche
const STORE = 'monitoring-notifications-lues'

const { lastUpdate, now } = useLiveState()
const { data, refresh } = useApi<Incident[]>('/api/incidents', { query: { limit: 30 } })
watch(lastUpdate, () => { refresh() }) // relue à chaque actualisation automatique

// ---- lu / non lu ----
const read = ref<Set<string>>(new Set())
function save() {
  try { localStorage.setItem(STORE, JSON.stringify([...read.value].slice(-300))) } catch { /* stockage indisponible */ }
}
function loadSaved(): string[] | null {
  try {
    const raw = localStorage.getItem(STORE)
    return raw ? JSON.parse(raw) : null
  } catch { return null }
}
const list = computed(() => (data.value ?? []).slice().sort((a, b) => b.started_at.localeCompare(a.started_at)).slice(0, SHOWN))
const unread = computed(() => (data.value ?? []).filter(i => !read.value.has(i.id)).length)
function markRead(...ids: string[]) {
  const next = new Set(read.value)
  ids.forEach(id => next.add(id))
  read.value = next
  save()
}
const markAll = () => markRead(...(data.value ?? []).map(i => i.id))

// ---- fenêtres temporaires ----
interface Toast { id: string; kind: Incident['kind']; title: string; text: string; monitorId: string }
const toasts = ref<Toast[]>([])
const reduceMotion = ref(false)
const seen = new Set<string>() // incidents déjà vus : l'identifiant ne dit plus lequel est le plus récent
let ready = false

function toastFor(i: Incident): Toast {
  const slow = i.kind === 'slow'
  return {
    id: i.id, kind: i.kind, monitorId: i.monitor_id,
    title: `${slow ? 'Lenteur' : 'Panne'} : ${i.monitor_name}`,
    text: `${i.domain}${i.last_error ? ` · ${i.last_error}` : ''}`,
  }
}
function dismiss(id: string) { toasts.value = toasts.value.filter(t => t.id !== id) }
function show(i: Incident) {
  toasts.value = [...toasts.value.filter(t => t.id !== i.id), toastFor(i)].slice(-3)
  // Avec « réduire les animations », la barre de progression ne bouge pas : un minuteur ferme la fenêtre.
  if (reduceMotion.value) setTimeout(() => dismiss(i.id), TOAST_MS)
}

watch(data, (incidents) => {
  if (!incidents) return
  if (!ready) {
    // Premier chargement : rien ne s'affiche. Au tout premier usage, les incidents déjà résolus comptent comme lus.
    const saved = loadSaved()
    if (saved) read.value = new Set(saved)
    else { read.value = new Set(incidents.filter(i => i.resolved_at).map(i => i.id)); save() }
    incidents.forEach(i => seen.add(i.id))
    ready = true
    return
  }
  // Ensuite, chaque incident jamais vu déclenche une fenêtre, du plus ancien au plus récent.
  incidents.filter(i => !seen.has(i.id)).sort((a, b) => a.started_at.localeCompare(b.started_at)).forEach(show)
  incidents.forEach(i => seen.add(i.id))
}, { immediate: true })

// ---- panneau ----
const open = ref(false)
const root = ref<HTMLElement | null>(null)
const button = ref<HTMLButtonElement | null>(null)
function close(refocus = false) {
  open.value = false
  if (refocus) button.value?.focus()
}
function onDocClick(e: MouseEvent) {
  if (open.value && root.value && !root.value.contains(e.target as Node)) close()
}
function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && open.value) close(true)
}
function onStorage(e: StorageEvent) {
  if (e.key === STORE) read.value = new Set(loadSaved() ?? []) // marqué lu dans un autre onglet
}
onMounted(() => {
  reduceMotion.value = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKey)
  window.addEventListener('storage', onStorage)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKey)
  window.removeEventListener('storage', onStorage)
})

const label = computed(() => unread.value ? `Notifications, ${unread.value} non lue${unread.value > 1 ? 's' : ''}` : 'Notifications')
function open1(i: Incident) { markRead(i.id); close() }
</script>

<template>
  <div ref="root" class="bell">
    <button ref="button" type="button" class="bell-btn" :aria-label="label" :aria-expanded="open" aria-controls="notif-panel" @click="open = !open">
      <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M6 9a6 6 0 1 1 12 0c0 6 2.5 7.5 2.5 7.5h-17S6 15 6 9Z" />
        <path d="M10 20a2 2 0 0 0 4 0" />
      </svg>
      <span v-if="unread" class="count num" aria-hidden="true">{{ unread > 9 ? '9+' : unread }}</span>
    </button>

    <section v-if="open" id="notif-panel" class="panel" aria-label="Notifications">
      <header class="panel-head">
        <h2>Notifications</h2>
        <button type="button" class="link" :disabled="!unread" @click="markAll">Tout marquer comme lu</button>
      </header>
      <ul v-if="list.length" class="items">
        <li v-for="i in list" :key="i.id" :class="[i.kind, { unread: !read.has(i.id) }]">
          <NuxtLink :to="`/monitors/${i.monitor_id}`" class="item" @click="open1(i)">
            <span class="dot" aria-hidden="true" />
            <span class="body">
              <strong>{{ i.kind === 'slow' ? 'Lenteur' : 'Panne' }} : {{ i.monitor_name }}</strong>
              <span class="detail">{{ i.domain }}{{ i.last_error ? ` · ${i.last_error}` : '' }}</span>
              <span class="when">
                <ClientOnly>{{ fmtAgo(i.started_at, now) }}</ClientOnly>
                · {{ i.resolved_at ? 'résolu' : 'en cours' }}
              </span>
            </span>
          </NuxtLink>
          <button v-if="!read.has(i.id)" type="button" class="check" :aria-label="`Marquer comme lu : ${i.monitor_name}`" title="Marquer comme lu" @click="markRead(i.id)">
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5" /></svg>
          </button>
        </li>
      </ul>
      <p v-else class="empty-n">Aucune notification pour l'instant.</p>
      <footer class="panel-foot">
        <NuxtLink :to="{ path: '/incidents', query: { status: 'all', range: '30d' } }" @click="close()">Voir toutes les notifications</NuxtLink>
      </footer>
    </section>

    <ClientOnly>
      <Teleport to="body">
        <div class="toasts" aria-live="polite">
          <div v-for="t in toasts" :key="t.id" class="toast" :class="t.kind" role="status">
            <NuxtLink :to="`/monitors/${t.monitorId}`" class="toast-body" @click="markRead(t.id); dismiss(t.id)">
              <strong>{{ t.title }}</strong>
              <span>{{ t.text }}</span>
            </NuxtLink>
            <button type="button" class="toast-close" aria-label="Fermer la notification" @click="dismiss(t.id)">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
            </button>
            <span class="progress" aria-hidden="true">
              <span class="bar" :style="{ animationDuration: `${TOAST_MS}ms` }" @animationend="dismiss(t.id)" />
            </span>
          </div>
        </div>
      </Teleport>
    </ClientOnly>
  </div>
</template>

<style scoped>
.bell { position: relative; }
.bell-btn {
  position: relative; display: grid; place-items: center; width: 38px; height: 34px; padding: 0; cursor: pointer;
  color: var(--ink-2); background: none; border: 1px solid transparent; border-radius: var(--radius);
  transition: color 150ms, background-color 150ms;
}
.bell-btn:hover, .bell-btn[aria-expanded='true'] { color: var(--ink); background: var(--surface-2); }
.count {
  position: absolute; top: 0; right: 0; min-width: 17px; height: 17px; padding: 0 4px; display: grid; place-items: center;
  font-size: 0.6875rem; font-weight: 700; line-height: 1; color: var(--paper); background: var(--down); border-radius: 9px;
  box-shadow: var(--glow-down);
}

.panel {
  position: absolute; top: calc(100% + 8px); right: 0; z-index: 30; width: min(380px, calc(100vw - 24px));
  background: var(--surface); border: 1px solid var(--line); border-radius: 10px;
  box-shadow: 0 12px 32px rgb(0 0 0 / 0.6); overflow: hidden;
}
.panel-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 14px; border-bottom: 1px solid var(--line); }
.panel-head h2 { font-family: var(--font-mono); font-size: var(--step-0); }
.link { font: inherit; font-size: var(--step--1); color: var(--focus); background: none; border: 0; padding: 2px 0; cursor: pointer; }
.link:hover:not(:disabled) { text-decoration: underline; }
.link:disabled { color: var(--ink-3); cursor: default; }
.items { list-style: none; margin: 0; padding: 0; max-height: min(420px, 60vh); overflow-y: auto; }
.items li { display: flex; align-items: flex-start; border-bottom: 1px solid var(--line-soft); }
.item { flex: 1; min-width: 0; display: flex; gap: 12px; padding: 12px 6px 12px 14px; color: var(--ink-2); text-decoration: none; }
.item:hover { background: var(--surface-2); }
.dot { width: 9px; height: 9px; margin-top: 7px; flex: none; border-radius: 50%; background: transparent; border: 2px solid var(--nodata); }
.body { display: grid; gap: 2px; min-width: 0; }
.body strong { font-weight: 500; overflow-wrap: anywhere; }
.detail { font-size: var(--step--1); overflow-wrap: anywhere; }
.when { font-size: var(--step--1); color: var(--ink-3); }
/* Non lue : pastille pleine et lumineuse, titre en clair. Lue : tout s'éteint. */
.unread .item { color: var(--ink); }
.unread .body strong { font-weight: 600; }
.unread.down .dot { background: var(--down); border-color: var(--down); box-shadow: var(--glow-down); }
.unread.slow .dot { background: var(--degraded); border-color: var(--degraded); box-shadow: var(--glow-degraded); }
.check {
  flex: none; width: 36px; height: 36px; margin: 8px 8px 0 0; display: grid; place-items: center; cursor: pointer;
  color: var(--ink-3); background: none; border: 0; border-radius: var(--radius);
}
.check:hover { color: var(--ink); background: var(--surface-2); }
.empty-n { margin: 0; padding: 28px 14px; text-align: center; color: var(--ink-2); }
.panel-foot { padding: 10px 14px; border-top: 1px solid var(--line); text-align: center; }
.panel-foot a { font-size: var(--step--1); color: var(--ink); }

/* Fenêtres temporaires, en haut à droite sous le bandeau. */
.toasts { position: fixed; top: 68px; right: 16px; z-index: 50; display: grid; gap: 10px; width: min(380px, calc(100vw - 32px)); pointer-events: none; }
.toast {
  position: relative; pointer-events: auto; overflow: hidden; padding: 14px 44px 18px 16px;
  background: var(--surface); border: 1px solid var(--line); border-radius: 10px;
  box-shadow: 0 12px 32px rgb(0 0 0 / 0.6); animation: slide-in 220ms ease-out;
}
.toast.down { --accent: var(--down); border-color: color-mix(in srgb, var(--down) 55%, var(--line)); }
.toast.slow { --accent: var(--degraded); border-color: color-mix(in srgb, var(--degraded) 55%, var(--line)); }
.toast-body { display: grid; gap: 2px; color: var(--ink-2); text-decoration: none; }
.toast-body strong { color: var(--ink); font-weight: 600; overflow-wrap: anywhere; }
.toast-body span { font-size: var(--step--1); overflow-wrap: anywhere; }
.toast-body:hover strong { text-decoration: underline; }
.toast-close {
  position: absolute; top: 10px; right: 10px; width: 28px; height: 28px; display: grid; place-items: center; cursor: pointer;
  color: var(--ink-3); background: none; border: 0; border-radius: var(--radius);
}
.toast-close:hover { color: var(--ink); background: var(--surface-2); }
/* Barre de temps restant : elle se vide pendant l'affichage et s'arrête quand la souris est dessus. */
.progress { position: absolute; left: 0; right: 0; bottom: 0; height: 4px; background: var(--line-soft); }
.bar { display: block; height: 100%; background: var(--accent); transform-origin: left; animation: drain linear forwards; }
.toast:hover .bar, .toast:focus-within .bar { animation-play-state: paused; }
@keyframes drain { from { transform: scaleX(1); } to { transform: scaleX(0); } }
@keyframes slide-in { from { opacity: 0; transform: translateX(16px); } to { opacity: 1; transform: none; } }
</style>

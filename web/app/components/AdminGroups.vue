<script setup lang="ts">
// Gestion des groupes : la liste de tous les groupes (choisir, supprimer, créer), puis deux rectangles, « Domaines » et le
// groupe choisi, avec une flèche pour ajouter les domaines sélectionnés au groupe et une pour les en retirer.
import type { DomainSummary, Group } from '~/utils/types'

const L = adminLabels.groups
const { api } = useAdmin()
const { data: domains, error: dErr } = useApi<DomainSummary[]>('/api/domains')
const { data: groups, error: gErr, refresh } = useApi<Group[]>('/api/groups')

const chosenId = ref<string | null>(null)
const chosen = computed(() => (groups.value ?? []).find(g => g.id === chosenId.value) ?? null)
// Sans choix (ou si le groupe choisi a disparu), le premier groupe est ouvert.
watchEffect(() => {
  const list = groups.value ?? []
  if (!chosen.value) chosenId.value = list[0]?.id ?? null
})

const sorted = computed(() => [...(domains.value ?? [])].sort((a, b) => a.name.localeCompare(b.name, 'fr', { numeric: true })))
const inGroup = computed(() => new Set(chosen.value?.domain_ids ?? []))
const outside = computed(() => sorted.value.filter(d => !inGroup.value.has(d.id)))
const inside = computed(() => sorted.value.filter(d => inGroup.value.has(d.id)))
// Recherche dans chaque rectangle : seuls les domaines affichés se sélectionnent et se déplacent.
const searchOut = ref('')
const searchIn = ref('')
const matching = (list: DomainSummary[], q: string) => {
  const t = q.trim().toLowerCase()
  return t ? list.filter(d => d.name.toLowerCase().includes(t)) : list
}
const outsideShown = computed(() => matching(outside.value, searchOut.value))
const insideShown = computed(() => matching(inside.value, searchIn.value))

// Sélection de chaque rectangle. Changer de groupe ou déplacer des domaines la vide.
const pickedOut = ref<string[]>([])
const pickedIn = ref<string[]>([])
watch(chosenId, () => { pickedOut.value = []; pickedIn.value = []; searchOut.value = ''; searchIn.value = '' })
// Un domaine sélectionné puis masqué par la recherche n'est plus sélectionné.
const selOut = computed(() => outsideShown.value.filter(d => pickedOut.value.includes(d.id)).map(d => d.id))
const selIn = computed(() => insideShown.value.filter(d => pickedIn.value.includes(d.id)).map(d => d.id))
const flip = (list: string[], id: string) => (list.includes(id) ? list.filter(x => x !== id) : [...list, id])
const toggleOut = (id: string) => { pickedOut.value = flip(pickedOut.value, id) }
const toggleIn = (id: string) => { pickedIn.value = flip(pickedIn.value, id) }

const busy = ref(false)
const message = ref('')
const failed = ref(false)
async function run<T>(job: () => Promise<T>, done?: string): Promise<T | undefined> {
  busy.value = true
  message.value = ''
  failed.value = false
  try {
    const r = await job()
    await refresh()
    if (done) message.value = done
    return r
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    busy.value = false
  }
}

const name = ref('')
async function create() {
  const created = await run(() => api<Group>('groups', { method: 'POST', body: { name: name.value } }))
  if (created) {
    message.value = L.created(created.name)
    name.value = ''
    chosenId.value = created.id
  }
}

const asking = ref<string | null>(null) // groupe dont on demande la confirmation de suppression
const renaming = ref<string | null>(null) // groupe en cours de renommage
const renameValue = ref('')
function startRename(g: Group) {
  asking.value = null
  renaming.value = g.id
  renameValue.value = g.name
  nextTick(() => document.getElementById(`rename-${g.id}`)?.focus()) // le clavier écrit tout de suite, Échap annule
}
async function rename(g: Group) {
  const done = await run(() => api<Group>(`groups/${g.id}`, { method: 'PATCH', body: { name: renameValue.value } }))
  if (done) { message.value = L.renamed(g.name, done.name); renaming.value = null }
}
async function remove(g: Group) {
  await run(() => api(`groups/${g.id}`, { method: 'DELETE' }), L.removed(g.name))
  asking.value = null
}

// Les flèches envoient la liste complète des domaines du groupe.
async function move(add: boolean) {
  const g = chosen.value
  if (!g) return
  const picked = add ? selOut.value : selIn.value
  const next = add ? [...g.domain_ids, ...picked] : g.domain_ids.filter(id => !picked.includes(id))
  await run(() => api(`groups/${g.id}/domains`, { method: 'PUT', body: { domain_ids: next } }))
  if (!failed.value) { pickedOut.value = pickedOut.value.filter(id => !picked.includes(id)); pickedIn.value = pickedIn.value.filter(id => !picked.includes(id)) }
}
</script>

<template>
  <div class="groups">
    <p v-if="dErr || gErr" class="msg down-t" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!groups || !domains" />
    <template v-else>
      <section class="card" aria-labelledby="g-list">
        <h2 id="g-list" class="card-title">{{ L.listTitle }}</h2>
        <p v-if="!groups.length" class="muted empty">{{ L.empty }}</p>
        <ul v-else class="list">
          <li v-for="g in groups" :key="g.id" class="item" :class="{ on: g.id === chosenId }">
            <form v-if="renaming === g.id" class="renaming" @submit.prevent="rename(g)">
              <input :id="`rename-${g.id}`" v-model="renameValue" type="text" class="input" :aria-label="L.renameLabel(g.name)" required maxlength="60" autocomplete="off" @keydown.esc="renaming = null">
              <button type="submit" class="btn primary" :disabled="busy || !renameValue.trim()">{{ L.renameSave }}</button>
              <button type="button" class="btn" @click="renaming = null">{{ L.cancel }}</button>
            </form>
            <template v-else>
              <button type="button" class="pick" :aria-pressed="g.id === chosenId" :aria-label="L.open(g.name)" @click="chosenId = g.id">
                <strong>{{ g.name }}</strong>
                <span class="muted">{{ L.members(g.domain_ids.length) }}</span>
              </button>
              <div v-if="asking === g.id" class="ask">
                <span>{{ L.removeAsk(g.name) }}</span>
                <button type="button" class="btn danger" :disabled="busy" @click="remove(g)">{{ L.removeConfirm }}</button>
                <button type="button" class="btn" @click="asking = null">{{ L.cancel }}</button>
              </div>
              <div v-else class="acts">
                <button type="button" class="btn" :disabled="busy" @click="startRename(g)">{{ L.rename }}</button>
                <button type="button" class="btn" :disabled="busy" @click="asking = g.id; renaming = null">{{ L.remove }}</button>
              </div>
            </template>
          </li>
        </ul>
        <form class="create" @submit.prevent="create">
          <label class="field">
            <span>{{ L.name }}</span>
            <input v-model="name" type="text" class="input" :placeholder="L.namePlaceholder" required maxlength="60" autocomplete="off">
          </label>
          <button type="submit" class="btn primary" :disabled="busy || !name.trim()">{{ busy ? L.creating : L.create }}</button>
        </form>
        <p v-if="message" class="msg" :class="failed ? 'down-t' : 'up-t'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
      </section>

      <section class="card" aria-labelledby="g-move">
        <h2 id="g-move" class="card-title">{{ chosen ? L.inGroup(chosen.name) : L.domains }}</h2>
        <p v-if="!chosen" class="muted empty">{{ L.pick }}</p>
        <p v-else-if="!sorted.length" class="muted empty">{{ L.noDomains }}</p>
        <template v-else>
          <p class="muted help">{{ L.moveHelp }}</p>
          <div class="shuttle">
            <div class="box">
              <div class="box-head">
                <strong>{{ L.domains }}</strong>
                <span class="muted">{{ L.domainsHint }} · {{ searchOut.trim() ? L.shownOf(outsideShown.length, outside.length) : outside.length }}<template v-if="selOut.length"> · {{ L.selected(selOut.length) }}</template></span>
                <input v-if="outside.length" v-model="searchOut" type="search" class="input find" :placeholder="L.search" :aria-label="`${L.search} : ${L.domains}`">
              </div>
              <p v-if="!outside.length" class="muted empty">{{ L.emptyDomains }}</p>
              <p v-else-if="!outsideShown.length" class="muted empty">{{ L.noMatch }}</p>
              <ul v-else class="doms" :aria-label="L.domains">
                <li v-for="d in outsideShown" :key="d.id">
                  <button type="button" class="dom" :aria-pressed="pickedOut.includes(d.id)" :disabled="busy" @click="toggleOut(d.id)">{{ d.name }}</button>
                </li>
              </ul>
            </div>

            <div class="arrows">
              <button type="button" class="btn arrow" :disabled="busy || !selOut.length" :title="L.add" :aria-label="L.add" @click="move(true)">
                <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 12h16M14 6l6 6-6 6" /></svg>
              </button>
              <button type="button" class="btn arrow" :disabled="busy || !selIn.length" :title="L.take" :aria-label="L.take" @click="move(false)">
                <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 12H4M10 6l-6 6 6 6" /></svg>
              </button>
            </div>

            <div class="box">
              <div class="box-head">
                <strong>{{ chosen.name }}</strong>
                <span class="muted">{{ searchIn.trim() ? L.shownOf(insideShown.length, inside.length) : L.members(inside.length) }}<template v-if="selIn.length"> · {{ L.selected(selIn.length) }}</template></span>
                <input v-if="inside.length" v-model="searchIn" type="search" class="input find" :placeholder="L.search" :aria-label="`${L.search} : ${chosen.name}`">
              </div>
              <p v-if="!inside.length" class="muted empty">{{ L.emptyGroup }}</p>
              <p v-else-if="!insideShown.length" class="muted empty">{{ L.noMatch }}</p>
              <ul v-else class="doms" :aria-label="chosen.name">
                <li v-for="d in insideShown" :key="d.id">
                  <button type="button" class="dom" :aria-pressed="pickedIn.includes(d.id)" :disabled="busy" @click="toggleIn(d.id)">{{ d.name }}</button>
                </li>
              </ul>
            </div>
          </div>
        </template>
      </section>
    </template>
  </div>
</template>

<style scoped>
.groups { display: grid; gap: 24px; }
.card { display: grid; gap: 14px; padding: 18px 20px; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); }
.card-title { margin: 0; font-size: var(--step-1); }
.empty, .help { margin: 0; }
.list { list-style: none; margin: 0; padding: 0; display: grid; border: 1px solid var(--line-soft); border-radius: var(--radius); }
.item { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 8px 16px; padding: 6px 8px 6px 6px; }
.item + .item { border-top: 1px solid var(--line-soft); }
.item.on { background: var(--surface-2); }
.pick { display: grid; gap: 1px; flex: 1 1 200px; min-width: 0; text-align: left; font: inherit; color: inherit; background: none; border: 0; padding: 6px 10px; border-radius: var(--radius); cursor: pointer; }
.pick:hover { background: var(--surface-2); }
.pick:focus-visible { outline: 2px solid var(--focus); outline-offset: 1px; }
.pick .muted { font-size: var(--step--1); }
.ask, .acts, .renaming { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.renaming { flex: 1 1 100%; padding: 4px 4px 4px 6px; }
.renaming .input { flex: 1 1 220px; max-width: 360px; }
.ask span { font-size: var(--step--1); }
.create { display: flex; flex-wrap: wrap; align-items: end; gap: 12px; }
.field { display: grid; gap: 4px; font-size: var(--step--1); color: var(--ink-2); flex: 1 1 240px; max-width: 360px; }

.shuttle { display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); gap: 14px; align-items: stretch; }
.box { display: grid; grid-template-rows: auto minmax(0, 1fr); border: 1px solid var(--line); border-radius: var(--radius); background: var(--paper); min-height: 220px; }
.box-head { display: grid; gap: 2px; padding: 10px 14px; border-bottom: 1px solid var(--line-soft); }
.box-head .muted { font-size: var(--step--1); }
.find { margin-top: 6px; font-size: var(--step--1); padding: 6px 10px; }
.box > .empty { padding: 14px; }
.doms { list-style: none; margin: 0; padding: 4px; max-height: 420px; overflow-y: auto; display: grid; align-content: start; gap: 1px; }
.dom {
  display: flex; align-items: center; gap: 10px; width: 100%; text-align: left; font: inherit; font-family: var(--font-mono); font-size: var(--step--1);
  color: var(--ink); background: none; border: 0; border-radius: 4px; padding: 7px 10px; cursor: pointer; overflow-wrap: anywhere;
}
.dom::before { content: ''; flex: none; width: 14px; height: 14px; border: 1.5px solid var(--ink-3); border-radius: 3px; }
.dom:hover:not(:disabled) { background: var(--surface-2); }
.dom[aria-pressed='true'] { background: var(--surface-2); }
.dom[aria-pressed='true']::before { background: var(--ink) center / 10px no-repeat url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 10 10'%3E%3Cpath d='M1.5 5.2 4 7.6 8.5 2.6' fill='none' stroke='%23000' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E"); border-color: var(--ink); }
.dom:focus-visible { outline: 2px solid var(--focus); outline-offset: -2px; }
.dom:disabled { cursor: wait; opacity: 0.6; }
.arrows { display: flex; flex-direction: column; justify-content: center; gap: 10px; }
.arrow { display: grid; place-items: center; width: 48px; height: 48px; padding: 0; }
.up-t { color: var(--up); }
.down-t { color: var(--down); }
.msg { margin: 0; font-weight: 600; overflow-wrap: anywhere; }
@media (max-width: 760px) {
  .item > .btn, .item > .ask { margin-left: 10px; } /* sous le nom, aligné avec lui */
  .shuttle { grid-template-columns: minmax(0, 1fr); }
  .arrows { flex-direction: row; justify-content: center; }
  .arrow svg { transform: rotate(90deg); }
}
</style>

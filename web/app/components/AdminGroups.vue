<script setup lang="ts">
// Gestion des groupes : la liste de tous les groupes (choisir, renommer, supprimer, créer), puis deux rectangles, « Domaines »
// et le groupe choisi, avec une flèche pour ajouter les domaines sélectionnés au groupe et une pour les en retirer. Les
// flèches préparent le groupe : « Enregistrer les domaines » l'enregistre, et une notification le confirme.
import type { DomainSummary, Group, GroupAlerts, GroupRule } from '~/utils/types'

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
// Brouillons : les domaines d'un groupe tels que les flèches les ont mis, tant qu'ils ne sont pas enregistrés.
const drafts = reactive<Record<string, string[]>>({})
const sameSet = (a: string[], b: string[]) => a.length === b.length && a.every(x => b.includes(x))
const membersOf = (g: Group) => drafts[g.id] ?? g.domain_ids
const dirtyOf = (g: Group) => drafts[g.id] !== undefined && !sameSet(drafts[g.id]!, g.domain_ids)
function setDraft(g: Group, next: string[]) {
  if (sameSet(next, g.domain_ids)) delete drafts[g.id]
  else drafts[g.id] = next
}
const members = computed(() => (chosen.value ? membersOf(chosen.value) : []))
const dirty = computed(() => !!chosen.value && dirtyOf(chosen.value))
const anyDirty = computed(() => (groups.value ?? []).some(dirtyOf))
const inGroup = computed(() => new Set(members.value))
const outside = computed(() => sorted.value.filter(d => !inGroup.value.has(d.id)))
const inside = computed(() => sorted.value.filter(d => inGroup.value.has(d.id)))
// Sélection de chaque rectangle. Changer de groupe la vide.
const pickedOut = ref<string[]>([])
const pickedIn = ref<string[]>([])
// Recherche dans chaque rectangle. Un domaine sélectionné reste affiché même quand la recherche change : on peut chercher,
// sélectionner, chercher autre chose, sélectionner, puis cliquer sur la flèche une seule fois.
const searchOut = ref('')
const searchIn = ref('')
const matching = (list: DomainSummary[], q: string) => {
  const t = q.trim().toLowerCase()
  return t ? list.filter(d => d.name.toLowerCase().includes(t)) : list
}
const matchOut = computed(() => matching(outside.value, searchOut.value)) // ceux qui correspondent à la recherche
const matchIn = computed(() => matching(inside.value, searchIn.value))
const shownWith = (list: DomainSummary[], match: DomainSummary[], picked: string[]) => {
  const ids = new Set(match.map(d => d.id))
  return list.filter(d => ids.has(d.id) || picked.includes(d.id)) // la liste garde son ordre
}
const outsideShown = computed(() => shownWith(outside.value, matchOut.value, pickedOut.value))
const insideShown = computed(() => shownWith(inside.value, matchIn.value, pickedIn.value))
watch(chosenId, () => { pickedOut.value = []; pickedIn.value = []; searchOut.value = ''; searchIn.value = '' })
// Les domaines sélectionnés sont tous affichés : ce sont ceux que la flèche déplace.
const selOut = computed(() => outside.value.filter(d => pickedOut.value.includes(d.id)).map(d => d.id))
const selIn = computed(() => inside.value.filter(d => pickedIn.value.includes(d.id)).map(d => d.id))
const flip = (list: string[], id: string) => (list.includes(id) ? list.filter(x => x !== id) : [...list, id])
const toggleOut = (id: string) => { pickedOut.value = flip(pickedOut.value, id) }
const toggleIn = (id: string) => { pickedIn.value = flip(pickedIn.value, id) }
// « Tout sélectionner » : les domaines qui correspondent à la recherche ; un second clic les désélectionne (les autres
// domaines déjà sélectionnés ne bougent pas).
const allOut = computed(() => matchOut.value.length > 0 && matchOut.value.every(d => pickedOut.value.includes(d.id)))
const allIn = computed(() => matchIn.value.length > 0 && matchIn.value.every(d => pickedIn.value.includes(d.id)))
const withAll = (picked: string[], match: DomainSummary[], all: boolean) => {
  const ids = match.map(d => d.id)
  return all ? picked.filter(id => !ids.includes(id)) : [...new Set([...picked, ...ids])]
}
const toggleAllOut = () => { pickedOut.value = withAll(pickedOut.value, matchOut.value, allOut.value) }
const toggleAllIn = () => { pickedIn.value = withAll(pickedIn.value, matchIn.value, allIn.value) }

const busy = ref(false)
const { message, failed } = useFeedback() // les résultats s'affichent en notification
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
  delete drafts[g.id]
  delete alertDrafts[g.id]
  asking.value = null
}

// Les flèches ne font que préparer le groupe : rien n'est enregistré avant « Enregistrer les domaines ».
function move(add: boolean) {
  const g = chosen.value
  if (!g) return
  const picked = add ? selOut.value : selIn.value
  const now = membersOf(g)
  setDraft(g, add ? [...now, ...picked] : now.filter(id => !picked.includes(id)))
  pickedOut.value = pickedOut.value.filter(id => !picked.includes(id))
  pickedIn.value = pickedIn.value.filter(id => !picked.includes(id))
}
async function saveDomains() {
  const g = chosen.value
  if (!g || !dirty.value) return
  const known = new Set((domains.value ?? []).map(d => d.id)) // un domaine supprimé entre-temps n'est pas renvoyé
  const next = membersOf(g).filter(id => known.has(id))
  const done = await run(() => api<Group>(`groups/${g.id}/domains`, { method: 'PUT', body: { domain_ids: next } }))
  if (done) { delete drafts[g.id]; message.value = L.domainsSaved(g.name, next.length) }
}
function cancelChanges() {
  if (chosen.value) delete drafts[chosen.value.id]
  pickedOut.value = []
  pickedIn.value = []
}

// Alertes du groupe : un brouillon par groupe, enregistré par son propre bouton.
const alertDrafts = reactive<Record<string, GroupAlerts>>({})
const alertsOf = (g: Group): GroupAlerts => alertDrafts[g.id] ?? g.alerts
const sameAlerts = (a: GroupAlerts, b: GroupAlerts) => (Object.keys(a) as (keyof GroupAlerts)[]).every(k => a[k] === b[k])
const alertsDirtyOf = (g: Group) => alertDrafts[g.id] !== undefined && !sameAlerts(alertDrafts[g.id]!, g.alerts)
const alertsDirty = computed(() => !!chosen.value && alertsDirtyOf(chosen.value))
const alerts = computed(() => (chosen.value ? alertsOf(chosen.value) : null))
function editAlerts(patch: Partial<GroupAlerts>) {
  const g = chosen.value
  if (!g) return
  const next = { ...alertsOf(g), ...patch }
  if (sameAlerts(next, g.alerts)) delete alertDrafts[g.id]
  else alertDrafts[g.id] = next
}
const setRule = (key: 'down_domain' | 'down_group' | 'slow_domain' | 'slow_group', rule: GroupRule) => editAlerts({ [key]: rule })
async function saveAlerts() {
  const g = chosen.value
  if (!g || !alertsDirty.value) return
  const done = await run(() => api<Group>(`groups/${g.id}/alerts`, { method: 'PUT', body: alertsOf(g) }))
  if (done) { delete alertDrafts[g.id]; message.value = L.alertsSaved(g.name) }
}

// Des modifications non enregistrées ne se perdent pas sans prévenir.
const anyUnsaved = computed(() => anyDirty.value || (groups.value ?? []).some(alertsDirtyOf))
onBeforeRouteLeave(() => !anyUnsaved.value || window.confirm(L.leave))
const warnUnload = (e: BeforeUnloadEvent) => { if (anyUnsaved.value) e.preventDefault() }
onMounted(() => window.addEventListener('beforeunload', warnUnload))
onBeforeUnmount(() => window.removeEventListener('beforeunload', warnUnload))
</script>

<template>
  <div class="groups">
    <p v-if="dErr || gErr" class="err" role="alert">{{ adminLabels.common.error }}</p>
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
                <span class="muted">{{ L.members(membersOf(g).length) }}<template v-if="dirtyOf(g)"> · <em class="unsaved">{{ L.unsavedShort }}</em></template></span>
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
                <div v-if="outside.length" class="tools">
                  <input v-model="searchOut" type="search" class="input find" :placeholder="L.search" :aria-label="`${L.search} : ${L.domains}`">
                  <button type="button" class="btn all" :disabled="busy || !matchOut.length" @click="toggleAllOut">{{ allOut ? L.deselectAll : L.selectAll }}</button>
                </div>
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
                <div v-if="inside.length" class="tools">
                  <input v-model="searchIn" type="search" class="input find" :placeholder="L.search" :aria-label="`${L.search} : ${chosen.name}`">
                  <button type="button" class="btn all" :disabled="busy || !matchIn.length" @click="toggleAllIn">{{ allIn ? L.deselectAll : L.selectAll }}</button>
                </div>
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
          <div class="save-row">
            <button type="button" class="btn primary" :disabled="busy || !dirty" @click="saveDomains">{{ busy ? L.saving : L.saveDomains }}</button>
            <button v-if="dirty" type="button" class="btn" :disabled="busy" @click="cancelChanges">{{ L.cancelChanges }}</button>
            <span v-if="dirty" class="unsaved-note">{{ L.unsaved }}</span>
          </div>
        </template>
      </section>

      <section v-if="chosen && alerts" class="card" aria-labelledby="g-alerts">
        <h2 id="g-alerts" class="card-title">{{ L.alertsTitle(chosen.name) }}</h2>
        <p class="muted help">{{ L.alertsIntro }}</p>
        <div class="rules">
          <div class="rule-block">
            <label class="check"><input type="checkbox" :checked="alerts.down" :disabled="busy" @change="editAlerts({ down: ($event.target as HTMLInputElement).checked })"> {{ L.alertDown }}</label>
            <fieldset class="rule">
              <legend>{{ L.ruleDomainDown }}</legend>
              <label><input type="radio" :name="`dd-${chosen.id}`" :checked="alerts.down_domain === 'any'" :disabled="busy" @change="setRule('down_domain', 'any')"> {{ L.domainAny }}</label>
              <label><input type="radio" :name="`dd-${chosen.id}`" :checked="alerts.down_domain === 'all'" :disabled="busy" @change="setRule('down_domain', 'all')"> {{ L.domainAll }}</label>
            </fieldset>
            <fieldset class="rule">
              <legend>{{ L.ruleGroupDown }}</legend>
              <label><input type="radio" :name="`dg-${chosen.id}`" :checked="alerts.down_group === 'any'" :disabled="busy" @change="setRule('down_group', 'any')"> {{ L.groupAny }}</label>
              <label><input type="radio" :name="`dg-${chosen.id}`" :checked="alerts.down_group === 'all'" :disabled="busy" @change="setRule('down_group', 'all')"> {{ L.groupAll }}</label>
            </fieldset>
          </div>
          <div class="rule-block">
            <label class="check"><input type="checkbox" :checked="alerts.slow" :disabled="busy" @change="editAlerts({ slow: ($event.target as HTMLInputElement).checked })"> {{ L.alertSlow }}</label>
            <fieldset class="rule">
              <legend>{{ L.ruleDomainSlow }}</legend>
              <label><input type="radio" :name="`sd-${chosen.id}`" :checked="alerts.slow_domain === 'any'" :disabled="busy" @change="setRule('slow_domain', 'any')"> {{ L.domainAny }}</label>
              <label><input type="radio" :name="`sd-${chosen.id}`" :checked="alerts.slow_domain === 'all'" :disabled="busy" @change="setRule('slow_domain', 'all')"> {{ L.domainAll }}</label>
            </fieldset>
            <fieldset class="rule">
              <legend>{{ L.ruleGroupSlow }}</legend>
              <label><input type="radio" :name="`sg-${chosen.id}`" :checked="alerts.slow_group === 'any'" :disabled="busy" @change="setRule('slow_group', 'any')"> {{ L.groupAny }}</label>
              <label><input type="radio" :name="`sg-${chosen.id}`" :checked="alerts.slow_group === 'all'" :disabled="busy" @change="setRule('slow_group', 'all')"> {{ L.groupAll }}</label>
            </fieldset>
          </div>
        </div>
        <p class="muted help">{{ L.alertsHelp }}</p>
        <div class="save-row">
          <button type="button" class="btn primary" :disabled="busy || !alertsDirty" @click="saveAlerts">{{ busy ? L.saving : L.saveAlerts }}</button>
          <button v-if="alertsDirty" type="button" class="btn" :disabled="busy" @click="delete alertDrafts[chosen.id]">{{ L.cancelChanges }}</button>
          <span v-if="alertsDirty" class="unsaved-note">{{ L.alertsUnsaved }}</span>
        </div>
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
.tools { display: flex; gap: 8px; margin-top: 6px; }
.find { flex: 1; min-width: 0; font-size: var(--step--1); padding: 6px 10px; }
.all { flex: none; padding: 5px 10px; font-size: var(--step--1); }
.save-row { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 12px; }
.unsaved { font-style: normal; color: var(--degraded); }
.unsaved-note { font-size: var(--step--1); color: var(--degraded); }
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
.err { margin: 0; color: var(--down); font-weight: 600; }
.rules { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 18px; }
.rule-block { display: grid; gap: 10px; align-content: start; padding: 14px 16px; border: 1px solid var(--line-soft); border-radius: var(--radius); background: var(--paper); }
.check { display: flex; align-items: center; gap: 8px; font-weight: 600; cursor: pointer; }
.rule { display: grid; gap: 4px; margin: 0; padding: 0; border: 0; }
.rule legend { padding: 0; margin-bottom: 4px; font-size: var(--step--1); color: var(--ink-2); }
.rule label { display: flex; align-items: center; gap: 8px; cursor: pointer; }
.rule input, .check input { accent-color: var(--ink); }
@media (max-width: 760px) {
  .item > .btn, .item > .ask { margin-left: 10px; } /* sous le nom, aligné avec lui */
  .shuttle { grid-template-columns: minmax(0, 1fr); }
  .arrows { flex-direction: row; justify-content: center; }
  .arrow svg { transform: rotate(90deg); }
}
</style>

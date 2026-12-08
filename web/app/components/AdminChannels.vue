<script setup lang="ts">
// Connecteurs d'alerte (webhook, Slack, Discord, Teams, Telegram, ntfy). L'adresse et les jetons ne sont jamais renvoyés par
// le serveur : à la modification, un champ laissé vide conserve la valeur enregistrée. « Tester » envoie un vrai message.
import type { Channel, ChannelKind, DomainSummary } from '~/utils/types'

const L = adminLabels.channels
const { api } = useAdmin()
const { data: list, error, refresh } = useAdminData<Channel[]>('channels')
const { data: domains } = useAdminData<DomainSummary[]>('domains')

type Draft = {
  id: string | null; name: string; kind: ChannelKind; enabled: boolean; all_domains: boolean; domain_ids: string[]
  url: string; token: string; secret: string; chat_id: string
}
const blank = (): Draft => ({ id: null, name: '', kind: 'slack', enabled: true, all_domains: true, domain_ids: [], url: '', token: '', secret: '', chat_id: '' })
const draft = ref<Draft | null>(null)
const asking = ref<string | null>(null) // connecteur dont on demande la confirmation de suppression
const message = ref('')
const failed = ref(false)
const busy = ref(false)
const testing = ref<string | null>(null) // 'form' ou l'identifiant d'un connecteur de la liste

const hasUrl = computed(() => draft.value?.kind !== 'telegram')
const isTelegram = computed(() => draft.value?.kind === 'telegram')
const tokenLabel = computed(() => (isTelegram.value ? L.tokenTelegram : L.tokenNtfy))
const tokenHelp = computed(() => (isTelegram.value ? L.tokenTelegramHelp : L.tokenNtfyHelp))
const hasToken = computed(() => draft.value?.kind === 'telegram' || draft.value?.kind === 'ntfy')

function open(c?: Channel) {
  message.value = ''
  asking.value = null
  draft.value = c
    ? { ...blank(), id: c.id, name: c.name, kind: c.kind, enabled: c.enabled, all_domains: c.all_domains, domain_ids: c.domains.map(d => d.id) }
    : blank()
}

// Seuls les champs remplis partent : à la modification, un champ vide garde la valeur enregistrée.
function configOf(d: Draft) {
  const all = { url: d.url, token: d.token, secret: d.secret, chat_id: d.chat_id }
  return Object.fromEntries(Object.entries(all).filter(([, v]) => v.trim() !== ''))
}

async function run(job: () => Promise<unknown>, done: string) {
  busy.value = true
  message.value = ''
  failed.value = false
  try {
    await job()
    await refresh()
    message.value = done
    return true
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
    return false
  } finally {
    busy.value = false
  }
}

async function save() {
  const d = draft.value!
  if (!d.all_domains && !d.domain_ids.length) {
    failed.value = true
    message.value = L.pickDomains
    return
  }
  const body = { name: d.name, kind: d.kind, enabled: d.enabled, all_domains: d.all_domains, domain_ids: d.all_domains ? [] : d.domain_ids, config: configOf(d) }
  const ok = await run(() => (d.id ? api(`channels/${d.id}`, { method: 'PATCH', body }) : api('channels', { method: 'POST', body })), L.saved)
  if (ok) draft.value = null
}

async function remove(c: Channel) {
  await run(() => api(`channels/${c.id}`, { method: 'DELETE' }), L.removed)
  asking.value = null
}

// Test : avec ce qui est saisi dans le formulaire, ou le connecteur enregistré (depuis la liste).
async function test(c?: Channel) {
  const d = draft.value
  testing.value = c ? c.id : 'form'
  message.value = ''
  failed.value = false
  try {
    const body = c ? { id: c.id, kind: c.kind, config: {} } : { id: d!.id ?? undefined, kind: d!.kind, config: configOf(d!) }
    const r = await api<{ ok: boolean; error?: string }>('channels/test', { method: 'POST', body })
    failed.value = !r.ok
    message.value = r.ok ? L.testOk : L.testFail + r.error
    if (c) await refresh()
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    testing.value = null
  }
}

const hasKeyProblem = computed(() => failed.value && /SECRETS_KEY/.test(message.value))
const scope = (c: Channel) => (c.all_domains ? L.allShort : L.domainsShort(c.domains.length))
</script>

<template>
  <section class="chans">
    <p class="muted lead">{{ L.intro }}</p>
    <p v-if="hasKeyProblem" class="msg down-t" role="alert">{{ L.noKey }}</p>

    <p v-if="error" class="msg down-t" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!list" />
    <template v-else>
      <p v-if="!list.length && !draft" class="muted">{{ L.empty }}</p>
      <ul v-if="list.length" class="list">
        <li v-for="c in list" :key="c.id" class="item">
          <div class="who">
            <strong>{{ c.name }}<span v-if="!c.enabled" class="tag">{{ L.paused }}</span></strong>
            <span class="muted">{{ L.kinds[c.kind] }}<template v-if="c.hint"> · {{ c.hint }}</template> · {{ scope(c) }}</span>
            <span v-if="c.last_error" class="down-t note">{{ c.last_error }}</span>
            <span v-else class="muted note">{{ L.lastSent }} : <LocalTime v-if="c.last_sent_at" :iso="c.last_sent_at" /><template v-else>{{ L.never }}</template></span>
          </div>
          <div v-if="asking === c.id" class="ask">
            <span>{{ L.removeAsk(c.name) }}</span>
            <button type="button" class="btn danger" :disabled="busy" @click="remove(c)">{{ L.removeConfirm }}</button>
            <button type="button" class="btn" @click="asking = null">{{ L.cancel }}</button>
          </div>
          <div v-else class="acts">
            <button type="button" class="btn" :disabled="testing !== null" @click="test(c)">{{ testing === c.id ? L.testing : L.test }}</button>
            <button type="button" class="btn" @click="open(c)">{{ L.edit }}</button>
            <button type="button" class="btn" @click="asking = c.id; draft = null">{{ L.remove }}</button>
          </div>
        </li>
      </ul>

      <form v-if="draft" class="form" @submit.prevent="save">
        <label class="field">
          <span>{{ L.name }}</span>
          <input v-model="draft.name" type="text" class="input" :placeholder="L.namePlaceholder" required maxlength="80" autocomplete="off">
        </label>
        <label class="field">
          <span>{{ L.kind }}</span>
          <select v-model="draft.kind" class="input" :disabled="!!draft.id">
            <option v-for="(label, k) in L.kinds" :key="k" :value="k">{{ label }}</option>
          </select>
        </label>
        <label v-if="hasUrl" class="field">
          <span>{{ L.url[draft.kind] }}</span>
          <input v-model="draft.url" type="text" class="input mono" :placeholder="draft.id ? L.keep : L.urlPlaceholder[draft.kind]"
                 :required="!draft.id" autocomplete="off" spellcheck="false">
          <span class="help">{{ L.urlHelp[draft.kind] }}</span>
        </label>
        <label v-if="hasToken" class="field">
          <span>{{ tokenLabel }}</span>
          <input v-model="draft.token" type="password" class="input mono" :required="isTelegram && !draft.id" autocomplete="new-password" spellcheck="false"
                 :placeholder="draft.id ? L.keep : ''">
          <span class="help">{{ tokenHelp }}</span>
        </label>
        <label v-if="isTelegram" class="field">
          <span>{{ L.chatId }}</span>
          <input v-model="draft.chat_id" type="text" class="input mono" :required="!draft.id" autocomplete="off" spellcheck="false"
                 :placeholder="draft.id ? L.keep : '-1001234567890'">
          <span class="help">{{ L.chatIdHelp }}</span>
        </label>
        <label v-if="draft.kind === 'webhook'" class="field">
          <span>{{ L.secret }}</span>
          <input v-model="draft.secret" type="password" class="input mono" autocomplete="new-password" spellcheck="false" :placeholder="draft.id ? L.keep : ''">
          <span class="help">{{ L.secretHelp }}</span>
        </label>

        <fieldset class="field scope">
          <legend>{{ L.domains }}</legend>
          <label class="check"><input v-model="draft.all_domains" type="radio" :value="true" name="scope"> {{ L.allDomains }}</label>
          <label class="check"><input v-model="draft.all_domains" type="radio" :value="false" name="scope"> {{ L.someDomains }}</label>
          <ul v-if="!draft.all_domains" class="doms">
            <li v-for="d in domains ?? []" :key="d.id">
              <label class="check"><input v-model="draft.domain_ids" type="checkbox" :value="d.id"> {{ d.name }}</label>
            </li>
          </ul>
        </fieldset>
        <label class="check"><input v-model="draft.enabled" type="checkbox"> {{ L.enabled }}</label>

        <div class="acts">
          <button type="submit" class="btn primary" :disabled="busy">{{ busy ? L.saving : L.save }}</button>
          <button type="button" class="btn" :disabled="testing !== null || (!draft.id && !(draft.url.trim() || draft.token.trim()))" @click="test()">{{ testing === 'form' ? L.testing : L.test }}</button>
          <button type="button" class="btn" @click="draft = null">{{ L.cancel }}</button>
        </div>
      </form>
      <div v-else class="acts"><button type="button" class="btn" @click="open()">{{ L.add }}</button></div>

      <p v-if="message && !hasKeyProblem" class="msg" :class="failed ? 'down-t' : 'up-t'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
    </template>
  </section>
</template>

<style scoped>
.chans { display: grid; gap: 14px; }
.lead { margin: 0; max-width: 66ch; }
.list { list-style: none; margin: 0; padding: 0; display: grid; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); }
.item { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 10px 16px; padding: 12px 16px; }
.item + .item { border-top: 1px solid var(--line-soft); }
.who { display: grid; gap: 2px; min-width: 0; }
.who .muted, .note { font-size: var(--step--1); overflow-wrap: anywhere; }
.tag { margin-left: 10px; padding: 1px 8px; border: 1px solid var(--line); border-radius: 999px; font-size: var(--step--1); font-weight: 400; color: var(--ink-2); }
.acts, .ask { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.ask span { font-size: var(--step--1); }
.form { display: grid; gap: 14px; max-width: 520px; padding: 16px; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); }
.field { display: grid; gap: 4px; font-size: var(--step--1); color: var(--ink-2); }
.help { color: var(--ink-2); max-width: 62ch; }
.scope { margin: 0; padding: 0; border: 0; min-width: 0; }
.scope legend { padding: 0; margin-bottom: 4px; }
.check { display: flex; align-items: center; gap: 8px; color: var(--ink); font-size: var(--step-0); }
.doms { list-style: none; margin: 6px 0 0; padding: 8px 12px; max-height: 14rem; overflow: auto; display: grid; gap: 4px; border: 1px solid var(--line); border-radius: var(--radius); }
.mono { font-family: var(--font-mono); font-size: var(--step--1); }
.up-t { color: var(--up); }
.down-t { color: var(--down); }
.msg { margin: 0; font-weight: 600; overflow-wrap: anywhere; }
</style>

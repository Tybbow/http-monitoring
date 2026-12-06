<script setup lang="ts">
// Abonnés aux alertes : la liste, l'ajout d'une adresse à tous les domaines, le retrait.
import type { MailSettings, Subscriber } from '~/utils/types'

const S = settingsLabels
const L = adminLabels.mail
useHead({ title: `Abonnés · ${S.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { data: settings } = useAdminData<MailSettings>('settings/mail')
const { data: subscribers, error, refresh } = useAdminData<Subscriber[]>('subscribers')
const { now } = useLiveState()

const removing = ref<string | null>(null)
const busy = ref(false)
const listError = ref('')
async function remove(id: string) {
  busy.value = true
  listError.value = ''
  try {
    await api(`subscribers/${id}`, { method: 'DELETE' })
    removing.value = null
    await refresh()
  } catch (e) {
    listError.value = apiError(e)
  } finally {
    busy.value = false
  }
}
const domainsOf = (s: Subscriber) => s.all_domains ? L.allDomains : s.domains.map(d => d.name).join(', ') || '—'
</script>

<template>
  <SettingsPanel title="Abonnés" :intro="L.subscribersIntro" :help="settingsHelp.abonnes">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!subscribers" />
    <template v-else>
      <div v-if="settings?.configured" class="sp-card">
        <div class="sp-card-head">Abonner une adresse</div>
        <div class="sp-card-body pad"><SubscribeForm all :label="L.subscribeAll" @done="refresh()" /></div>
      </div>

      <div class="sp-card">
        <div class="sp-card-head">{{ L.subscribers }} <span class="muted count">{{ L.addresses(subscribers.length) }}</span></div>
        <div v-if="subscribers.length" class="scroll">
          <table class="grid-table subs">
            <thead>
              <tr><th>{{ L.cols.address }}</th><th>{{ L.cols.state }}</th><th>{{ L.cols.domains }}</th><th>{{ L.cols.since }}</th><th /></tr>
            </thead>
            <tbody>
              <tr v-for="s in subscribers" :key="s.id">
                <td class="email">{{ s.email }}</td>
                <td :class="s.confirmed ? 'sp-ok' : 'sp-warn'">{{ s.confirmed ? L.confirmed : L.pending }}</td>
                <td>{{ domainsOf(s) }}</td>
                <td class="muted nowrap"><ClientOnly>{{ fmtAgo(s.created_at, now) }}</ClientOnly></td>
                <td class="r">
                  <span v-if="removing === s.id" class="acts">
                    <button type="button" class="btn danger" :disabled="busy" @click="remove(s.id)">{{ L.removeConfirm }}</button>
                    <button type="button" class="btn" :disabled="busy" @click="removing = null">{{ L.cancel }}</button>
                  </span>
                  <button v-else type="button" class="btn" @click="removing = s.id">{{ L.remove }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="empty none">{{ L.none }}</p>
        <p v-if="listError" class="sp-msg sp-bad pad-msg" role="alert">{{ listError }}</p>
      </div>
    </template>
  </SettingsPanel>
</template>

<style scoped>
.count { font-weight: 400; font-size: var(--step--1); }
.scroll { overflow-x: auto; padding: 0 18px 8px; }
.subs td { vertical-align: middle; }
.email { font-weight: 600; overflow-wrap: anywhere; }
.acts { display: inline-flex; gap: 8px; }
.r { text-align: right; }
.nowrap { white-space: nowrap; }
.none { margin: 0; padding: 18px; }
.pad-msg { padding: 0 18px 14px; }
</style>

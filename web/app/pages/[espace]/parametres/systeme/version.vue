<script setup lang="ts">
// Version installée et état du vérificateur de mesures (le service « checker »).
import type { AdminStats, SystemInfo } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Version et état · ${S.title} · Administration · ntwrkperf` })
const { data: sys, error } = useAdminData<SystemInfo>('admin/system')
const { data: st } = useAdminData<AdminStats>('admin/stats')
const { now } = useLiveState()

// Le checker écrit un battement toutes les 15 s : sans nouvelle depuis 3 minutes, il est arrêté. Les versions qui ne battent
// pas encore (premier démarrage après la mise à jour) se jugent à la dernière mesure : actif si elle date de moins de trois
// fois la fréquence de l'URL la plus rapide (60 s au moins).
const beat = computed(() => sys.value?.checker ?? null)
const checker = computed(() => {
  const b = beat.value
  if (b) {
    if (now.value - Date.parse(b.at) > 180_000) return { cls: 'sp-bad', text: 'Ne répond plus : vérifiez le service checker (docker compose logs checker).' }
    if (b.network_down_since) return { cls: 'sp-warn', text: 'Actif, mais son réseau est interrompu : les mesures en échec sont ignorées.' }
    return { cls: 'sp-ok', text: 'Actif' }
  }
  const s = st.value
  if (!s) return null
  if (!s.monitors.active) return { cls: 'sp-warn', text: 'Aucune URL active : rien à mesurer.' }
  if (!s.last_check_at) return { cls: 'sp-bad', text: 'Aucune mesure sur les dernières 24 h.' }
  const limit = Math.max(60, (s.fastest_interval_seconds ?? 60) * 3) * 1000
  return Date.parse(s.last_check_at) > now.value - limit
    ? { cls: 'sp-ok', text: 'Actif' }
    : { cls: 'sp-bad', text: 'Sans nouvelle mesure : vérifiez le service checker (docker compose logs checker).' }
})
</script>

<template>
  <SettingsPanel title="Version et état" intro="Ce qui est installé, et si les mesures continuent d'arriver." :help="settingsHelp.version">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!sys" />
    <template v-else>
      <div class="sp-card">
        <div class="sp-card-head">Installation</div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">Version</span><span class="sp-value">{{ sys.version }} <a href="https://github.com/Tybbow/ntwrkperf/releases" target="_blank" rel="noopener">Notes de version</a></span></div>
          <div class="sp-row"><span class="sp-label">Moteur (Go)</span><span class="sp-value">{{ sys.go_version }}</span></div>
        </div>
      </div>
      <div class="sp-card">
        <div class="sp-card-head">Vérificateur de mesures</div>
        <div class="sp-card-body">
          <LoadingSpinner v-if="!st" />
          <template v-else>
            <div class="sp-row"><span class="sp-label">État</span><span v-if="checker" class="sp-value" :class="checker.cls">{{ checker.text }}</span></div>
            <div v-if="beat" class="sp-row"><span class="sp-label">Dernier battement</span><span class="sp-value"><ClientOnly>{{ fmtAgo(beat.at, now) }}</ClientOnly><span class="sp-note">Démarré {{ fmtAgo(beat.started, now) }}.</span></span></div>
            <div v-if="beat?.network_down_since" class="sp-row"><span class="sp-label">Réseau interrompu</span><span class="sp-value sp-warn"><ClientOnly>{{ fmtAgo(beat.network_down_since, now) }}</ClientOnly></span></div>
            <div class="sp-row"><span class="sp-label">Dernière mesure</span><span class="sp-value"><ClientOnly>{{ st.last_check_at ? fmtAgo(st.last_check_at, now) : '—' }}</ClientOnly></span></div>
            <div v-if="st.fastest_interval_seconds" class="sp-row"><span class="sp-label">Fréquence la plus rapide</span><span class="sp-value">{{ st.fastest_interval_seconds }} s</span></div>
          </template>
        </div>
      </div>
    </template>
  </SettingsPanel>
</template>

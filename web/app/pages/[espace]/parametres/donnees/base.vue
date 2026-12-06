<script setup lang="ts">
// Base de données : taille et volume des mesures, en lecture seule. La rétention et l'agrégation réglables viendront ici.
import type { AdminStats } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Base de données · ${S.title} · Administration · ntwrkperf` })

const { data: st, error } = useAdminData<AdminStats>('admin/stats')
const n = (v: number) => v.toLocaleString('fr-FR')
</script>

<template>
  <SettingsPanel title="Base de données" intro="Ce que contient PostgreSQL, et combien de temps les mesures sont gardées." :help="settingsHelp.base">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!st" />
    <template v-else>
      <div class="sp-card">
        <div class="sp-card-head">Contenu</div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">Taille de la base</span><span class="sp-value">{{ fmtBytes(st.database_bytes) }}</span></div>
          <div class="sp-row"><span class="sp-label">Mesures enregistrées</span><span class="sp-value">{{ n(st.checks.total) }} <span class="muted">(estimation)</span></span></div>
          <div class="sp-row"><span class="sp-label">Mesures sur 24 h</span><span class="sp-value">{{ n(st.checks.last_24h) }}</span></div>
          <div class="sp-row"><span class="sp-label">Domaines</span><span class="sp-value">{{ n(st.domains) }}</span></div>
          <div class="sp-row"><span class="sp-label">URL</span><span class="sp-value">{{ n(st.monitors.total) }} <span class="muted">({{ n(st.monitors.active) }} actives, {{ n(st.monitors.paused) }} en pause)</span></span></div>
          <div class="sp-row"><span class="sp-label">Incidents</span><span class="sp-value">{{ n(st.incidents.open) }} en cours <span class="muted">· {{ n(st.incidents.last_24h) }} sur 24 h</span></span></div>
        </div>
      </div>
      <div class="sp-card">
        <div class="sp-card-head">Conservation</div>
        <div class="sp-card-body">
          <div class="sp-row"><span class="sp-label">Mesures</span><span class="sp-value">30 jours<span class="sp-note">Les mesures plus anciennes sont supprimées chaque heure. Durée et agrégation réglables dans une prochaine version.</span></span></div>
          <div class="sp-row"><span class="sp-label">Incidents</span><span class="sp-value">Conservés</span></div>
        </div>
      </div>
    </template>
  </SettingsPanel>
</template>

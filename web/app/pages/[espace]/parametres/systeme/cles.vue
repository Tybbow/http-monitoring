<script setup lang="ts">
// Clés : l'API et le chiffrement des identifiants. Jamais de valeur affichée, seulement leur présence.
import type { SystemInfo } from '~/utils/types'

const S = settingsLabels
useHead({ title: `Clés et chiffrement · ${S.title} · Administration · ntwrkperf` })
const { data: sys, error } = useAdminData<SystemInfo>('admin/system')
</script>

<template>
  <SettingsPanel title="Clés et chiffrement" intro="Les deux clés de l'installation. Leur valeur n'est jamais affichée." :help="settingsHelp.cles">
    <p v-if="error" class="sp-msg sp-bad" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!sys" />
    <div v-else class="sp-card">
      <div class="sp-card-head">État <span class="sp-tag">{{ S.fromEnv }}</span></div>
      <div class="sp-card-body">
        <div class="sp-row"><span class="sp-label">Clé d'API</span><span class="sp-value sp-ok">API_KEY définie<span class="sp-note">Obligatoire : l'API ne démarre pas sans elle.</span></span></div>
        <div class="sp-row">
          <span class="sp-label">Chiffrement des identifiants</span>
          <span class="sp-value" :class="sys.secrets_key ? 'sp-ok' : 'sp-warn'">
            {{ sys.secrets_key ? 'SECRETS_KEY valide' : 'SECRETS_KEY absente' }}
            <span v-if="!sys.secrets_key" class="sp-note">Sans elle, les identifiants ne peuvent pas être créés et les URL qui en dépendent n'envoient pas leur requête. Ajoutez-la au .env (16 caractères au moins), puis docker compose up -d api checker.</span>
          </span>
        </div>
        <div class="sp-row"><span class="sp-label">Mail</span><span class="sp-value" :class="sys.mail_configured ? 'sp-ok' : 'sp-warn'">{{ sys.mail_configured ? 'SMTP configuré' : 'SMTP non configuré' }}</span></div>
      </div>
    </div>
  </SettingsPanel>
</template>

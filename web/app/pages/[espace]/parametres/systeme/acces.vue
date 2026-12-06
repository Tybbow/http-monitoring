<script setup lang="ts">
// Accès à l'administration : ce qui la protège (lecture seule : ADMIN_PATH et ADMIN_PASSWORD viennent du .env).
const S = settingsLabels
useHead({ title: `Accès à l'administration · ${S.title} · Administration · ntwrkperf` })
const { logout } = useAdmin()
</script>

<template>
  <SettingsPanel title="Accès à l'administration" intro="Comment l'espace d'administration est protégé." :help="settingsHelp.acces">
    <div class="sp-card">
      <div class="sp-card-head">Protection <span class="sp-tag">{{ S.fromEnv }}</span></div>
      <div class="sp-card-body">
        <div class="sp-row"><span class="sp-label">Adresse secrète</span><span class="sp-value">ADMIN_PATH <span class="muted">· définie, masquée ici</span></span></div>
        <div class="sp-row"><span class="sp-label">Mot de passe</span><span class="sp-value">ADMIN_PASSWORD <span class="muted">· défini, 12 caractères au moins</span></span></div>
        <div class="sp-row"><span class="sp-label">Durée d'une session</span><span class="sp-value">8 heures</span></div>
        <div class="sp-row"><span class="sp-label">Mots de passe faux</span><span class="sp-value">5 par adresse et par quart d'heure, 30 pour tout le site</span></div>
        <div class="sp-row"><span class="sp-label">Cookie de session</span><span class="sp-value">signé, HttpOnly, SameSite=Strict</span></div>
      </div>
    </div>
    <div class="sp-card">
      <div class="sp-card-head">Session</div>
      <div class="sp-actions flat">
        <button type="button" class="btn" @click="logout">Se déconnecter</button>
        <span class="muted">Changer le mot de passe ou la clé d'API ferme aussi toutes les sessions.</span>
      </div>
    </div>
  </SettingsPanel>
</template>

<style scoped>
.flat { border-top: 0; }
</style>

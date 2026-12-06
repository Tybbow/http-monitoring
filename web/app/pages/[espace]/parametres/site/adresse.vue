<script setup lang="ts">
// Adresse publique du site et référencement : en lecture seule (PUBLIC_URL vient du .env).
const S = settingsLabels
useHead({ title: `Adresse et référencement · ${S.title} · Administration · ntwrkperf` })

const config = useRuntimeConfig()
const { isPublic } = useSite()
const url = computed(() => String(config.public.siteUrl ?? '').trim().replace(/\/+$/, ''))
const local = computed(() => /^https?:\/\/(localhost|127\.|\[::1\])/.test(url.value))
const secure = computed(() => url.value.startsWith('https://'))
const verdict = computed(() => {
  if (!url.value) return { cls: 'sp-bad', text: 'Non défini : les liens des mails et du sitemap sont incomplets.' }
  if (local.value) return { cls: 'sp-warn', text: 'Adresse locale : à remplacer par l\'adresse publique avant de mettre en ligne.' }
  if (!secure.value) return { cls: 'sp-warn', text: 'Sans HTTPS : le mot de passe de l\'administration circulerait en clair.' }
  return { cls: 'sp-ok', text: 'Adresse publique en HTTPS.' }
})
</script>

<template>
  <SettingsPanel title="Adresse et référencement" intro="L'adresse sous laquelle le site est joignable, et ce que les moteurs de recherche en voient." :help="settingsHelp.adresse">
    <div class="sp-card">
      <div class="sp-card-head">Adresse publique <span class="sp-tag">{{ S.fromEnv }}</span></div>
      <div class="sp-card-body">
        <div class="sp-row"><span class="sp-label">PUBLIC_URL</span><span class="sp-value">{{ url || 'non défini' }}</span></div>
        <div class="sp-row"><span class="sp-label">Contrôle</span><span class="sp-value" :class="verdict.cls">{{ verdict.text }}</span></div>
      </div>
    </div>

    <div class="sp-card">
      <div class="sp-card-head">Moteurs de recherche</div>
      <div class="sp-card-body">
        <div class="sp-row"><span class="sp-label">Indexation</span><span class="sp-value" :class="isPublic ? 'sp-ok' : 'sp-warn'">{{ isPublic ? 'Autorisée (mode public)' : 'Interdite (mode interne)' }}</span></div>
        <div class="sp-row"><span class="sp-label">robots.txt</span><span class="sp-value"><a href="/robots.txt" target="_blank" rel="noopener">/robots.txt</a></span></div>
        <div class="sp-row"><span class="sp-label">sitemap.xml</span><span class="sp-value"><template v-if="isPublic"><a href="/sitemap.xml" target="_blank" rel="noopener">/sitemap.xml</a></template><template v-else><span class="muted">Publié seulement en mode public</span></template></span></div>
      </div>
    </div>
  </SettingsPanel>
</template>

<script setup lang="ts">
// Paramètres : ce que voient les visiteurs à l'accueil (présentation ou liste des domaines) et les identifiants
// d'authentification des URL.
import type { SiteInfo } from '~/utils/types'

const L = adminLabels.settings
useHead({ title: `${L.title} · Administration · ntwrkperf` })

const { api } = useAdmin()
const { refreshSite } = useSite()
const { data: site, error, refresh } = useApi<SiteInfo>('/api/site')

// Le choix en cours de saisie ; il reprend la valeur enregistrée dès qu'elle est connue.
const choice = ref<'public' | 'internal'>('internal')
watch(site, (s) => { if (s) choice.value = s.presentation ? 'public' : 'internal' }, { immediate: true })
const dirty = computed(() => !!site.value && (choice.value === 'public') !== site.value.presentation)

const saving = ref(false)
const message = ref('')
const failed = ref(false)
async function save() {
  saving.value = true
  message.value = ''
  failed.value = false
  try {
    await api('settings/site', { method: 'PUT', body: { presentation: choice.value === 'public' } })
    await Promise.all([refresh(), refreshSite()])
    message.value = L.saved
  } catch (e) {
    failed.value = true
    message.value = apiError(e)
  } finally {
    saving.value = false
  }
}

const OPTIONS = [
  { value: 'public', label: L.modePublic, help: L.modePublicHelp },
  { value: 'internal', label: L.modeInternal, help: L.modeInternalHelp },
] as const
</script>

<template>
  <div>
    <header class="head">
      <h1 class="headline">{{ L.title }}</h1>
      <p class="muted intro">{{ L.intro }}</p>
    </header>

    <p v-if="error" class="err" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!site" />
    <form v-else class="block" @submit.prevent="save">
      <fieldset class="modes">
        <legend class="section-title">{{ L.site }}</legend>
        <p class="muted lead">{{ L.siteIntro }}</p>
        <label v-for="o in OPTIONS" :key="o.value" class="opt" :class="{ on: choice === o.value }">
          <input v-model="choice" type="radio" name="mode" :value="o.value">
          <span class="txt">
            <strong>{{ o.label }}</strong>
            <span class="help">{{ o.help }}</span>
          </span>
          <span v-if="(o.value === 'public') === site.presentation" class="cur">{{ L.current }}</span>
        </label>
      </fieldset>
      <p class="muted seo">{{ L.searchEngines }}</p>

      <p v-if="message" class="msg" :class="failed ? 'down-t' : 'up-t'" :role="failed ? 'alert' : 'status'">{{ message }}</p>
      <div class="actions">
        <button type="submit" class="btn primary" :disabled="saving || !dirty">{{ saving ? L.saving : L.save }}</button>
      </div>
    </form>
    <AdminCredentials class="block" />
  </div>
</template>

<style scoped>
.head { margin: 0 0 8px; }
.intro { margin: 10px 0 0; max-width: 62ch; }
.err { color: var(--down); font-weight: 600; }
.block { margin-top: 36px; display: grid; gap: 20px; max-width: 760px; }
.modes { margin: 0; padding: 0; border: 0; display: grid; gap: 12px; min-width: 0; }
.modes legend { padding: 0; margin-bottom: 6px; }
.lead { margin: 0 0 4px; }
.opt {
  display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: start; gap: 14px;
  padding: 16px 18px; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
  cursor: pointer; transition: border-color 150ms;
}
.opt:hover { border-color: var(--ink-3); }
.opt.on { border-color: var(--ink); }
/* Pastille de choix dessinée aux couleurs du thème : le rond du navigateur est presque invisible sur fond noir. */
.opt input {
  appearance: none; width: 18px; height: 18px; margin: 3px 0 0; border: 2px solid var(--ink-3); border-radius: 50%;
  background: transparent; display: grid; place-content: center; flex: none; cursor: pointer; transition: border-color 150ms;
}
.opt input::before { content: ''; width: 8px; height: 8px; border-radius: 50%; background: var(--ink); transform: scale(0); transition: transform 150ms; }
.opt input:checked { border-color: var(--ink); }
.opt input:checked::before { transform: scale(1); }
.txt { display: grid; gap: 4px; }
.help { color: var(--ink-2); font-size: var(--step--1); max-width: 62ch; text-wrap: pretty; }
.cur { font-size: var(--step--1); color: var(--ink-2); padding: 1px 8px; border: 1px solid var(--line); border-radius: 999px; white-space: nowrap; }
.seo { margin: 0; font-size: var(--step--1); }
.msg { margin: 0; font-weight: 600; }
.up-t { color: var(--up); }
.down-t { color: var(--down); }
</style>

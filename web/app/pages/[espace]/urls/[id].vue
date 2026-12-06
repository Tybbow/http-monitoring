<script setup lang="ts">
import type { Check, Monitor } from '~/utils/types'

const L = adminLabels.form
const route = useRoute()
const root = computed(() => `/${String(route.params.espace)}`)
const id = computed(() => String(route.params.id ?? '').match(/^\d+/)?.[0] ?? '0')
const { data: m, error, refresh } = useAdminData<Monitor>(() => `monitors/${id.value}`)
const notice = ref('')
async function saved() {
  await refresh()
  notice.value = L.saved
}

// « Interroger maintenant » : une mesure tout de suite, enregistrée comme une mesure normale.
const { api } = useAdmin()
const polling = ref(false)
const poll = ref<{ ok: boolean; text: string } | null>(null)
async function pollNow() {
  polling.value = true
  poll.value = null
  try {
    const c = await api<Check>(`monitors/${id.value}/poll`, { method: 'POST' })
    poll.value = c.success
      ? { ok: true, text: `${L.pollDone} : réponse ${c.status_code} en ${fmtMs(c.total_ms)}.` }
      : { ok: false, text: `${L.pollDone} : ${c.error}` }
    await refresh()
  } catch (e) {
    poll.value = { ok: false, text: apiError(e) }
  } finally {
    polling.value = false
  }
}
useHead({ title: computed(() => `${m.value?.name ?? L.editTitle} · Administration · ntwrkperf`) })
</script>

<template>
  <div>
    <nav class="crumbs" aria-label="Fil d'Ariane"><NuxtLink :to="`${root}/urls`">{{ L.back }}</NuxtLink></nav>
    <p v-if="error" class="err" role="alert">{{ adminLabels.common.error }}</p>
    <LoadingSpinner v-else-if="!m" />
    <template v-else>
      <h1 class="headline">{{ L.editTitle }}</h1>
      <p class="muted intro">{{ L.editIntro }}</p>
      <div class="poll">
        <button type="button" class="btn" :disabled="polling" @click="pollNow">{{ polling ? L.polling : L.pollNow }}</button>
        <span class="muted">{{ L.pollHelp }}</span>
        <p v-if="poll" class="pollres" :class="poll.ok ? 'up-t' : 'down-t'" role="status">{{ poll.text }}</p>
      </div>
      <p v-if="notice" class="done" role="status">{{ notice }}</p>
      <AdminMonitorForm :key="m.id" :monitor="m" @saved="saved" @input="notice = ''" />
      <p class="see"><NuxtLink :to="`/monitors/${m.id}`">Voir la page de cette URL</NuxtLink></p>
    </template>
  </div>
</template>

<style scoped>
.crumbs { font-size: var(--step--1); color: var(--ink-2); margin-bottom: 8px; }
.intro { margin: 12px 0 32px; max-width: 60ch; }
.err { color: var(--down); font-weight: 600; }
.poll { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 14px; margin: 0 0 28px; font-size: var(--step--1); }
.up-t { color: var(--up); }
.down-t { color: var(--down); }
.pollres { flex-basis: 100%; margin: 0; font-weight: 600; overflow-wrap: anywhere; }
.done { margin: 0 0 24px; color: var(--up); font-weight: 600; }
.see { margin: 32px 0 0; font-size: var(--step--1); }
</style>

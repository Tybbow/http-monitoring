<script setup lang="ts">
import type { Monitor } from '~/utils/types'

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
.done { margin: 0 0 24px; color: var(--up); font-weight: 600; }
.see { margin: 32px 0 0; font-size: var(--step--1); }
</style>

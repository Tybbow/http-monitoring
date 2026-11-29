<script setup lang="ts">
// Petite icône d'un domaine (Liste, Grille), sur une tuile claire : les favicons sont dessinés pour un onglet clair,
// plusieurs (GitHub, ChatGPT) disparaîtraient sur le fond sombre. Sans icône, ou si l'image ne se charge pas,
// un emplacement vide de même taille garde les noms alignés.
import type { DomainSummary } from '~/utils/types'

const props = withDefaults(defineProps<{ d: Pick<DomainSummary, 'id' | 'icon_v'>; size?: number }>(), { size: 20 })
const broken = ref(false)
watch(() => props.d.icon_v, () => { broken.value = false })
</script>

<template>
  <img
    v-if="d.icon_v > 0 && !broken" :src="`/api/domains/${d.id}/icon?v=${d.icon_v}`" class="dicon" alt=""
    :width="size" :height="size" loading="lazy" decoding="async" @error="broken = true"
  >
  <span v-else class="dicon empty" :style="{ width: `${size}px`, height: `${size}px` }" aria-hidden="true" />
</template>

<style scoped>
.dicon { flex: none; box-sizing: content-box; padding: 2px; border-radius: 5px; background: #d9d7d3; object-fit: contain; }
.dicon.empty { background: none; }
</style>

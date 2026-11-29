<script setup lang="ts">
// Icône d'un domaine (Liste : 20 px, à côté du nom ; Grille : 32 px, en haut à droite de la carte), sur une tuile claire : les favicons sont dessinés pour un onglet clair,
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
    :width="size" :height="size" :style="{ padding: `${Math.max(2, Math.round(size / 10))}px`, borderRadius: `${Math.round(size / 4)}px` }"
    loading="lazy" decoding="async" @error="broken = true"
  >
  <span v-else class="dicon empty" :style="{ width: `${size}px`, height: `${size}px`, padding: `${Math.max(2, Math.round(size / 10))}px` }" aria-hidden="true" />
</template>

<style scoped>
.dicon { flex: none; box-sizing: content-box; background: #d9d7d3; object-fit: contain; }
.dicon.empty { background: none; }
</style>

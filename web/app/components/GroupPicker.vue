<script setup lang="ts">
// Choix de plusieurs groupes, fait pour en avoir des dizaines : les groupes cochés restent visibles en pastilles (un clic les retire),
// un champ de recherche filtre la liste (au-delà de quelques groupes), et la liste défile au lieu de grandir.
import type { Group } from '~/utils/types'

const props = defineProps<{ groups: Group[]; modelValue: string[] }>()
const emit = defineEmits<{ 'update:modelValue': [string[]] }>()
const L = adminLabels.groupPicker

const search = ref('')
const SEARCH_FROM = 7 // en dessous, la liste est courte : pas de recherche
const sorted = computed(() => [...props.groups].sort((a, b) => a.name.localeCompare(b.name, 'fr', { numeric: true })))
const shown = computed(() => {
  const q = search.value.trim().toLowerCase()
  return q ? sorted.value.filter(g => g.name.toLowerCase().includes(q)) : sorted.value
})
const picked = computed(() => sorted.value.filter(g => props.modelValue.includes(g.id)))
const toggle = (id: string) => emit('update:modelValue', props.modelValue.includes(id) ? props.modelValue.filter(x => x !== id) : [...props.modelValue, id])
// « Tout cocher » ne vaut que pour ce que la recherche montre.
const allShown = computed(() => shown.value.length > 0 && shown.value.every(g => props.modelValue.includes(g.id)))
function toggleShown() {
  const ids = shown.value.map(g => g.id)
  emit('update:modelValue', allShown.value ? props.modelValue.filter(id => !ids.includes(id)) : [...new Set([...props.modelValue, ...ids])])
}
</script>

<template>
  <div class="picker">
    <ul v-if="picked.length" class="chips" :aria-label="L.chosen">
      <li v-for="g in picked" :key="g.id">
        <button type="button" class="chip" :aria-label="L.remove(g.name)" @click="toggle(g.id)">{{ g.name }} <span aria-hidden="true">×</span></button>
      </li>
    </ul>
    <div v-if="groups.length >= SEARCH_FROM" class="tools">
      <input v-model="search" type="search" class="input find" :placeholder="L.search" :aria-label="L.search">
      <button type="button" class="btn all" :disabled="!shown.length" @click="toggleShown">{{ allShown ? L.none : L.all }}</button>
    </div>
    <p v-if="!shown.length" class="muted none">{{ L.noMatch }}</p>
    <ul v-else class="list" :aria-label="L.list">
      <li v-for="g in shown" :key="g.id">
        <label class="check"><input type="checkbox" :checked="modelValue.includes(g.id)" @change="toggle(g.id)"> <span>{{ g.name }}</span></label>
      </li>
    </ul>
    <p class="count muted">{{ L.count(modelValue.length, groups.length) }}</p>
  </div>
</template>

<style scoped>
.picker { display: grid; gap: 8px; }
.chips { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: 6px; }
.chip {
  font: inherit; font-size: var(--step--1); color: var(--ink); cursor: pointer; padding: 3px 10px; background: var(--surface-2);
  border: 1px solid var(--line); border-radius: 999px;
}
.chip:hover { border-color: var(--ink-2); }
.chip:focus-visible, .find:focus-visible { outline: 2px solid var(--focus); outline-offset: 1px; }
.tools { display: flex; gap: 8px; }
.find { flex: 1; min-width: 0; font-size: var(--step--1); padding: 6px 10px; }
.all { flex: none; padding: 5px 10px; font-size: var(--step--1); }
.list {
  list-style: none; margin: 0; padding: 4px; max-height: 11rem; overflow-y: auto; display: grid; gap: 1px;
  border: 1px solid var(--line); border-radius: var(--radius); background: var(--paper);
}
.list li { min-width: 0; }
.check { display: flex; align-items: center; gap: 8px; padding: 5px 8px; border-radius: 4px; cursor: pointer; color: var(--ink); font-size: var(--step-0); }
.check:hover { background: var(--surface-2); }
.check span { overflow-wrap: anywhere; }
.none { margin: 0; font-size: var(--step--1); }
.count { margin: 0; font-size: var(--step--1); }
</style>

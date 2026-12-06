<script setup lang="ts">
// Éditeur d'en-têtes HTTP : une ligne par en-tête (nom, valeur), on en ajoute et on en retire.
export interface HeaderRow { name: string; value: string }

const rows = defineModel<HeaderRow[]>({ required: true })
const L = adminLabels.form

function add() { rows.value = [...rows.value, { name: '', value: '' }] }
function remove(i: number) { rows.value = rows.value.filter((_, k) => k !== i) }
</script>

<template>
  <div class="hdrs">
    <div v-for="(r, i) in rows" :key="i" class="row">
      <input v-model="r.name" type="text" class="input name" :aria-label="`${L.headerName} ${i + 1}`" :placeholder="L.headerName"
             autocomplete="off" spellcheck="false">
      <input v-model="r.value" type="text" class="input value" :aria-label="`${L.headerValue} ${i + 1}`" :placeholder="L.headerValue"
             autocomplete="off" spellcheck="false">
      <button type="button" class="btn rm" :aria-label="L.headerRemove" :title="L.headerRemove" @click="remove(i)">×</button>
    </div>
    <button type="button" class="btn add" @click="add">{{ L.headerAdd }}</button>
  </div>
</template>

<style scoped>
.hdrs { display: grid; gap: 8px; justify-items: start; }
.row { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) auto; gap: 8px; width: 100%; }
.input { font-family: var(--font-mono); font-size: var(--step--1); }
.rm { padding-inline: 12px; }
@media (max-width: 720px) { .row { grid-template-columns: 1fr auto; } .row .value { grid-column: 1; } .row .rm { grid-column: 2; grid-row: 1 / span 2; } }
</style>

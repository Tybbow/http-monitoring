<script setup lang="ts">
// Légende du graphique de latence. Survoler une entrée la met en surbrillance ;
// cliquer dessus n'affiche plus que les entrées choisies (plusieurs possibles, re-cliquer pour retirer).
const props = withDefaults(defineProps<{ avg?: boolean; min?: boolean; max?: boolean; p95?: boolean; trim?: boolean; selected?: string[]; proxy?: boolean }>(), { avg: true, selected: () => [] })
const phases = computed(() => phasesWith(!!props.proxy))
const emit = defineEmits<{ hover: [name: string | null]; toggle: [name: string] }>()
const on = (name: string) => ({
  onMouseenter: () => emit('hover', name), onMouseleave: () => emit('hover', null),
  onFocus: () => emit('hover', name), onBlur: () => emit('hover', null),
  onClick: () => emit('toggle', name),
  onKeydown: (e: KeyboardEvent) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); emit('toggle', name) } },
  role: 'button', 'aria-pressed': props.selected.includes(name),
  class: { off: props.selected.length > 0 && !props.selected.includes(name) },
})
</script>

<template>
  <ul class="legend" aria-label="Légende du graphique">
    <template v-if="avg">
      <li v-for="p in phases" :key="p.key" :title="p.hint" tabindex="0" v-bind="on(p.label)">
        <span class="sw" :style="{ background: p.color }" aria-hidden="true" />{{ p.label }}
      </li>
    </template>
    <li v-if="min" class="min" title="Requête la plus rapide de chaque intervalle" tabindex="0" v-bind="on('Minimum')">
      <span class="line" aria-hidden="true" />Minimum
    </li>
    <li v-if="max" class="max" title="Requête la plus lente de chaque intervalle" tabindex="0" v-bind="on('Maximum')">
      <span class="line" aria-hidden="true" />Maximum
    </li>
    <li v-if="p95" class="p95" title="95 % des requêtes ont un temps total inférieur à cette valeur" tabindex="0" v-bind="on('p95')">
      <span class="line dashed" aria-hidden="true" />p95
    </li>
    <li v-if="trim" class="trim" title="Moyenne du temps total sans les 5 % de requêtes les plus lentes" tabindex="0" v-bind="on('Moyenne tronquée')">
      <span class="line dotted" aria-hidden="true" />Moyenne tronquée
    </li>
  </ul>
</template>

<style scoped>
.legend { display: flex; flex-wrap: wrap; gap: 6px 18px; list-style: none; margin: 0; padding: 0; font-size: var(--step--1); color: var(--ink-2); }
.legend li { display: flex; align-items: center; gap: 6px; cursor: pointer; border-radius: 4px; }
.legend li.off { opacity: 0.45; }
.legend li:hover, .legend li:focus-visible { color: var(--ink); }
.sw { width: 14px; height: 8px; border-radius: 1px; }
.line { width: 18px; border-top: 2px solid currentColor; }
.dashed { border-top-style: dashed; }
.dotted { border-top-style: dotted; border-top-width: 3px; }
.min { color: var(--ink-2); }
.max, .p95 { color: var(--ink); }
.trim { color: var(--ink-2); }
</style>

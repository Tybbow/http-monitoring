<script setup lang="ts">
// Alertes d'une URL : nombre de dépassements avant alerte, et seuils de temps par phase.
// Modifie directement l'objet `form` reçu (voir utils/alertForm.ts).
import type { AlertForm } from '~/utils/alertForm'
defineProps<{ form: AlertForm }>()
</script>

<template>
  <div class="alert-fields">
    <label class="check">
      <input v-model="form.alert_enabled" type="checkbox"> Alertes activées
    </label>
    <label class="field narrow">
      <span>Incident après</span>
      <span class="inline">
        <input v-model="form.failure_threshold" type="number" min="1" step="1" class="input" required>
        <span class="muted">vérifications de suite</span>
      </span>
    </label>
    <div role="group" aria-labelledby="limits-title">
      <p id="limits-title" class="muted hint">Seuils de temps, en ms. Laisser vide pour ne pas surveiller une phase.</p>
      <div class="limits">
        <label v-for="l in LIMIT_FIELDS" :key="l.key" class="field">
          <span>{{ l.label }}</span>
          <input v-model="form[l.key]" type="number" min="1" step="any" inputmode="decimal" class="input" placeholder="aucun">
        </label>
      </div>
    </div>
  </div>
</template>

<style scoped>
.alert-fields { display: grid; gap: 16px; }
.check { display: flex; align-items: center; gap: 8px; }
.field { display: grid; gap: 4px; font-size: var(--step--1); color: var(--ink-2); }
.field.narrow { max-width: 320px; }
.inline { display: flex; align-items: center; gap: 10px; }
.inline .input { width: 90px; }
.hint { margin: 0 0 10px; font-size: var(--step--1); }
.limits { display: grid; grid-template-columns: repeat(auto-fill, minmax(130px, 1fr)); gap: 12px 16px; }
</style>

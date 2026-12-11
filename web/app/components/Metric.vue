<script setup lang="ts">
defineProps<{ label: string; value: string; tone?: 'up' | 'degraded' | 'down' | null; hint?: string }>()
</script>

<template>
  <div class="metric" :title="hint">
    <dt>{{ label }}</dt>
    <dd class="num" :class="tone">{{ value }}</dd>
  </div>
</template>

<style scoped>
.metric { min-width: 0; }
dt { font-size: var(--step--1); color: var(--ink-2); }
dd { margin: 2px 0 0; font-size: var(--step-1); line-height: 1.15; }
@media (max-width: 1180px) { dd { font-size: var(--step-2); } }
.up { color: var(--up); }
.degraded { color: var(--degraded); }
.down { color: var(--down); }
</style>

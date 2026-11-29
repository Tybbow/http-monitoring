<script setup lang="ts">
// Vue « Favicons » : un grand rectangle où chaque domaine est représenté par l'icône de son site.
// Les domaines en difficulté d'abord, en haut à gauche. La tuile est claire et estompée, avec un contour vert quand tout va bien ; un
// contour rouge (panne) ou jaune (lenteur), avec une lueur, signale un problème ; un domaine en pause est grisé.
// Le nom n'apparaît qu'au survol. Sans icône (rien trouvé sur le site), la tuile affiche les deux premières lettres.
import type { LocationQueryRaw } from 'vue-router'
import type { DomainSummary } from '~/utils/types'

const props = defineProps<{ domains: DomainSummary[]; query: LocationQueryRaw }>()

const sorted = computed(() => [...props.domains].sort((a, b) => statusRank[a.status] - statusRank[b.status] || a.name.localeCompare(b.name)))

// Une icône qui ne se charge pas (fichier abîmé) laisse la place aux lettres.
const broken = reactive(new Set<number>())
const hasIcon = (d: DomainSummary) => d.icon_v > 0 && !broken.has(d.id)
const iconSrc = (d: DomainSummary) => `/api/domains/${d.id}/icon?v=${d.icon_v}` // la version renouvelle le cache du navigateur
const label = (d: DomainSummary) =>
  `${d.name} : ${statusLabel[d.status]}, disponibilité ${fmtPct(d.uptime_24h)}, ${d.counts.down} en panne, ${d.counts.degraded} lente(s)`

// Infobulle : une seule, au-dessus de la tuile (en dessous pour la première ligne), décalée si elle sortait du rectangle.
const wall = ref<HTMLElement>()
const tip = ref<HTMLElement>()
const active = ref<{ d: DomainSummary; x: number; y: number; below: boolean } | null>(null)
async function show(d: DomainSummary, e: Event) {
  const t = e.currentTarget as HTMLElement
  const below = t.offsetTop < 70
  active.value = { d, x: t.offsetLeft + t.offsetWidth / 2, y: below ? t.offsetTop + t.offsetHeight + 8 : t.offsetTop - 8, below }
  await nextTick()
  if (!wall.value || !tip.value || !active.value) return
  const half = tip.value.offsetWidth / 2
  active.value.x = Math.min(Math.max(active.value.x, half), wall.value.clientWidth - half)
}
</script>

<template>
  <div>
    <ul class="legend muted" aria-label="Légende">
      <li><span class="sw ring-up" aria-hidden="true" />Contour vert : toutes les URL en ligne</li>
      <li><span class="sw ring-down" aria-hidden="true" />Contour rouge : une URL au moins en panne</li>
      <li><span class="sw ring-deg" aria-hidden="true" />Contour jaune : une URL au moins lente</li>
      <li><span class="sw dim" aria-hidden="true" />Estompé : en pause ou sans données</li>
    </ul>

    <div ref="wall" class="wall">
      <NuxtLink
        v-for="d in sorted" :key="d.id" :to="{ path: `/domains/${d.id}`, query }"
        class="tile" :class="`st-${d.status}`" :aria-label="label(d)"
        @mouseenter="show(d, $event)" @mouseleave="active = null" @focus="show(d, $event)" @blur="active = null"
      >
        <img v-if="hasIcon(d)" :src="iconSrc(d)" alt="" width="36" height="36" loading="lazy" decoding="async" @error="broken.add(d.id)">
        <span v-else class="abbr">{{ domainAbbr(d.name) }}</span>
      </NuxtLink>

      <div
        v-if="active" ref="tip" class="tip" :class="{ below: active.below }" role="tooltip"
        :style="{ left: `${active.x}px`, top: `${active.y}px` }"
      >
        <span class="tip-name">{{ active.d.name }}</span>
        <StatusDot :status="active.d.status" label />
      </div>
    </div>
  </div>
</template>

<style scoped>
.legend { display: flex; flex-wrap: wrap; gap: 8px 24px; list-style: none; margin: 0 0 16px; padding: 0; font-size: var(--step--1); }
.legend li { display: flex; align-items: center; gap: 8px; }
.sw { width: 14px; height: 14px; border-radius: 4px; background: #a9a7a4; }
.sw.ring-up { box-shadow: 0 0 0 2px var(--up); }
.sw.ring-down { box-shadow: 0 0 0 2px var(--down); }
.sw.ring-deg { box-shadow: 0 0 0 2px var(--degraded); }
.sw.dim { opacity: 0.35; }

.wall {
  position: relative; display: grid; grid-template-columns: repeat(auto-fill, 56px); justify-content: start; gap: 14px;
  margin: 0 0 24px; padding: 20px; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
}
/* Tuile claire : les favicons sont dessinés pour un onglet clair, plusieurs (GitHub, ChatGPT) disparaîtraient sur du noir.
   Sa luminosité est baissée tant que tout va bien : la lumière signale le problème, pas le calme. */
.tile {
  display: grid; place-items: center; width: 56px; height: 56px; border-radius: 12px; background: #d9d7d3; text-decoration: none;
  filter: brightness(0.78); transition: transform 120ms, filter 120ms;
}
.tile img { width: 36px; height: 36px; object-fit: contain; }
.abbr { font-family: var(--font-mono); font-weight: 600; font-size: 18px; color: #3a3a3a; }
.tile:hover, .tile:focus-visible { transform: scale(1.08); filter: none; z-index: 2; }
.tile:focus-visible { outline: 2px solid var(--focus); outline-offset: 4px; }
/* Le contour et sa lueur marquent le problème ; la panne l'emporte sur la lenteur (l'état du domaine est le pire de ses URL). */
.tile.st-down { filter: none; box-shadow: 0 0 0 2px var(--paper), 0 0 0 4px var(--down), 0 0 14px 4px rgb(255 93 93 / 0.55); }
.tile.st-degraded { filter: none; box-shadow: 0 0 0 2px var(--paper), 0 0 0 4px var(--degraded), 0 0 12px 2px rgb(242 179 61 / 0.45); }
/* Domaine en ligne : contour vert, sans lueur (la lueur est réservée aux problèmes). */
.tile.st-up { box-shadow: 0 0 0 2px var(--paper), 0 0 0 4px var(--up); }
.tile.st-nodata { filter: grayscale(0.6) brightness(0.6); }
.tile.st-paused { opacity: 0.35; filter: grayscale(1); }

.tip {
  position: absolute; z-index: 5; pointer-events: none; transform: translate(-50%, -100%);
  display: flex; align-items: center; gap: 12px; max-width: min(360px, 100%); padding: 8px 12px; white-space: nowrap;
  background: var(--surface-2); border: 1px solid var(--line); border-radius: var(--radius); box-shadow: 0 8px 24px rgb(0 0 0 / 0.6);
}
.tip.below { transform: translate(-50%, 0); }
.tip-name { min-width: 0; overflow: hidden; font-weight: 600; text-overflow: ellipsis; }
@media (prefers-reduced-motion: reduce) { .tile { transition: none; } }
</style>

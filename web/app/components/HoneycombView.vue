<script setup lang="ts">
// Vue « Ruche » : une alvéole par domaine, pour voir d'un coup d'œil où ça va mal. Aucun historique : l'état de l'instant.
// Intérieur vert = le site est disponible ; contour rouge = au moins une URL en panne ; contour jaune = au moins une URL lente.
// Une panne l'emporte sur une lenteur (l'état du domaine est le pire de ses URL).
import type { DomainSummary, Status } from '~/utils/types'

const props = defineProps<{ domains: DomainSummary[]; query: Record<string, unknown> }>()
const { now } = useLiveState()

const W = 76 // largeur d'une alvéole (pointe en haut)
const GAP = 6
const H = Math.round((W * 2) / Math.sqrt(3))
const ROW = H * 0.75 + GAP * 0.866 // décalage vertical entre deux rangées imbriquées
const GOOD = 99 // en dessous, l'intérieur n'est plus vert

const box = ref<HTMLElement>()
const width = ref(0)
let observer: ResizeObserver | undefined
onMounted(() => {
  if (!box.value) return
  width.value = Math.floor(box.value.clientWidth)
  observer = new ResizeObserver(([e]) => { width.value = Math.floor(e!.contentRect.width) })
  observer.observe(box.value)
})
onBeforeUnmount(() => observer?.disconnect())

// Les domaines en difficulté d'abord : en haut à gauche, là où l'œil arrive.
const rank: Record<Status, number> = { down: 0, degraded: 1, nodata: 2, up: 3, paused: 4 }
const sorted = computed(() => [...props.domains].sort((a, b) => rank[a.status] - rank[b.status] || a.name.localeCompare(b.name)))

const cols = computed(() => Math.max(1, Math.floor((width.value + GAP) / (W + GAP))))
const cells = computed(() => {
  const c = cols.value
  const capacity = (row: number) => (c === 1 ? 1 : row % 2 ? c - 1 : c) // une rangée sur deux est décalée d'une demi-alvéole
  let row = 0, col = 0
  return sorted.value.map((d) => {
    if (col >= capacity(row)) { row++; col = 0 }
    const x = col * (W + GAP) + (c > 1 && row % 2 ? (W + GAP) / 2 : 0)
    col++
    return { d, x, y: row * ROW }
  })
})
const height = computed(() => (cells.value.length ? cells.value[cells.value.length - 1]!.y + H : 0))

function fillClass(d: DomainSummary) {
  if (d.status === 'paused') return 'f-paused'
  if (d.uptime_24h == null) return 'f-none'
  return d.uptime_24h >= GOOD ? 'f-good' : 'f-bad'
}
const abbr = (name: string) => name.slice(0, 2).replace(/^./, c => c.toUpperCase())
const label = (d: DomainSummary) =>
  `${d.name} : ${statusLabel[d.status]}, disponibilité ${fmtPct(d.uptime_24h)}, ${d.counts.down} en panne, ${d.counts.degraded} lente(s)`

// Infobulle : une seule, placée au-dessus de l'alvéole (en dessous pour la première rangée, faute de place).
const TIP_W = 250
const active = ref<(typeof cells.value)[number] | null>(null)
const tip = computed(() => {
  const a = active.value
  if (!a) return null
  const left = Math.min(Math.max(a.x + W / 2, TIP_W / 2), Math.max(width.value - TIP_W / 2, TIP_W / 2))
  const below = a.y < 150
  return { left, top: below ? a.y + H + 8 : a.y - 8, below }
})
const certDays = computed(() => (active.value ? daysUntil(active.value.d.tls_expiry, now.value) : null))
</script>

<template>
  <div>
    <div ref="box" class="hive" :style="{ height: `${height}px` }">
      <NuxtLink
        v-for="c in cells" :key="c.d.id" :to="{ path: `/domains/${c.d.id}`, query }"
        class="cell" :class="[`st-${c.d.status}`, fillClass(c.d)]"
        :style="{ left: `${c.x}px`, top: `${c.y}px`, width: `${W}px`, height: `${H}px` }" :aria-label="label(c.d)"
        @mouseenter="active = c" @mouseleave="active = null" @focus="active = c" @blur="active = null"
      >
        <span class="ring"><span class="fill"><span class="abbr">{{ abbr(c.d.name) }}</span></span></span>
      </NuxtLink>

      <div
        v-if="tip && active" class="tip" :class="{ below: tip.below }" role="tooltip"
        :style="{ left: `${tip.left}px`, top: `${tip.top}px`, width: `${TIP_W}px` }"
      >
        <p class="tip-name"><span>{{ active.d.name }}</span><StatusDot :status="active.d.status" label /></p>
        <dl>
          <dt>Disponibilité (24 h)</dt><dd class="num">{{ fmtPct(active.d.uptime_24h) }}</dd>
          <dt>URL en ligne</dt><dd class="num">{{ active.d.counts.up }} / {{ active.d.monitors - active.d.counts.paused }}</dd>
          <dt>En panne</dt><dd class="num" :class="{ 'down-t': active.d.counts.down }">{{ active.d.counts.down }}</dd>
          <dt>Lente</dt><dd class="num" :class="{ 'deg-t': active.d.counts.degraded }">{{ active.d.counts.degraded }}</dd>
          <dt>p95 (24 h)</dt><dd class="num">{{ fmtMs(active.d.p95_total_24h) }}</dd>
          <template v-if="certDays != null"><dt>Certificat</dt><dd class="num">{{ certDays }} j</dd></template>
        </dl>
        <p v-if="active.d.uptime_source === 'urls'" class="tip-note muted">Aucune page d'accueil surveillée : moyenne des URL.</p>
      </div>
    </div>

    <ul class="legend muted" aria-label="Légende">
      <li><span class="sw good" aria-hidden="true" />Site disponible</li>
      <li><span class="sw ring-down" aria-hidden="true" />Contour rouge : une URL au moins en panne</li>
      <li><span class="sw ring-deg" aria-hidden="true" />Contour jaune : une URL au moins lente</li>
      <li><span class="sw none" aria-hidden="true" />Gris : sans données ou en pause</li>
    </ul>
  </div>
</template>

<style scoped>
.hive { position: relative; margin: 8px 0 24px; }
.cell {
  --r: 4px; /* épaisseur du contour */
  position: absolute; display: block; text-decoration: none;
  --hex: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%);
  /* L'ombre est portée par l'élément, hors de la forme : le clip-path ne la coupe pas. */
  filter: drop-shadow(0 0 0 transparent);
  transition: transform 120ms;
}
.cell:hover, .cell:focus-visible { transform: scale(1.08); z-index: 2; outline: none; }
.cell:focus-visible .ring { background: var(--focus); }
.ring, .fill { position: absolute; display: grid; place-items: center; clip-path: var(--hex); }
.ring { inset: 0; background: var(--ring); }
.fill { inset: calc(var(--r) * 1.1547) var(--r); background: var(--fill); }
.abbr { font-family: var(--font-mono); font-weight: 600; font-size: 1.05rem; letter-spacing: -0.02em; color: var(--on-fill); }

/* Intérieur : la disponibilité du site. */
.f-good { --fill: var(--up-bar); --on-fill: #04210f; }
.f-bad { --fill: #5e2222; --on-fill: #ffd9d9; }
.f-none { --fill: var(--nodata-soft); --on-fill: var(--ink-2); }
.f-paused { --fill: var(--surface); --on-fill: var(--ink-3); }
/* Contour : l'état du domaine. La panne l'emporte sur la lenteur ; sans problème il reste discret. */
.cell { --ring: color-mix(in srgb, var(--fill) 55%, #000); }
.cell.st-down { --ring: var(--down); filter: drop-shadow(0 0 7px rgb(255 93 93 / 0.7)); }
.cell.st-degraded { --ring: var(--degraded); filter: drop-shadow(0 0 7px rgb(242 179 61 / 0.6)); }
.cell.st-nodata { --ring: var(--nodata); }
.cell.st-paused { --ring: var(--paused); }

.tip {
  position: absolute; z-index: 5; pointer-events: none; transform: translate(-50%, -100%);
  padding: 12px 14px; background: var(--surface-2); border: 1px solid var(--line); border-radius: var(--radius);
  box-shadow: 0 8px 24px rgb(0 0 0 / 0.6);
}
.tip.below { transform: translate(-50%, 0); }
.tip-name { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin: 0 0 8px; font-weight: 600; }
.tip-name span:first-child { min-width: 0; word-break: break-all; }
.tip dl { display: grid; grid-template-columns: 1fr auto; gap: 4px 16px; margin: 0; }
.tip dt { color: var(--ink-2); font-size: var(--step--1); }
.tip dd { margin: 0; text-align: right; }
.tip-note { margin: 8px 0 0; font-size: var(--step--1); }

.legend { display: flex; flex-wrap: wrap; gap: 8px 24px; list-style: none; margin: 0; padding: 0; font-size: var(--step--1); }
.legend li { display: flex; align-items: center; gap: 8px; }
.sw { width: 14px; height: 16px; clip-path: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%); background: var(--c); }
.sw.good { --c: var(--up-bar); }
.sw.ring-down { --c: var(--down); }
.sw.ring-deg { --c: var(--degraded); }
.sw.none { --c: var(--nodata); }
@media (prefers-reduced-motion: reduce) { .cell { transition: none; } }
</style>

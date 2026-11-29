<script setup lang="ts">
// Vue « Ruche » : un grand hexagone rempli d'alvéoles, une par domaine. Il grandit avec le nombre de domaines.
// Elle se remplit ligne par ligne, de haut en bas et de gauche à droite : les domaines en difficulté en haut à gauche,
// là où commence la lecture ; les places libres restent en bas.
// Intérieur vert = le site répond ; contour rouge = au moins une URL en panne ; contour jaune = au moins une URL lente.
// Une panne l'emporte sur une lenteur (l'état du domaine est le pire de ses URL). Aucun historique : l'état de l'instant.
import type { DomainSummary, Status } from '~/utils/types'

const props = defineProps<{ domains: DomainSummary[]; query: Record<string, unknown> }>()
const { now } = useLiveState()

const MAX_W = 76 // largeur maximale d'une alvéole (pointe en haut) ; elle rétrécit pour que la ruche tienne à l'écran
const SQ3 = Math.sqrt(3)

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

// Les domaines en difficulté d'abord : en haut de la ruche.
const rank: Record<Status, number> = { down: 0, degraded: 1, nodata: 2, up: 3, paused: 4 }
const sorted = computed(() => [...props.domains].sort((a, b) => rank[a.status] - rank[b.status] || a.name.localeCompare(b.name)))

// Nombre d'anneaux autour de l'alvéole centrale : 0 → 1 alvéole, 1 → 7, 2 → 19, 3 → 37…
const rings = computed(() => {
  let r = 0
  while (3 * r * (r + 1) + 1 < sorted.value.length) r++
  return r
})

// Positions des alvéoles (coordonnées axiales q, r) dans l'ordre de lecture : ligne r du haut vers le bas,
// puis de gauche à droite. Les lignes s'allongent jusqu'au milieu (2R + 1 alvéoles) puis raccourcissent.
function rows(R: number) {
  const out: Array<[number, number]> = []
  for (let r = -R; r <= R; r++) {
    for (let q = Math.max(-R, -r - R); q <= Math.min(R, -r + R); q++) out.push([q, r])
  }
  return out
}

// Taille : tout est proportionnel à la largeur W d'une alvéole. L'hexagone de la ruche a 2·(2,16·R + 1,8)·W de large environ.
const W = computed(() => Math.max(30, Math.min(MAX_W, Math.floor(width.value / (2.16 * rings.value + 1.8)))))
const H = computed(() => (W.value * 2) / SQ3)
const GAP = computed(() => W.value * 0.08)
const sx = computed(() => W.value + GAP.value)
const sy = computed(() => H.value * 0.75 + GAP.value * (SQ3 / 2))
const apothem = computed(() => rings.value * sy.value + H.value / 2 + W.value * 0.2) // distance du centre aux côtés plats
const radius = computed(() => apothem.value / (SQ3 / 2)) // distance du centre aux pointes gauche et droite
const height = computed(() => Math.ceil(apothem.value * 2))

const slots = computed(() => {
  const cx = width.value / 2, cy = apothem.value
  return rows(rings.value).map(([q, r], i) => ({ x: cx + sx.value * (q + r / 2), y: cy + sy.value * r, d: sorted.value[i] }))
})
const cells = computed(() => slots.value.filter((s): s is typeof s & { d: DomainSummary } => !!s.d))
const empty = computed(() => slots.value.filter(s => !s.d))

// Grand hexagone (côtés plats en haut et en bas), centré.
const outline = computed(() => {
  const cx = width.value / 2, cy = apothem.value, a = radius.value, h = apothem.value
  return [[cx - a, cy], [cx - a / 2, cy - h], [cx + a / 2, cy - h], [cx + a, cy], [cx + a / 2, cy + h], [cx - a / 2, cy + h]]
    .map(p => p.map(v => v.toFixed(1)).join(',')).join(' ')
})

function fillClass(d: DomainSummary) {
  if (d.status === 'paused') return 'f-paused'
  if (d.uptime_24h == null) return 'f-none'
  return 'f-good' // l'intérieur reflète l'état actuel ; la disponibilité sur 24 h est dans l'infobulle
}
// Deux premiers caractères, sans point : « x. » devient « X ».
const abbr = (name: string) => name.slice(0, 2).replace(/\./g, "").replace(/^./, c => c.toUpperCase())
const label = (d: DomainSummary) =>
  `${d.name} : ${statusLabel[d.status]}, disponibilité ${fmtPct(d.uptime_24h)}, ${d.counts.down} en panne, ${d.counts.degraded} lente(s)`

// Infobulle : une seule, placée au-dessus de l'alvéole (en dessous si elle sortirait en haut de la ruche).
const TIP_W = 250
const active = ref<(typeof cells.value)[number] | null>(null)
const tip = computed(() => {
  const a = active.value
  if (!a) return null
  const left = Math.min(Math.max(a.x, TIP_W / 2), Math.max(width.value - TIP_W / 2, TIP_W / 2))
  const below = a.y - H.value / 2 < 200
  return { left, top: below ? a.y + H.value / 2 + 8 : a.y - H.value / 2 - 8, below }
})
const certDays = computed(() => (active.value ? daysUntil(active.value.d.tls_expiry, now.value) : null))
</script>

<template>
  <div>
    <ul class="legend muted" aria-label="Légende">
      <li><span class="sw good" aria-hidden="true" />Site disponible</li>
      <li><span class="sw ring-down" aria-hidden="true" />Contour rouge : une URL au moins en panne</li>
      <li><span class="sw ring-deg" aria-hidden="true" />Contour jaune : une URL au moins lente</li>
      <li><span class="sw none" aria-hidden="true" />Gris : sans données ou en pause</li>
    </ul>

    <div ref="box" class="hive" :style="{ height: `${height}px`, '--w': `${W}px` }">
      <template v-if="width">
        <svg class="shape" :width="width" :height="height" aria-hidden="true">
          <polygon :points="outline" />
        </svg>
        <span
          v-for="(e, i) in empty" :key="`e${i}`" class="cell hole" aria-hidden="true"
          :style="{ left: `${e.x - W / 2}px`, top: `${e.y - H / 2}px`, width: `${W}px`, height: `${H}px` }"
        />
        <NuxtLink
          v-for="c in cells" :key="c.d.id" :to="{ path: `/domains/${c.d.id}`, query }"
          class="cell" :class="[`st-${c.d.status}`, fillClass(c.d)]"
          :style="{ left: `${c.x - W / 2}px`, top: `${c.y - H / 2}px`, width: `${W}px`, height: `${H}px` }" :aria-label="label(c.d)"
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
      </template>
    </div>
  </div>
</template>

<style scoped>
.legend { display: flex; flex-wrap: wrap; gap: 8px 24px; list-style: none; margin: 0 0 16px; padding: 0; font-size: var(--step--1); }
.legend li { display: flex; align-items: center; gap: 8px; }
.sw { width: 14px; height: 16px; clip-path: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%); background: var(--c); }
.sw.good { --c: var(--up-bar); }
.sw.ring-down { --c: var(--down); }
.sw.ring-deg { --c: var(--degraded); }
.sw.none { --c: var(--nodata); }

.hive { position: relative; margin: 0 0 24px; }
.shape { position: absolute; inset: 0; }
.shape polygon { fill: #0b0b0b; stroke: var(--line); stroke-width: 2; stroke-linejoin: round; }
.cell {
  --r: 4px; /* épaisseur du contour */
  position: absolute; display: block; text-decoration: none;
  --hex: polygon(50% 0, 100% 25%, 100% 75%, 50% 100%, 0 75%, 0 25%);
  transition: transform 120ms;
}
/* Place libre dans la ruche : alvéole vide très discrète, pour garder la forme en nid d'abeille. */
.hole { background: var(--surface); clip-path: var(--hex); opacity: 0.55; }
a.cell:hover, a.cell:focus-visible { transform: scale(1.08); z-index: 2; outline: none; }
a.cell:focus-visible .ring { background: var(--focus); }
.ring, .fill { position: absolute; display: grid; place-items: center; clip-path: var(--hex); }
.ring { inset: 0; background: var(--ring); }
.fill { inset: calc(var(--r) * 1.1547) var(--r); background: var(--fill); }
.abbr { font-family: var(--font-mono); font-weight: 600; font-size: calc(var(--w) * 0.28); letter-spacing: -0.02em; color: var(--on-fill); }

/* Intérieur : la disponibilité du site. */
.f-good { --fill: var(--up-bar); --on-fill: #04210f; }
.f-none { --fill: var(--nodata-soft); --on-fill: var(--ink-2); }
.f-paused { --fill: var(--surface); --on-fill: var(--ink-3); }
/* Contour : l'état du domaine. La panne l'emporte sur la lenteur ; sans problème il reste discret.
   L'ombre est portée par l'élément lui-même, hors de la forme : le clip-path ne la coupe pas. */
a.cell { --ring: color-mix(in srgb, var(--fill) 55%, #000); }
a.cell.st-down { --ring: var(--down); filter: drop-shadow(0 0 7px rgb(255 93 93 / 0.7)); }
a.cell.st-degraded { --ring: var(--degraded); filter: drop-shadow(0 0 7px rgb(242 179 61 / 0.6)); }
a.cell.st-nodata { --ring: var(--nodata); }
a.cell.st-paused { --ring: var(--paused); }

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
@media (prefers-reduced-motion: reduce) { .cell { transition: none; } }
</style>

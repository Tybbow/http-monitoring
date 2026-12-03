// Mise en forme des valeurs affichées (français, heure locale).
import type { Bucket, Status } from './types'

const nf = (digits: number) => new Intl.NumberFormat('fr-FR', { maximumFractionDigits: digits, minimumFractionDigits: digits })

/** Entier avec séparateur de milliers : 247 166. */
export const fmtInt = (v: number | null | undefined): string => (v == null ? '—' : new Intl.NumberFormat('fr-FR').format(v))

export function fmtMs(v: number | null | undefined): string {
  if (v == null) return '—'
  if (v >= 1000) return `${nf(v >= 10000 ? 1 : 2).format(v / 1000)} s`
  return `${nf(v < 10 ? 1 : 0).format(v)} ms`
}

export function fmtPct(v: number | null | undefined): string {
  if (v == null) return '—'
  if (v === 100) return '100 %'
  return `${nf(v >= 99 ? 2 : 1).format(v)} %`
}

export function fmtBytes(v: number | null | undefined): string {
  if (v == null) return '—'
  if (v < 1024) return `${Math.round(v)} o`
  if (v < 1024 * 1024) return `${nf(v < 10240 ? 1 : 0).format(v / 1024)} Ko`
  return `${nf(1).format(v / 1024 / 1024)} Mo`
}

export function fmtDateTime(iso: string | null | undefined): string {
  if (!iso) return '—'
  return new Date(iso).toLocaleString('fr-FR', { dateStyle: 'short', timeStyle: 'medium' })
}

export function fmtTime(iso: string): string {
  return new Date(iso).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })
}

/** « il y a 12 s », « il y a 3 min », « il y a 2 h », « il y a 4 j ». */
export function fmtAgo(iso: string | null | undefined, now = Date.now()): string {
  if (!iso) return 'jamais'
  const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000))
  if (s < 60) return `il y a ${s} s`
  if (s < 3600) return `il y a ${Math.floor(s / 60)} min`
  if (s < 86400) return `il y a ${Math.floor(s / 3600)} h`
  return `il y a ${Math.floor(s / 86400)} j`
}

/** Durée en secondes : « 45 s », « 2 min 05 s », « 1 h 05 ». */
export function fmtSeconds(total: number): string {
  const s = Math.max(0, Math.round(total))
  if (s < 60) return `${s} s`
  if (s < 3600) return `${Math.floor(s / 60)} min ${String(s % 60).padStart(2, '0')} s`
  return `${Math.floor(s / 3600)} h ${String(Math.floor((s % 3600) / 60)).padStart(2, '0')}`
}

/** Durée écoulée depuis iso : « 14 min », « 3 h 20 », « 2 j ». */
export function fmtDuration(iso: string | null | undefined, now = Date.now()): string {
  if (!iso) return '—'
  const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000))
  if (s < 60) return `${s} s`
  if (s < 3600) return `${Math.floor(s / 60)} min`
  if (s < 86400) {
    const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60)
    return m ? `${h} h ${String(m).padStart(2, '0')}` : `${h} h`
  }
  return `${Math.floor(s / 86400)} j`
}

export function daysUntil(iso: string | null | undefined, now = Date.now()): number | null {
  if (!iso) return null
  return Math.floor((new Date(iso).getTime() - now) / 86400000)
}

export const statusLabel: Record<Status, string> = {
  up: 'En ligne',
  degraded: 'Lent',
  down: 'En panne',
  nodata: 'Sans données',
  paused: 'En pause',
}

/** Ordre d'affichage des domaines dans les vues Ruche et Favicons : ceux en difficulté d'abord. */
export const statusRank: Record<Status, number> = { down: 0, degraded: 1, nodata: 2, up: 3, paused: 4 }

/** Deux premiers caractères d'un domaine, sans point : « x. » donne « X ». */
export const domainAbbr = (name: string) => name.slice(0, 2).replace(/\./g, '').replace(/^./, c => c.toUpperCase())

/** État d'une tranche de temps pour les barres d'historique. */
export function bucketStatus(b: Bucket): Status {
  if (b.checks === 0) return 'nodata'
  if (b.successes < b.checks) return 'down'
  if (b.violations > 0) return 'degraded'
  return 'up'
}

/** « 1.1.1.1 » → « 1.1.1.1 (Cloudflare) » */
export function dnsLabel(ip: string | undefined): string {
  const names: Record<string, string> = { '1.1.1.1': 'Cloudflare', '8.8.8.8': 'Google', '127.0.0.11': 'résolveur de Docker' }
  if (!ip) return '—'
  return names[ip] ? `${ip} (${names[ip]})` : ip
}

/** URL lisible : %C3%A9 → é (le lien garde l'URL d'origine). */
export function readableUrl(url: string): string {
  try { return decodeURI(url) } catch { return url }
}

export function pathOf(url: string): string {
  try {
    const u = new URL(url)
    return decodeURIComponent(u.pathname + u.search) || '/'
  } catch {
    return url
  }
}

export function plural(n: number, one: string, many: string): string {
  return `${n} ${n > 1 ? many : one}`
}

const INTERVALS = [
  { value: 60, label: '1 minute' }, { value: 300, label: '5 minutes' }, { value: 900, label: '15 minutes' },
  { value: 1800, label: '30 minutes' }, { value: 3600, label: '1 heure' },
]
/** Fréquences proposées ; une valeur posée par l'API (au moins 5 s) hors de la liste est ajoutée pour ne pas être perdue. */
export function intervalChoices(current?: number) {
  if (!current || INTERVALS.some(i => i.value === current)) return INTERVALS
  return [...INTERVALS, { value: current, label: `${current} s` }].sort((a, b) => a.value - b.value)
}

/** Largeur de l'infobulle d'un domaine (Ruche, Favicons), connue d'avance pour la garder dans le cadre. */
export const TIP_WIDTH = 250

/** Typographie française : espace insécable avant « : ; ? ! % » », après « «, et entre un nombre et son unité. */
export function fr(s: string): string {
  return s
    .replace(/ ([:;?!%»])/g, '\u00a0$1')
    .replace(/« /g, '«\u00a0')
    .replace(/(\d) (ms|s|h|min|j|jours|Ko|Mo|URL)\b/g, '$1\u00a0$2')
}

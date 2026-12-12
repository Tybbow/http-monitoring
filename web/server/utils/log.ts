// Journaux du serveur web. Chaque ligne reste sur la sortie standard du processus et, selon le niveau réglé dans
// l'administration (Paramètres > Système > Journaux), part par lots vers l'API, qui l'écrit dans le dossier des journaux sous le
// service « web » (le serveur web n'a pas accès à ce dossier). Jamais de mot de passe, de jeton ni de corps de requête.
import { $fetch } from 'ofetch'

export type LogLevel = 'debug' | 'info' | 'warn' | 'error'
const RANK: Record<LogLevel, number> = { debug: 10, info: 20, warn: 30, error: 40 }
const MIN_RANK: Record<string, number> = { none: 99, error: 40, warn: 30, info: 20, debug: 10 }

interface Line { t: string; level: LogLevel; msg: string; fields: Record<string, string> }

let queue: Line[] = []
let level = 'info' // le niveau réglé dans l'administration, relu toutes les 10 s
let timer: unknown // le minuteur d'envoi (Node : un objet ; le type DOM dit nombre)
let lastLevelRead = 0

/** Écrit une ligne si son niveau est assez grave pour le réglage en vigueur. */
export function webLog(l: LogLevel, msg: string, fields: Record<string, string | number | undefined> = {}) {
  if (RANK[l] < (MIN_RANK[level] ?? 20)) return
  const clean: Record<string, string> = {}
  for (const [k, v] of Object.entries(fields)) if (v !== undefined && !/pass|token|secret|key|cookie|authorization/i.test(k)) clean[k] = String(v)
  const line: Line = { t: new Date().toISOString(), level: l, msg, fields: clean }
  console[l === 'debug' ? 'log' : l](`time=${line.t} level=${l.toUpperCase()} service=web msg=${JSON.stringify(msg)}`, Object.keys(clean).length ? clean : '')
  if (queue.length < 2000) queue.push(line) // l'API injoignable ne fait pas grossir la mémoire sans fin
}

/** Démarre l'envoi par lots et la relecture du niveau (une fois). */
export function startWebLogs(apiBase: string, apiKey: string) {
  if (timer) return
  const headers = { 'X-API-Key': apiKey }
  const flush = async () => {
    if (Date.now() - lastLevelRead > 10_000) {
      lastLevelRead = Date.now()
      try {
        const s = await $fetch<{ config?: { level?: string } }>('/api/settings/logs', { baseURL: apiBase, headers, timeout: 5000 })
        if (s.config?.level) level = s.config.level
      } catch { /* l'API ne répond pas : on garde le dernier niveau */ }
    }
    if (!queue.length) return
    const lines = queue.splice(0, 400)
    try {
      await $fetch('/api/logs/ingest', { baseURL: apiBase, method: 'POST', headers, body: { lines }, timeout: 5000 })
    } catch { /* perdues pour les fichiers ; elles sont restées sur la sortie standard */ }
  }
  const t = setInterval(flush, 2000)
  ;(t as { unref?: () => void }).unref?.()
  timer = t
}

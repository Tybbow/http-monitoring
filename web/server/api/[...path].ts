// Relais vers l'API Go : ajoute la clé côté serveur pour qu'elle n'atteigne jamais le navigateur.
// Lecture libre ; écriture limitée à ce que l'interface utilise : tester, créer, modifier et supprimer une URL,
// s'abonner aux alertes par mail (et confirmer, se désabonner), retirer un abonné, envoyer un mail de test.
// Les messages d'erreur ne décrivent jamais le fonctionnement interne : introuvable, requête invalide ou
// service indisponible. Seuls les messages de validation d'un formulaire (création, modification, test)
// sont transmis tels quels, pour dire à l'utilisateur quel champ corriger.
import { FetchError } from 'ofetch'

const SAFE_PATH = /^[a-z0-9/_-]+$/i
const STREAMED = /\/(export|icon)$/
// En-têtes de la réponse transmis tels quels : type, nom de fichier, cache de l'icône et ses protections (un SVG ouvert
// directement ne doit exécuter aucun script).
const FORWARDED = ['content-type', 'content-disposition', 'cache-control', 'content-security-policy', 'x-content-type-options']
const WRITES: Record<string, RegExp> = {
  POST: /^(probe|favicon|monitors|subscriptions|subscription\/(confirm|unsubscribe)|settings\/mail\/test)$/,
  PATCH: /^monitors\/\d+$/,
  DELETE: /^(monitors|subscribers)\/\d+$/,
}

const notFound = () => createError({ statusCode: 404, statusMessage: 'Introuvable' })
const unavailable = () => createError({ statusCode: 503, statusMessage: 'Service momentanément indisponible' })

/** Erreur renvoyée au navigateur, à partir du code et du message de l'API. */
function publicError(method: string, status: number, message: string | undefined) {
  if (status === 404) return notFound()
  // 400 et 409 sur une écriture : message de validation destiné à l'utilisateur (champ à corriger, doublon).
  if (method !== 'GET' && (status === 400 || status === 409) && message) return createError({ statusCode: status, statusMessage: message })
  // 502 sur une écriture : un mail qui n'a pas pu partir ; le message le dit sans rien révéler du serveur.
  if (method !== 'GET' && status === 502 && message) return createError({ statusCode: 502, statusMessage: message })
  if (status >= 400 && status < 500 && status !== 401 && status !== 403) return createError({ statusCode: 400, statusMessage: 'Requête invalide' })
  return unavailable() // 401/403 (configuration) et 5xx : rien sur la cause
}

export default defineEventHandler(async (event): Promise<unknown> => {
  const path = getRouterParam(event, 'path') ?? ''
  if (!SAFE_PATH.test(path) || path.includes('..')) throw notFound()
  const method = event.method
  if (method !== 'GET' && !WRITES[method]?.test(path)) {
    throw createError({ statusCode: 405, statusMessage: 'Méthode non autorisée' })
  }
  const { apiBase, apiKey } = useRuntimeConfig(event)
  try {
    // Export (volumineux) et icône (image) : la réponse n'est pas du JSON, on la fait suivre au fil de l'eau.
    if (method === 'GET' && STREAMED.test(path)) {
      const res = await $fetch.raw(`/api/${path}`, {
        baseURL: apiBase, query: getQuery(event), headers: { 'X-API-Key': apiKey },
        responseType: 'stream', ignoreResponseError: true, timeout: 70000,
      })
      if (!res.ok) throw publicError(method, res.status, undefined)
      for (const h of FORWARDED) {
        const v = res.headers.get(h)
        if (v) setResponseHeader(event, h, v)
      }
      return sendStream(event, res._data as ReadableStream)
    }
    return await $fetch<unknown>(`/api/${path}`, {
      baseURL: apiBase,
      method,
      body: method === 'GET' ? undefined : await readBody(event),
      query: getQuery(event),
      headers: { 'X-API-Key': apiKey },
      timeout: 70000, // un test peut durer jusqu'à 60 s
    })
  } catch (err) {
    if (err && typeof err === 'object' && 'statusCode' in err && !(err instanceof FetchError)) throw err // erreur déjà formée ci-dessus
    if (err instanceof FetchError && err.statusCode) throw publicError(method, err.statusCode, err.data?.error)
    throw unavailable()
  }
})

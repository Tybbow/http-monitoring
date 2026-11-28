// Relais vers l'API Go : ajoute la clé côté serveur pour qu'elle n'atteigne jamais le navigateur.
// Lecture libre ; écriture limitée à ce que l'interface utilise : tester, créer, modifier et supprimer une URL.
import { FetchError } from 'ofetch'

const SAFE_PATH = /^[a-z0-9/_-]+$/i
const WRITES: Record<string, RegExp> = {
  POST: /^(probe|monitors)$/,
  PATCH: /^monitors\/\d+$/,
  DELETE: /^monitors\/\d+$/,
}

export default defineEventHandler(async (event): Promise<unknown> => {
  const path = getRouterParam(event, 'path') ?? ''
  if (!SAFE_PATH.test(path) || path.includes('..')) {
    throw createError({ statusCode: 400, statusMessage: 'Chemin invalide' })
  }
  const method = event.method
  if (method !== 'GET' && !WRITES[method]?.test(path)) {
    throw createError({ statusCode: 405, statusMessage: 'Action non autorisée depuis l\'interface' })
  }
  const { apiBase, apiKey } = useRuntimeConfig(event)
  try {
    // Export : la réponse peut être volumineuse, on la fait suivre au fil de l'eau sans la charger en mémoire.
    if (method === 'GET' && path.endsWith('/export')) {
      const res = await $fetch.raw(`/api/${path}`, {
        baseURL: apiBase, query: getQuery(event), headers: { 'X-API-Key': apiKey },
        responseType: 'stream', ignoreResponseError: true, timeout: 70000,
      })
      if (!res.ok) {
        let message = res.statusText
        try { message = JSON.parse(await new Response(res._data as ReadableStream).text()).error ?? message } catch { /* corps non JSON */ }
        throw createError({ statusCode: res.status, statusMessage: message })
      }
      for (const h of ['content-type', 'content-disposition']) {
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
    if (err instanceof FetchError && err.statusCode) {
      throw createError({ statusCode: err.statusCode, statusMessage: err.data?.error ?? err.statusMessage })
    }
    throw createError({ statusCode: 502, statusMessage: "L'API de monitoring ne répond pas" })
  }
})

// Branche les journaux du serveur web : démarrage, requêtes (niveau debug), erreurs.
export default defineNitroPlugin((nitro) => {
  const c = useRuntimeConfig()
  if (!c.apiBase || !c.apiKey) return
  startWebLogs(String(c.apiBase), String(c.apiKey))
  webLog('info', 'serveur web démarré')

  // L'adresse secrète de l'administration n'est jamais écrite : /<secret>/parametres devient /<admin>/parametres.
  const secret = String(c.adminPath ?? '').trim().replace(/^\/+|\/+$/g, '')
  const safe = (p: string | undefined) => {
    const path = (p ?? '').split('?')[0] ?? ''
    return secret && (path === `/${secret}` || path.startsWith(`/${secret}/`)) ? `/<admin>${path.slice(secret.length + 1)}` : path
  }
  const started = new WeakMap<object, number>()
  nitro.hooks.hook('request', (event) => { started.set(event, Date.now()) })
  nitro.hooks.hook('afterResponse', (event) => {
    const begin = started.get(event)
    const path = safe(event.path)
    // Les images et les fichiers du site ne méritent pas une ligne chacun.
    if (path.startsWith('/_nuxt/') || path.startsWith('/captures/') || path.startsWith('/fonts/')) return
    webLog('debug', 'requête', {
      method: event.method, path,
      status: event.node.res.statusCode, duration: begin ? `${Date.now() - begin}ms` : undefined,
    })
  })
  nitro.hooks.hook('error', (error, ctx) => {
    const status = (error as { statusCode?: number }).statusCode ?? 500
    if (status < 500) return // un 404 ou une requête refusée n'est pas une erreur du serveur
    webLog('error', 'erreur du serveur web', { path: safe(ctx.event?.path), message: String((error as Error).message ?? error).slice(0, 200) })
  })
})

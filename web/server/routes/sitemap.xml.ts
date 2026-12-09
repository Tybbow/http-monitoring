// sitemap.xml : les pages publiques, et la page de chaque domaine surveillé (mode public seulement ; l'adresse du site
// vient de PUBLIC_URL). Les pages des URL (/monitors/…) n'y figurent pas.
export default defineEventHandler(async (event) => {
  const base = siteUrl(event)
  const site = await readSite(event)
  if (!base || !site?.presentation) throw createError({ statusCode: 404, statusMessage: 'Introuvable' })
  setResponseHeader(event, 'Content-Type', 'application/xml; charset=utf-8')

  const { apiBase, apiKey } = useRuntimeConfig(event)
  const domains = await $fetch<Array<{ id: string }>>('/api/domains', { baseURL: apiBase, headers: { 'X-API-Key': apiKey }, timeout: 10000 }).catch(() => [])

  const pages: Array<[string, string]> = [['/', '1.0'], ['/domaines', '0.8'], ['/documentation', '0.7'], ['/rapport', '0.6'], ['/incidents', '0.5'], ['/a-propos', '0.4'], ['/mentions-legales', '0.2'], ['/confidentialite', '0.2'], ['/cgu', '0.2']]
  // Un sitemap compte 50 000 adresses au plus.
  for (const d of domains.slice(0, 50_000 - pages.length)) pages.push([`/domains/${d.id}`, '0.6'])
  const urls = pages.map(([p, prio]) => `  <url><loc>${base}${p}</loc><priority>${prio}</priority></url>`).join('\n')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`
})

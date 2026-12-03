// robots.txt : le site public se laisse indexer ; en mode interne, rien ne doit l'être.
export default defineEventHandler(async (event) => {
  setResponseHeader(event, 'Content-Type', 'text/plain; charset=utf-8')
  const site = await readSite(event)
  if (!site?.presentation) return 'User-agent: *\nDisallow: /\n'
  const base = siteUrl(event)
  return `User-agent: *\nAllow: /\nDisallow: /api/\n${base ? `\nSitemap: ${base}/sitemap.xml\n` : ''}`
})

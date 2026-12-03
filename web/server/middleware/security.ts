// En-têtes de sécurité de toutes les réponses. Le HTTPS (et son en-tête HSTS) se règle sur le serveur placé devant,
// voir la section « Mettre en ligne » du README.
export default defineEventHandler(async (event) => {
  setResponseHeaders(event, {
    'X-Content-Type-Options': 'nosniff',
    'X-Frame-Options': 'DENY', // le site ne s'affiche dans aucun cadre d'un autre site
    'Referrer-Policy': 'strict-origin-when-cross-origin',
    'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
  })
  // L'espace d'administration n'est jamais indexé (et n'apparaît pas dans robots.txt, qui révélerait son adresse).
  const cfg = await adminConfig(event)
  const path = event.path.split('?')[0]!
  if (cfg && (path === `/${cfg.path}` || path.startsWith(`/${cfg.path}/`))) {
    setResponseHeader(event, 'X-Robots-Tag', 'noindex, nofollow')
  }
})

// Relais public vers l'API Go (voir utils/relay.ts). Lecture libre, abonnement aux alertes par mail ; tout le reste
// demande la clé d'API dans l'en-tête X-API-Key (scripts). L'interface d'administration passe par son propre relais,
// sous l'adresse secrète de l'espace d'administration.
export default defineEventHandler(async (event) => {
  const access: Access = (await checkApiKey(event)) === 'valid' ? 'admin' : 'public'
  return relay(event, getRouterParam(event, 'path') ?? '', access)
})

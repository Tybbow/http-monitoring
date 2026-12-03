// Charge le mode du site avant l'affichage : la page d'accueil est rendue sur le serveur, présentation ou liste.
export default defineNuxtPlugin(async () => {
  const { site, refreshSite } = useSite()
  if (!site.value) await refreshSite()
})

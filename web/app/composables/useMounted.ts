/** true une fois le composant monté côté navigateur (évite les écarts serveur/client). */
export function useMounted() {
  const mounted = ref(false)
  onMounted(() => { mounted.value = true })
  return mounted
}

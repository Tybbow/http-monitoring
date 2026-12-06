<script setup lang="ts">
// Ancienne adresse des alertes par mail : elles sont maintenant dans Paramètres > Notifications.
const route = useRoute()
await navigateTo(`/${String(route.params.espace)}/parametres/notifications/abonnes`, { replace: true })
</script>

<template><div /></template>

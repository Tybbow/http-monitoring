<script setup lang="ts">
const S = settingsLabels
useHead({ title: `Connecteurs · ${S.title} · Administration · ntwrkperf` })
</script>

<template>
  <SettingsPanel title="Connecteurs d'alerte" :help="settingsHelp.connecteurs">
    <AdminChannels />
  </SettingsPanel>
</template>

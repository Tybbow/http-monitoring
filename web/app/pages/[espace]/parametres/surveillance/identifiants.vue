<script setup lang="ts">
const S = settingsLabels
useHead({ title: `Identifiants · ${S.title} · Administration · ntwrkperf` })
</script>

<template>
  <SettingsPanel title="Identifiants" :help="settingsHelp.identifiants">
    <AdminCredentials />
  </SettingsPanel>
</template>

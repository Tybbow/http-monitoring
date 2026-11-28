<!-- Logo : les cinq phases d'une requête. -->
<template>
  <svg class="mark" viewBox="0 0 30 10" aria-hidden="true">
    <rect x="0" y="0" width="4" height="10" fill="var(--phase-dns)" />
    <rect x="5" y="0" width="4" height="10" fill="var(--phase-connect)" />
    <rect x="10" y="0" width="5" height="10" fill="var(--phase-tls)" />
    <rect x="16" y="0" width="9" height="10" fill="var(--phase-ttfb)" />
    <rect x="26" y="0" width="4" height="10" fill="var(--phase-download)" />
  </svg>
</template>

<style scoped>
.mark { width: 30px; height: 10px; display: block; }
</style>

<template>
  <div class="shell">
    <AppHeader />
    <main class="wrap main">
      <NuxtPage />
    </main>
  </div>
</template>

<style scoped>
.shell { min-height: 100vh; }
.main { padding-top: 32px; padding-bottom: 80px; }
</style>

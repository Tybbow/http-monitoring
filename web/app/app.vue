<template>
  <div class="shell">
    <AppHeader />
    <main class="main">
      <div class="wrap">
        <NuxtPage />
      </div>
    </main>
  </div>
</template>

<style scoped>
/* Rail de navigation à gauche, contenu à droite. Sur petit écran, le rail passe en haut. */
.shell { display: grid; grid-template-columns: 248px minmax(0, 1fr); min-height: 100vh; }
.main { min-width: 0; padding-top: 36px; padding-bottom: 80px; }
@media (max-width: 960px) {
  .shell { grid-template-columns: minmax(0, 1fr); }
  .main { padding-top: 24px; }
}
</style>

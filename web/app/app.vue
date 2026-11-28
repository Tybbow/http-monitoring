<template>
  <div class="shell">
    <AppHeader />
    <div class="body">
      <AppSidebar />
      <main class="main">
        <div class="wrap">
          <NuxtPage />
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
/* Bandeau en haut, état global à gauche, contenu à droite. Sur petit écran, la barre de gauche est masquée. */
.shell { min-height: 100vh; }
.body { display: grid; grid-template-columns: 220px minmax(0, 1fr); }
.main { min-width: 0; padding-top: 32px; padding-bottom: 80px; }
@media (max-width: 960px) {
  .body { grid-template-columns: minmax(0, 1fr); }
  .main { padding-top: 24px; }
}
</style>

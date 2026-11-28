<template>
  <div class="shell">
    <AppHeader />
    <div class="body">
      <AppSidebar />
      <main class="main">
        <div class="wrap">
          <NuxtPage />
        </div>
        <footer class="wrap foot">
          Fait avec <span class="heart">♥</span> par
          <a href="https://github.com/Tybbow" target="_blank" rel="noopener">Tybbow</a>
        </footer>
      </main>
    </div>
  </div>
</template>

<style scoped>
/* Bandeau en haut, état global à gauche, contenu à droite. Sur petit écran, la barre de gauche est masquée. */
.shell { min-height: 100vh; }
.body { display: grid; grid-template-columns: 220px minmax(0, 1fr); }
.main { min-width: 0; padding-top: 32px; padding-bottom: 24px; display: flex; flex-direction: column; min-height: calc(100vh - 57px); }
.main > .wrap:first-child { flex: 1; width: 100%; padding-bottom: 56px; }
/* Pied de page discret, collé en bas même sur une page courte. */
.foot { width: 100%; padding-top: 20px; border-top: 1px solid var(--line-soft); color: var(--ink-3); font-size: var(--step--1); }
.foot a { color: var(--ink-2); }
.foot a:hover { color: var(--ink); }
.heart { color: var(--down); }
@media (max-width: 960px) {
  .body { grid-template-columns: minmax(0, 1fr); }
  .main { padding-top: 24px; }
}
</style>

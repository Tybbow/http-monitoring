<script setup lang="ts">
// Écran de connexion de l'espace d'administration : un mot de passe, rien d'autre. Le serveur limite les essais
// (au bout de cinq erreurs, la connexion est bloquée un quart d'heure) et n'indique jamais ce qui a échoué en dehors
// de « mot de passe incorrect » ou « trop de tentatives ».
const L = adminLabels.login
const { state, expired, base } = useAdmin()

const password = ref('')
const busy = ref(false)
const error = ref('')
const field = ref<HTMLInputElement>()
onMounted(() => field.value?.focus())

async function submit() {
  busy.value = true
  error.value = ''
  try {
    await $fetch(`${base.value}/login`, { method: 'POST', body: { password: password.value } })
    password.value = ''
    expired.value = false
    state.value = 'in'
  } catch (e: any) {
    const code = e?.statusCode ?? e?.response?.status
    error.value = code === 401 || code === 429 ? apiError(e) : L.unavailable
    password.value = ''
    field.value?.focus()
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="login">
    <form class="panel" @submit.prevent="submit">
      <PhaseMark class="mark" />
      <h1 class="title">{{ L.title }}</h1>
      <p class="muted intro">{{ expired ? L.expired : L.intro }}</p>
      <label class="field">
        <span>{{ L.password }}</span>
        <input
          ref="field" v-model="password" type="password" class="input" required autocomplete="current-password"
          :aria-invalid="error ? 'true' : undefined" aria-describedby="login-error"
        >
      </label>
      <p id="login-error" class="err" role="alert">{{ error }}</p>
      <button type="submit" class="btn primary" :disabled="busy || !password">{{ busy ? L.busy : L.submit }}</button>
    </form>
  </main>
</template>

<style scoped>
.login { min-height: 100vh; display: grid; place-items: center; padding: 32px var(--gutter); }
.panel {
  width: min(100%, 380px); display: grid; gap: 14px; padding: 28px 28px 26px;
  background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
}
.mark { width: 45px; height: 15px; }
.title { margin: 6px 0 0; font-family: var(--font-mono); font-size: var(--step-2); font-weight: 600; letter-spacing: -0.02em; }
.intro { margin: 0 0 6px; }
.field { display: grid; gap: 6px; font-size: var(--step--1); color: var(--ink-2); }
.input[aria-invalid='true'] { border-color: var(--down); }
.err { margin: 0; min-height: 1.4em; color: var(--down); font-weight: 600; font-size: var(--step--1); }
.btn { justify-self: start; }
</style>

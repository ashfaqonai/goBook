<script setup lang="ts">
import { useAuth } from "./composables/useAuth";
import CounterPanel from "./components/CounterPanel.vue";
import TodoApp from "./components/TodoApp.vue";

const { user, login, logout } = useAuth();

function signIn() {
  login({ id: "1", email: "ashfaq@example.com", name: "Ashfaq" });
}
</script>

<template>
  <main class="page">
    <h1>Chapter 4 — Vue + TypeScript</h1>

    <section>
      <h2>Auth composable</h2>
      <p v-if="user">Signed in as {{ user.email }}</p>
      <p v-else>Signed out</p>
      <button type="button" @click="signIn">Login</button>
      <button type="button" @click="logout">Logout</button>
    </section>

    <CounterPanel />
    <TodoApp />
  </main>
</template>

<style scoped>
.page {
  font-family: system-ui, sans-serif;
  padding: 1.5rem;
  max-width: 720px;
}
section {
  margin-bottom: 1.5rem;
}
button {
  margin-right: 0.5rem;
}
</style>

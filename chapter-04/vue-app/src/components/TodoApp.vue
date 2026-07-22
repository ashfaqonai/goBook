<script setup lang="ts">
import { useTodos } from "../composables/useTodos";

const { todos, addTodo } = useTodos();
</script>

<template>
  <section>
    <h2>Todos</h2>
    <button type="button" @click="addTodo('New Task')">Add Todo</button>
    <div v-for="todo in todos" :key="todo.id">
      {{ todo.title }} - {{ todo.completed ? "Done" : "Pending" }}
    </div>
  </section>
</template>

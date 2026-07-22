import { ref } from "vue";
import type { Todo } from "../types";

export function useTodos() {
  const todos = ref<Todo[]>([]);

  function addTodo(title: string) {
    todos.value.push({
      id: todos.value.length + 1,
      title,
      completed: false,
    });
  }

  return { todos, addTodo };
}

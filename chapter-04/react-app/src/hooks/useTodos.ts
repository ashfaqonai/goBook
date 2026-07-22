import { useState } from "react";
import type { Todo } from "../types";

const initialTodos: Todo[] = [];

export function useTodos() {
  const [todos, setTodos] = useState<Todo[]>(initialTodos);

  function addTodo(todo: Todo) {
    setTodos([...todos, todo]);
  }

  function addTodoByTitle(title: string) {
    addTodo({
      id: todos.length + 1,
      title,
      completed: false,
    });
  }

  return { todos, addTodo, addTodoByTitle };
}

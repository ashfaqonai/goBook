import { useTodos } from "../hooks/useTodos";

export function TodoApp() {
  const { todos, addTodoByTitle } = useTodos();

  return (
    <div>
      <h2>Todos</h2>
      <button type="button" onClick={() => addTodoByTitle("New Task")}>
        Add Todo
      </button>
      <div>
        {todos.map((todo) => (
          <div key={todo.id}>
            {todo.title} - {todo.completed ? "Done" : "Pending"}
          </div>
        ))}
      </div>
    </div>
  );
}

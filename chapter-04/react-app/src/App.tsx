import { useReducer, useState } from "react";
import { authReducer, initialAuthState } from "./auth/authReducer";
import { Counter } from "./components/Counter";
import { Greeting } from "./components/Greeting";
import { List } from "./components/List";
import { Modal } from "./components/Modal";
import { TodoApp } from "./components/TodoApp";

const demoUsers = [
  { id: "1", name: "Alice" },
  { id: "2", name: "Bob" },
];

function App() {
  const [auth, dispatch] = useReducer(authReducer, initialAuthState);
  const [modalOpen, setModalOpen] = useState(false);

  return (
    <main style={{ fontFamily: "system-ui", padding: "1.5rem", maxWidth: 720 }}>
      <h1>Chapter 4 — React + TypeScript</h1>

      <section>
        <Greeting name="Ashfaq" />
        <Counter />
      </section>

      <section>
        <h2>Auth reducer</h2>
        <p>
          {auth.isAuthenticated
            ? `Signed in as ${auth.user?.email}`
            : "Signed out"}
        </p>
        <button
          type="button"
          onClick={() =>
            dispatch({
              type: "LOGIN",
              payload: { id: "1", email: "ashfaq@example.com", name: "Ashfaq" },
            })
          }
        >
          Login
        </button>
        <button type="button" onClick={() => dispatch({ type: "LOGOUT" })}>
          Logout
        </button>
      </section>

      <section>
        <h2>Generic List</h2>
        <List items={demoUsers} render={(user) => <span>{user.name}</span>} />
      </section>

      <section>
        <button type="button" onClick={() => setModalOpen(true)}>
          Open modal
        </button>
        <Modal
          isOpen={modalOpen}
          title="Typed Modal"
          onClose={() => setModalOpen(false)}
        >
          <p>Props are an explicit TypeScript contract.</p>
        </Modal>
      </section>

      <TodoApp />
    </main>
  );
}

export default App;

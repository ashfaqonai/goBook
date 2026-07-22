import { useState } from "react";

export function Counter() {
  const [count, setCount] = useState(0);

  return (
    <div>
      <p>Count: {count}</p>
      <button type="button" onClick={() => setCount((previous) => previous + 1)}>
        Increment
      </button>
    </div>
  );
}

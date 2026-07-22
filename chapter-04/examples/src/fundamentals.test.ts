import { describe, it } from "node:test";
import assert from "node:assert/strict";
import { format, isUser, wrap } from "./generics.js";
import { describeResult } from "./result.js";
import { parseUser } from "./validation.js";
import type { UserUpdate } from "./types.js";

describe("TypeScript fundamentals", () => {
  it("wraps values with generics", () => {
    assert.deepEqual(wrap(42), { value: 42 });
  });

  it("formats strings and numbers with typeof narrowing", () => {
    assert.equal(format("hello"), "HELLO");
    assert.equal(format(3.14159), "3.14");
  });

  it("narrows unknown values with a type predicate", () => {
    assert.equal(isUser({ id: "1", email: "a@b.com" }), true);
    assert.equal(isUser({ id: 1 }), false);
  });

  it("handles discriminated Result unions exhaustively", () => {
    const text = describeResult(
      { status: "success", data: { id: "1", email: "a@b.com" } },
      {
        showSpinner: () => "loading",
        render: (u) => u.email,
        showError: (m) => m,
      },
    );
    assert.equal(text, "a@b.com");
  });

  it("supports Partial utility updates", () => {
    const update: UserUpdate = { email: "new@example.com" };
    assert.equal(update.email, "new@example.com");
  });

  it("validates external JSON with Zod", () => {
    const bad = parseUser(JSON.parse("{}"));
    assert.equal(bad.success, false);

    const good = parseUser({ id: 1, name: "Alice" });
    assert.equal(good.success, true);
  });
});

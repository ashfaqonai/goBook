import type { Result, User } from "./types.js";

export function describeResult(
  result: Result,
  handlers: {
    showSpinner: () => string;
    render: (data: User) => string;
    showError: (message: string) => string;
  },
): string {
  switch (result.status) {
    case "loading":
      return handlers.showSpinner();
    case "success":
      return handlers.render(result.data);
    case "error":
      return handlers.showError(result.message);
  }
}

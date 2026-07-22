export function wrap<T>(value: T): { value: T } {
  return { value };
}

export async function fetchJSON<T>(url: string): Promise<T> {
  const response = await fetch(url);
  return response.json() as Promise<T>;
}

export function format(value: string | number): string {
  return typeof value === "string" ? value.toUpperCase() : value.toFixed(2);
}

export function isUser(value: unknown): value is { id: string; email: string } {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof (value as { id: unknown }).id === "string"
  );
}

export function createHandler<T>(fn: (arg: T) => void): (arg: T) => void {
  return (arg: T) => fn(arg);
}

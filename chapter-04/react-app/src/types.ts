export interface User {
  id: string;
  email: string;
  name?: string;
}

export interface Todo {
  id: number;
  title: string;
  completed: boolean;
}

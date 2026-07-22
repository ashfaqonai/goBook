export interface User {
  id: string;
  email: string;
}

export interface Product {
  id: string;
  name: string;
}

export interface Todo {
  id: number;
  title: string;
  completed: boolean;
}

export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
}

export type LoadState = "idle" | "loading" | "success" | "error";

export type Result =
  | { status: "loading" }
  | { status: "success"; data: User }
  | { status: "error"; message: string };

export type Timestamped = {
  createdAt: string;
};

export type Entity = {
  id: string;
} & Timestamped;

export type Auditable = {
  createdAt: string;
  updatedAt: string;
};

export type AuditableProduct = {
  id: string;
  name: string;
} & Auditable;

export type FullUser = {
  id: string;
  name: string;
  email: string;
  role: string;
};

export type UserUpdate = Partial<Omit<FullUser, "id">>;

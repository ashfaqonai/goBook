import { ref } from "vue";
import type { User } from "../types";

export function useAuth() {
  const user = ref<User | null>(null);

  function login(u: User) {
    user.value = u;
  }

  function logout() {
    user.value = null;
  }

  return {
    user,
    login,
    logout,
  };
}

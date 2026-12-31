import { createContext, useContext } from "react";
import type { AuthConfig, CurrentUser } from "@/lib/api";

export interface AuthContextValue {
  /** Null on the pages for guests. */
  user: CurrentUser | null;
  config: AuthConfig;
  refetch: () => void;
  formatTime: (iso?: string | null) => string;
}

export const AuthContext = createContext<AuthContextValue | null>(null);

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth needs an AuthContext");
  return value;
}

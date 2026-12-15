"use client";

import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { getCurrentUser } from "@/auth/authHandlers";
import type { UserResponse } from "@/types";

const CurrentUserContext = createContext<UserResponse | null>(null);

/** Loads the logged-in account once for the app shell. */
export function CurrentUserProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<UserResponse | null>(null);

  useEffect(() => {
    getCurrentUser()
      .then(setUser)
      // A 401 already redirected to /login (see apiFetch); other errors leave
      // the name blank rather than breaking the page.
      .catch(() => setUser(null));
  }, []);

  return <CurrentUserContext value={user}>{children}</CurrentUserContext>;
}

/** The logged-in account, or null while it is loading. */
export function useCurrentUser(): UserResponse | null {
  return useContext(CurrentUserContext);
}

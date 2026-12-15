"use client";

import { useState } from "react";
import { LogOut } from "lucide-react";
import { displayNameOf, logout } from "@/auth/authHandlers";
import { useCurrentUser } from "@/auth/CurrentUser";

export function TopNav() {
  const user = useCurrentUser();
  const [signingOut, setSigningOut] = useState(false);

  const handleLogout = async () => {
    setSigningOut(true);
    try {
      await logout();
    } catch (error) {
      console.error("Error signing out:", error);
    } finally {
      window.location.assign("/login");
    }
  };

  return (
    <header className="fixed top-0 w-full z-50 glass-nav bg-white/80 dark:bg-slate-900/80 shadow-[0_12px_40px_rgba(0,93,182,0.06)] flex justify-between items-center px-6 md:px-8 h-16">
      <div className="flex items-center gap-4 md:pl-64">
        <span className="font-manrope tracking-tight font-bold text-xl md:text-2xl text-blue-700 dark:text-blue-400">
          Calo Hub
        </span>
      </div>

      <div className="flex items-center gap-3 md:gap-4">
        {user ? (
          <div className="text-right hidden sm:block">
            <p className="text-xs font-bold text-on-surface">{displayNameOf(user)}</p>
            <p className="text-[10px] text-on-surface-variant font-medium">@{user.username}</p>
          </div>
        ) : null}
        <button
          type="button"
          onClick={() => void handleLogout()}
          disabled={signingOut}
          className="cursor-pointer flex items-center gap-2 rounded-lg border border-outline-variant/40 px-3 py-2 text-xs font-bold text-on-surface transition-colors hover:text-primary disabled:opacity-60"
        >
          <LogOut className="w-4 h-4" />
          <span className="hidden sm:inline">{signingOut ? "Signing out..." : "Log out"}</span>
        </button>
      </div>
    </header>
  );
}

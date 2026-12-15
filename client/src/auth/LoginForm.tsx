"use client";

import { useState, type FormEvent } from "react";
import { Activity, LogIn } from "lucide-react";
import { login } from "@/auth/authHandlers";

export function LoginForm({ next }: { next: string }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setSubmitting(true);
    setError(null);
    try {
      await login(username.trim(), password);
      // Full navigation so the app shell loads with the new session.
      window.location.assign(next);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Sign in failed.");
      setPassword("");
      setSubmitting(false);
    }
  };

  return (
    <main className="flex min-h-screen items-center justify-center bg-background px-4">
      <div className="w-full max-w-sm rounded-xl bg-surface-container-lowest p-8 ambient-shadow">
        <div className="mb-8 flex items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary">
            <Activity className="h-6 w-6 text-white" />
          </div>
          <div>
            <h1 className="font-manrope text-lg font-bold leading-none text-blue-700">Calo Hub</h1>
            <p className="mt-1 text-[10px] font-semibold uppercase tracking-widest text-outline-variant">
              Sign in to continue
            </p>
          </div>
        </div>

        <form onSubmit={(event) => void handleSubmit(event)} className="space-y-4">
          <div className="space-y-2">
            <label htmlFor="username" className="block text-[11px] font-bold uppercase tracking-widest text-outline">
              Username
            </label>
            <input
              id="username"
              name="username"
              autoComplete="username"
              autoFocus
              required
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              className="w-full rounded-lg border border-outline-variant bg-surface-container-high px-4 py-3 text-on-surface outline-none focus:border-primary"
            />
          </div>

          <div className="space-y-2">
            <label htmlFor="password" className="block text-[11px] font-bold uppercase tracking-widest text-outline">
              Password
            </label>
            <input
              id="password"
              name="password"
              type="password"
              autoComplete="current-password"
              required
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              className="w-full rounded-lg border border-outline-variant bg-surface-container-high px-4 py-3 text-on-surface outline-none focus:border-primary"
            />
          </div>

          {error ? (
            <p role="alert" className="text-sm text-error">
              {error}
            </p>
          ) : null}

          <button
            type="submit"
            disabled={submitting}
            className="flex w-full cursor-pointer items-center justify-center gap-2 rounded-lg bg-primary px-4 py-3 font-bold text-on-primary disabled:opacity-60"
          >
            <LogIn className="h-4 w-4" />
            {submitting ? "Signing in..." : "Sign in"}
          </button>
        </form>

        <p className="mt-6 text-center text-xs text-on-surface-variant">
          Accounts are issued by your administrator.
        </p>
      </div>
    </main>
  );
}

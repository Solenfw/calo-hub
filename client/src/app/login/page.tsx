import type { Metadata } from "next";
import { LoginForm } from "@/auth/LoginForm";

export const metadata: Metadata = {
  title: "Sign in · Calo Hub",
};

export default async function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ [key: string]: string | string[] | undefined }>;
}) {
  const { next } = await searchParams;
  return <LoginForm next={safeRedirectPath(next)} />;
}

// Only same-site paths: "/report" is fine, "//evil.com" or "https://..." is not.
function safeRedirectPath(value: string | string[] | undefined): string {
  const path = Array.isArray(value) ? value[0] : value;
  if (!path || !path.startsWith("/") || path.startsWith("//") || path.startsWith("/\\")) {
    return "/";
  }
  return path;
}

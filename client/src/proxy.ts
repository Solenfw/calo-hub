import { NextResponse, type NextRequest } from "next/server";

// Must match auth.SessionCookieName in the Go server.
const SESSION_COOKIE = "calo_session";

// Optimistic check: only looks for the session cookie, never whether the
// session is valid. The Go API validates every request and clears the cookie
// when a session is expired or revoked, after which this redirect applies.
export function proxy(request: NextRequest) {
  if (request.cookies.has(SESSION_COOKIE)) {
    return NextResponse.next();
  }

  const loginUrl = new URL("/login", request.url);
  const next = request.nextUrl.pathname + request.nextUrl.search;
  if (next !== "/") {
    loginUrl.searchParams.set("next", next);
  }
  return NextResponse.redirect(loginUrl);
}

export const config = {
  // Everything except the API rewrite, the login page, and static assets.
  matcher: ["/((?!api/|login|_next/static|_next/image|favicon.ico|icon.svg).*)"],
};

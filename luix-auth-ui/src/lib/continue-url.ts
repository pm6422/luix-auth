/**
 * The request of the application that the user comes from, or null. Anything else is ignored, so
 * that a link to the sign-in page cannot lead to another site.
 */
export function readContinueUrl(searchParams: URLSearchParams): string | null {
  const url = searchParams.get("continue");
  return url?.startsWith("/oidc/auth?") ? url : null;
}

export function readClientId(continueUrl: string | null): string | null {
  if (!continueUrl) return null;
  return new URL(continueUrl, window.location.origin).searchParams.get(
    "client_id",
  );
}

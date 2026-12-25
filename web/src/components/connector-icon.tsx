import { useEffect, useState } from "react";
import { cn, useTheme } from "@luixtech/ui";
import {
  LetterBoldDuotone,
  LinkSquareBoldDuotone,
  ShieldKeyholeBoldDuotone,
} from "solar-icon-set";
import { isValidHttpUrl } from "@/lib/validation";

interface ConnectorIconProps {
  connectorKey: string;
  category?: "social" | "email";
  logoUrl?: string;
  darkLogoUrl?: string;
  name?: string;
  size?: "sm" | "md";
  className?: string;
}

/**
 * Renders a connector's custom light/dark icon URL when configured and valid,
 * falling back to built-in provider brand marks.
 */
export function ConnectorIcon({
  connectorKey,
  category,
  logoUrl,
  darkLogoUrl,
  name,
  size = "sm",
  className,
}: ConnectorIconProps) {
  const { theme } = useTheme();
  const isDark =
    theme === "dark" ||
    (theme === "system" &&
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-color-scheme: dark)").matches);

  const resolvedUrl = (
    isDark ? darkLogoUrl || logoUrl : logoUrl || darkLogoUrl
  )?.trim();

  const [imgFailed, setImgFailed] = useState(false);

  useEffect(() => {
    setImgFailed(false);
  }, [resolvedUrl]);

  const dimClass = size === "md" ? "size-5" : "size-4";
  const pxSize = size === "md" ? 20 : 16;

  if (resolvedUrl && isValidHttpUrl(resolvedUrl) && !imgFailed) {
    return (
      <img
        src={resolvedUrl}
        alt={name || connectorKey}
        draggable={false}
        onError={() => setImgFailed(true)}
        className={cn(dimClass, "object-contain shrink-0", className)}
      />
    );
  }

  if (connectorKey === "google") {
    return (
      <svg
        viewBox="0 0 24 24"
        aria-hidden="true"
        className={cn(dimClass, "shrink-0", className)}
      >
        <path
          fill="#4285F4"
          d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
        />
        <path
          fill="#34A853"
          d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
        />
        <path
          fill="#FBBC05"
          d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
        />
        <path
          fill="#EA4335"
          d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
        />
      </svg>
    );
  }

  if (connectorKey === "github") {
    return (
      <svg
        viewBox="0 0 24 24"
        fill="currentColor"
        aria-hidden="true"
        className={cn(dimClass, "shrink-0", className)}
      >
        <path d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0 1 12 6.844a9.59 9.59 0 0 1 2.504.337c1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.02 10.02 0 0 0 22 12.017C22 6.484 17.522 2 12 2z" />
      </svg>
    );
  }

  if (connectorKey === "generic_oidc") {
    return (
      <svg
        viewBox="0 0 24 24"
        fill="currentColor"
        aria-hidden="true"
        className={cn(dimClass, "shrink-0", className)}
      >
        <path d="M13.5 2.5v16.03l-2.5 1.18V3.68L13.5 2.5zm-4.5 5.1c-3.92.62-6.8 2.79-6.8 5.4 0 2.67 3.01 4.88 7.05 5.44v-2.16c-2.54-.49-4.35-1.76-4.35-3.28 0-1.46 1.67-2.69 4.1-3.22V7.6zm6 0v2.18c1.49.33 2.71.97 3.43 1.77l-2.18.92 5.55.98-1.43-4.63-1.69.71c-1.01-.95-2.28-1.63-3.68-1.93z" />
      </svg>
    );
  }

  if (connectorKey === "generic_oauth2") {
    return (
      <ShieldKeyholeBoldDuotone
        size={pxSize}
        className={cn("shrink-0", className)}
      />
    );
  }

  if (connectorKey === "smtp" || category === "email") {
    return (
      <LetterBoldDuotone size={pxSize} className={cn("shrink-0", className)} />
    );
  }

  return (
    <LinkSquareBoldDuotone
      size={pxSize}
      className={cn("shrink-0", className)}
    />
  );
}

import { cn } from "@luixtech/ui";

interface PassportLogoProps {
  className?: string;
  size?: "sm" | "md" | "lg";
  showText?: boolean;
}

/**
 * Luix Passport brand mark using the canonical static SVG assets.
 */
export function PassportLogo({
  className,
  size = "md",
  showText = true,
}: PassportLogoProps) {
  const sizeClass = showText
    ? size === "sm"
      ? "h-6 w-auto"
      : size === "lg"
        ? "h-12 w-auto"
        : "h-8 w-auto"
    : size === "sm"
      ? "size-6"
      : size === "lg"
        ? "size-12"
        : "size-8";

  return (
    <img
      src={
        showText
          ? "/assets/images/logos/logo-with-text.svg"
          : "/assets/images/logos/logo.svg"
      }
      alt="Luix Passport"
      draggable={false}
      className={cn(sizeClass, "select-none shrink-0", className)}
    />
  );
}

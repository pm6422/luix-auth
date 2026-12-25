/* luix-style-ignore: brand logo artwork uses signature emerald-to-ocean-teal origami ribbon palette */
import { useId } from "react";
import { cn } from "@luixtech/ui";

interface PassportLogoProps {
  className?: string;
  size?: "sm" | "md" | "lg";
  showText?: boolean;
}

/**
 * Luix Passport Origami P ribbon emblem in emerald-to-ocean-teal gradients.
 */
export function PassportLogo({
  className,
  size = "md",
  showText = true,
}: PassportLogoProps) {
  const uid = useId().replace(/:/g, "");
  const iconClass =
    size === "sm" ? "size-6" : size === "lg" ? "size-12" : "size-8";
  const textClass =
    size === "sm" ? "text-xs" : size === "lg" ? "text-lg" : "text-sm";

  const id = (name: string) => `lp-${uid}-${name}`;

  return (
    <span
      className={cn(
        "inline-flex items-center gap-2.5 select-none shrink-0",
        className,
      )}
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="48 48 416 416"
        fill="none"
        role="img"
        aria-label="Luix Passport"
        className={cn(iconClass, "shrink-0")}
      >
        <defs>
          <clipPath id={id("clip")} clipRule="evenodd">
            <path
              fillRule="evenodd"
              d="M 119,400 L 119,205 A 137,137 0 1 1 256,342 L 207,342 L 207,400 A 44,44 0 0 1 119,400 Z M 207,156 L 256,156 A 49,49 0 0 1 256,254 L 207,254 Z"
            />
          </clipPath>
          <linearGradient
            id={id("bowl-lower")}
            x1="207"
            y1="342"
            x2="386"
            y2="195"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#0b756d" />
            <stop offset="52%" stopColor="#0e9181" />
            <stop offset="100%" stopColor="#0a6f6b" />
          </linearGradient>
          <linearGradient
            id={id("shadow-under")}
            x1="295"
            y1="156"
            x2="338"
            y2="274"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#043e3b" stopOpacity="0.56" />
            <stop offset="58%" stopColor="#043e3b" stopOpacity="0.18" />
            <stop offset="100%" stopColor="#043e3b" stopOpacity="0" />
          </linearGradient>
          <linearGradient
            id={id("tuck-bottom")}
            x1="207"
            y1="298"
            x2="245"
            y2="298"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#043937" stopOpacity="0.50" />
            <stop offset="100%" stopColor="#043937" stopOpacity="0" />
          </linearGradient>
          <linearGradient
            id={id("fold-upper")}
            x1="207"
            y1="108"
            x2="388"
            y2="264"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#0d8f7a" />
            <stop offset="50%" stopColor="#15b889" />
            <stop offset="100%" stopColor="#34de9f" />
          </linearGradient>
          <linearGradient
            id={id("top-crease")}
            x1="212"
            y1="112"
            x2="274"
            y2="112"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#054a42" stopOpacity="0.36" />
            <stop offset="100%" stopColor="#054a42" stopOpacity="0" />
          </linearGradient>
          <linearGradient
            id={id("stem-front")}
            x1="126"
            y1="84"
            x2="218"
            y2="440"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#3be4a6" />
            <stop offset="52%" stopColor="#1cc98e" />
            <stop offset="100%" stopColor="#0dad78" />
          </linearGradient>
        </defs>

        <g clipPath={`url(#${id("clip")})`}>
          {/* Layer 1: Lower back bowl */}
          <rect
            x="110"
            y="60"
            width="295"
            height="395"
            fill={`url(#${id("bowl-lower")})`}
          />
          <path
            d="M 207,156 L 260,156 C 338,156 386,216 368,295 L 330,322 C 344,244 316,184 246,166 L 207,166 Z"
            fill={`url(#${id("shadow-under")})`}
          />
          <rect
            x="207"
            y="254"
            width="38"
            height="90"
            fill={`url(#${id("tuck-bottom")})`}
          />

          {/* Layer 2: Upper-right sweeping origami fold */}
          <path
            d="M 207,156 C 207,108 230,74 268,68.53 A 137,137 0 0 1 362.5,291.2 C 384,246 346,156 256,156 Z"
            fill={`url(#${id("fold-upper")})`}
          />
          <path
            d="M 207,156 C 207,108 230,74 268,68.53 L 296,68.53 C 254,84 232,118 228,156 Z"
            fill={`url(#${id("top-crease")})`}
          />

          {/* Layer 3: Front-left vertical stem and upper-left arch */}
          <path
            d="M 119,400 L 119,205 A 137,137 0 0 1 268,68.53 C 230,74 207,108 207,156 L 207,400 A 44,44 0 0 1 119,400 Z"
            fill={`url(#${id("stem-front")})`}
          />
        </g>
      </svg>

      {showText && (
        <span
          className={cn(
            textClass,
            "font-black uppercase tracking-[0.12em] text-foreground leading-none whitespace-nowrap",
          )}
        >
          Luix Passport
        </span>
      )}
    </span>
  );
}

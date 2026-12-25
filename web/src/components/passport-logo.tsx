/* luix-style-ignore: brand logo artwork preserves signature Royal Violet (#7c3aed) and Crimson Coral (#f4374c) interwoven knot */
import { useId } from "react";
import { cn } from "@luixtech/ui";

interface PassportLogoProps {
  className?: string;
  size?: "sm" | "md" | "lg";
  showText?: boolean;
}

/**
 * Luix Passport sculpted 4-fold interlocking knot emblem evolved from the legacy
 * brand identity (Royal Violet #7c3aed + Crimson Coral #f4374c).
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
        viewBox="40 40 432 432"
        fill="none"
        role="img"
        aria-label="Luix Passport"
        className={cn(iconClass, "shrink-0")}
      >
        <defs>
          <linearGradient
            id={id("bar-l")}
            x1="-46"
            y1="-92"
            x2="-46"
            y2="92"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#8b5cf6" />
            <stop offset="50%" stopColor="#7c3aed" />
            <stop offset="100%" stopColor="#6d28d9" />
          </linearGradient>
          <linearGradient
            id={id("bar-r")}
            x1="46"
            y1="-92"
            x2="46"
            y2="92"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#6d28d9" />
            <stop offset="50%" stopColor="#7c3aed" />
            <stop offset="100%" stopColor="#8b5cf6" />
          </linearGradient>
          <linearGradient
            id={id("bar-t")}
            x1="-92"
            y1="-46"
            x2="92"
            y2="-46"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#fb7185" />
            <stop offset="50%" stopColor="#f4374c" />
            <stop offset="100%" stopColor="#e11d48" />
          </linearGradient>
          <linearGradient
            id={id("bar-b")}
            x1="-92"
            y1="46"
            x2="92"
            y2="46"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#e11d48" />
            <stop offset="50%" stopColor="#f4374c" />
            <stop offset="100%" stopColor="#fb7185" />
          </linearGradient>

          <linearGradient
            id={id("lobe-n")}
            x1="-46"
            y1="-92"
            x2="-92"
            y2="-46"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#8b5cf6" />
            <stop offset="50%" stopColor="#a855f7" />
            <stop offset="100%" stopColor="#fb7185" />
          </linearGradient>
          <linearGradient
            id={id("lobe-e")}
            x1="46"
            y1="-92"
            x2="92"
            y2="-46"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#6d28d9" />
            <stop offset="50%" stopColor="#9d174d" />
            <stop offset="100%" stopColor="#e11d48" />
          </linearGradient>
          <linearGradient
            id={id("lobe-s")}
            x1="46"
            y1="92"
            x2="92"
            y2="46"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#8b5cf6" />
            <stop offset="50%" stopColor="#e1487a" />
            <stop offset="100%" stopColor="#fb7185" />
          </linearGradient>
          <linearGradient
            id={id("lobe-w")}
            x1="-46"
            y1="92"
            x2="-92"
            y2="46"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#6d28d9" />
            <stop offset="50%" stopColor="#9d174d" />
            <stop offset="100%" stopColor="#e11d48" />
          </linearGradient>

          <linearGradient
            id={id("ao-x-l")}
            x1="-82"
            y1="0"
            x2="-67"
            y2="0"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0.52" />
          </linearGradient>
          <linearGradient
            id={id("ao-x-r")}
            x1="-25"
            y1="0"
            x2="-10"
            y2="0"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0.52" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0" />
          </linearGradient>
          <linearGradient
            id={id("ao-x-bl")}
            x1="10"
            y1="0"
            x2="25"
            y2="0"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0.52" />
          </linearGradient>
          <linearGradient
            id={id("ao-x-br")}
            x1="67"
            y1="0"
            x2="82"
            y2="0"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0.52" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0" />
          </linearGradient>
          <linearGradient
            id={id("ao-y-t")}
            x1="0"
            y1="-82"
            x2="0"
            y2="-67"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0.52" />
          </linearGradient>
          <linearGradient
            id={id("ao-y-b")}
            x1="0"
            y1="-25"
            x2="0"
            y2="-10"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0.52" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0" />
          </linearGradient>
          <linearGradient
            id={id("ao-y-bt")}
            x1="0"
            y1="10"
            x2="0"
            y2="25"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0.52" />
          </linearGradient>
          <linearGradient
            id={id("ao-y-bb")}
            x1="0"
            y1="67"
            x2="0"
            y2="82"
            gradientUnits="userSpaceOnUse"
          >
            <stop offset="0%" stopColor="#090514" stopOpacity="0.52" />
            <stop offset="100%" stopColor="#090514" stopOpacity="0" />
          </linearGradient>
        </defs>

        <g
          transform="translate(256, 256) rotate(45)"
          strokeLinecap="butt"
          strokeLinejoin="round"
        >
          <path
            d="M -46,-92 A 46,46 0 1 0 -92,-46"
            stroke={`url(#${id("lobe-n")})`}
            strokeWidth="42"
          />
          <path
            d="M 92,-46 A 46,46 0 1 0 46,-92"
            stroke={`url(#${id("lobe-e")})`}
            strokeWidth="42"
          />
          <path
            d="M 46,92 A 46,46 0 1 0 92,46"
            stroke={`url(#${id("lobe-s")})`}
            strokeWidth="42"
          />
          <path
            d="M -92,46 A 46,46 0 1 0 -46,92"
            stroke={`url(#${id("lobe-w")})`}
            strokeWidth="42"
          />

          <path
            d="M -46,-92 A 46,46 0 1 0 -92,-46"
            stroke="#ffffff"
            strokeOpacity="0.16"
            strokeWidth="26"
          />
          <path
            d="M 92,-46 A 46,46 0 1 0 46,-92"
            stroke="#ffffff"
            strokeOpacity="0.10"
            strokeWidth="26"
          />
          <path
            d="M 46,92 A 46,46 0 1 0 92,46"
            stroke="#ffffff"
            strokeOpacity="0.16"
            strokeWidth="26"
          />
          <path
            d="M -92,46 A 46,46 0 1 0 -46,92"
            stroke="#ffffff"
            strokeOpacity="0.10"
            strokeWidth="26"
          />

          <line
            x1="-46"
            y1="-93"
            x2="-46"
            y2="93"
            stroke={`url(#${id("bar-l")})`}
            strokeWidth="42"
          />
          <line
            x1="46"
            y1="-93"
            x2="46"
            y2="93"
            stroke={`url(#${id("bar-r")})`}
            strokeWidth="42"
          />
          <line
            x1="-93"
            y1="-46"
            x2="93"
            y2="-46"
            stroke={`url(#${id("bar-t")})`}
            strokeWidth="42"
          />
          <line
            x1="-93"
            y1="46"
            x2="93"
            y2="46"
            stroke={`url(#${id("bar-b")})`}
            strokeWidth="42"
          />
          <line
            x1="-46"
            y1="-93"
            x2="-46"
            y2="93"
            stroke="#ffffff"
            strokeOpacity="0.13"
            strokeWidth="26"
          />
          <line
            x1="46"
            y1="-93"
            x2="46"
            y2="93"
            stroke="#ffffff"
            strokeOpacity="0.13"
            strokeWidth="26"
          />
          <line
            x1="-93"
            y1="-46"
            x2="93"
            y2="-46"
            stroke="#ffffff"
            strokeOpacity="0.13"
            strokeWidth="26"
          />
          <line
            x1="-93"
            y1="46"
            x2="93"
            y2="46"
            stroke="#ffffff"
            strokeOpacity="0.13"
            strokeWidth="26"
          />

          <rect x="-82" y="-67" width="15" height="42" fill={`url(#${id("ao-x-l")})`} />
          <rect x="-25" y="-67" width="15" height="42" fill={`url(#${id("ao-x-r")})`} />
          <rect x="25" y="-82" width="42" height="15" fill={`url(#${id("ao-y-t")})`} />
          <rect x="25" y="-25" width="42" height="15" fill={`url(#${id("ao-y-b")})`} />
          <rect x="10" y="25" width="15" height="42" fill={`url(#${id("ao-x-bl")})`} />
          <rect x="67" y="25" width="15" height="42" fill={`url(#${id("ao-x-br")})`} />
          <rect x="-67" y="10" width="42" height="15" fill={`url(#${id("ao-y-bt")})`} />
          <rect x="-67" y="67" width="42" height="15" fill={`url(#${id("ao-y-bb")})`} />

          <line
            x1="-46"
            y1="-69"
            x2="-46"
            y2="-23"
            stroke={`url(#${id("bar-l")})`}
            strokeWidth="42"
          />
          <line
            x1="-46"
            y1="-69"
            x2="-46"
            y2="-23"
            stroke="#ffffff"
            strokeOpacity="0.16"
            strokeWidth="26"
          />
          <line
            x1="23"
            y1="-46"
            x2="69"
            y2="-46"
            stroke={`url(#${id("bar-t")})`}
            strokeWidth="42"
          />
          <line
            x1="23"
            y1="-46"
            x2="69"
            y2="-46"
            stroke="#ffffff"
            strokeOpacity="0.16"
            strokeWidth="26"
          />
          <line
            x1="46"
            y1="23"
            x2="46"
            y2="69"
            stroke={`url(#${id("bar-r")})`}
            strokeWidth="42"
          />
          <line
            x1="46"
            y1="23"
            x2="46"
            y2="69"
            stroke="#ffffff"
            strokeOpacity="0.16"
            strokeWidth="26"
          />
          <line
            x1="-69"
            y1="46"
            x2="-23"
            y2="46"
            stroke={`url(#${id("bar-b")})`}
            strokeWidth="42"
          />
          <line
            x1="-69"
            y1="46"
            x2="-23"
            y2="46"
            stroke="#ffffff"
            strokeOpacity="0.16"
            strokeWidth="26"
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

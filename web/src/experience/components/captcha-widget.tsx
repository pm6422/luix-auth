import { createElement, useEffect, useRef } from "react";

interface TurnstileAPI {
  render: (
    container: HTMLElement,
    options: {
      sitekey: string;
      callback: (token: string) => void;
      "expired-callback"?: () => void;
      "error-callback"?: () => void;
    },
  ) => string;
  reset: (widgetId?: string) => void;
  remove: (widgetId?: string) => void;
}

declare global {
  interface Window {
    turnstile?: TurnstileAPI;
  }
}

interface CaptchaWidgetProps {
  provider: string;
  siteKey: string;
  endpoint?: string;
  resetKey: number;
  onToken: (token: string) => void;
}

function loadScriptOnce(id: string, src: string, onLoad: () => void) {
  const existing = document.getElementById(id) as HTMLScriptElement | null;
  if (existing) {
    if (existing.dataset.loaded === "true") {
      onLoad();
    } else {
      existing.addEventListener("load", onLoad, { once: true });
    }
    return;
  }
  const script = document.createElement("script");
  script.id = id;
  script.src = src;
  script.async = true;
  script.defer = true;
  script.addEventListener(
    "load",
    () => {
      script.dataset.loaded = "true";
      onLoad();
    },
    { once: true },
  );
  document.head.appendChild(script);
}

/**
 * Renders Cloudflare Turnstile or a self-hosted Cap proof-of-work widget.
 */
export function CaptchaWidget({
  provider,
  siteKey,
  endpoint,
  resetKey,
  onToken,
}: CaptchaWidgetProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const widgetIdRef = useRef<string | undefined>(undefined);
  const capRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    if (provider !== "turnstile" || !siteKey) return;
    let disposed = false;

    const mount = () => {
      if (disposed || !containerRef.current || !window.turnstile) return;
      containerRef.current.innerHTML = "";
      widgetIdRef.current = window.turnstile.render(containerRef.current, {
        sitekey: siteKey,
        callback: (token) => onToken(token),
        "expired-callback": () => onToken(""),
        "error-callback": () => onToken(""),
      });
    };

    loadScriptOnce(
      "luix-turnstile-script",
      "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit",
      mount,
    );

    return () => {
      disposed = true;
      if (widgetIdRef.current && window.turnstile) {
        window.turnstile.remove(widgetIdRef.current);
        widgetIdRef.current = undefined;
      }
    };
  }, [provider, siteKey, onToken]);

  useEffect(() => {
    if (provider === "turnstile" && widgetIdRef.current && window.turnstile) {
      window.turnstile.reset(widgetIdRef.current);
      onToken("");
    }
  }, [provider, resetKey, onToken]);

  useEffect(() => {
    if (provider !== "cap" || !siteKey || !endpoint) return;
    const base = endpoint.replace(/\/+$/, "");
    loadScriptOnce("luix-cap-script", `${base}/assets/widget.js`, () => {
      // Custom element upgrades automatically once loaded.
    });
    const el = capRef.current;
    if (!el) return;
    const onSolve = (ev: Event) => {
      const detail = (ev as CustomEvent<{ token?: string }>).detail;
      onToken(detail?.token || "");
    };
    const onReset = () => onToken("");
    el.addEventListener("solve", onSolve);
    el.addEventListener("reset", onReset);
    return () => {
      el.removeEventListener("solve", onSolve);
      el.removeEventListener("reset", onReset);
    };
  }, [provider, siteKey, endpoint, onToken]);

  if (provider === "turnstile" && siteKey) {
    return (
      <div className="flex justify-center pt-1">
        <div ref={containerRef} />
      </div>
    );
  }

  if (provider === "cap" && siteKey && endpoint) {
    const base = endpoint.replace(/\/+$/, "");
    return (
      <div className="flex justify-center pt-1" key={resetKey}>
        {createElement("cap-widget", {
          ref: capRef,
          "data-cap-api-endpoint": `${base}/${encodeURIComponent(siteKey)}/`,
        })}
      </div>
    );
  }

  return null;
}

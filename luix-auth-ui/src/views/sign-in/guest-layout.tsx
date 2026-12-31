import type { ReactNode } from "react";
import { LUIXTECH_PORTAL_URL, LuixTechLogo } from "@luixtech/ui";

/** The frame of the pages without the navigation. */
export function GuestLayout({ children }: { children: ReactNode }) {
  return (
    <div className="relative flex min-h-dvh flex-col overflow-hidden bg-background pt-[env(safe-area-inset-top,0px)] text-foreground antialiased">
      <div
        aria-hidden="true"
        className="pointer-events-none fixed inset-0 bg-[radial-gradient(#cbd5e1_1px,transparent_1px)] [background-size:24px_24px] [mask-image:radial-gradient(ellipse_75%_65%_at_50%_46%,#000_25%,transparent_100%)] dark:bg-[radial-gradient(rgba(255,255,255,0.09)_1px,transparent_1px)]"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none fixed top-1/4 left-1/2 size-[min(90vw,40rem)] -translate-x-1/2 rounded-full bg-brand/15 blur-[110px] dark:bg-brand/25"
      />

      <main className="relative z-10 mx-auto flex w-full max-w-lg flex-1 flex-col items-center justify-center gap-6 px-4 py-8">
        <img
          src="/logo-with-text.svg"
          alt="Luix Auth"
          className="h-10 w-auto select-none sm:h-12"
        />
        {children}
      </main>

      <footer className="relative z-10 flex flex-col items-center px-4 pt-2 pb-[calc(env(safe-area-inset-bottom,0px)+1.5rem)]">
        <a
          href={LUIXTECH_PORTAL_URL}
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Visit LuixTech"
          className="flex flex-col items-center gap-1.5 opacity-90 transition-opacity hover:opacity-100"
        >
          <span className="text-[10px] font-semibold tracking-widest text-muted-foreground/70 uppercase">
            A product by
          </span>
          <LuixTechLogo size={22} showText />
        </a>
      </footer>
    </div>
  );
}

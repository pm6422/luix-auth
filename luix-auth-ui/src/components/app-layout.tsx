import { LuixTechFooter, MobileNav, TopNav } from "@luixtech/ui";
import { Link, Outlet, useLocation } from "react-router-dom";
import { RiGroupFill, RiLayoutGridFill, RiUserFill } from "@remixicon/react";
import { AccountNav } from "@/components/account-nav";
import { useAuth } from "@/lib/auth-context";

const ADMIN_NAV_ITEMS = [
  { title: "Applications", href: "/applications", icon: RiLayoutGridFill },
  { title: "Users", href: "/users", icon: RiGroupFill },
];

const MOBILE_NAV_ITEMS = [
  ...ADMIN_NAV_ITEMS,
  { title: "Account", href: "/account", icon: RiUserFill },
];

export function AppLayout() {
  const { pathname } = useLocation();
  const { user } = useAuth();

  return (
    <div className="relative flex min-h-dvh w-full flex-col bg-background text-foreground">
      <header className="sticky top-0 z-30 flex h-[calc(env(safe-area-inset-top,0px)+3rem)] flex-none items-center gap-4 bg-background/90 px-3 pt-[calc(env(safe-area-inset-top,0px)+0.25rem)] pb-1 backdrop-blur-md sm:px-5 md:h-[calc(env(safe-area-inset-top,0px)+3.5rem)] lg:px-6">
        <Link
          to="/"
          aria-label="Luix Auth"
          className="inline-flex shrink-0 items-center transition-opacity hover:opacity-90"
        >
          <img
            src="/logo-with-text.svg"
            alt="Luix Auth"
            className="h-7 w-auto select-none"
          />
        </Link>

        <div className="ml-auto hidden items-center gap-4 md:flex">
          {user?.isAdmin && (
            <TopNav
              items={ADMIN_NAV_ITEMS}
              pathname={pathname}
              linkComponent={Link}
            />
          )}
          <AccountNav />
        </div>
      </header>

      <main className="mx-auto w-full max-w-7xl flex-1 px-3 py-3.5 pb-[calc(env(safe-area-inset-bottom,0px)+5.5rem)] sm:px-5 md:py-5 md:pb-8 lg:px-6">
        <Outlet />
      </main>

      <LuixTechFooter appName="Luix Auth" className="hidden md:block" />
      {/* Other users only have the account page, which shows its own menu on phones. */}
      {user?.isAdmin && (
        <MobileNav
          items={MOBILE_NAV_ITEMS}
          pathname={pathname}
          linkComponent={Link}
        />
      )}
    </div>
  );
}

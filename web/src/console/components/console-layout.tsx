import { useState, type ReactNode } from "react";
import { Link, Outlet, useLocation, useNavigate } from "react-router-dom";
import {
  AccountMenu,
  Button,
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  cn,
} from "@luixtech/ui";
import {
  BoltBoldDuotone,
  ChartSquareBoldDuotone,
  ClipboardTextBoldDuotone,
  CodeSquareBoldDuotone,
  HamburgerMenuLinear,
  KeyMinimalisticBoldDuotone,
  LinkSquareBoldDuotone,
  LockKeyholeBoldDuotone,
  PaletteBoldDuotone,
  ServerBoldDuotone,
  SettingsBoldDuotone,
  ShieldCheckBoldDuotone,
  UserCircleBoldDuotone,
  UsersGroupRoundedBoldDuotone,
  Widget2BoldDuotone,
} from "solar-icon-set";
import { PassportLogo } from "@/components/passport-logo";
import { StatusBadge } from "@/components/status-badge";
import type { AdminView } from "../api";

interface NavItem {
  label: string;
  to: string;
  icon: ReactNode;
}

interface NavGroup {
  title: string;
  items: NavItem[];
}

const NAV_GROUPS: NavGroup[] = [
  {
    title: "总览",
    items: [
      {
        label: "开始上手",
        to: "/get-started",
        icon: <BoltBoldDuotone size={18} />,
      },
      {
        label: "仪表盘",
        to: "/dashboard",
        icon: <ChartSquareBoldDuotone size={18} />,
      },
    ],
  },
  {
    title: "身份验证",
    items: [
      {
        label: "全部应用",
        to: "/applications",
        icon: <Widget2BoldDuotone size={18} />,
      },
      {
        label: "登录与账户",
        to: "/sign-in-experience",
        icon: <KeyMinimalisticBoldDuotone size={18} />,
      },
      {
        label: "多因素认证",
        to: "/mfa",
        icon: <LockKeyholeBoldDuotone size={18} />,
      },
      {
        label: "连接器",
        to: "/connectors",
        icon: <LinkSquareBoldDuotone size={18} />,
      },
      {
        label: "安全",
        to: "/security",
        icon: <ShieldCheckBoldDuotone size={18} />,
      },
    ],
  },
  {
    title: "授权",
    items: [
      {
        label: "API 资源",
        to: "/api-resources",
        icon: <ServerBoldDuotone size={18} />,
      },
      {
        label: "角色",
        to: "/roles",
        icon: <UserCircleBoldDuotone size={18} />,
      },
    ],
  },
  {
    title: "用户",
    items: [
      {
        label: "用户管理",
        to: "/users",
        icon: <UsersGroupRoundedBoldDuotone size={18} />,
      },
    ],
  },
  {
    title: "开发者",
    items: [
      {
        label: "自定义 JWT",
        to: "/custom-jwt",
        icon: <CodeSquareBoldDuotone size={18} />,
      },
      {
        label: "审计日志",
        to: "/audit-logs",
        icon: <ClipboardTextBoldDuotone size={18} />,
      },
    ],
  },
  {
    title: "系统",
    items: [
      {
        label: "系统设置",
        to: "/settings",
        icon: <SettingsBoldDuotone size={18} />,
      },
    ],
  },
];

function SidebarNav({
  pathname,
  onNavigate,
}: {
  pathname: string;
  onNavigate?: () => void;
}) {
  return (
    <nav className="space-y-5">
      {NAV_GROUPS.map((group) => (
        <div key={group.title} className="space-y-1">
          <div className="px-3 pb-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground/80">
            {group.title}
          </div>
          {group.items.map((item) => {
            const active =
              pathname === item.to || pathname.startsWith(`${item.to}/`);
            return (
              <Link
                key={item.to}
                to={item.to}
                onClick={onNavigate}
                className={cn(
                  "flex items-center gap-2.5 px-3 py-2 rounded-xl text-xs transition-colors duration-150",
                  active
                    ? "bg-accent text-accent-foreground font-semibold"
                    : "text-muted-foreground hover:bg-accent/50 hover:text-foreground font-medium",
                )}
              >
                <span className="shrink-0">{item.icon}</span>
                <span className="truncate">{item.label}</span>
              </Link>
            );
          })}
        </div>
      ))}
    </nav>
  );
}

interface ConsoleLayoutProps {
  admin: AdminView;
  onSignOut: () => void | Promise<void>;
}

export function ConsoleLayout({ admin, onSignOut }: ConsoleLayoutProps) {
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const [mobileOpen, setMobileOpen] = useState(false);

  return (
    <div className="min-h-svh flex flex-col bg-background text-foreground">
      {/* Top bar (clean monochrome design aligned with luix-video) */}
      <header className="sticky top-0 z-30 h-14 flex items-center gap-3 bg-background/90 backdrop-blur-md border-b border-border/40 px-4 lg:px-6">
        <Button
          variant="ghost"
          size="icon-sm"
          className="lg:hidden rounded-xl"
          aria-label="打开菜单"
          onClick={() => setMobileOpen(true)}
        >
          <HamburgerMenuLinear size={18} />
        </Button>

        <Link
          to="/dashboard"
          className="inline-flex items-center gap-2.5 shrink-0 hover:opacity-90 transition-opacity"
        >
          <PassportLogo size="md" />
          <StatusBadge tone="neutral" className="hidden sm:inline-flex">
            Console
          </StatusBadge>
        </Link>

        <div className="ml-auto flex items-center gap-2">
          <div className="flex h-11 items-center rounded-full border border-border bg-card/80 p-0.5 shadow-xs backdrop-blur-md">
            <AccountMenu
              user={{
                name: admin.username,
                email: admin.email || `${admin.role} account`,
              }}
              items={[
                {
                  label: "外观主题",
                  icon: <PaletteBoldDuotone size={16} />,
                  onSelect: () => navigate("/appearance"),
                },
              ]}
              onSignOut={onSignOut}
            />
          </div>
        </div>
      </header>

      <div className="flex-1 flex w-full">
        {/* Desktop sidebar */}
        <aside className="hidden lg:block w-60 shrink-0 border-r border-border/40 bg-background/60 px-3 py-5">
          <div className="sticky top-[4.5rem]">
            <SidebarNav pathname={pathname} />
          </div>
        </aside>

        {/* Main content area */}
        <main className="flex-1 min-w-0 max-w-6xl w-full mx-auto px-4 sm:px-6 py-6">
          <Outlet />
        </main>
      </div>

      {/* Mobile drawer menu */}
      <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
        <SheetContent side="left" className="w-64 p-4">
          <SheetHeader className="pb-4 text-left">
            <SheetTitle>
              <PassportLogo size="sm" />
            </SheetTitle>
          </SheetHeader>
          <SidebarNav
            pathname={pathname}
            onNavigate={() => setMobileOpen(false)}
          />
        </SheetContent>
      </Sheet>
    </div>
  );
}

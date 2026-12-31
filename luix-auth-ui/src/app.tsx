import { lazy, Suspense, useMemo } from "react";
import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import {
  AccountAppearance,
  formatUserTime,
  RouteLoading,
  ServerUnreachable,
  useSession,
} from "@luixtech/ui";
import { accountApi, authApi, http } from "@/lib/api";
import { AuthContext } from "@/lib/auth-context";
import { readContinueUrl } from "@/lib/continue-url";
import { AppLayout } from "@/components/app-layout";

const SignInPage = lazy(() =>
  import("@/views/sign-in").then((m) => ({ default: m.SignInPage })),
);
const RequestErrorPage = lazy(() =>
  import("@/views/sign-in/request-error").then((m) => ({
    default: m.RequestErrorPage,
  })),
);
const UserManagement = lazy(() =>
  import("@/views/admin/users").then((m) => ({ default: m.UserManagement })),
);
const ApplicationManagement = lazy(() =>
  import("@/views/admin/applications").then((m) => ({
    default: m.ApplicationManagement,
  })),
);
const AccountLayout = lazy(() =>
  import("@/views/account").then((m) => ({ default: m.AccountLayout })),
);
const AccountSettingsView = lazy(() =>
  import("@/views/account/settings-view").then((m) => ({
    default: m.AccountSettingsView,
  })),
);
const AccountPasswordView = lazy(() =>
  import("@/views/account/password-view").then((m) => ({
    default: m.AccountPasswordView,
  })),
);

export function App() {
  const { pathname, search } = useLocation();
  const { loading, config, user, refetch, retry } = useSession({
    getConfig: authApi.getConfig,
    getCurrentUser: accountApi.getCurrentUser,
    http,
  });

  const authValue = useMemo(
    () =>
      config && {
        user: user ?? null,
        config,
        refetch,
        formatTime: (iso?: string | null) =>
          formatUserTime(iso, user ?? undefined) || "-",
      },
    [user, config, refetch],
  );

  const pageLoading = <RouteLoading text="Loading Luix Auth..." />;

  if (loading) {
    return pageLoading;
  }
  if (!authValue || user === undefined) {
    return <ServerUnreachable onRetry={retry} />;
  }

  // An application may ask to sign in again, or with another account.
  const signingIn =
    pathname === "/sign-in" &&
    readContinueUrl(new URLSearchParams(search)) !== null;
  const home = user?.isAdmin ? "/applications" : "/account";

  return (
    <AuthContext.Provider value={authValue}>
      <Suspense fallback={pageLoading}>
        <Routes>
          <Route path="/request-error" element={<RequestErrorPage />} />
          {!user || signingIn ? (
            <Route path="*" element={<SignInPage />} />
          ) : (
            <Route element={<AppLayout />}>
              {user.isAdmin && (
                <>
                  <Route
                    path="/applications"
                    element={<ApplicationManagement />}
                  />
                  <Route path="/users" element={<UserManagement />} />
                </>
              )}
              <Route path="/account" element={<AccountLayout />}>
                <Route index element={<AccountSettingsView />} />
                <Route path="settings" element={<AccountSettingsView />} />
                <Route
                  path="appearance"
                  element={<AccountAppearance themePicker="cards" />}
                />
                <Route path="password" element={<AccountPasswordView />} />
              </Route>
              <Route path="*" element={<Navigate to={home} replace />} />
            </Route>
          )}
        </Routes>
      </Suspense>
    </AuthContext.Provider>
  );
}

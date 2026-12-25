import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Navigate, Route, Routes } from "react-router-dom";
import { RouteLoading } from "@luixtech/ui";
import { toast } from "sonner";
import { adminAuthApi } from "./api";
import { ConsoleLayout } from "./components/console-layout";
import { ApiResourcesPage } from "./pages/api-resources-page";
import { AppearancePage } from "./pages/appearance-page";
import { ApplicationDetailPage } from "./pages/application-detail-page";
import { ApplicationsPage } from "./pages/applications-page";
import { AuditLogsPage } from "./pages/audit-logs-page";
import { ConnectorsPage } from "./pages/connectors-page";
import { CustomJWTPage } from "./pages/custom-jwt-page";
import { DashboardPage } from "./pages/dashboard-page";
import { GetStartedPage } from "./pages/get-started-page";
import { LoginPage } from "./pages/login-page";
import { MFAPage } from "./pages/mfa-page";
import { RolesPage } from "./pages/roles-page";
import { SecurityPage } from "./pages/security-page";
import { SettingsPage } from "./pages/settings-page";
import { SignInExperiencePage } from "./pages/sign-in-experience-page";
import { UserDetailPage } from "./pages/user-detail-page";
import { UsersPage } from "./pages/users-page";

export function ConsoleApp() {
  const qc = useQueryClient();
  const {
    data: admin,
    isLoading,
    isError,
  } = useQuery({
    queryKey: ["admin", "me"],
    queryFn: adminAuthApi.me,
    retry: false,
  });

  if (isLoading) {
    return <RouteLoading />;
  }

  if (isError || !admin) {
    return (
      <LoginPage
        onSuccess={(loggedIn) => {
          qc.setQueryData(["admin", "me"], loggedIn);
        }}
      />
    );
  }

  const handleSignOut = async () => {
    try {
      await adminAuthApi.logout();
    } catch {
      toast.error("登出请求异常，已清理本地状态");
    }
    qc.setQueryData(["admin", "me"], null);
    await qc.invalidateQueries();
  };

  return (
    <Routes>
      <Route element={<ConsoleLayout admin={admin} onSignOut={handleSignOut} />}>
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="/get-started" element={<GetStartedPage />} />
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/applications" element={<ApplicationsPage />} />
        <Route path="/applications/:id" element={<ApplicationDetailPage />} />
        <Route path="/sign-in-experience" element={<SignInExperiencePage />} />
        <Route path="/mfa" element={<MFAPage />} />
        <Route path="/connectors" element={<ConnectorsPage />} />
        <Route path="/security" element={<SecurityPage />} />
        <Route path="/api-resources" element={<ApiResourcesPage />} />
        <Route path="/roles" element={<RolesPage />} />
        <Route path="/users" element={<UsersPage />} />
        <Route path="/users/:id" element={<UserDetailPage />} />
        <Route path="/custom-jwt" element={<CustomJWTPage />} />
        <Route path="/audit-logs" element={<AuditLogsPage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="/appearance" element={<AppearancePage />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Route>
    </Routes>
  );
}

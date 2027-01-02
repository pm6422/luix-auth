import { useNavigate } from "react-router-dom";
import {
  AccountHubPreferences,
  AccountHubRow,
  AccountHubSignOut,
  AccountIdentityCard,
  signOut,
} from "@luixtech/ui";
import { RiLockPasswordFill } from "@remixicon/react";
import { useAuth } from "@/lib/auth-context";

export function MobileAccountHub() {
  const { user, config } = useAuth();
  const navigate = useNavigate();

  return (
    <div className="w-full space-y-4 pt-1 font-sans">
      <AccountIdentityCard
        name={user?.name || "User"}
        email={user?.email ?? undefined}
        picture={user?.picture}
        isAdmin={user?.isAdmin}
        authMode={config.mode}
      />
      <AccountHubPreferences>
        <AccountHubRow
          title="Password"
          description="Change your password"
          icon={<RiLockPasswordFill size={18} />}
          onClick={() => navigate("/account/password")}
        />
      </AccountHubPreferences>
      <AccountHubSignOut onSignOut={signOut} />
    </div>
  );
}

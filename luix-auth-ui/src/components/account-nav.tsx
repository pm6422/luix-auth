import { useNavigate } from "react-router-dom";
import { AccountMenu, signOut } from "@luixtech/ui";
import { RiUserFill } from "@remixicon/react";
import { useAuth } from "@/lib/auth-context";

export function AccountNav() {
  const { user } = useAuth();
  const navigate = useNavigate();

  return (
    <div className="flex h-11 items-center rounded-full border border-border bg-card/80 p-0.5 shadow-xs backdrop-blur-md transition-all duration-300">
      <AccountMenu
        user={{
          name: user?.name,
          email: user?.email ?? undefined,
          picture: user?.picture,
        }}
        items={[
          {
            label: "Account Settings",
            icon: <RiUserFill size={16} />,
            onSelect: () => navigate("/account"),
          },
        ]}
        onSignOut={signOut}
      />
    </div>
  );
}

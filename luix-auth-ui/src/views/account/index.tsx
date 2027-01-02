import { Outlet, useLocation, useNavigate } from "react-router-dom";
import { AccountSettingsLayout } from "@luixtech/ui";
import { RiLockPasswordFill } from "@remixicon/react";
import { MobileAccountHub } from "./mobile-account-hub";

const ITEMS = [
  {
    title: "Password",
    href: "/account/password",
    icon: <RiLockPasswordFill size={18} />,
  },
];

export function AccountLayout() {
  const { pathname } = useLocation();
  const navigate = useNavigate();

  return (
    <AccountSettingsLayout
      pathname={pathname}
      onNavigate={navigate}
      items={ITEMS}
      mobileHub={<MobileAccountHub />}
    >
      <Outlet />
    </AccountSettingsLayout>
  );
}

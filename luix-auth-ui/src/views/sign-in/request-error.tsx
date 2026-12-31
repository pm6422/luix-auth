import { Button, Notice } from "@luixtech/ui";
import { Link } from "react-router-dom";
import { GuestLayout } from "./guest-layout";

/** Shown instead of returning to an application whose address cannot be trusted. */
export function RequestErrorPage() {
  return (
    <GuestLayout>
      <Notice tone="rose" title="This sign-in link does not work" className="w-full">
        The application is unknown or disabled, or its redirect address is not
        registered. Go back to the application and try again, or contact an
        administrator.
      </Notice>
      <Button asChild variant="outline">
        <Link to="/">Go to Luix Auth</Link>
      </Button>
    </GuestLayout>
  );
}

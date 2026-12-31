import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import {
  AuthErrorBanner,
  Button,
  leavePage,
  LocalSignInCard,
} from "@luixtech/ui";
import { GithubLogoIcon, GoogleLogoIcon } from "@phosphor-icons/react";
import { accountApi, type SocialProvider } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";
import { readClientId, readContinueUrl } from "@/lib/continue-url";
import { GuestLayout } from "./guest-layout";

const ERROR_MESSAGES = {
  access_denied:
    "No user here has the verified email address of this account. Please contact an administrator.",
};

const SOCIAL_PROVIDERS = {
  google: { label: "Continue with Google", Icon: GoogleLogoIcon },
  github: { label: "Continue with GitHub", Icon: GithubLogoIcon },
};

export function SignInPage() {
  const { config, refetch } = useAuth();
  const [searchParams] = useSearchParams();
  const continueUrl = readContinueUrl(searchParams);
  const clientId = readClientId(continueUrl);

  const { data: application } = useQuery({
    queryKey: ["auth", "application", clientId],
    queryFn: () => accountApi.getApplication(clientId!),
    enabled: clientId !== null,
    retry: false,
  });

  const onSignedIn = () => {
    if (continueUrl) {
      leavePage(continueUrl);
    } else {
      refetch();
    }
  };

  const signInWith = (provider: SocialProvider) => {
    const query = continueUrl
      ? `?${new URLSearchParams({ continue: continueUrl })}`
      : "";
    leavePage(`/api/auth/social/${provider}${query}`);
  };

  return (
    <GuestLayout>
      <h1 className="text-center text-xl font-bold tracking-tight text-balance">
        {application ? `Sign in to ${application.name}` : "Sign in"}
      </h1>

      <AuthErrorBanner
        errorCode={searchParams.get("error")}
        messages={ERROR_MESSAGES}
      />

      <LocalSignInCard
        login={accountApi.login}
        onSignedIn={onSignedIn}
        description="Use your username or email address."
        accentClassName="text-brand"
      />

      {config.socialProviders.length > 0 && (
        <div className="flex w-full flex-col gap-3">
          <div className="flex items-center gap-3 text-xs text-muted-foreground">
            <span className="h-px flex-1 bg-border" />
            or
            <span className="h-px flex-1 bg-border" />
          </div>
          <div className="flex flex-col gap-3 sm:flex-row">
            {config.socialProviders.map((provider) => {
              const { label, Icon } = SOCIAL_PROVIDERS[provider];
              return (
                <Button
                  key={provider}
                  type="button"
                  variant="outline"
                  className="h-11 flex-1"
                  onClick={() => signInWith(provider)}
                >
                  <Icon size={18} weight="bold" />
                  {label}
                </Button>
              );
            })}
          </div>
        </div>
      )}
    </GuestLayout>
  );
}

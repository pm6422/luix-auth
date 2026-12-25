import axios from "axios";

const http = axios.create({
  withCredentials: true,
});

export interface SocialConnectorPublic {
  slug: string;
  name: string;
  connectorKey: string;
  logoUrl?: string;
  darkLogoUrl?: string;
}

export interface ExperienceConfig {
  siteName: string;
  brandColorLight: string;
  brandColorDark: string;
  logoUrl: string;
  darkLogoUrl: string;
  faviconUrl: string;
  darkFaviconUrl: string;
  darkModeEnabled: boolean;
  allowPublicSignUp: boolean;
  passwordSignIn: boolean;
  usernameSignUp: boolean;
  termsOfUseUrl: string;
  privacyPolicyUrl: string;
  supportEmail: string;
  supportWebsiteUrl: string;
  defaultLocale: string;
  autoDetectLocale: boolean;
  appName?: string;
  brandingOverrode: boolean;
  socialConnectors: SocialConnectorPublic[];
}

export const experienceApi = {
  getConfig: async (authRequestId: string): Promise<ExperienceConfig> => {
    const { data } = await http.get<ExperienceConfig>("/api/experience/config", {
      params: authRequestId ? { authRequestId } : undefined,
    });
    return data;
  },
  signInPassword: async (payload: {
    authRequestId: string;
    identifier: string;
    password: string;
  }): Promise<{ redirectTo: string }> => {
    const { data } = await http.post<{ redirectTo: string }>(
      "/api/experience/sign-in/password",
      payload,
    );
    return data;
  },
  registerUsername: async (payload: {
    authRequestId: string;
    username: string;
    name: string;
    password: string;
  }): Promise<{ redirectTo: string }> => {
    const { data } = await http.post<{ redirectTo: string }>(
      "/api/experience/register",
      payload,
    );
    return data;
  },
};

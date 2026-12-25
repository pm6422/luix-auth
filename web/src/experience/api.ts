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
  emailConnectorEnabled: boolean;
  emailCodeSignIn: boolean;
  emailSignUp: boolean;
  forgotPasswordEnabled: boolean;
  usernameSignUp: boolean;
  collectProfileEnabled: boolean;
  collectProfileFields: string[];
  usernameMinLength: number;
  usernameMaxLength: number;
  unknownSessionRedirectUrl: string;
  captchaEnabled: boolean;
  captchaProvider?: string;
  captchaSiteKey?: string;
  captchaEndpoint?: string;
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

export interface AuthFlowResult {
  redirectTo?: string;
  nextStep?: "collect_profile" | "mfa_verify" | "mfa_enroll";
  missingFields?: string[];
  availableMethods?: string[];
  enrollableMethods?: string[];
  trustedDeviceEnabled?: boolean;
  trustedDeviceTtlDays?: number;
  backupCodes?: string[];
}

export interface TOTPSetupPayload {
  secret: string;
  otpauthUri: string;
  qrCodeDataUrl: string;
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
    captchaToken?: string;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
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
    captchaToken?: string;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/register",
      payload,
    );
    return data;
  },
  sendVerificationCode: async (payload: {
    authRequestId: string;
    email: string;
    purpose: "sign_in" | "register" | "forgot_password";
    captchaToken?: string;
  }): Promise<{ ok: boolean }> => {
    const { data } = await http.post<{ ok: boolean }>(
      "/api/experience/verification-code/send",
      payload,
    );
    return data;
  },
  signInEmailCode: async (payload: {
    authRequestId: string;
    email: string;
    code: string;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/sign-in/email-code",
      payload,
    );
    return data;
  },
  registerEmail: async (payload: {
    authRequestId: string;
    email: string;
    code: string;
    name: string;
    password: string;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/register/email",
      payload,
    );
    return data;
  },
  resetForgotPassword: async (payload: {
    authRequestId: string;
    email: string;
    code: string;
    newPassword: string;
  }): Promise<{ ok: boolean }> => {
    const { data } = await http.post<{ ok: boolean }>(
      "/api/experience/forgot-password/reset",
      payload,
    );
    return data;
  },
  completeProfile: async (payload: {
    authRequestId: string;
    name: string;
    username: string;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/profile/complete",
      payload,
    );
    return data;
  },
  mfaSetupTOTP: async (authRequestId: string): Promise<TOTPSetupPayload> => {
    const { data } = await http.post<TOTPSetupPayload>(
      "/api/experience/mfa/totp/setup",
      { authRequestId },
    );
    return data;
  },
  mfaConfirmTOTP: async (payload: {
    authRequestId: string;
    name: string;
    code: string;
    trustDevice: boolean;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/mfa/totp/confirm",
      payload,
    );
    return data;
  },
  mfaStartWebAuthnRegister: async (
    authRequestId: string,
  ): Promise<{ publicKey: Record<string, unknown> }> => {
    const { data } = await http.post<{ publicKey: Record<string, unknown> }>(
      "/api/experience/mfa/webauthn/register/start",
      { authRequestId },
    );
    return data;
  },
  mfaFinishWebAuthnRegister: async (
    params: { authRequestId: string; name: string; trustDevice: boolean },
    credentialJSON: Record<string, unknown>,
  ): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/mfa/webauthn/register/finish",
      credentialJSON,
      { params },
    );
    return data;
  },
  mfaStartWebAuthnVerify: async (
    authRequestId: string,
  ): Promise<{ publicKey: Record<string, unknown> }> => {
    const { data } = await http.post<{ publicKey: Record<string, unknown> }>(
      "/api/experience/mfa/webauthn/verify/start",
      { authRequestId },
    );
    return data;
  },
  mfaFinishWebAuthnVerify: async (
    params: { authRequestId: string; trustDevice: boolean },
    assertionJSON: Record<string, unknown>,
  ): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/mfa/webauthn/verify/finish",
      assertionJSON,
      { params },
    );
    return data;
  },
  mfaSendEmailCode: async (authRequestId: string): Promise<{ ok: boolean }> => {
    const { data } = await http.post<{ ok: boolean }>(
      "/api/experience/mfa/email/send",
      { authRequestId },
    );
    return data;
  },
  mfaVerify: async (payload: {
    authRequestId: string;
    method: "totp" | "email" | "backup_code";
    code: string;
    trustDevice: boolean;
  }): Promise<AuthFlowResult> => {
    const { data } = await http.post<AuthFlowResult>(
      "/api/experience/mfa/verify",
      payload,
    );
    return data;
  },
};

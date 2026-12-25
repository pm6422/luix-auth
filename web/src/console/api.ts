import axios from "axios";

const http = axios.create({
  withCredentials: true,
});

export interface AdminView {
  id: string;
  username: string;
  email?: string | null;
  role: string;
  enabled: boolean;
  lastLoginAt?: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface Application {
  id: string;
  name: string;
  description: string;
  type: "traditional_web" | "spa" | "native" | "m2m";
  redirectUris: string[];
  postLogoutRedirectUris: string[];
  corsAllowedOrigins: string[];
  customData: string;
  idTokenTtlSec: number;
  refreshTokenTtlSec: number;
  rotateRefreshToken: boolean;
  alwaysIssueRefreshToken: boolean;
  backchannelLogoutUri?: string | null;
  backchannelLogoutSessionRequired: boolean;
  brandingEnabled: boolean;
  brandingConfig: string;
  accessControlEnabled: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface ApplicationPayload {
  name: string;
  description: string;
  type?: Application["type"];
  redirectUris: string[];
  postLogoutRedirectUris: string[];
  corsAllowedOrigins: string[];
  customData?: Record<string, unknown>;
  idTokenTtlSec: number;
  refreshTokenTtlSec: number;
  rotateRefreshToken: boolean;
  alwaysIssueRefreshToken: boolean;
  backchannelLogoutUri?: string | null;
  backchannelLogoutSessionRequired: boolean;
  brandingEnabled: boolean;
  brandingConfig?: Record<string, unknown>;
  accessControlEnabled: boolean;
}

export interface ApplicationSecretView {
  id: string;
  applicationId: string;
  name: string;
  value: string;
  expiresAt?: string | null;
  createdAt: string;
}

export interface ApplicationAccessRule {
  id: string;
  applicationId: string;
  ruleType: "user" | "user_role" | "organization" | "organization_role";
  targetId: string;
  organizationId?: string | null;
  createdAt: string;
}

export interface UserView {
  id: string;
  username?: string | null;
  email?: string | null;
  emailVerified: boolean;
  phone?: string | null;
  phoneVerified: boolean;
  name: string;
  avatarUrl: string;
  suspended: boolean;
  mfaRequired: boolean;
  profile: string;
  customData: string;
  registeredAppId?: string | null;
  lastSignInAt?: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface UserSessionView {
  id: string;
  userId: string;
  authTime: string;
  amr: string[];
  userAgent: string;
  ipAddress: string;
  createdAt: string;
  lastActiveAt: string;
  expiresAt: string;
}

export interface SystemMeta {
  issuer: string;
  endpoint: string;
  adminEndpoint: string;
  managementApiIndicator: string;
}

export interface DailyActivePoint {
  date: string;
  count: number;
}

export interface DashboardOverview {
  date: string;
  totalUsers: number;
  newUsersToday: number;
  newUsersTodayDelta: number;
  newUsersLast7Days: number;
  newUsersLast7DaysDelta: number;
  dau: number;
  dauDelta: number;
  wau: number;
  wauDelta: number;
  mau: number;
  mauDelta: number;
  dauSeries: DailyActivePoint[];
}

export interface AuditLogView {
  id: string;
  eventKey: string;
  result: "success" | "failed";
  actorType: "user" | "admin" | "system" | "m2m";
  actorId: string;
  userId?: string;
  applicationId?: string;
  ipAddress: string;
  userAgent: string;
  payload: Record<string, unknown>;
  createdAt: string;
}

export interface UserIdentity {
  id: string;
  userId: string;
  connectorId: string;
  providerUserId: string;
  details: string;
  createdAt: string;
}

export interface ApiResource {
  id: string;
  name: string;
  indicator: string;
  accessTokenTtlSec: number;
  isBuiltin: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface ApiScope {
  id: string;
  resourceId: string;
  name: string;
  description: string;
  createdAt: string;
}

export interface Role {
  id: string;
  name: string;
  description: string;
  type: "user" | "m2m";
  createdAt: string;
  updatedAt: string;
}

export interface RoleScopeRow {
  id: string;
  resourceId: string;
  name: string;
  description: string;
  resourceName: string;
  resourceIndicator: string;
}

export interface ConnectorView {
  id: string;
  slug: string;
  connectorKey: string;
  category: "social" | "email";
  name: string;
  logoUrl?: string;
  darkLogoUrl?: string;
  config: Record<string, unknown>;
  enabled: boolean;
  sortOrder: number;
  metadata: string;
  createdAt: string;
  updatedAt: string;
}

export interface OIDCConfig {
  sessionTtlDays: number;
}

export interface SignInExperience {
  brandColorLight: string;
  brandColorDark: string;
  logoUrl: string;
  darkLogoUrl: string;
  faviconUrl: string;
  darkFaviconUrl: string;
  darkModeEnabled: boolean;
  siteName: string;
  allowPublicSignUp: boolean;
  autoLinkByVerifiedEmail: boolean;
  requireMissingSignUpIdentifier: boolean;
  passwordSignIn: boolean;
  emailCodeSignIn: boolean;
  emailSignUp: boolean;
  forgotPasswordEnabled: boolean;
  usernameSignUp: boolean;
  collectProfileEnabled: boolean;
  collectProfileFields: string[];
  usernameMinLength: number;
  usernameMaxLength: number;
  unknownSessionRedirectUrl: string;
  termsOfUseUrl: string;
  privacyPolicyUrl: string;
  supportEmail: string;
  supportWebsiteUrl: string;
  defaultLocale: string;
  autoDetectLocale: boolean;
}

export interface CustomJWTConfig {
  idToken: {
    roles: boolean;
    customData: boolean;
    identities: boolean;
    organizations: boolean;
    organizationData: boolean;
    organizationRoles: boolean;
  };
}

export interface SecurityPolicy {
  password: {
    minLength: number;
    maxLength: number;
    minCharTypes: number;
    rejectRepetition: boolean;
    rejectSequential: boolean;
    rejectUserInfo: boolean;
    checkBreached: boolean;
    bannedWords: string[];
  };
  blocklist: {
    blockedEmails: string[];
    blockedDomains: string[];
    rejectDisposableEmail: boolean;
    normalizeGmailAliases: boolean;
  };
  captcha: {
    enabled: boolean;
    provider: "" | "turnstile" | "cap";
    siteKey: string;
    secretKey?: string;
    endpoint?: string;
  };
  maxFailedAttempts: number;
  maxIdentifierFailures: number;
  lockoutDurationMinutes: number;
  verificationCodeTtlMinutes: number;
  verificationCodeMaxAttempts: number;
}

export interface MFAPolicy {
  policy: "optional" | "user_controlled" | "mandatory";
  totpEnabled: boolean;
  webAuthnEnabled: boolean;
  emailEnabled: boolean;
  backupCodesEnabled: boolean;
  trustedDeviceEnabled: boolean;
  trustedDeviceTtlDays: number;
}

export interface MFAFactorView {
  id: string;
  userId: string;
  factorType: "totp" | "webauthn" | "email";
  name: string;
  lastUsedAt?: string;
  createdAt: string;
}

export interface TrustedDeviceView {
  id: string;
  userId: string;
  deviceName: string;
  userAgent: string;
  ipAddress: string;
  lastUsedAt: string;
  expiresAt: string;
  createdAt: string;
}

export interface SigningKeyMetadata {
  id: string;
  alg: string;
  status: string;
  createdAt: string;
  rotatedAt?: string | null;
}

export const adminAuthApi = {
  me: async (): Promise<AdminView> => {
    const { data } = await http.get<AdminView>("/api/admin/auth/me");
    return data;
  },
  login: async (username: string, password: string): Promise<AdminView> => {
    const { data } = await http.post<AdminView>("/api/admin/auth/login", {
      username,
      password,
    });
    return data;
  },
  logout: async (): Promise<void> => {
    await http.post("/api/admin/auth/logout");
  },
};

export const appsApi = {
  list: async (): Promise<Application[]> => {
    const { data } = await http.get<{ items: Application[] }>(
      "/api/v1/applications",
    );
    return data.items;
  },
  get: async (id: string): Promise<Application> => {
    const { data } = await http.get<Application>(`/api/v1/applications/${id}`);
    return data;
  },
  create: async (
    payload: ApplicationPayload,
  ): Promise<{
    application: Application;
    defaultSecret?: ApplicationSecretView;
  }> => {
    const { data } = await http.post("/api/v1/applications", payload);
    return data;
  },
  update: async (
    id: string,
    payload: ApplicationPayload,
  ): Promise<Application> => {
    const { data } = await http.put<Application>(
      `/api/v1/applications/${id}`,
      payload,
    );
    return data;
  },
  remove: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/applications/${id}`);
  },
  listSecrets: async (id: string): Promise<ApplicationSecretView[]> => {
    const { data } = await http.get<{ items: ApplicationSecretView[] }>(
      `/api/v1/applications/${id}/secrets`,
    );
    return data.items;
  },
  createSecret: async (
    id: string,
    name: string,
    expiresAt?: string | null,
  ): Promise<ApplicationSecretView> => {
    const { data } = await http.post<ApplicationSecretView>(
      `/api/v1/applications/${id}/secrets`,
      { name, expiresAt: expiresAt || null },
    );
    return data;
  },
  deleteSecret: async (id: string, secretId: string): Promise<void> => {
    await http.delete(`/api/v1/applications/${id}/secrets/${secretId}`);
  },
  listAccessRules: async (id: string): Promise<ApplicationAccessRule[]> => {
    const { data } = await http.get<{ items: ApplicationAccessRule[] }>(
      `/api/v1/applications/${id}/access-rules`,
    );
    return data.items;
  },
  addAccessRule: async (
    id: string,
    ruleType: string,
    targetId: string,
  ): Promise<ApplicationAccessRule> => {
    const { data } = await http.post<ApplicationAccessRule>(
      `/api/v1/applications/${id}/access-rules`,
      { ruleType, targetId },
    );
    return data;
  },
  deleteAccessRule: async (id: string, ruleId: string): Promise<void> => {
    await http.delete(`/api/v1/applications/${id}/access-rules/${ruleId}`);
  },
  listRoles: async (id: string): Promise<Role[]> => {
    const { data } = await http.get<{ items: Role[] }>(
      `/api/v1/applications/${id}/roles`,
    );
    return data.items;
  },
  addRole: async (id: string, roleId: string): Promise<void> => {
    await http.post(`/api/v1/applications/${id}/roles`, { roleId });
  },
  removeRole: async (id: string, roleId: string): Promise<void> => {
    await http.delete(`/api/v1/applications/${id}/roles/${roleId}`);
  },
};

export const usersApi = {
  list: async (
    q: string,
    limit = 20,
    offset = 0,
  ): Promise<{ items: UserView[]; total: number }> => {
    const { data } = await http.get<{ items: UserView[]; total: number }>(
      "/api/v1/users",
      { params: { q, limit, offset } },
    );
    return data;
  },
  get: async (id: string): Promise<UserView> => {
    const { data } = await http.get<UserView>(`/api/v1/users/${id}`);
    return data;
  },
  create: async (payload: {
    username?: string;
    email?: string;
    emailVerified?: boolean;
    phone?: string;
    name?: string;
    password?: string;
  }): Promise<UserView> => {
    const { data } = await http.post<UserView>("/api/v1/users", payload);
    return data;
  },
  update: async (
    id: string,
    payload: {
      username?: string;
      email?: string;
      emailVerified?: boolean;
      phone?: string;
      phoneVerified?: boolean;
      name?: string;
      avatarUrl?: string;
      mfaRequired?: boolean;
    },
  ): Promise<UserView> => {
    const { data } = await http.put<UserView>(`/api/v1/users/${id}`, payload);
    return data;
  },
  remove: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}`);
  },
  updatePassword: async (id: string, password: string): Promise<void> => {
    await http.put(`/api/v1/users/${id}/password`, { password });
  },
  setSuspended: async (id: string, suspended: boolean): Promise<void> => {
    await http.put(`/api/v1/users/${id}/suspended`, { suspended });
  },
  listRoles: async (id: string): Promise<Role[]> => {
    const { data } = await http.get<{ items: Role[] }>(
      `/api/v1/users/${id}/roles`,
    );
    return data.items;
  },
  assignRole: async (id: string, roleId: string): Promise<void> => {
    await http.post(`/api/v1/users/${id}/roles`, { roleId });
  },
  removeRole: async (id: string, roleId: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/roles/${roleId}`);
  },
  listIdentities: async (id: string): Promise<UserIdentity[]> => {
    const { data } = await http.get<{ items: UserIdentity[] }>(
      `/api/v1/users/${id}/identities`,
    );
    return data.items;
  },
  deleteIdentity: async (id: string, identityId: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/identities/${identityId}`);
  },
  listSessions: async (id: string): Promise<UserSessionView[]> => {
    const { data } = await http.get<{ items: UserSessionView[] }>(
      `/api/v1/users/${id}/sessions`,
    );
    return data.items;
  },
  revokeSession: async (id: string, sessionId: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/sessions/${sessionId}`);
  },
  revokeAllSessions: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/sessions`);
  },
  listMFAFactors: async (
    id: string,
  ): Promise<{ items: MFAFactorView[]; unusedBackupCodes: number }> => {
    const { data } = await http.get<{
      items: MFAFactorView[];
      unusedBackupCodes: number;
    }>(`/api/v1/users/${id}/mfa-factors`);
    return data;
  },
  deleteMFAFactor: async (id: string, factorId: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/mfa-factors/${factorId}`);
  },
  resetMFA: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/mfa-factors`);
  },
  listTrustedDevices: async (id: string): Promise<TrustedDeviceView[]> => {
    const { data } = await http.get<{ items: TrustedDeviceView[] }>(
      `/api/v1/users/${id}/trusted-devices`,
    );
    return data.items;
  },
  revokeTrustedDevice: async (id: string, deviceId: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/trusted-devices/${deviceId}`);
  },
  revokeAllTrustedDevices: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/users/${id}/trusted-devices`);
  },
};

export const rbacApi = {
  listResources: async (): Promise<ApiResource[]> => {
    const { data } = await http.get<{ items: ApiResource[] }>(
      "/api/v1/resources",
    );
    return data.items;
  },
  createResource: async (payload: {
    name: string;
    indicator: string;
    accessTokenTtlSec: number;
  }): Promise<ApiResource> => {
    const { data } = await http.post<ApiResource>("/api/v1/resources", payload);
    return data;
  },
  updateResource: async (
    id: string,
    payload: { name: string; accessTokenTtlSec: number },
  ): Promise<ApiResource> => {
    const { data } = await http.put<ApiResource>(
      `/api/v1/resources/${id}`,
      payload,
    );
    return data;
  },
  deleteResource: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/resources/${id}`);
  },
  listScopes: async (resourceId: string): Promise<ApiScope[]> => {
    const { data } = await http.get<{ items: ApiScope[] }>(
      `/api/v1/resources/${resourceId}/scopes`,
    );
    return data.items;
  },
  createScope: async (
    resourceId: string,
    payload: { name: string; description: string },
  ): Promise<ApiScope> => {
    const { data } = await http.post<ApiScope>(
      `/api/v1/resources/${resourceId}/scopes`,
      payload,
    );
    return data;
  },
  deleteScope: async (resourceId: string, scopeId: string): Promise<void> => {
    await http.delete(`/api/v1/resources/${resourceId}/scopes/${scopeId}`);
  },
  listRoles: async (type = ""): Promise<Role[]> => {
    const { data } = await http.get<{ items: Role[] }>("/api/v1/roles", {
      params: type ? { type } : undefined,
    });
    return data.items;
  },
  createRole: async (payload: {
    name: string;
    description: string;
    type: "user" | "m2m";
  }): Promise<Role> => {
    const { data } = await http.post<Role>("/api/v1/roles", payload);
    return data;
  },
  updateRole: async (
    id: string,
    payload: { name: string; description: string },
  ): Promise<Role> => {
    const { data } = await http.put<Role>(`/api/v1/roles/${id}`, payload);
    return data;
  },
  deleteRole: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/roles/${id}`);
  },
  listRoleScopes: async (roleId: string): Promise<RoleScopeRow[]> => {
    const { data } = await http.get<{ items: RoleScopeRow[] }>(
      `/api/v1/roles/${roleId}/scopes`,
    );
    return data.items;
  },
  addRoleScope: async (roleId: string, scopeId: string): Promise<void> => {
    await http.post(`/api/v1/roles/${roleId}/scopes`, { scopeId });
  },
  removeRoleScope: async (roleId: string, scopeId: string): Promise<void> => {
    await http.delete(`/api/v1/roles/${roleId}/scopes/${scopeId}`);
  },
};

export const connectorsApi = {
  list: async (category = ""): Promise<ConnectorView[]> => {
    const { data } = await http.get<{ items: ConnectorView[] }>(
      "/api/v1/connectors",
      { params: category ? { category } : undefined },
    );
    return data.items;
  },
  create: async (payload: {
    slug: string;
    connectorKey: string;
    category: "social" | "email";
    name: string;
    config: Record<string, unknown>;
    enabled: boolean;
    sortOrder?: number;
    metadata?: Record<string, unknown>;
  }): Promise<ConnectorView> => {
    const { data } = await http.post<ConnectorView>(
      "/api/v1/connectors",
      payload,
    );
    return data;
  },
  update: async (
    id: string,
    payload: {
      name: string;
      config: Record<string, unknown>;
      enabled: boolean;
      sortOrder?: number;
      metadata?: Record<string, unknown>;
    },
  ): Promise<ConnectorView> => {
    const { data } = await http.put<ConnectorView>(
      `/api/v1/connectors/${id}`,
      payload,
    );
    return data;
  },
  remove: async (id: string): Promise<void> => {
    await http.delete(`/api/v1/connectors/${id}`);
  },
  sendTestEmail: async (id: string, to: string): Promise<void> => {
    await http.post(`/api/v1/connectors/${id}/email/test`, { to });
  },
};

export const settingsApi = {
  getOIDC: async (): Promise<OIDCConfig> => {
    const { data } = await http.get<OIDCConfig>("/api/v1/settings/oidc");
    return data;
  },
  saveOIDC: async (payload: OIDCConfig): Promise<OIDCConfig> => {
    const { data } = await http.put<OIDCConfig>(
      "/api/v1/settings/oidc",
      payload,
    );
    return data;
  },
  getSignInExperience: async (): Promise<SignInExperience> => {
    const { data } = await http.get<SignInExperience>(
      "/api/v1/settings/sign-in-experience",
    );
    return data;
  },
  saveSignInExperience: async (
    payload: SignInExperience,
  ): Promise<SignInExperience> => {
    const { data } = await http.put<SignInExperience>(
      "/api/v1/settings/sign-in-experience",
      payload,
    );
    return data;
  },
  getCustomJWT: async (): Promise<CustomJWTConfig> => {
    const { data } = await http.get<CustomJWTConfig>(
      "/api/v1/settings/custom-jwt",
    );
    return data;
  },
  saveCustomJWT: async (
    payload: CustomJWTConfig,
  ): Promise<CustomJWTConfig> => {
    const { data } = await http.put<CustomJWTConfig>(
      "/api/v1/settings/custom-jwt",
      payload,
    );
    return data;
  },
  getSecurity: async (): Promise<SecurityPolicy> => {
    const { data } = await http.get<SecurityPolicy>(
      "/api/v1/settings/security",
    );
    return data;
  },
  saveSecurity: async (payload: SecurityPolicy): Promise<SecurityPolicy> => {
    const { data } = await http.put<SecurityPolicy>(
      "/api/v1/settings/security",
      payload,
    );
    return data;
  },
  getMFA: async (): Promise<MFAPolicy> => {
    const { data } = await http.get<MFAPolicy>("/api/v1/settings/mfa");
    return data;
  },
  saveMFA: async (payload: MFAPolicy): Promise<MFAPolicy> => {
    const { data } = await http.put<MFAPolicy>(
      "/api/v1/settings/mfa",
      payload,
    );
    return data;
  },
  listSigningKeys: async (): Promise<SigningKeyMetadata[]> => {
    const { data } = await http.get<{ items: SigningKeyMetadata[] }>(
      "/api/v1/signing-keys",
    );
    return data.items;
  },
  rotateSigningKey: async (): Promise<SigningKeyMetadata> => {
    const { data } = await http.post<SigningKeyMetadata>(
      "/api/v1/signing-keys/rotate",
    );
    return data;
  },
  rotateCookieKey: async (): Promise<{ id: string }> => {
    const { data } = await http.post<{ id: string }>(
      "/api/v1/cookie-keys/rotate",
    );
    return data;
  },
  listAdmins: async (): Promise<AdminView[]> => {
    const { data } = await http.get<{ items: AdminView[] }>("/api/v1/admins");
    return data.items;
  },
  createAdmin: async (payload: {
    username: string;
    password: string;
    email?: string;
    role?: string;
  }): Promise<AdminView> => {
    const { data } = await http.post<AdminView>("/api/v1/admins", payload);
    return data;
  },
  changeAdminPassword: async (id: string, password: string): Promise<void> => {
    await http.put(`/api/v1/admins/${id}/password`, { password });
  },
  setAdminEnabled: async (id: string, enabled: boolean): Promise<void> => {
    await http.put(`/api/v1/admins/${id}/enabled`, { enabled });
  },
};

export const metaApi = {
  get: async (): Promise<SystemMeta> => {
    const { data } = await http.get<SystemMeta>("/api/v1/meta");
    return data;
  },
};

export const dashboardApi = {
  getOverview: async (date?: string): Promise<DashboardOverview> => {
    const { data } = await http.get<DashboardOverview>("/api/v1/dashboard", {
      params: date ? { date } : undefined,
    });
    return data;
  },
};

export const auditLogsApi = {
  list: async (params: {
    eventKey?: string;
    result?: string;
    userId?: string;
    applicationId?: string;
    since?: string;
    until?: string;
    limit?: number;
    offset?: number;
  }): Promise<{
    items: AuditLogView[];
    total: number;
    limit: number;
    offset: number;
  }> => {
    const { data } = await http.get<{
      items: AuditLogView[];
      total: number;
      limit: number;
      offset: number;
    }>("/api/v1/audit-logs", { params });
    return data;
  },
  get: async (id: string): Promise<AuditLogView> => {
    const { data } = await http.get<AuditLogView>(`/api/v1/audit-logs/${id}`);
    return data;
  },
};

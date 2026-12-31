import axios from "axios";
import {
  createAccountApi,
  type AuthConfig as BaseAuthConfig,
  type CurrentUser as BaseCurrentUser,
} from "@luixtech/ui";

export const http = axios.create({
  baseURL: "/api",
  withCredentials: true,
});

export type SocialProvider = "google" | "github";

export interface AuthConfig extends BaseAuthConfig {
  /** Users sign in here and not at another identity provider. */
  mode: "local";
  /** The buttons below the password. */
  socialProviders: SocialProvider[];
}

export interface CurrentUser extends Omit<BaseCurrentUser, "email"> {
  username: string;
  email: string | null;
  /** False for users who only sign in with Google or GitHub. */
  hasPassword: boolean;
}

export type Role = "ROLE_ADMIN" | "ROLE_USER";

export interface User {
  id: string;
  username: string;
  email: string | null;
  name: string;
  picture: string | null;
  roleIds: Role[];
  enabled: boolean;
  lastSignInAt: string | null;
  createdAt: string;
}

/** Fields that are left out stay unchanged. */
export interface UserRequest {
  username?: string;
  email?: string;
  name?: string;
  password?: string;
  role?: Role;
  enabled?: boolean;
}

export type ApplicationType = "WEB" | "SPA" | "M2M";

export interface Application {
  id: string;
  clientId: string;
  name: string;
  description: string | null;
  type: ApplicationType;
  redirectUris: string[];
  postLogoutRedirectUris: string[];
  apiResources: string[];
  enabled: boolean;
  createdAt: string;
}

export interface ApplicationRequest {
  name: string;
  description: string;
  type: ApplicationType;
  redirectUris: string[];
  postLogoutRedirectUris: string[];
  apiResources: string[];
  enabled: boolean;
}

/** The server shows the secret only once. */
export interface ApplicationSecret {
  clientId: string;
  /** Null for applications in the browser. */
  clientSecret: string | null;
}

export const accountApi = {
  ...createAccountApi<CurrentUser, AuthConfig>(http),
  changePassword: (body: { currentPassword: string; newPassword: string }) =>
    http.put("/users/me/password", body),
  /** The application somebody signs in to. */
  getApplication: (clientId: string) =>
    http
      .get<{ name: string }>("/auth/application", { params: { clientId } })
      .then((r) => r.data),
};

export const usersApi = {
  list: () => http.get<User[]>("/users").then((r) => r.data),
  create: (body: UserRequest) => http.post("/users", body),
  update: (id: string, body: UserRequest) => http.put(`/users/${id}`, body),
  delete: (id: string) => http.delete(`/users/${id}`),
  batchUpdateStatus: (ids: string[], enabled: boolean) =>
    http
      .put<{ affectedCount: number }>("/users/batch/status", { ids, enabled })
      .then((r) => r.data),
  batchDelete: (ids: string[]) => http.post("/users/batch/delete", { ids }),
};

export const applicationsApi = {
  list: () => http.get<Application[]>("/applications").then((r) => r.data),
  create: (body: ApplicationRequest) =>
    http.post<ApplicationSecret>("/applications", body).then((r) => r.data),
  update: (id: string, body: ApplicationRequest) =>
    http.put(`/applications/${id}`, body),
  rotateSecret: (id: string) =>
    http
      .post<ApplicationSecret>(`/applications/${id}/secret`)
      .then((r) => r.data),
  delete: (id: string) => http.delete(`/applications/${id}`),
};

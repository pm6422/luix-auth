import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { useSearchParams } from "react-router-dom";
import { z } from "zod";
import {
  AuthErrorBanner,
  Button,
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  InlineLoading,
  Input,
  LoadingButton,
  RequiredFormLabel,
  getErrorMessage,
  useTheme,
} from "@luixtech/ui";
import { Login3BoldDuotone, ShieldKeyholeBoldDuotone } from "solar-icon-set";
import { PassportLogo } from "@/components/passport-logo";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import {
  optionalTrimmedMax,
  requiredTrimmed,
  usernameSchema,
} from "@/lib/validation";
import { experienceApi, type SocialConnectorPublic } from "../api";

const signInSchema = z.object({
  identifier: requiredTrimmed("请输入用户名或邮箱"),
  password: z.string().min(1, "请输入密码"),
});

type SignInFormValues = z.infer<typeof signInSchema>;

const registerSchema = z.object({
  username: usernameSchema,
  name: optionalTrimmedMax(100, "显示名称"),
  password: z
    .string()
    .min(8, "密码长度至少 8 位")
    .max(128, "密码长度不能超过 128 位"),
});

type RegisterFormValues = z.infer<typeof registerSchema>;

const ERROR_MESSAGES: Record<string, string> = {
  email_link_rejected:
    "检测到同邮箱账号，但其中一方邮箱尚未验证。为保护账户安全已阻止自动关联。",
  account_disabled: "该账号已被管理员禁用，请联系系统管理员。",
  sign_up_disabled: "当前系统已关闭自助注册。",
  social_exchange_failed: "第三方登录授权已失效或失败，请重试。",
  social_login_failed: "第三方登录失败，请稍后重试。",
};

function SocialProviderIcon({ connectorKey }: { connectorKey: string }) {
  if (connectorKey === "google") {
    return (
      <svg viewBox="0 0 24 24" aria-hidden="true" className="size-4 shrink-0">
        <path
          fill="#4285F4"
          d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
        />
        <path
          fill="#34A853"
          d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
        />
        <path
          fill="#FBBC05"
          d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
        />
        <path
          fill="#EA4335"
          d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
        />
      </svg>
    );
  }
  if (connectorKey === "github") {
    return (
      <svg
        viewBox="0 0 24 24"
        fill="currentColor"
        aria-hidden="true"
        className="size-4 shrink-0"
      >
        <path d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0 1 12 6.844a9.59 9.59 0 0 1 2.504.337c1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.02 10.02 0 0 0 22 12.017C22 6.484 17.522 2 12 2z" />
      </svg>
    );
  }
  return <Login3BoldDuotone size={16} className="shrink-0" />;
}

export function SignInPage() {
  const [searchParams] = useSearchParams();
  const authRequestId = searchParams.get("authRequestId") || "";
  const urlError = searchParams.get("error");
  const { theme } = useTheme();

  const [mode, setMode] = useState<"sign-in" | "register">("sign-in");
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  const signInForm = useForm<SignInFormValues>({
    resolver: zodResolver(signInSchema),
    mode: "onTouched",
    defaultValues: { identifier: "", password: "" },
  });

  const registerForm = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    mode: "onTouched",
    defaultValues: { username: "", name: "", password: "" },
  });

  const { data: config, isLoading } = useQuery({
    queryKey: ["experience", "config", authRequestId],
    queryFn: () => experienceApi.getConfig(authRequestId),
  });

  const isDark =
    theme === "dark" ||
    (theme === "system" &&
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-color-scheme: dark)").matches);

  const customLogo = isDark
    ? config?.darkLogoUrl || config?.logoUrl
    : config?.logoUrl || config?.darkLogoUrl;

  const canUsernameRegister =
    Boolean(config?.allowPublicSignUp) && Boolean(config?.usernameSignUp);
  const socialConnectors: SocialConnectorPublic[] =
    config?.socialConnectors ?? [];

  const handleSignIn = async (values: SignInFormValues) => {
    setFormError(null);
    if (!authRequestId) {
      setFormError("缺少授权请求上下文，请从业务应用重新发起登录。");
      return;
    }
    setSubmitting(true);
    try {
      const res = await experienceApi.signInPassword({
        authRequestId,
        identifier: values.identifier.trim(),
        password: values.password,
      });
      window.location.assign(res.redirectTo);
    } catch (err) {
      setFormError(getErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  const handleRegister = async (values: RegisterFormValues) => {
    setFormError(null);
    if (!authRequestId) {
      setFormError("缺少授权请求上下文，请从业务应用重新发起登录。");
      return;
    }
    setSubmitting(true);
    try {
      const res = await experienceApi.registerUsername({
        authRequestId,
        username: values.username.trim(),
        name: values.name.trim(),
        password: values.password,
      });
      window.location.assign(res.redirectTo);
    } catch (err) {
      setFormError(getErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  const startSocial = (slug: string) => {
    if (!authRequestId) {
      setFormError("缺少授权请求上下文，请从业务应用重新发起登录。");
      return;
    }
    window.location.assign(
      `/api/experience/social/${encodeURIComponent(slug)}/start?authRequestId=${encodeURIComponent(authRequestId)}`,
    );
  };

  return (
    <div className="relative min-h-svh flex flex-col bg-background text-foreground overflow-hidden">
      {/* Subtle architectural dot-grid background aligned with luix-video */}
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[radial-gradient(#cbd5e1_1px,transparent_1px)] dark:bg-[radial-gradient(rgba(255,255,255,0.06)_1px,transparent_1px)] [background-size:24px_24px] [mask-image:radial-gradient(ellipse_75%_65%_at_50%_46%,#000_25%,transparent_100%)]"
      />

      <main className="relative z-10 flex-1 flex items-center justify-center px-4 py-10">
        <div className="w-full max-w-md rounded-2xl bg-card/95 backdrop-blur-md border border-border/50 p-6 sm:p-8 shadow-sm space-y-6">
          {/* Brand header */}
          <div className="flex flex-col items-center text-center gap-3">
            {(() => {
              const hasCustomSiteName = Boolean(
                config?.siteName && config.siteName !== "Luix Passport",
              );
              const showLockup = !customLogo && !hasCustomSiteName;
              return (
                <>
                  {customLogo ? (
                    <img
                      src={customLogo}
                      alt={config?.siteName || "Luix Passport"}
                      className="h-10 max-w-48 object-contain"
                    />
                  ) : showLockup ? (
                    <PassportLogo size="md" className="h-9" />
                  ) : (
                    <PassportLogo size="lg" showText={false} />
                  )}

                  <div className="space-y-1">
                    {showLockup ? (
                      <h1 className="sr-only">Luix Passport</h1>
                    ) : (
                      <h1 className="text-xl font-black tracking-tight text-foreground">
                        {config?.siteName || "Luix Passport"}
                      </h1>
                    )}
                    {config?.appName ? (
                      <div className="flex items-center justify-center gap-1.5 text-xs text-muted-foreground">
                        <span>继续访问</span>
                        <StatusBadge tone="neutral">{config.appName}</StatusBadge>
                      </div>
                    ) : (
                      <p className="text-xs text-muted-foreground">
                        统一身份认证中心
                      </p>
                    )}
                  </div>
                </>
              );
            })()}
          </div>

          {isLoading ? (
            <div className="py-10 flex justify-center">
              <InlineLoading text="正在加载登录选项..." />
            </div>
          ) : (
            <div className="space-y-5">
              <AuthErrorBanner errorCode={urlError} messages={ERROR_MESSAGES} />

              {!authRequestId && (
                <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-3.5 py-2.5 text-xs text-amber-600 dark:text-amber-300 flex items-start gap-2">
                  <ShieldKeyholeBoldDuotone
                    size={16}
                    className="shrink-0 mt-0.5"
                  />
                  <span>
                    当前未携带 OIDC 授权请求参数，请从已接入的应用发起登录。
                  </span>
                </div>
              )}

              {formError && (
                <div className="rounded-xl border border-rose-500/30 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-600 dark:text-rose-300">
                  {formError}
                </div>
              )}

              {/* Social sign-in (borderless secondary filled buttons) */}
              {socialConnectors.length > 0 && (
                <div className="space-y-2.5">
                  {socialConnectors.map((conn) => (
                    <Button
                      key={conn.slug}
                      type="button"
                      variant="secondary"
                      disabled={!authRequestId || submitting}
                      onClick={() => startSocial(conn.slug)}
                      className="w-full h-11 rounded-xl text-xs font-semibold gap-2.5"
                    >
                      <SocialProviderIcon connectorKey={conn.connectorKey} />
                      <span>使用 {conn.name} 继续</span>
                    </Button>
                  ))}
                </div>
              )}

              {/* Divider */}
              {socialConnectors.length > 0 && config?.passwordSignIn !== false && (
                <div className="relative flex items-center gap-3">
                  <span className="h-px flex-1 bg-border/60" />
                  <span className="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
                    或使用账号密码
                  </span>
                  <span className="h-px flex-1 bg-border/60" />
                </div>
              )}

              {/* Borderless sign-in/register switcher */}
              {config?.passwordSignIn !== false && canUsernameRegister && (
                <SegmentedTabs
                  fullWidth
                  items={[
                    { key: "sign-in", label: "账号登录" },
                    { key: "register", label: "注册账号" },
                  ]}
                  value={mode}
                  onChange={(next) => {
                    setMode(next);
                    setFormError(null);
                    signInForm.clearErrors();
                    registerForm.clearErrors();
                  }}
                />
              )}

              {/* Password sign-in */}
              {config?.passwordSignIn !== false && mode === "sign-in" && (
                <Form {...signInForm}>
                  <form
                    noValidate
                    onSubmit={signInForm.handleSubmit(handleSignIn)}
                    className="space-y-4"
                  >
                    <FormField
                      control={signInForm.control}
                      name="identifier"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="identifier"
                            required
                            className="text-xs font-medium"
                          >
                            用户名或邮箱
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="identifier"
                              autoComplete="username"
                              placeholder="请输入用户名或邮箱"
                              aria-invalid={fieldState.invalid}
                              className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={signInForm.control}
                      name="password"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="password"
                            required
                            className="text-xs font-medium"
                          >
                            密码
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="password"
                              type="password"
                              autoComplete="current-password"
                              placeholder="请输入密码"
                              aria-invalid={fieldState.invalid}
                              className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <LoadingButton
                      type="submit"
                      loading={submitting}
                      disabled={!authRequestId}
                      className="w-full h-11 rounded-xl text-sm font-semibold"
                    >
                      登录
                    </LoadingButton>
                  </form>
                </Form>
              )}

              {/* Username self-registration (unverified email sign-up disabled in Phase 1) */}
              {canUsernameRegister && mode === "register" && (
                <Form {...registerForm}>
                  <form
                    noValidate
                    onSubmit={registerForm.handleSubmit(handleRegister)}
                    className="space-y-4"
                  >
                    <FormField
                      control={registerForm.control}
                      name="username"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="reg-username"
                            required
                            className="text-xs font-medium"
                          >
                            用户名
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="reg-username"
                              autoComplete="username"
                              placeholder="用于登录的唯一用户名"
                              aria-invalid={fieldState.invalid}
                              className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={registerForm.control}
                      name="name"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <FormLabel
                            htmlFor="reg-name"
                            className="text-xs font-medium"
                          >
                            显示名称（可选）
                          </FormLabel>
                          <FormControl>
                            <Input
                              id="reg-name"
                              placeholder="例如：张三"
                              aria-invalid={fieldState.invalid}
                              className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={registerForm.control}
                      name="password"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="reg-password"
                            required
                            className="text-xs font-medium"
                          >
                            密码
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="reg-password"
                              type="password"
                              autoComplete="new-password"
                              placeholder="至少 8 位字符"
                              aria-invalid={fieldState.invalid}
                              className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <LoadingButton
                      type="submit"
                      loading={submitting}
                      disabled={!authRequestId}
                      className="w-full h-11 rounded-xl text-sm font-semibold"
                    >
                      创建账号并登录
                    </LoadingButton>
                  </form>
                </Form>
              )}

              {(config?.termsOfUseUrl ||
                config?.privacyPolicyUrl ||
                config?.supportEmail) && (
                <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 pt-2 border-t border-border/40 text-[11px] text-muted-foreground">
                  {config.termsOfUseUrl && (
                    <a
                      href={config.termsOfUseUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="hover:text-foreground transition-colors"
                    >
                      服务条款
                    </a>
                  )}
                  {config.privacyPolicyUrl && (
                    <a
                      href={config.privacyPolicyUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="hover:text-foreground transition-colors"
                    >
                      隐私政策
                    </a>
                  )}
                  {config.supportEmail && (
                    <a
                      href={`mailto:${config.supportEmail}`}
                      className="hover:text-foreground transition-colors"
                    >
                      联系支持
                    </a>
                  )}
                </div>
              )}
            </div>
          )}
        </div>
      </main>

      <footer className="relative z-10 py-4 px-6 text-center text-xs text-muted-foreground">
        © 2026 {config?.siteName || "Luix Passport"}
      </footer>
    </div>
  );
}

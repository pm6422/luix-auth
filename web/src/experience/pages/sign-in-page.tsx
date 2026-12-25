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
import { ShieldKeyholeBoldDuotone } from "solar-icon-set";
import { ConnectorIcon } from "@/components/connector-icon";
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
                      <ConnectorIcon
                        connectorKey={conn.connectorKey}
                        logoUrl={conn.logoUrl}
                        darkLogoUrl={conn.darkLogoUrl}
                        name={conn.name}
                        size="sm"
                      />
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

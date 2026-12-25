import { useCallback, useEffect, useState } from "react";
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
  Switch,
  cn,
  getErrorMessage,
  useTheme,
} from "@luixtech/ui";
import { ShieldKeyholeBoldDuotone } from "solar-icon-set";
import { toast } from "sonner";
import { ConnectorIcon } from "@/components/connector-icon";
import { CopyButton } from "@/components/copy-button";
import { PassportLogo } from "@/components/passport-logo";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import { CaptchaWidget } from "../components/captcha-widget";
import {
  runPasskeyAssertion,
  runPasskeyRegistration,
} from "../lib/webauthn";
import {
  optionalTrimmedMax,
  requiredEmailSchema,
  requiredTrimmed,
  usernameSchema,
} from "@/lib/validation";
import {
  experienceApi,
  type AuthFlowResult,
  type SocialConnectorPublic,
  type TOTPSetupPayload,
} from "../api";

const signInSchema = z.object({
  identifier: requiredTrimmed("请输入用户名或邮箱"),
  password: z.string().min(1, "请输入密码"),
});

const emailCodeSignInSchema = z.object({
  email: requiredEmailSchema,
  code: requiredTrimmed("请输入 6 位验证码", 12),
});

const emailRegisterSchema = z.object({
  email: requiredEmailSchema,
  code: requiredTrimmed("请输入 6 位验证码", 12),
  name: optionalTrimmedMax(100, "显示名称"),
  password: z
    .string()
    .max(128, "密码长度不能超过 128 位")
    .refine((v) => v === "" || v.length >= 8, "若设置密码，长度至少 8 位"),
});

const registerSchema = z.object({
  username: usernameSchema,
  name: optionalTrimmedMax(100, "显示名称"),
  password: z
    .string()
    .min(8, "密码长度至少 8 位")
    .max(128, "密码长度不能超过 128 位"),
});

const forgotSchema = z
  .object({
    email: requiredEmailSchema,
    code: requiredTrimmed("请输入 6 位验证码", 12),
    newPassword: z
      .string()
      .min(8, "密码长度至少 8 位")
      .max(128, "密码长度不能超过 128 位"),
    confirmPassword: z.string().min(1, "请再次输入新密码"),
  })
  .superRefine((values, ctx) => {
    if (values.confirmPassword !== values.newPassword) {
      ctx.addIssue({
        code: "custom",
        path: ["confirmPassword"],
        message: "两次输入的密码不一致",
      });
    }
  });

const profileSchema = z.object({
  name: optionalTrimmedMax(100, "显示名称"),
  username: optionalTrimmedMax(64, "用户名"),
});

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

  const [view, setView] = useState<
    | "auth"
    | "forgot"
    | "collect_profile"
    | "mfa_verify"
    | "mfa_enroll"
    | "mfa_backup_codes"
  >("auth");
  const [mfaMethods, setMfaMethods] = useState<string[]>([]);
  const [mfaMethod, setMfaMethod] = useState<string>("totp");
  const [trustDevice, setTrustDevice] = useState(true);
  const [trustedDeviceEnabled, setTrustedDeviceEnabled] = useState(false);
  const [trustedDeviceTtlDays, setTrustedDeviceTtlDays] = useState(30);
  const [totpSetup, setTotpSetup] = useState<TOTPSetupPayload | null>(null);
  const [mfaCode, setMfaCode] = useState("");
  const [passkeyName, setPasskeyName] = useState("");
  const [backupCodes, setBackupCodes] = useState<string[]>([]);
  const [pendingRedirect, setPendingRedirect] = useState<string>("");
  const [mode, setMode] = useState<"sign-in" | "register">("sign-in");
  const [signInMethod, setSignInMethod] = useState<"password" | "email-code">(
    "password",
  );
  const [registerMethod, setRegisterMethod] = useState<"email" | "username">(
    "email",
  );
  const [missingFields, setMissingFields] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [cooldown, setCooldown] = useState(0);
  const [formError, setFormError] = useState<string | null>(null);
  const [captchaToken, setCaptchaToken] = useState("");
  const [captchaResetKey, setCaptchaResetKey] = useState(0);

  const handleCaptchaToken = useCallback((tok: string) => {
    setCaptchaToken(tok);
  }, []);

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = window.setTimeout(() => setCooldown((c) => c - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [cooldown]);

  const signInForm = useForm<z.infer<typeof signInSchema>>({
    resolver: zodResolver(signInSchema),
    mode: "onTouched",
    defaultValues: { identifier: "", password: "" },
  });

  const emailCodeForm = useForm<z.infer<typeof emailCodeSignInSchema>>({
    resolver: zodResolver(emailCodeSignInSchema),
    mode: "onTouched",
    defaultValues: { email: "", code: "" },
  });

  const emailRegisterForm = useForm<z.infer<typeof emailRegisterSchema>>({
    resolver: zodResolver(emailRegisterSchema),
    mode: "onTouched",
    defaultValues: { email: "", code: "", name: "", password: "" },
  });

  const registerForm = useForm<z.infer<typeof registerSchema>>({
    resolver: zodResolver(registerSchema),
    mode: "onTouched",
    defaultValues: { username: "", name: "", password: "" },
  });

  const forgotForm = useForm<z.infer<typeof forgotSchema>>({
    resolver: zodResolver(forgotSchema),
    mode: "onTouched",
    defaultValues: { email: "", code: "", newPassword: "", confirmPassword: "" },
  });

  const profileForm = useForm<z.infer<typeof profileSchema>>({
    resolver: zodResolver(profileSchema),
    mode: "onTouched",
    defaultValues: { name: "", username: "" },
  });

  const { data: config, isLoading } = useQuery({
    queryKey: ["experience", "config", authRequestId],
    queryFn: () => experienceApi.getConfig(authRequestId),
  });

  useEffect(() => {
    if (!config) return;
    if (!config.passwordSignIn && config.emailCodeSignIn) {
      setSignInMethod("email-code");
    }
    if (!config.emailSignUp && config.usernameSignUp) {
      setRegisterMethod("username");
    }
  }, [config]);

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
  const canEmailRegister =
    Boolean(config?.allowPublicSignUp) && Boolean(config?.emailSignUp);
  const canAnyRegister = canUsernameRegister || canEmailRegister;
  const socialConnectors: SocialConnectorPublic[] =
    config?.socialConnectors ?? [];

  const handleFlowResult = (res: AuthFlowResult) => {
    if (res.nextStep === "collect_profile") {
      setMissingFields(res.missingFields ?? []);
      setFormError(null);
      profileForm.reset({ name: "", username: "" });
      setView("collect_profile");
      return;
    }
    if (res.nextStep === "mfa_verify") {
      const methods = res.availableMethods ?? ["totp"];
      setMfaMethods(methods);
      setMfaMethod(methods[0] || "totp");
      setTrustedDeviceEnabled(Boolean(res.trustedDeviceEnabled));
      setTrustedDeviceTtlDays(res.trustedDeviceTtlDays || 30);
      setTrustDevice(Boolean(res.trustedDeviceEnabled));
      setMfaCode("");
      setFormError(null);
      setView("mfa_verify");
      return;
    }
    if (res.nextStep === "mfa_enroll") {
      const methods = res.enrollableMethods ?? ["totp"];
      setMfaMethods(methods);
      setMfaMethod(methods[0] || "totp");
      setTrustedDeviceEnabled(Boolean(res.trustedDeviceEnabled));
      setTrustedDeviceTtlDays(res.trustedDeviceTtlDays || 30);
      setTrustDevice(Boolean(res.trustedDeviceEnabled));
      setMfaCode("");
      setTotpSetup(null);
      setFormError(null);
      setView("mfa_enroll");
      return;
    }
    if (res.backupCodes && res.backupCodes.length > 0 && res.redirectTo) {
      setBackupCodes(res.backupCodes);
      setPendingRedirect(res.redirectTo);
      setView("mfa_backup_codes");
      return;
    }
    if (res.redirectTo) {
      window.location.assign(res.redirectTo);
    }
  };

  useEffect(() => {
    if (view !== "mfa_enroll" || mfaMethod !== "totp" || totpSetup || !authRequestId) {
      return;
    }
    experienceApi
      .mfaSetupTOTP(authRequestId)
      .then((data) => setTotpSetup(data))
      .catch((err) => setFormError(getErrorMessage(err)));
  }, [view, mfaMethod, totpSetup, authRequestId]);

  const handleSendCode = async (
    email: string,
    purpose: "sign_in" | "register" | "forgot_password",
  ) => {
    setFormError(null);
    if (!authRequestId) {
      setFormError("缺少授权请求上下文，请从业务应用重新发起登录。");
      return;
    }
    const trimmed = email.trim();
    if (!trimmed || !trimmed.includes("@")) {
      setFormError("请输入有效的邮箱地址。");
      return;
    }
    setSendingCode(true);
    try {
      await experienceApi.sendVerificationCode({
        authRequestId,
        email: trimmed,
        purpose,
        captchaToken: captchaToken || undefined,
      });
      setCooldown(60);
      setCaptchaResetKey((k) => k + 1);
      toast.success("若邮箱符合条件，验证码已发送。");
    } catch (err) {
      setCaptchaResetKey((k) => k + 1);
      setFormError(getErrorMessage(err));
    } finally {
      setSendingCode(false);
    }
  };

  const runAction = async (fn: () => Promise<void>) => {
    setFormError(null);
    if (!authRequestId) {
      setFormError("缺少授权请求上下文，请从业务应用重新发起登录。");
      return;
    }
    setSubmitting(true);
    try {
      await fn();
    } catch (err) {
      setCaptchaResetKey((k) => k + 1);
      setFormError(getErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  const startSocial = (slug: string) => {
    if (!authRequestId) return;
    window.location.assign(
      `/api/experience/social/${encodeURIComponent(slug)}/start?authRequestId=${encodeURIComponent(authRequestId)}`,
    );
  };

  const hasCustomSiteName = Boolean(
    config?.siteName && config.siteName !== "Luix Passport",
  );
  const showLockup = !customLogo && !hasCustomSiteName;

  return (
    <div className="relative min-h-svh flex flex-col bg-background text-foreground overflow-hidden">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[radial-gradient(#cbd5e1_1px,transparent_1px)] dark:bg-[radial-gradient(rgba(255,255,255,0.06)_1px,transparent_1px)] [background-size:24px_24px] [mask-image:radial-gradient(ellipse_75%_65%_at_50%_46%,#000_25%,transparent_100%)]"
      />

      <main className="relative z-10 flex-1 flex items-center justify-center px-4 py-10">
        <div className="w-full max-w-md rounded-2xl bg-card/95 backdrop-blur-md border border-border/50 p-6 sm:p-8 shadow-sm space-y-6">
          {/* Brand header */}
          <div className="flex flex-col items-center text-center gap-3">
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
                  {view === "forgot"
                    ? "重置账号密码"
                    : view === "collect_profile"
                      ? "完善你的账户资料"
                      : view === "mfa_verify"
                        ? "完成二次安全验证"
                        : view === "mfa_enroll"
                          ? "绑定多因素认证方式"
                          : view === "mfa_backup_codes"
                            ? "保存你的备用恢复码"
                            : "统一身份认证中心"}
                </p>
              )}
            </div>
          </div>

          {isLoading ? (
            <div className="py-10 flex justify-center">
              <InlineLoading text="正在加载登录选项..." />
            </div>
          ) : (
            <div className="space-y-5">
              <AuthErrorBanner errorCode={urlError} messages={ERROR_MESSAGES} />

              {!authRequestId && (
                <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-3.5 py-2.5 text-xs text-amber-600 dark:text-amber-300 space-y-2">
                  <div className="flex items-start gap-2">
                    <ShieldKeyholeBoldDuotone
                      size={16}
                      className="shrink-0 mt-0.5"
                    />
                    <span>
                      当前未携带 OIDC 授权请求参数，请从已接入的应用发起登录。
                    </span>
                  </div>
                  {config?.unknownSessionRedirectUrl && (
                    <Button
                      asChild
                      variant="secondary"
                      size="sm"
                      className="w-full rounded-xl text-xs"
                    >
                      <a href={config.unknownSessionRedirectUrl}>返回应用门户</a>
                    </Button>
                  )}
                </div>
              )}

              {formError && (
                <div className="rounded-xl border border-rose-500/30 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-600 dark:text-rose-300">
                  {formError}
                </div>
              )}

              {view === "mfa_verify" && (
                <div className="space-y-4">
                  <div className="flex flex-wrap gap-2">
                    {mfaMethods.map((m) => (
                      <button
                        key={m}
                        type="button"
                        onClick={() => {
                          setMfaMethod(m);
                          setMfaCode("");
                          setFormError(null);
                        }}
                        className={cn(
                          "px-3 py-1.5 rounded-xl text-xs font-medium border transition-colors cursor-pointer",
                          mfaMethod === m
                            ? "border-foreground/70 bg-accent text-accent-foreground"
                            : "border-border/50 bg-muted/20 text-muted-foreground hover:text-foreground",
                        )}
                      >
                        {m === "totp"
                          ? "认证器"
                          : m === "webauthn"
                            ? "Passkey"
                            : m === "email"
                              ? "邮箱验证码"
                              : "备用恢复码"}
                      </button>
                    ))}
                  </div>

                  {mfaMethod === "webauthn" ? (
                    <LoadingButton
                      type="button"
                      loading={submitting}
                      className="w-full h-11 rounded-xl text-sm font-semibold"
                      onClick={() =>
                        runAction(async () => {
                          const opts =
                            await experienceApi.mfaStartWebAuthnVerify(
                              authRequestId,
                            );
                          const assertion = await runPasskeyAssertion(opts);
                          const res =
                            await experienceApi.mfaFinishWebAuthnVerify(
                              { authRequestId, trustDevice },
                              assertion,
                            );
                          handleFlowResult(res);
                        })
                      }
                    >
                      使用 Passkey 验证
                    </LoadingButton>
                  ) : (
                    <div className="space-y-3">
                      {mfaMethod === "email" && (
                        <Button
                          type="button"
                          variant="secondary"
                          disabled={sendingCode || cooldown > 0}
                          className="w-full rounded-xl text-xs"
                          onClick={async () => {
                            setFormError(null);
                            setSendingCode(true);
                            try {
                              await experienceApi.mfaSendEmailCode(
                                authRequestId,
                              );
                              setCooldown(60);
                              toast.success("验证码已发送至你的已验证邮箱。");
                            } catch (err) {
                              setFormError(getErrorMessage(err));
                            } finally {
                              setSendingCode(false);
                            }
                          }}
                        >
                          {cooldown > 0
                            ? `${cooldown}s 后可重发`
                            : "发送邮箱验证码"}
                        </Button>
                      )}
                      <Input
                        value={mfaCode}
                        onChange={(e) => setMfaCode(e.target.value)}
                        placeholder={
                          mfaMethod === "backup_code"
                            ? "XXXXX-XXXXX"
                            : "输入 6 位验证码"
                        }
                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm font-mono tracking-widest text-center"
                      />
                      <LoadingButton
                        type="button"
                        loading={submitting}
                        className="w-full h-11 rounded-xl text-sm font-semibold"
                        onClick={() =>
                          runAction(async () => {
                            const res = await experienceApi.mfaVerify({
                              authRequestId,
                              method: mfaMethod as
                                | "totp"
                                | "email"
                                | "backup_code",
                              code: mfaCode.trim(),
                              trustDevice,
                            });
                            handleFlowResult(res);
                          })
                        }
                      >
                        验证并继续
                      </LoadingButton>
                    </div>
                  )}

                  {trustedDeviceEnabled && (
                    <div className="flex items-center justify-between gap-3 pt-2 border-t border-border/40 text-xs">
                      <span className="text-muted-foreground">
                        信任此设备 {trustedDeviceTtlDays} 天
                      </span>
                      <Switch
                        checked={trustDevice}
                        onCheckedChange={setTrustDevice}
                      />
                    </div>
                  )}
                </div>
              )}

              {view === "mfa_enroll" && (
                <div className="space-y-4">
                  <div className="flex flex-wrap gap-2">
                    {mfaMethods.map((m) => (
                      <button
                        key={m}
                        type="button"
                        onClick={() => {
                          setMfaMethod(m);
                          setMfaCode("");
                          setFormError(null);
                        }}
                        className={cn(
                          "px-3 py-1.5 rounded-xl text-xs font-medium border transition-colors cursor-pointer",
                          mfaMethod === m
                            ? "border-foreground/70 bg-accent text-accent-foreground"
                            : "border-border/50 bg-muted/20 text-muted-foreground hover:text-foreground",
                        )}
                      >
                        {m === "totp" ? "认证器应用（TOTP）" : "Passkey 通行密钥"}
                      </button>
                    ))}
                  </div>

                  {mfaMethod === "totp" ? (
                    <div className="space-y-3">
                      {totpSetup ? (
                        <div className="flex flex-col items-center gap-3 rounded-xl bg-muted/30 p-4">
                          <img
                            src={totpSetup.qrCodeDataUrl}
                            alt="TOTP 二维码"
                            className="size-44 rounded-lg bg-white p-2"
                          />
                          <div className="w-full flex items-center justify-between gap-2 rounded-lg bg-background/80 px-3 py-1.5">
                            <code className="text-[11px] font-mono truncate">
                              {totpSetup.secret}
                            </code>
                            <CopyButton
                              value={totpSetup.secret}
                              label="复制密钥"
                            />
                          </div>
                        </div>
                      ) : (
                        <div className="py-6 flex justify-center">
                          <InlineLoading text="正在生成二维码..." />
                        </div>
                      )}
                      <Input
                        value={mfaCode}
                        onChange={(e) => setMfaCode(e.target.value)}
                        inputMode="numeric"
                        placeholder="输入认证器中的 6 位数字"
                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm font-mono tracking-widest text-center"
                      />
                      <LoadingButton
                        type="button"
                        loading={submitting}
                        disabled={!totpSetup}
                        className="w-full h-11 rounded-xl text-sm font-semibold"
                        onClick={() =>
                          runAction(async () => {
                            const res = await experienceApi.mfaConfirmTOTP({
                              authRequestId,
                              name: "Authenticator App",
                              code: mfaCode.trim(),
                              trustDevice,
                            });
                            handleFlowResult(res);
                          })
                        }
                      >
                        确认绑定并登录
                      </LoadingButton>
                    </div>
                  ) : (
                    <div className="space-y-3">
                      <Input
                        value={passkeyName}
                        onChange={(e) => setPasskeyName(e.target.value)}
                        placeholder="设备名称（如 MacBook Touch ID）"
                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                      />
                      <LoadingButton
                        type="button"
                        loading={submitting}
                        className="w-full h-11 rounded-xl text-sm font-semibold"
                        onClick={() =>
                          runAction(async () => {
                            const opts =
                              await experienceApi.mfaStartWebAuthnRegister(
                                authRequestId,
                              );
                            const cred = await runPasskeyRegistration(opts);
                            const res =
                              await experienceApi.mfaFinishWebAuthnRegister(
                                {
                                  authRequestId,
                                  name: passkeyName.trim() || "Passkey",
                                  trustDevice,
                                },
                                cred,
                              );
                            handleFlowResult(res);
                          })
                        }
                      >
                        创建并绑定 Passkey
                      </LoadingButton>
                    </div>
                  )}

                  {trustedDeviceEnabled && (
                    <div className="flex items-center justify-between gap-3 pt-2 border-t border-border/40 text-xs">
                      <span className="text-muted-foreground">
                        信任此设备 {trustedDeviceTtlDays} 天
                      </span>
                      <Switch
                        checked={trustDevice}
                        onCheckedChange={setTrustDevice}
                      />
                    </div>
                  )}
                </div>
              )}

              {view === "mfa_backup_codes" && (
                <div className="space-y-4">
                  <p className="text-xs text-muted-foreground">
                    请妥善保存以下一次性备用恢复码，每个恢复码仅可使用一次。
                  </p>
                  <div className="grid grid-cols-2 gap-2 rounded-xl bg-muted/30 p-3.5 font-mono text-xs text-center">
                    {backupCodes.map((c) => (
                      <code key={c} className="py-1">
                        {c}
                      </code>
                    ))}
                  </div>
                  <div className="flex items-center justify-between gap-2">
                    <CopyButton
                      value={backupCodes.join("\n")}
                      label="复制全部恢复码"
                    />
                    <Button
                      type="button"
                      className="flex-1 h-10 rounded-xl text-sm font-semibold"
                      onClick={() => window.location.assign(pendingRedirect)}
                    >
                      我已保存，继续登录
                    </Button>
                  </div>
                </div>
              )}

              {view === "collect_profile" && (
                <Form {...profileForm}>
                  <form
                    noValidate
                    onSubmit={profileForm.handleSubmit((values) =>
                      runAction(async () => {
                        for (const f of missingFields) {
                          if (f === "name" && !values.name.trim()) {
                            profileForm.setError("name", {
                              message: "请输入显示名称",
                            });
                            return;
                          }
                          if (f === "username" && !values.username.trim()) {
                            profileForm.setError("username", {
                              message: "请输入用户名",
                            });
                            return;
                          }
                        }
                        const res = await experienceApi.completeProfile({
                          authRequestId,
                          name: values.name.trim(),
                          username: values.username.trim(),
                        });
                        handleFlowResult(res);
                      }),
                    )}
                    className="space-y-4"
                  >
                    {missingFields.includes("name") && (
                      <FormField
                        control={profileForm.control}
                        name="name"
                        render={({ field, fieldState }) => (
                          <FormItem className="space-y-1.5">
                            <RequiredFormLabel
                              htmlFor="collect-name"
                              required
                              className="text-xs font-medium"
                            >
                              显示名称
                            </RequiredFormLabel>
                            <FormControl>
                              <Input
                                id="collect-name"
                                placeholder="怎么称呼你"
                                aria-invalid={fieldState.invalid}
                                className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                                {...field}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    )}
                    {missingFields.includes("username") && (
                      <FormField
                        control={profileForm.control}
                        name="username"
                        render={({ field, fieldState }) => (
                          <FormItem className="space-y-1.5">
                            <RequiredFormLabel
                              htmlFor="collect-username"
                              required
                              className="text-xs font-medium"
                            >
                              用户名
                            </RequiredFormLabel>
                            <FormControl>
                              <Input
                                id="collect-username"
                                placeholder="字母、数字或下划线"
                                aria-invalid={fieldState.invalid}
                                className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                                {...field}
                              />
                            </FormControl>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    )}
                    <LoadingButton
                      type="submit"
                      loading={submitting}
                      className="w-full h-11 rounded-xl text-sm font-semibold"
                    >
                      保存并继续登录
                    </LoadingButton>
                  </form>
                </Form>
              )}

              {view === "forgot" && (
                <Form {...forgotForm}>
                  <form
                    noValidate
                    onSubmit={forgotForm.handleSubmit((values) =>
                      runAction(async () => {
                        await experienceApi.resetForgotPassword({
                          authRequestId,
                          email: values.email.trim(),
                          code: values.code.trim(),
                          newPassword: values.newPassword,
                        });
                        toast.success("密码已重置，请使用新密码登录。");
                        forgotForm.reset();
                        setView("auth");
                        setMode("sign-in");
                        setSignInMethod("password");
                      }),
                    )}
                    className="space-y-4"
                  >
                    <FormField
                      control={forgotForm.control}
                      name="email"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="forgot-email"
                            required
                            className="text-xs font-medium"
                          >
                            邮箱地址
                          </RequiredFormLabel>
                          <div className="flex gap-2">
                            <FormControl>
                              <Input
                                id="forgot-email"
                                type="email"
                                placeholder="name@example.com"
                                aria-invalid={fieldState.invalid}
                                className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                                {...field}
                              />
                            </FormControl>
                            <Button
                              type="button"
                              variant="secondary"
                              disabled={
                                !authRequestId || sendingCode || cooldown > 0
                              }
                              onClick={() =>
                                handleSendCode(
                                  forgotForm.getValues("email"),
                                  "forgot_password",
                                )
                              }
                              className="h-10 shrink-0 rounded-xl text-xs px-3"
                            >
                              {cooldown > 0 ? `${cooldown}s` : "发送验证码"}
                            </Button>
                          </div>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={forgotForm.control}
                      name="code"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="forgot-code"
                            required
                            className="text-xs font-medium"
                          >
                            邮箱验证码
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="forgot-code"
                              inputMode="numeric"
                              placeholder="6 位数字验证码"
                              aria-invalid={fieldState.invalid}
                              className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm font-mono tracking-widest"
                              {...field}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={forgotForm.control}
                      name="newPassword"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="forgot-pw"
                            required
                            className="text-xs font-medium"
                          >
                            新密码
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="forgot-pw"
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
                    <FormField
                      control={forgotForm.control}
                      name="confirmPassword"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            htmlFor="forgot-pw-confirm"
                            required
                            className="text-xs font-medium"
                          >
                            确认新密码
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              id="forgot-pw-confirm"
                              type="password"
                              autoComplete="new-password"
                              placeholder="再次输入新密码"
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
                      确认重置密码
                    </LoadingButton>
                    <Button
                      type="button"
                      variant="ghost"
                      className="w-full rounded-xl text-xs"
                      onClick={() => {
                        setFormError(null);
                        setView("auth");
                      }}
                    >
                      返回登录
                    </Button>
                  </form>
                </Form>
              )}

              {view === "auth" && (
                <>
                  {/* Social sign-in */}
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

                  {socialConnectors.length > 0 &&
                    (config?.passwordSignIn !== false ||
                      config?.emailCodeSignIn) && (
                      <div className="relative flex items-center gap-3">
                        <span className="h-px flex-1 bg-border/60" />
                        <span className="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
                          或使用账号
                        </span>
                        <span className="h-px flex-1 bg-border/60" />
                      </div>
                    )}

                  {canAnyRegister && (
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
                      }}
                    />
                  )}

                  {mode === "sign-in" && (
                    <div className="space-y-4">
                      {config?.passwordSignIn !== false &&
                        config?.emailCodeSignIn && (
                          <div className="flex items-center justify-center gap-4 text-xs">
                            <button
                              type="button"
                              onClick={() => {
                                setSignInMethod("password");
                                setFormError(null);
                              }}
                              className={
                                signInMethod === "password"
                                  ? "font-semibold text-foreground"
                                  : "text-muted-foreground hover:text-foreground"
                              }
                            >
                              密码登录
                            </button>
                            <span className="h-3 w-px bg-border" />
                            <button
                              type="button"
                              onClick={() => {
                                setSignInMethod("email-code");
                                setFormError(null);
                              }}
                              className={
                                signInMethod === "email-code"
                                  ? "font-semibold text-foreground"
                                  : "text-muted-foreground hover:text-foreground"
                              }
                            >
                              邮箱验证码登录
                            </button>
                          </div>
                        )}

                      {signInMethod === "password" &&
                        config?.passwordSignIn !== false && (
                          <Form {...signInForm}>
                            <form
                              noValidate
                              onSubmit={signInForm.handleSubmit((values) =>
                                runAction(async () => {
                                  const res =
                                    await experienceApi.signInPassword({
                                      authRequestId,
                                      identifier: values.identifier.trim(),
                                      password: values.password,
                                      captchaToken: captchaToken || undefined,
                                    });
                                  handleFlowResult(res);
                                }),
                              )}
                              className="space-y-4"
                            >
                              <FormField
                                control={signInForm.control}
                                name="identifier"
                                render={({ field, fieldState }) => (
                                  <FormItem className="space-y-1.5">
                                    <RequiredFormLabel
                                      htmlFor="login-identifier"
                                      required
                                      className="text-xs font-medium"
                                    >
                                      用户名或邮箱
                                    </RequiredFormLabel>
                                    <FormControl>
                                      <Input
                                        id="login-identifier"
                                        autoComplete="username"
                                        placeholder="输入用户名或邮箱"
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
                                    <div className="flex items-center justify-between">
                                      <RequiredFormLabel
                                        htmlFor="login-password"
                                        required
                                        className="text-xs font-medium"
                                      >
                                        密码
                                      </RequiredFormLabel>
                                      {config?.forgotPasswordEnabled && (
                                        <button
                                          type="button"
                                          onClick={() => {
                                            setFormError(null);
                                            setView("forgot");
                                          }}
                                          className="text-[11px] text-muted-foreground hover:text-foreground"
                                        >
                                          忘记密码？
                                        </button>
                                      )}
                                    </div>
                                    <FormControl>
                                      <Input
                                        id="login-password"
                                        type="password"
                                        autoComplete="current-password"
                                        placeholder="输入密码"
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

                      {signInMethod === "email-code" &&
                        config?.emailCodeSignIn && (
                          <Form {...emailCodeForm}>
                            <form
                              noValidate
                              onSubmit={emailCodeForm.handleSubmit((values) =>
                                runAction(async () => {
                                  const res =
                                    await experienceApi.signInEmailCode({
                                      authRequestId,
                                      email: values.email.trim(),
                                      code: values.code.trim(),
                                    });
                                  handleFlowResult(res);
                                }),
                              )}
                              className="space-y-4"
                            >
                              <FormField
                                control={emailCodeForm.control}
                                name="email"
                                render={({ field, fieldState }) => (
                                  <FormItem className="space-y-1.5">
                                    <RequiredFormLabel
                                      htmlFor="otp-email"
                                      required
                                      className="text-xs font-medium"
                                    >
                                      邮箱地址
                                    </RequiredFormLabel>
                                    <div className="flex gap-2">
                                      <FormControl>
                                        <Input
                                          id="otp-email"
                                          type="email"
                                          autoComplete="email"
                                          placeholder="name@example.com"
                                          aria-invalid={fieldState.invalid}
                                          className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                                          {...field}
                                        />
                                      </FormControl>
                                      <Button
                                        type="button"
                                        variant="secondary"
                                        disabled={
                                          !authRequestId ||
                                          sendingCode ||
                                          cooldown > 0
                                        }
                                        onClick={() =>
                                          handleSendCode(
                                            emailCodeForm.getValues("email"),
                                            "sign_in",
                                          )
                                        }
                                        className="h-10 shrink-0 rounded-xl text-xs px-3"
                                      >
                                        {cooldown > 0
                                          ? `${cooldown}s`
                                          : "发送验证码"}
                                      </Button>
                                    </div>
                                    <FormMessage />
                                  </FormItem>
                                )}
                              />
                              <FormField
                                control={emailCodeForm.control}
                                name="code"
                                render={({ field, fieldState }) => (
                                  <FormItem className="space-y-1.5">
                                    <RequiredFormLabel
                                      htmlFor="otp-code"
                                      required
                                      className="text-xs font-medium"
                                    >
                                      验证码
                                    </RequiredFormLabel>
                                    <FormControl>
                                      <Input
                                        id="otp-code"
                                        inputMode="numeric"
                                        placeholder="6 位数字验证码"
                                        aria-invalid={fieldState.invalid}
                                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm font-mono tracking-widest"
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
                                验证并登录
                              </LoadingButton>
                            </form>
                          </Form>
                        )}
                    </div>
                  )}

                  {mode === "register" && canAnyRegister && (
                    <div className="space-y-4">
                      {canEmailRegister && canUsernameRegister && (
                        <div className="flex items-center justify-center gap-4 text-xs">
                          <button
                            type="button"
                            onClick={() => {
                              setRegisterMethod("email");
                              setFormError(null);
                            }}
                            className={
                              registerMethod === "email"
                                ? "font-semibold text-foreground"
                                : "text-muted-foreground hover:text-foreground"
                            }
                          >
                            邮箱注册
                          </button>
                          <span className="h-3 w-px bg-border" />
                          <button
                            type="button"
                            onClick={() => {
                              setRegisterMethod("username");
                              setFormError(null);
                            }}
                            className={
                              registerMethod === "username"
                                ? "font-semibold text-foreground"
                                : "text-muted-foreground hover:text-foreground"
                            }
                          >
                            用户名注册
                          </button>
                        </div>
                      )}

                      {registerMethod === "email" && canEmailRegister && (
                        <Form {...emailRegisterForm}>
                          <form
                            noValidate
                            onSubmit={emailRegisterForm.handleSubmit((values) =>
                              runAction(async () => {
                                const res = await experienceApi.registerEmail({
                                  authRequestId,
                                  email: values.email.trim(),
                                  code: values.code.trim(),
                                  name: values.name.trim(),
                                  password: values.password,
                                });
                                handleFlowResult(res);
                              }),
                            )}
                            className="space-y-4"
                          >
                            <FormField
                              control={emailRegisterForm.control}
                              name="email"
                              render={({ field, fieldState }) => (
                                <FormItem className="space-y-1.5">
                                  <RequiredFormLabel
                                    htmlFor="reg-email"
                                    required
                                    className="text-xs font-medium"
                                  >
                                    邮箱地址
                                  </RequiredFormLabel>
                                  <div className="flex gap-2">
                                    <FormControl>
                                      <Input
                                        id="reg-email"
                                        type="email"
                                        autoComplete="email"
                                        placeholder="name@example.com"
                                        aria-invalid={fieldState.invalid}
                                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                                        {...field}
                                      />
                                    </FormControl>
                                    <Button
                                      type="button"
                                      variant="secondary"
                                      disabled={
                                        !authRequestId ||
                                        sendingCode ||
                                        cooldown > 0
                                      }
                                      onClick={() =>
                                        handleSendCode(
                                          emailRegisterForm.getValues("email"),
                                          "register",
                                        )
                                      }
                                      className="h-10 shrink-0 rounded-xl text-xs px-3"
                                    >
                                      {cooldown > 0
                                        ? `${cooldown}s`
                                        : "发送验证码"}
                                    </Button>
                                  </div>
                                  <FormMessage />
                                </FormItem>
                              )}
                            />
                            <FormField
                              control={emailRegisterForm.control}
                              name="code"
                              render={({ field, fieldState }) => (
                                <FormItem className="space-y-1.5">
                                  <RequiredFormLabel
                                    htmlFor="reg-code"
                                    required
                                    className="text-xs font-medium"
                                  >
                                    邮箱验证码
                                  </RequiredFormLabel>
                                  <FormControl>
                                    <Input
                                      id="reg-code"
                                      inputMode="numeric"
                                      placeholder="6 位数字验证码"
                                      aria-invalid={fieldState.invalid}
                                      className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm font-mono tracking-widest"
                                      {...field}
                                    />
                                  </FormControl>
                                  <FormMessage />
                                </FormItem>
                              )}
                            />
                            <FormField
                              control={emailRegisterForm.control}
                              name="name"
                              render={({ field, fieldState }) => (
                                <FormItem className="space-y-1.5">
                                  <FormLabel
                                    htmlFor="reg-email-name"
                                    className="text-xs font-medium"
                                  >
                                    显示名称（可选）
                                  </FormLabel>
                                  <FormControl>
                                    <Input
                                      id="reg-email-name"
                                      placeholder="怎么称呼你"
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
                              control={emailRegisterForm.control}
                              name="password"
                              render={({ field, fieldState }) => (
                                <FormItem className="space-y-1.5">
                                  <FormLabel
                                    htmlFor="reg-email-pw"
                                    className="text-xs font-medium"
                                  >
                                    登录密码（可选）
                                  </FormLabel>
                                  <FormControl>
                                    <Input
                                      id="reg-email-pw"
                                      type="password"
                                      autoComplete="new-password"
                                      placeholder="至少 8 位，也可留空免密登录"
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
                              注册并登录
                            </LoadingButton>
                          </form>
                        </Form>
                      )}

                      {registerMethod === "username" && canUsernameRegister && (
                        <Form {...registerForm}>
                          <form
                            noValidate
                            onSubmit={registerForm.handleSubmit((values) =>
                              runAction(async () => {
                                const res =
                                  await experienceApi.registerUsername({
                                    authRequestId,
                                    username: values.username.trim(),
                                    name: values.name.trim(),
                                    password: values.password,
                                    captchaToken: captchaToken || undefined,
                                  });
                                handleFlowResult(res);
                              }),
                            )}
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
                                      placeholder="字母、数字或下划线"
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
                                      placeholder="怎么称呼你"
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
                    </div>
                  )}
                  {view === "auth" &&
                    config?.captchaEnabled &&
                    config.captchaProvider &&
                    config.captchaSiteKey && (
                      <CaptchaWidget
                        provider={config.captchaProvider}
                        siteKey={config.captchaSiteKey}
                        endpoint={config.captchaEndpoint}
                        resetKey={captchaResetKey}
                        onToken={handleCaptchaToken}
                      />
                    )}
                </>
              )}

              {(config?.termsOfUseUrl ||
                config?.privacyPolicyUrl ||
                config?.supportEmail ||
                config?.supportWebsiteUrl) && (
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
                  {config.supportWebsiteUrl && (
                    <a
                      href={config.supportWebsiteUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="hover:text-foreground transition-colors"
                    >
                      帮助中心
                    </a>
                  )}
                </div>
              )}
            </div>
          )}
        </div>
      </main>

      <footer className="relative z-10 pb-5 text-center text-[11px] text-muted-foreground/70">
        © 2026 {config?.siteName || "Luix Passport"}
      </footer>
    </div>
  );
}

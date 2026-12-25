import { useEffect, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm, type FieldErrors } from "react-hook-form";
import { z } from "zod";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  InlineLoading,
  Input,
  LoadingButton,
  PageHeader,
  RequiredFormLabel,
  Switch,
  Textarea,
  cn,
  getErrorMessage,
} from "@luixtech/ui";
import { ShieldCheckBoldDuotone, ShieldKeyholeBoldDuotone } from "solar-icon-set";
import { toast } from "sonner";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { joinLines, splitLines } from "@/lib/format";
import { intStringSchema, optionalHttpUrlSchema } from "@/lib/validation";
import { settingsApi, type SecurityPolicy } from "../api";

const MASK = "••••••••";

type SecurityTab = "password" | "captcha" | "blocklist" | "general";

const securityPolicySchema = z
  .object({
    minLength: intStringSchema(6, 64, "最小长度"),
    maxLength: intStringSchema(16, 256, "最大长度"),
    minCharTypes: intStringSchema(1, 4, "最少字符类别数"),
    rejectRepetition: z.boolean(),
    rejectSequential: z.boolean(),
    rejectUserInfo: z.boolean(),
    checkBreached: z.boolean(),
    bannedText: z.string(),
    captchaEnabled: z.boolean(),
    captchaProvider: z.enum(["", "turnstile", "cap"]),
    captchaSiteKey: z.string(),
    captchaSecretKey: z.string(),
    captchaEndpoint: optionalHttpUrlSchema,
    blockedEmailsText: z.string(),
    blockedDomainsText: z.string(),
    rejectDisposableEmail: z.boolean(),
    normalizeGmailAliases: z.boolean(),
    maxFailedAttempts: intStringSchema(1, 100, "单 IP 最大失败次数"),
    maxIdentifierFailures: intStringSchema(1, 500, "全局单账号失败上限"),
    lockoutDurationMinutes: intStringSchema(1, 1440, "锁定时长"),
    verificationCodeTtlMinutes: intStringSchema(1, 60, "验证码有效期"),
    verificationCodeMaxAttempts: intStringSchema(1, 20, "验证码最大重试次数"),
  })
  .superRefine((values, ctx) => {
    const minLen = Number(values.minLength.trim());
    const maxLen = Number(values.maxLength.trim());
    if (
      Number.isSafeInteger(minLen) &&
      Number.isSafeInteger(maxLen) &&
      maxLen < minLen
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["maxLength"],
        message: "最大长度不能小于最小长度",
      });
    }
    const maxIp = Number(values.maxFailedAttempts.trim());
    const maxGlobal = Number(values.maxIdentifierFailures.trim());
    if (
      Number.isSafeInteger(maxIp) &&
      Number.isSafeInteger(maxGlobal) &&
      maxGlobal < maxIp
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["maxIdentifierFailures"],
        message: "全局单账号失败上限不能小于单 IP 最大失败次数",
      });
    }
    if (values.captchaEnabled) {
      if (!values.captchaProvider) {
        ctx.addIssue({
          code: "custom",
          path: ["captchaProvider"],
          message: "请选择人机验证提供商",
        });
      }
      if (!values.captchaSiteKey.trim()) {
        ctx.addIssue({
          code: "custom",
          path: ["captchaSiteKey"],
          message: "请输入 Site Key",
        });
      }
      if (values.captchaProvider === "cap" && !values.captchaEndpoint.trim()) {
        ctx.addIssue({
          code: "custom",
          path: ["captchaEndpoint"],
          message: "请输入 Cap 实例地址",
        });
      }
    }
  });

type SecurityPolicyFormValues = z.infer<typeof securityPolicySchema>;

const EMPTY_SECURITY: SecurityPolicyFormValues = {
  minLength: "8",
  maxLength: "128",
  minCharTypes: "1",
  rejectRepetition: true,
  rejectSequential: true,
  rejectUserInfo: true,
  checkBreached: false,
  bannedText: "",
  captchaEnabled: false,
  captchaProvider: "turnstile",
  captchaSiteKey: "",
  captchaSecretKey: "",
  captchaEndpoint: "",
  blockedEmailsText: "",
  blockedDomainsText: "",
  rejectDisposableEmail: false,
  normalizeGmailAliases: false,
  maxFailedAttempts: "5",
  maxIdentifierFailures: "20",
  lockoutDurationMinutes: "15",
  verificationCodeTtlMinutes: "10",
  verificationCodeMaxAttempts: "5",
};

const FIELD_TAB_MAP: Partial<Record<keyof SecurityPolicyFormValues, SecurityTab>> = {
  minLength: "password",
  maxLength: "password",
  minCharTypes: "password",
  bannedText: "password",
  captchaEnabled: "captcha",
  captchaProvider: "captcha",
  captchaSiteKey: "captcha",
  captchaSecretKey: "captcha",
  captchaEndpoint: "captcha",
  blockedEmailsText: "blocklist",
  blockedDomainsText: "blocklist",
  maxFailedAttempts: "general",
  maxIdentifierFailures: "general",
  lockoutDurationMinutes: "general",
  verificationCodeTtlMinutes: "general",
  verificationCodeMaxAttempts: "general",
};

export function SecurityPage() {
  const qc = useQueryClient();
  const [tab, setTab] = useState<SecurityTab>("password");
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "security"],
    queryFn: settingsApi.getSecurity,
  });

  const form = useForm<SecurityPolicyFormValues>({
    resolver: zodResolver(securityPolicySchema),
    mode: "onTouched",
    defaultValues: EMPTY_SECURITY,
  });

  const captchaProvider = form.watch("captchaProvider");

  useEffect(() => {
    if (data) {
      form.reset({
        minLength: String(data.password?.minLength ?? 8),
        maxLength: String(data.password?.maxLength ?? 128),
        minCharTypes: String(data.password?.minCharTypes ?? 1),
        rejectRepetition: Boolean(data.password?.rejectRepetition ?? true),
        rejectSequential: Boolean(data.password?.rejectSequential ?? true),
        rejectUserInfo: Boolean(data.password?.rejectUserInfo ?? true),
        checkBreached: Boolean(data.password?.checkBreached ?? false),
        bannedText: joinLines(data.password?.bannedWords),
        captchaEnabled: Boolean(data.captcha?.enabled ?? false),
        captchaProvider: data.captcha?.provider || "turnstile",
        captchaSiteKey: data.captcha?.siteKey || "",
        captchaSecretKey: data.captcha?.secretKey || "",
        captchaEndpoint: data.captcha?.endpoint || "",
        blockedEmailsText: joinLines(data.blocklist?.blockedEmails),
        blockedDomainsText: joinLines(data.blocklist?.blockedDomains),
        rejectDisposableEmail: Boolean(
          data.blocklist?.rejectDisposableEmail ?? false,
        ),
        normalizeGmailAliases: Boolean(
          data.blocklist?.normalizeGmailAliases ?? false,
        ),
        maxFailedAttempts: String(data.maxFailedAttempts ?? 5),
        maxIdentifierFailures: String(data.maxIdentifierFailures ?? 20),
        lockoutDurationMinutes: String(data.lockoutDurationMinutes ?? 15),
        verificationCodeTtlMinutes: String(
          data.verificationCodeTtlMinutes ?? 10,
        ),
        verificationCodeMaxAttempts: String(
          data.verificationCodeMaxAttempts ?? 5,
        ),
      });
    }
  }, [data, form]);

  const saveMutation = useMutation({
    mutationFn: (payload: SecurityPolicy) => settingsApi.saveSecurity(payload),
    onSuccess: async () => {
      toast.success("安全策略已保存");
      await qc.invalidateQueries({ queryKey: ["settings", "security"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleSave = (values: SecurityPolicyFormValues) => {
    saveMutation.mutate({
      password: {
        minLength: Number(values.minLength.trim()),
        maxLength: Number(values.maxLength.trim()),
        minCharTypes: Number(values.minCharTypes.trim()),
        rejectRepetition: values.rejectRepetition,
        rejectSequential: values.rejectSequential,
        rejectUserInfo: values.rejectUserInfo,
        checkBreached: values.checkBreached,
        bannedWords: splitLines(values.bannedText),
      },
      blocklist: {
        blockedEmails: splitLines(values.blockedEmailsText),
        blockedDomains: splitLines(values.blockedDomainsText),
        rejectDisposableEmail: values.rejectDisposableEmail,
        normalizeGmailAliases: values.normalizeGmailAliases,
      },
      captcha: {
        enabled: values.captchaEnabled,
        provider: values.captchaProvider,
        siteKey: values.captchaSiteKey.trim(),
        secretKey: values.captchaSecretKey.trim(),
        endpoint: values.captchaEndpoint.trim(),
      },
      maxFailedAttempts: Number(values.maxFailedAttempts.trim()),
      maxIdentifierFailures: Number(values.maxIdentifierFailures.trim()),
      lockoutDurationMinutes: Number(values.lockoutDurationMinutes.trim()),
      verificationCodeTtlMinutes: Number(
        values.verificationCodeTtlMinutes.trim(),
      ),
      verificationCodeMaxAttempts: Number(
        values.verificationCodeMaxAttempts.trim(),
      ),
    });
  };

  const handleInvalid = (errors: FieldErrors<SecurityPolicyFormValues>) => {
    const firstKey = Object.keys(errors)[0] as keyof SecurityPolicyFormValues;
    const targetTab = FIELD_TAB_MAP[firstKey];
    if (targetTab) {
      setTab(targetTab);
    }
    toast.error("请检查表单中的校验错误");
  };

  if (isLoading || !data) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载安全策略..." />
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="安全"
        description="配置密码复杂度与泄露检测、人机验证（Turnstile / Cap）、邮箱阻止列表及防爆破锁定策略。"
        actions={
          <LoadingButton
            size="sm"
            loading={saveMutation.isPending}
            onClick={form.handleSubmit(handleSave, handleInvalid)}
            className="h-9 px-4 rounded-xl text-xs font-semibold"
          >
            保存策略
          </LoadingButton>
        }
      />

      <SegmentedTabs
        items={[
          { key: "password", label: "密码策略" },
          { key: "captcha", label: "验证码" },
          { key: "blocklist", label: "阻止列表" },
          { key: "general", label: "常规" },
        ]}
        value={tab}
        onChange={setTab}
      />

      <Form {...form}>
        <form
          noValidate
          onSubmit={form.handleSubmit(handleSave, handleInvalid)}
          className="space-y-6"
        >
          {tab === "password" && (
            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
              <div className="space-y-0.5">
                <h2 className="text-sm font-bold text-foreground">密码策略</h2>
                <p className="text-xs text-muted-foreground">
                  作用于所有新建用户、管理员账号及密码重置流程。
                </p>
              </div>

              <div className="grid gap-4 sm:grid-cols-3">
                <FormField
                  control={form.control}
                  name="minLength"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="pw-min-len"
                        required
                        className="text-xs font-medium"
                      >
                        最小长度
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="pw-min-len"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="maxLength"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="pw-max-len"
                        required
                        className="text-xs font-medium"
                      >
                        最大长度
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="pw-max-len"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="minCharTypes"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="pw-char-types"
                        required
                        className="text-xs font-medium"
                      >
                        最少字符类别数 (1–4)
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="pw-char-types"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <div className="divide-y divide-border/40">
                {(
                  [
                    {
                      key: "rejectRepetition",
                      title: "拒绝连续重复字符",
                      desc: "禁止出现如 aaaa、1111 等连续相同字符。",
                    },
                    {
                      key: "rejectSequential",
                      title: "拒绝连续递增/递减序列",
                      desc: "禁止出现如 1234、abcd 等弱序列。",
                    },
                    {
                      key: "rejectUserInfo",
                      title: "拒绝包含账号信息",
                      desc: "禁止密码包含用户名、邮箱前缀或手机号片段。",
                    },
                    {
                      key: "checkBreached",
                      title: "检测已知泄露密码（HIBP k-anonymity）",
                      desc: "仅发送 SHA-1 前 5 位哈希至 Have I Been Pwned，网络异常时自动放行。",
                    },
                  ] as const
                ).map((item) => (
                  <FormField
                    key={item.key}
                    control={form.control}
                    name={item.key}
                    render={({ field }) => (
                      <div className="flex items-center justify-between gap-4 py-3.5 first:pt-1 last:pb-0">
                        <div className="space-y-0.5">
                          <div className="text-sm font-medium text-foreground">
                            {item.title}
                          </div>
                          <p className="text-xs text-muted-foreground">
                            {item.desc}
                          </p>
                        </div>
                        <Switch
                          checked={field.value}
                          onCheckedChange={field.onChange}
                        />
                      </div>
                    )}
                  />
                ))}
              </div>

              <FormField
                control={form.control}
                name="bannedText"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel
                      htmlFor="pw-banned"
                      className="text-xs font-medium"
                    >
                      禁用弱词列表（每行一个）
                    </FormLabel>
                    <FormControl>
                      <Textarea
                        id="pw-banned"
                        rows={4}
                        placeholder="password&#10;12345678"
                        aria-invalid={fieldState.invalid}
                        className="rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          )}

          {tab === "captcha" && (
            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
              <div className="flex items-center justify-between gap-4">
                <div className="space-y-0.5">
                  <h2 className="text-sm font-bold text-foreground">
                    人机验证（CAPTCHA）
                  </h2>
                  <p className="text-xs text-muted-foreground">
                    在密码登录、用户名注册与发送邮箱验证码入口启用机器人防护。
                  </p>
                </div>
                <FormField
                  control={form.control}
                  name="captchaEnabled"
                  render={({ field }) => (
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  )}
                />
              </div>

              <FormField
                control={form.control}
                name="captchaProvider"
                render={({ field }) => (
                  <FormItem className="space-y-2">
                    <FormLabel className="text-xs font-medium">
                      验证提供商
                    </FormLabel>
                    <div className="grid sm:grid-cols-2 gap-3">
                      {[
                        {
                          value: "turnstile" as const,
                          title: "Cloudflare Turnstile",
                          desc: "无感智能验证，免拼图干扰。",
                          icon: <ShieldCheckBoldDuotone size={20} />,
                        },
                        {
                          value: "cap" as const,
                          title: "Cap（开源自托管 PoW）",
                          desc: "轻量工作量证明，适合内网与隐私优先场景。",
                          icon: <ShieldKeyholeBoldDuotone size={20} />,
                        },
                      ].map((opt) => {
                        const active = field.value === opt.value;
                        return (
                          <button
                            key={opt.value}
                            type="button"
                            onClick={() => field.onChange(opt.value)}
                            className={cn(
                              "flex items-start gap-3 rounded-xl border p-3.5 text-left transition-colors cursor-pointer",
                              active
                                ? "border-foreground/70 bg-accent text-accent-foreground"
                                : "border-border/50 bg-muted/20 text-foreground hover:bg-accent/50",
                            )}
                          >
                            <span className="size-9 rounded-lg bg-background/80 flex items-center justify-center shrink-0">
                              {opt.icon}
                            </span>
                            <span className="min-w-0">
                              <span className="block text-xs font-semibold">
                                {opt.title}
                              </span>
                              <span className="block text-[10px] text-muted-foreground mt-0.5">
                                {opt.desc}
                              </span>
                            </span>
                          </button>
                        );
                      })}
                    </div>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <div className="grid gap-4 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="captchaSiteKey"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        Site Key
                      </FormLabel>
                      <FormControl>
                        <Input
                          placeholder="0x4AAAA..."
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="captchaSecretKey"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        Secret Key（AES-256-GCM 加密存储）
                      </FormLabel>
                      <FormControl>
                        <Input
                          type="password"
                          placeholder={`留空或 ${MASK} 保留原密钥`}
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              {captchaProvider === "cap" && (
                <FormField
                  control={form.control}
                  name="captchaEndpoint"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        Cap 实例地址
                      </FormLabel>
                      <FormControl>
                        <Input
                          placeholder="https://cap.example.com"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              )}
            </div>
          )}

          {tab === "blocklist" && (
            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
              <div className="space-y-0.5">
                <h2 className="text-sm font-bold text-foreground">
                  阻止列表与邮箱规范化
                </h2>
                <p className="text-xs text-muted-foreground">
                  在自助注册流程拦截黑名单邮箱、域名与一次性临时邮箱。
                </p>
              </div>

              <div className="grid gap-4 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="blockedEmailsText"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        阻止邮箱（每行一个）
                      </FormLabel>
                      <FormControl>
                        <Textarea
                          rows={5}
                          placeholder="spammer@example.com"
                          aria-invalid={fieldState.invalid}
                          className="rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="blockedDomainsText"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        阻止域名（每行一个，含子域名）
                      </FormLabel>
                      <FormControl>
                        <Textarea
                          rows={5}
                          placeholder="bad-domain.example"
                          aria-invalid={fieldState.invalid}
                          className="rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <div className="divide-y divide-border/40">
                <FormField
                  control={form.control}
                  name="rejectDisposableEmail"
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 py-3.5 first:pt-1">
                      <div className="space-y-0.5">
                        <div className="text-sm font-medium text-foreground">
                          拦截一次性临时邮箱
                        </div>
                        <p className="text-xs text-muted-foreground">
                          自动拦截 mailinator、10minutemail、tempmail 等常见临时邮箱域名。
                        </p>
                      </div>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </div>
                  )}
                />
                <FormField
                  control={form.control}
                  name="normalizeGmailAliases"
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 py-3.5 last:pb-0">
                      <div className="space-y-0.5">
                        <div className="text-sm font-medium text-foreground">
                          Gmail 别名归一化
                        </div>
                        <p className="text-xs text-muted-foreground">
                          忽略 Gmail / Googlemail 用户名中的点号（.）与 +tag 后缀，防止重复注册与绕过黑名单。
                        </p>
                      </div>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </div>
                  )}
                />
              </div>
            </div>
          )}

          {tab === "general" && (
            <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
              <div className="space-y-0.5">
                <h2 className="text-sm font-bold text-foreground">
                  防爆破锁定与验证码策略
                </h2>
                <p className="text-xs text-muted-foreground">
                  同时按「标识 + IP」与「全局单标识」双层计数，并控制邮箱验证码有效期与重试次数。
                </p>
              </div>

              <div className="grid gap-4 sm:grid-cols-3">
                <FormField
                  control={form.control}
                  name="maxFailedAttempts"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="max-failed"
                        required
                        className="text-xs font-medium"
                      >
                        单 IP 最大失败次数
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="max-failed"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="maxIdentifierFailures"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="max-id-failed"
                        required
                        className="text-xs font-medium"
                      >
                        全局单账号失败上限
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="max-id-failed"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="lockoutDurationMinutes"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="lock-minutes"
                        required
                        className="text-xs font-medium"
                      >
                        锁定时长（分钟）
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="lock-minutes"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>

              <div className="grid gap-4 sm:grid-cols-2 pt-2 border-t border-border/40">
                <FormField
                  control={form.control}
                  name="verificationCodeTtlMinutes"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="otp-ttl"
                        required
                        className="text-xs font-medium"
                      >
                        验证码有效期（分钟）
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="otp-ttl"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="verificationCodeMaxAttempts"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="otp-max-attempts"
                        required
                        className="text-xs font-medium"
                      >
                        验证码最大重试次数
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="otp-max-attempts"
                          type="number"
                          inputMode="numeric"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </div>
          )}
        </form>
      </Form>
    </div>
  );
}

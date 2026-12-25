import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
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
  getErrorMessage,
} from "@luixtech/ui";
import { toast } from "sonner";
import {
  localeSchema,
  optionalEmailSchema,
  optionalHexColorSchema,
  optionalHttpUrlSchema,
  requiredTrimmed,
} from "@/lib/validation";
import { settingsApi, type SignInExperience } from "../api";

const signInExperienceSchema = z
  .object({
    siteName: requiredTrimmed("请输入站点名称", 100),
    logoUrl: optionalHttpUrlSchema,
    darkLogoUrl: optionalHttpUrlSchema,
    brandColorLight: optionalHexColorSchema,
    brandColorDark: optionalHexColorSchema,
    passwordSignIn: z.boolean(),
    emailCodeSignIn: z.boolean(),
    emailSignUp: z.boolean(),
    forgotPasswordEnabled: z.boolean(),
    allowPublicSignUp: z.boolean(),
    usernameSignUp: z.boolean(),
    autoLinkByVerifiedEmail: z.boolean(),
    collectProfileEnabled: z.boolean(),
    collectName: z.boolean(),
    collectUsername: z.boolean(),
    usernameMinLength: z.string(),
    usernameMaxLength: z.string(),
    unknownSessionRedirectUrl: optionalHttpUrlSchema,
    termsOfUseUrl: optionalHttpUrlSchema,
    privacyPolicyUrl: optionalHttpUrlSchema,
    supportEmail: optionalEmailSchema,
    supportWebsiteUrl: optionalHttpUrlSchema,
    defaultLocale: localeSchema,
  })
  .superRefine((values, ctx) => {
    const min = Number(values.usernameMinLength);
    const max = Number(values.usernameMaxLength);
    if (!Number.isInteger(min) || min < 1 || min > 64) {
      ctx.addIssue({
        code: "custom",
        path: ["usernameMinLength"],
        message: "请输入 1–64 之间的整数",
      });
    }
    if (!Number.isInteger(max) || max < 1 || max > 64) {
      ctx.addIssue({
        code: "custom",
        path: ["usernameMaxLength"],
        message: "请输入 1–64 之间的整数",
      });
    } else if (Number.isInteger(min) && max < min) {
      ctx.addIssue({
        code: "custom",
        path: ["usernameMaxLength"],
        message: "最大长度不能小于最小长度",
      });
    }
  });

type SignInExperienceFormValues = z.infer<typeof signInExperienceSchema>;

const EMPTY_EXPERIENCE: SignInExperienceFormValues = {
  siteName: "",
  logoUrl: "",
  darkLogoUrl: "",
  brandColorLight: "",
  brandColorDark: "",
  passwordSignIn: true,
  emailCodeSignIn: true,
  emailSignUp: true,
  forgotPasswordEnabled: true,
  allowPublicSignUp: false,
  usernameSignUp: false,
  autoLinkByVerifiedEmail: true,
  collectProfileEnabled: false,
  collectName: true,
  collectUsername: false,
  usernameMinLength: "3",
  usernameMaxLength: "32",
  unknownSessionRedirectUrl: "",
  termsOfUseUrl: "",
  privacyPolicyUrl: "",
  supportEmail: "",
  supportWebsiteUrl: "",
  defaultLocale: "zh-CN",
};

export function SignInExperiencePage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "sign-in-experience"],
    queryFn: settingsApi.getSignInExperience,
  });

  const form = useForm<SignInExperienceFormValues>({
    resolver: zodResolver(signInExperienceSchema),
    mode: "onTouched",
    defaultValues: EMPTY_EXPERIENCE,
  });

  useEffect(() => {
    if (data) {
      const fields = data.collectProfileFields || [];
      form.reset({
        siteName: data.siteName || "",
        logoUrl: data.logoUrl || "",
        darkLogoUrl: data.darkLogoUrl || "",
        brandColorLight: data.brandColorLight || "",
        brandColorDark: data.brandColorDark || "",
        passwordSignIn: data.passwordSignIn,
        emailCodeSignIn: data.emailCodeSignIn ?? true,
        emailSignUp: data.emailSignUp ?? true,
        forgotPasswordEnabled: data.forgotPasswordEnabled ?? true,
        allowPublicSignUp: data.allowPublicSignUp,
        usernameSignUp: data.usernameSignUp,
        autoLinkByVerifiedEmail: data.autoLinkByVerifiedEmail,
        collectProfileEnabled: data.collectProfileEnabled ?? false,
        collectName: fields.includes("name"),
        collectUsername: fields.includes("username"),
        usernameMinLength: String(data.usernameMinLength || 3),
        usernameMaxLength: String(data.usernameMaxLength || 32),
        unknownSessionRedirectUrl: data.unknownSessionRedirectUrl || "",
        termsOfUseUrl: data.termsOfUseUrl || "",
        privacyPolicyUrl: data.privacyPolicyUrl || "",
        supportEmail: data.supportEmail || "",
        supportWebsiteUrl: data.supportWebsiteUrl || "",
        defaultLocale: data.defaultLocale || "zh-CN",
      });
    }
  }, [data, form]);

  const saveMutation = useMutation({
    mutationFn: (payload: SignInExperience) =>
      settingsApi.saveSignInExperience(payload),
    onSuccess: async () => {
      toast.success("登录与账户体验配置已保存");
      await qc.invalidateQueries({
        queryKey: ["settings", "sign-in-experience"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleSave = (values: SignInExperienceFormValues) => {
    if (!data) return;
    const collectProfileFields: string[] = [];
    if (values.collectName) collectProfileFields.push("name");
    if (values.collectUsername) collectProfileFields.push("username");
    saveMutation.mutate({
      ...data,
      siteName: values.siteName.trim(),
      logoUrl: values.logoUrl.trim(),
      darkLogoUrl: values.darkLogoUrl.trim(),
      brandColorLight: values.brandColorLight.trim(),
      brandColorDark: values.brandColorDark.trim(),
      passwordSignIn: values.passwordSignIn,
      emailCodeSignIn: values.emailCodeSignIn,
      emailSignUp: values.emailSignUp,
      forgotPasswordEnabled: values.forgotPasswordEnabled,
      allowPublicSignUp: values.allowPublicSignUp,
      usernameSignUp: values.usernameSignUp,
      autoLinkByVerifiedEmail: values.autoLinkByVerifiedEmail,
      collectProfileEnabled: values.collectProfileEnabled,
      collectProfileFields,
      usernameMinLength: Number(values.usernameMinLength),
      usernameMaxLength: Number(values.usernameMaxLength),
      unknownSessionRedirectUrl: values.unknownSessionRedirectUrl.trim(),
      termsOfUseUrl: values.termsOfUseUrl.trim(),
      privacyPolicyUrl: values.privacyPolicyUrl.trim(),
      supportEmail: values.supportEmail.trim(),
      supportWebsiteUrl: values.supportWebsiteUrl.trim(),
      defaultLocale: values.defaultLocale.trim(),
    });
  };

  if (isLoading || !data) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载登录体验配置..." />
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="登录与账户"
        description="配置全局品牌外观、注册/登录方式及社交邮箱自动关联策略。"
        actions={
          <LoadingButton
            size="sm"
            loading={saveMutation.isPending}
            onClick={form.handleSubmit(handleSave)}
            className="h-9 px-4 rounded-xl text-xs font-semibold"
          >
            保存配置
          </LoadingButton>
        }
      />

      <Form {...form}>
        <form
          noValidate
          onSubmit={form.handleSubmit(handleSave)}
          className="space-y-6"
        >
          {/* Brand appearance */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <h2 className="text-sm font-bold">全局品牌外观</h2>
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="siteName"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5 sm:col-span-2">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      站点名称
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="logoUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      浅色模式 Logo URL
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="留空使用内置 Luix Passport 徽标"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="darkLogoUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      深色模式 Logo URL
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="留空回退浅色 Logo"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="brandColorLight"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      浅色品牌主色
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="#18181b"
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
                name="brandColorDark"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      深色品牌主色
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="#f4f4f5"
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
          </div>

          {/* Sign-in and registration policy */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <h2 className="text-sm font-bold">登录与注册策略</h2>
            <div className="divide-y divide-border/40">
              {(
                [
                  {
                    key: "passwordSignIn",
                    title: "允许用户名 / 邮箱 + 密码登录",
                    desc: "开启后登录页展示账密登录表单。",
                  },
                  {
                    key: "emailCodeSignIn",
                    title: "允许邮箱验证码无密码登录",
                    desc: "需先在「连接器」启用 SMTP 邮件连接器后生效。",
                  },
                  {
                    key: "forgotPasswordEnabled",
                    title: "允许忘记密码（邮箱验证码重置）",
                    desc: "需先启用 SMTP 邮件连接器。",
                  },
                  {
                    key: "allowPublicSignUp",
                    title: "开放自助注册",
                    desc: "关闭后仅允许管理员创建或已关联的用户登录。",
                  },
                  {
                    key: "emailSignUp",
                    title: "允许邮箱验证码自助注册",
                    desc: "注册完成即标记 email_verified=true（需启用 SMTP）。",
                  },
                  {
                    key: "usernameSignUp",
                    title: "允许用户名自助注册",
                    desc: "开启后允许仅凭用户名与密码直接注册。",
                  },
                  {
                    key: "autoLinkByVerifiedEmail",
                    title: "双验证邮箱自动关联社交账号",
                    desc: "仅当社交平台与本地账号 email_verified 均为 true 时自动绑定，防止账号接管。",
                  },
                  {
                    key: "collectProfileEnabled",
                    title: "登录后收集缺失资料",
                    desc: "若用户缺少指定资料字段，则在签发 SSO 会话前引导补全。",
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
                        <div className="text-sm font-medium">{item.title}</div>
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
          </div>

          {/* Profile collection & username policy */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <h2 className="text-sm font-bold">资料收集与用户名规则</h2>
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="collectName"
                render={({ field }) => (
                  <div className="flex items-center justify-between gap-3 rounded-xl bg-muted/20 border border-border/40 px-3.5 py-2.5">
                    <span className="text-xs font-medium">收集显示名称</span>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </div>
                )}
              />
              <FormField
                control={form.control}
                name="collectUsername"
                render={({ field }) => (
                  <div className="flex items-center justify-between gap-3 rounded-xl bg-muted/20 border border-border/40 px-3.5 py-2.5">
                    <span className="text-xs font-medium">收集用户名</span>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </div>
                )}
              />
              <FormField
                control={form.control}
                name="usernameMinLength"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      用户名最小长度
                    </FormLabel>
                    <FormControl>
                      <Input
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
                name="usernameMaxLength"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      用户名最大长度
                    </FormLabel>
                    <FormControl>
                      <Input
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
            <FormField
              control={form.control}
              name="unknownSessionRedirectUrl"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5">
                  <FormLabel className="text-xs font-medium">
                    未知会话引导跳转 URL
                  </FormLabel>
                  <FormControl>
                    <Input
                      placeholder="https://portal.example.com"
                      aria-invalid={fieldState.invalid}
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          {/* Legal and support */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <h2 className="text-sm font-bold">法律链接与语言</h2>
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="termsOfUseUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      服务条款 URL
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="https://..."
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="privacyPolicyUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      隐私政策 URL
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="https://..."
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="supportEmail"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      支持邮箱
                    </FormLabel>
                    <FormControl>
                      <Input
                        type="email"
                        placeholder="support@example.com"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="supportWebsiteUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      支持站点 URL
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="https://support.example.com"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="defaultLocale"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      默认语言
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        placeholder="zh-CN"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>
          </div>
        </form>
      </Form>
    </div>
  );
}

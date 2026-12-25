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

const signInExperienceSchema = z.object({
  siteName: requiredTrimmed("请输入站点名称", 100),
  logoUrl: optionalHttpUrlSchema,
  darkLogoUrl: optionalHttpUrlSchema,
  brandColorLight: optionalHexColorSchema,
  brandColorDark: optionalHexColorSchema,
  passwordSignIn: z.boolean(),
  allowPublicSignUp: z.boolean(),
  usernameSignUp: z.boolean(),
  autoLinkByVerifiedEmail: z.boolean(),
  termsOfUseUrl: optionalHttpUrlSchema,
  privacyPolicyUrl: optionalHttpUrlSchema,
  supportEmail: optionalEmailSchema,
  defaultLocale: localeSchema,
});

type SignInExperienceFormValues = z.infer<typeof signInExperienceSchema>;

const EMPTY_EXPERIENCE: SignInExperienceFormValues = {
  siteName: "",
  logoUrl: "",
  darkLogoUrl: "",
  brandColorLight: "",
  brandColorDark: "",
  passwordSignIn: true,
  allowPublicSignUp: false,
  usernameSignUp: false,
  autoLinkByVerifiedEmail: true,
  termsOfUseUrl: "",
  privacyPolicyUrl: "",
  supportEmail: "",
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
      form.reset({
        siteName: data.siteName || "",
        logoUrl: data.logoUrl || "",
        darkLogoUrl: data.darkLogoUrl || "",
        brandColorLight: data.brandColorLight || "",
        brandColorDark: data.brandColorDark || "",
        passwordSignIn: data.passwordSignIn,
        allowPublicSignUp: data.allowPublicSignUp,
        usernameSignUp: data.usernameSignUp,
        autoLinkByVerifiedEmail: data.autoLinkByVerifiedEmail,
        termsOfUseUrl: data.termsOfUseUrl || "",
        privacyPolicyUrl: data.privacyPolicyUrl || "",
        supportEmail: data.supportEmail || "",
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
    saveMutation.mutate({
      ...data,
      siteName: values.siteName.trim(),
      logoUrl: values.logoUrl.trim(),
      darkLogoUrl: values.darkLogoUrl.trim(),
      brandColorLight: values.brandColorLight.trim(),
      brandColorDark: values.brandColorDark.trim(),
      passwordSignIn: values.passwordSignIn,
      allowPublicSignUp: values.allowPublicSignUp,
      usernameSignUp: values.usernameSignUp,
      autoLinkByVerifiedEmail: values.autoLinkByVerifiedEmail,
      termsOfUseUrl: values.termsOfUseUrl.trim(),
      privacyPolicyUrl: values.privacyPolicyUrl.trim(),
      supportEmail: values.supportEmail.trim(),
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
                    key: "allowPublicSignUp",
                    title: "开放自助注册",
                    desc: "关闭后仅允许管理员创建或已关联的用户登录。",
                  },
                  {
                    key: "usernameSignUp",
                    title: "允许用户名自助注册",
                    desc: "Phase 1 尚未开启邮箱验证码，自助注册仅开放社交登录与「用户名 + 密码」。",
                  },
                  {
                    key: "autoLinkByVerifiedEmail",
                    title: "双验证邮箱自动关联社交账号",
                    desc: "仅当社交平台与本地账号 email_verified 均为 true 时自动绑定，防止账号接管。",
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

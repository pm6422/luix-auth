import { useEffect, useMemo, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm, type FieldErrors } from "react-hook-form";
import { useNavigate, useParams } from "react-router-dom";
import { z } from "zod";
import {
  ActionIconButton,
  BackButton,
  Button,
  ConfirmDialog,
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  InlineLoading,
  Input,
  Label,
  LoadingButton,
  PageHeader,
  RequiredFormLabel,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Switch,
  Textarea,
  getErrorMessage,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  EyeBoldDuotone,
  EyeClosedBoldDuotone,
  ShieldWarningBoldDuotone,
  TrashBin2BoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { CopyButton } from "@/components/copy-button";
import { SegmentedTabs, type SegmentedTabItem } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import {
  appTypeLabel,
  formatDateTime,
  joinLines,
  safeJsonParse,
  splitLines,
} from "@/lib/format";
import {
  intStringSchema,
  optionalHexColorSchema,
  optionalHttpUrlSchema,
  optionalTrimmedMax,
  requiredTrimmed,
  validateOriginLines,
  validateUriLines,
} from "@/lib/validation";
import { appsApi, rbacApi, usersApi } from "../api";

type DetailTab = "general" | "secrets" | "branding" | "access" | "m2m_roles";

interface BrandingConfig {
  siteName: string;
  logoUrl: string;
  darkLogoUrl: string;
  brandColorLight: string;
  brandColorDark: string;
}

const EMPTY_BRANDING: BrandingConfig = {
  siteName: "",
  logoUrl: "",
  darkLogoUrl: "",
  brandColorLight: "",
  brandColorDark: "",
};

function buildAppSettingsSchema(allowCustomScheme: boolean, isM2M: boolean) {
  return z
    .object({
      name: requiredTrimmed("请输入应用名称", 100),
      description: optionalTrimmedMax(500, "描述"),
      redirectsText: z.string(),
      postLogoutText: z.string(),
      corsText: z.string(),
      backchannelURI: isM2M ? z.string() : optionalHttpUrlSchema,
      idTokenTTL: intStringSchema(60, 86400, "ID Token 有效期"),
      refreshTTL: intStringSchema(60, 31536000, "Refresh Token 有效期"),
      rotateRefresh: z.boolean(),
      alwaysIssueRefresh: z.boolean(),
      brandingEnabled: z.boolean(),
      brandingSiteName: optionalTrimmedMax(100, "站点显示名称"),
      brandingLogoUrl: optionalHttpUrlSchema,
      brandingDarkLogoUrl: optionalHttpUrlSchema,
      brandingColorLight: optionalHexColorSchema,
      brandingColorDark: optionalHexColorSchema,
      accessControlEnabled: z.boolean(),
    })
    .superRefine((values, ctx) => {
      if (isM2M) return;
      const redirectErr = validateUriLines(
        values.redirectsText,
        allowCustomScheme,
      );
      if (redirectErr) {
        ctx.addIssue({
          code: "custom",
          path: ["redirectsText"],
          message: redirectErr,
        });
      }
      const logoutErr = validateUriLines(
        values.postLogoutText,
        allowCustomScheme,
      );
      if (logoutErr) {
        ctx.addIssue({
          code: "custom",
          path: ["postLogoutText"],
          message: logoutErr,
        });
      }
      const corsErr = validateOriginLines(values.corsText);
      if (corsErr) {
        ctx.addIssue({
          code: "custom",
          path: ["corsText"],
          message: corsErr,
        });
      }
    });
}

type AppSettingsFormValues = z.infer<ReturnType<typeof buildAppSettingsSchema>>;

const GENERAL_FIELDS: ReadonlyArray<keyof AppSettingsFormValues> = [
  "name",
  "description",
  "redirectsText",
  "postLogoutText",
  "corsText",
  "backchannelURI",
  "idTokenTTL",
  "refreshTTL",
];

const BRANDING_FIELDS: ReadonlyArray<keyof AppSettingsFormValues> = [
  "brandingSiteName",
  "brandingLogoUrl",
  "brandingDarkLogoUrl",
  "brandingColorLight",
  "brandingColorDark",
];

const EMPTY_FORM_VALUES: AppSettingsFormValues = {
  name: "",
  description: "",
  redirectsText: "",
  postLogoutText: "",
  corsText: "",
  backchannelURI: "",
  idTokenTTL: "3600",
  refreshTTL: "1209600",
  rotateRefresh: true,
  alwaysIssueRefresh: false,
  brandingEnabled: false,
  brandingSiteName: "",
  brandingLogoUrl: "",
  brandingDarkLogoUrl: "",
  brandingColorLight: "",
  brandingColorDark: "",
  accessControlEnabled: false,
};

const secretNameSchema = z.object({
  name: optionalTrimmedMax(64, "密钥名称"),
});

type SecretNameFormValues = z.infer<typeof secretNameSchema>;

export function ApplicationDetailPage() {
  const { id = "" } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [tab, setTab] = useState<DetailTab>("general");
  const [revealedSecrets, setRevealedSecrets] = useState<Record<string, boolean>>(
    {},
  );
  const [ruleType, setRuleType] = useState<"user" | "user_role">("user_role");
  const [ruleTargetId, setRuleTargetId] = useState("");
  const [selectedM2MRoleId, setSelectedM2MRoleId] = useState("");
  const [deleteOpen, setDeleteOpen] = useState(false);

  const { data: app, isLoading } = useQuery({
    queryKey: ["applications", id],
    queryFn: () => appsApi.get(id),
    enabled: Boolean(id),
  });

  const isConfidential =
    app?.type === "traditional_web" || app?.type === "m2m";
  const isM2M = app?.type === "m2m";
  const allowCustomScheme = app?.type === "native";

  const settingsSchema = useMemo(
    () => buildAppSettingsSchema(allowCustomScheme, isM2M),
    [allowCustomScheme, isM2M],
  );

  const form = useForm<AppSettingsFormValues>({
    resolver: zodResolver(settingsSchema),
    mode: "onTouched",
    defaultValues: EMPTY_FORM_VALUES,
  });

  const secretForm = useForm<SecretNameFormValues>({
    resolver: zodResolver(secretNameSchema),
    mode: "onTouched",
    defaultValues: { name: "" },
  });

  const brandingEnabled = form.watch("brandingEnabled");
  const accessControlEnabled = form.watch("accessControlEnabled");

  const { data: secrets = [] } = useQuery({
    queryKey: ["applications", id, "secrets"],
    queryFn: () => appsApi.listSecrets(id),
    enabled: Boolean(id && isConfidential),
  });

  const { data: rules = [] } = useQuery({
    queryKey: ["applications", id, "access-rules"],
    queryFn: () => appsApi.listAccessRules(id),
    enabled: Boolean(id),
  });

  const { data: appRoles = [] } = useQuery({
    queryKey: ["applications", id, "roles"],
    queryFn: () => appsApi.listRoles(id),
    enabled: Boolean(id && isM2M),
  });

  const { data: userRoles = [] } = useQuery({
    queryKey: ["roles", "user"],
    queryFn: () => rbacApi.listRoles("user"),
    enabled: tab === "access",
  });

  const { data: m2mRoles = [] } = useQuery({
    queryKey: ["roles", "m2m"],
    queryFn: () => rbacApi.listRoles("m2m"),
    enabled: tab === "m2m_roles",
  });

  const { data: usersData } = useQuery({
    queryKey: ["users", "", 100, 0],
    queryFn: () => usersApi.list("", 100, 0),
    enabled: tab === "access",
  });

  useEffect(() => {
    if (!app) return;
    const parsedBranding: BrandingConfig = {
      ...EMPTY_BRANDING,
      ...safeJsonParse<Partial<BrandingConfig>>(app.brandingConfig, {}),
    };
    form.reset({
      name: app.name,
      description: app.description,
      redirectsText: joinLines(app.redirectUris),
      postLogoutText: joinLines(app.postLogoutRedirectUris),
      corsText: joinLines(app.corsAllowedOrigins),
      backchannelURI: app.backchannelLogoutUri || "",
      idTokenTTL: String(app.idTokenTtlSec),
      refreshTTL: String(app.refreshTokenTtlSec),
      rotateRefresh: app.rotateRefreshToken,
      alwaysIssueRefresh: app.alwaysIssueRefreshToken,
      brandingEnabled: app.brandingEnabled,
      brandingSiteName: parsedBranding.siteName,
      brandingLogoUrl: parsedBranding.logoUrl,
      brandingDarkLogoUrl: parsedBranding.darkLogoUrl,
      brandingColorLight: parsedBranding.brandColorLight,
      brandingColorDark: parsedBranding.brandColorDark,
      accessControlEnabled: app.accessControlEnabled,
    });
  }, [app, form]);

  const saveMutation = useMutation({
    mutationFn: (values: AppSettingsFormValues) =>
      appsApi.update(id, {
        name: values.name.trim(),
        description: values.description.trim(),
        redirectUris: splitLines(values.redirectsText),
        postLogoutRedirectUris: splitLines(values.postLogoutText),
        corsAllowedOrigins: splitLines(values.corsText),
        idTokenTtlSec: Number(values.idTokenTTL.trim()),
        refreshTokenTtlSec: Number(values.refreshTTL.trim()),
        rotateRefreshToken: values.rotateRefresh,
        alwaysIssueRefreshToken: values.alwaysIssueRefresh,
        backchannelLogoutUri: values.backchannelURI.trim() || null,
        backchannelLogoutSessionRequired: false,
        brandingEnabled: values.brandingEnabled,
        brandingConfig: {
          siteName: values.brandingSiteName.trim(),
          logoUrl: values.brandingLogoUrl.trim(),
          darkLogoUrl: values.brandingDarkLogoUrl.trim(),
          brandColorLight: values.brandingColorLight.trim(),
          brandColorDark: values.brandingColorDark.trim(),
        },
        accessControlEnabled: values.accessControlEnabled,
      }),
    onSuccess: async () => {
      toast.success("应用设置已保存");
      await qc.invalidateQueries({ queryKey: ["applications"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleInvalidSave = (errors: FieldErrors<AppSettingsFormValues>) => {
    const hasGeneralError = GENERAL_FIELDS.some((key) => Boolean(errors[key]));
    const hasBrandingError = BRANDING_FIELDS.some((key) => Boolean(errors[key]));
    if (hasGeneralError && tab !== "general") {
      setTab("general");
    } else if (!isM2M && hasBrandingError && tab !== "branding") {
      setTab("branding");
    }
    toast.error("请先修正表单中的错误项");
  };

  const createSecretMutation = useMutation({
    mutationFn: (values: SecretNameFormValues) =>
      appsApi.createSecret(id, values.name.trim() || "Rotated Secret"),
    onSuccess: async (sec) => {
      secretForm.reset({ name: "" });
      setRevealedSecrets((prev) => ({ ...prev, [sec.id]: true }));
      toast.success("新密钥已生成");
      await qc.invalidateQueries({ queryKey: ["applications", id, "secrets"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteSecretMutation = useMutation({
    mutationFn: (secretId: string) => appsApi.deleteSecret(id, secretId),
    onSuccess: async () => {
      toast.success("密钥已删除");
      await qc.invalidateQueries({ queryKey: ["applications", id, "secrets"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const addRuleMutation = useMutation({
    mutationFn: () => appsApi.addAccessRule(id, ruleType, ruleTargetId),
    onSuccess: async () => {
      setRuleTargetId("");
      toast.success("访问规则已添加");
      await qc.invalidateQueries({
        queryKey: ["applications", id, "access-rules"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteRuleMutation = useMutation({
    mutationFn: (ruleId: string) => appsApi.deleteAccessRule(id, ruleId),
    onSuccess: async () => {
      toast.success("访问规则已删除");
      await qc.invalidateQueries({
        queryKey: ["applications", id, "access-rules"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const addAppRoleMutation = useMutation({
    mutationFn: () => appsApi.addRole(id, selectedM2MRoleId),
    onSuccess: async () => {
      setSelectedM2MRoleId("");
      toast.success("M2M 角色已分配");
      await qc.invalidateQueries({ queryKey: ["applications", id, "roles"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const removeAppRoleMutation = useMutation({
    mutationFn: (roleId: string) => appsApi.removeRole(id, roleId),
    onSuccess: async () => {
      toast.success("M2M 角色已移除");
      await qc.invalidateQueries({ queryKey: ["applications", id, "roles"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteAppMutation = useMutation({
    mutationFn: () => appsApi.remove(id),
    onSuccess: async () => {
      toast.success("应用已删除");
      await qc.invalidateQueries({ queryKey: ["applications"] });
      navigate("/applications");
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  if (isLoading || !app) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载应用详情..." />
      </div>
    );
  }

  const tabs: SegmentedTabItem<DetailTab>[] = [
    { key: "general", label: "基础与端点" },
    ...(isConfidential
      ? [{ key: "secrets" as const, label: "密钥", badge: secrets.length }]
      : []),
    ...(!isM2M
      ? [
          { key: "branding" as const, label: "应用品牌" },
          {
            key: "access" as const,
            label: "访问控制",
            badge: rules.length,
          },
        ]
      : []),
    ...(isM2M
      ? [
          {
            key: "m2m_roles" as const,
            label: "M2M 角色",
            badge: appRoles.length,
          },
        ]
      : []),
  ];

  const resolveRuleLabel = (rule: { ruleType: string; targetId: string }) => {
    if (rule.ruleType === "user_role") {
      return userRoles.find((r) => r.id === rule.targetId)?.name || rule.targetId;
    }
    if (rule.ruleType === "user") {
      const u = usersData?.items.find((x) => x.id === rule.targetId);
      return u ? `${u.name || u.username || u.email} (${u.id})` : rule.targetId;
    }
    return rule.targetId;
  };

  return (
    <div className="space-y-6 pb-8">
      <div className="space-y-3">
        <BackButton
          onClick={() => navigate("/applications")}
          label="返回应用列表"
        />
        <PageHeader
          title={app.name}
          description={`${appTypeLabel(app.type)} · App ID: ${app.id}`}
          actions={
            <div className="flex items-center gap-2">
              <CopyButton value={app.id} label="复制 App ID" />
              <Button
                variant="destructive"
                size="sm"
                className="rounded-xl"
                onClick={() => setDeleteOpen(true)}
              >
                删除
              </Button>
              <LoadingButton
                size="sm"
                loading={saveMutation.isPending}
                onClick={form.handleSubmit(
                  (values) => saveMutation.mutate(values),
                  handleInvalidSave,
                )}
                className="h-9 px-4 rounded-xl text-xs font-semibold"
              >
                保存更改
              </LoadingButton>
            </div>
          }
        />
      </div>

      <SegmentedTabs items={tabs} value={tab} onChange={setTab} />

      <Form {...form}>
        {tab === "general" && (
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="name"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="det-name"
                      required
                      className="text-xs font-medium"
                    >
                      应用名称
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="det-name"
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
                name="description"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel
                      htmlFor="det-desc"
                      className="text-xs font-medium"
                    >
                      描述
                    </FormLabel>
                    <FormControl>
                      <Input
                        id="det-desc"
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

            {!isM2M && (
              <>
                <FormField
                  control={form.control}
                  name="redirectsText"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel
                        htmlFor="det-redirects"
                        className="text-xs font-medium"
                      >
                        Redirect URIs（每行一个，精确匹配）
                      </FormLabel>
                      <FormControl>
                        <Textarea
                          id="det-redirects"
                          rows={3}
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
                  name="postLogoutText"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel
                        htmlFor="det-logout"
                        className="text-xs font-medium"
                      >
                        Post Sign-out Redirect URIs（每行一个）
                      </FormLabel>
                      <FormControl>
                        <Textarea
                          id="det-logout"
                          rows={2}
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
                  name="corsText"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel
                        htmlFor="det-cors"
                        className="text-xs font-medium"
                      >
                        CORS Allowed Origins（每行一个，SPA 跨域调用必填）
                      </FormLabel>
                      <FormControl>
                        <Textarea
                          id="det-cors"
                          rows={2}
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
                  name="backchannelURI"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel
                        htmlFor="det-bcl"
                        className="text-xs font-medium"
                      >
                        Backchannel Logout URI（可选）
                      </FormLabel>
                      <FormControl>
                        <Input
                          id="det-bcl"
                          placeholder="https://app.example.com/logout/backchannel"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </>
            )}

            <div className="grid gap-4 sm:grid-cols-2 pt-2 border-t border-border/40">
              <FormField
                control={form.control}
                name="idTokenTTL"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="det-id-ttl"
                      required
                      className="text-xs font-medium"
                    >
                      ID Token 有效期（秒）
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="det-id-ttl"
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
                name="refreshTTL"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="det-rt-ttl"
                      required
                      className="text-xs font-medium"
                    >
                      Refresh Token 有效期（秒）
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="det-rt-ttl"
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

            {!isM2M && (
              <div className="divide-y divide-border/40">
                <FormField
                  control={form.control}
                  name="rotateRefresh"
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 py-3">
                      <div>
                        <div className="text-sm font-medium">
                          Refresh Token 轮换
                        </div>
                        <p className="text-xs text-muted-foreground">
                          机密客户端在超过 70% 生命周期时自动签发新 Refresh
                          Token。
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
                  name="alwaysIssueRefresh"
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 py-3 pb-0">
                      <div>
                        <div className="text-sm font-medium">
                          始终签发 Refresh Token
                        </div>
                        <p className="text-xs text-muted-foreground">
                          即使客户端未传 offline_access 也尝试签发刷新令牌。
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
            )}
          </div>
        )}

        {tab === "branding" && !isM2M && (
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
            <FormField
              control={form.control}
              name="brandingEnabled"
              render={({ field }) => (
                <div className="flex items-center justify-between gap-4">
                  <div className="space-y-0.5">
                    <h2 className="text-sm font-bold">启用应用级独立品牌</h2>
                    <p className="text-xs text-muted-foreground">
                      开启后，访问该应用登录页时将覆盖全局 Logo、名称与品牌色（例如
                      skytrading）。
                    </p>
                  </div>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </div>
              )}
            />

            <div
              className={`grid gap-4 sm:grid-cols-2 transition-opacity ${
                brandingEnabled ? "" : "opacity-50"
              }`}
            >
              <FormField
                control={form.control}
                name="brandingSiteName"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5 sm:col-span-2">
                    <FormLabel className="text-xs font-medium">
                      站点显示名称
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="例如：Sky Trading"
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
                name="brandingLogoUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      浅色模式 Logo URL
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
                name="brandingDarkLogoUrl"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      深色模式 Logo URL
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
                name="brandingColorLight"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      浅色品牌色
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
                name="brandingColorDark"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      深色品牌色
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
        )}

        {tab === "access" && !isM2M && (
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
            <FormField
              control={form.control}
              name="accessControlEnabled"
              render={({ field }) => (
                <div className="flex items-center justify-between gap-4">
                  <div className="space-y-0.5">
                    <h2 className="text-sm font-bold">启用应用级访问控制</h2>
                    <p className="text-xs text-muted-foreground">
                      默认遵循 fail-closed
                      原则：开启后若规则列表为空，将拒绝所有用户登录该应用。
                    </p>
                  </div>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </div>
              )}
            />

            {accessControlEnabled && rules.length === 0 && (
              <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 px-3.5 py-2.5 text-xs text-amber-600 dark:text-amber-300 flex items-center gap-2">
                <ShieldWarningBoldDuotone size={16} className="shrink-0" />
                <span>
                  当前未添加任何允许规则，所有用户暂时都无法登录此应用。
                </span>
              </div>
            )}

            <div className="grid gap-3 sm:grid-cols-[160px_1fr_auto] items-end pt-2 border-t border-border/40">
              <div className="space-y-1.5">
                <Label className="text-xs font-medium">规则类型</Label>
                <Select
                  value={ruleType}
                  onValueChange={(v) => {
                    setRuleType(v as "user" | "user_role");
                    setRuleTargetId("");
                  }}
                >
                  <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="user_role">用户角色</SelectItem>
                    <SelectItem value="user">指定用户</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1.5">
                <Label className="text-xs font-medium">目标对象</Label>
                <Select value={ruleTargetId} onValueChange={setRuleTargetId}>
                  <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                    <SelectValue
                      placeholder={
                        ruleType === "user_role" ? "选择角色" : "选择用户"
                      }
                    />
                  </SelectTrigger>
                  <SelectContent>
                    {ruleType === "user_role"
                      ? userRoles.map((r) => (
                          <SelectItem key={r.id} value={r.id}>
                            {r.name}
                          </SelectItem>
                        ))
                      : (usersData?.items ?? []).map((u) => (
                          <SelectItem key={u.id} value={u.id}>
                            {u.name || u.username || u.email || u.id}
                          </SelectItem>
                        ))}
                  </SelectContent>
                </Select>
              </div>

              <LoadingButton
                size="sm"
                loading={addRuleMutation.isPending}
                disabled={!ruleTargetId}
                onClick={() => addRuleMutation.mutate()}
                className="h-9 px-4 rounded-xl text-xs font-semibold gap-1.5"
              >
                <AddCircleLinear size={15} />
                <span>添加规则</span>
              </LoadingButton>
            </div>

            <div className="divide-y divide-border/40">
              {rules.map((rule) => (
                <div
                  key={rule.id}
                  className="py-3 flex items-center justify-between gap-3"
                >
                  <div className="flex items-center gap-2.5 min-w-0">
                    <StatusBadge
                      tone={rule.ruleType === "user_role" ? "blue" : "neutral"}
                    >
                      {rule.ruleType === "user_role" ? "角色" : "用户"}
                    </StatusBadge>
                    <span className="text-xs font-medium truncate">
                      {resolveRuleLabel(rule)}
                    </span>
                  </div>
                  <ActionIconButton
                    label="移除"
                    onClick={() => deleteRuleMutation.mutate(rule.id)}
                  >
                    <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
                  </ActionIconButton>
                </div>
              ))}
              {rules.length === 0 && (
                <p className="py-6 text-center text-xs text-muted-foreground">
                  暂无允许规则。
                </p>
              )}
            </div>
          </div>
        )}
      </Form>

      {tab === "secrets" && isConfidential && (
        <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
          <Form {...secretForm}>
            <form
              noValidate
              onSubmit={secretForm.handleSubmit((values) =>
                createSecretMutation.mutate(values),
              )}
              className="flex flex-col sm:flex-row sm:items-start gap-3"
            >
              <FormField
                control={secretForm.control}
                name="name"
                render={({ field, fieldState }) => (
                  <FormItem className="flex-1 space-y-1.5">
                    <FormLabel
                      htmlFor="sec-name"
                      className="text-xs font-medium"
                    >
                      新增应用密钥（支持多密钥平滑轮换）
                    </FormLabel>
                    <FormControl>
                      <Input
                        id="sec-name"
                        placeholder="例如：Production 2027"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <LoadingButton
                type="submit"
                size="sm"
                loading={createSecretMutation.isPending}
                className="h-9 px-4 rounded-xl text-xs font-semibold gap-1.5 sm:mt-6"
              >
                <AddCircleLinear size={15} />
                <span>生成新密钥</span>
              </LoadingButton>
            </form>
          </Form>

          <div className="divide-y divide-border/40">
            {secrets.map((sec) => {
              const revealed = Boolean(revealedSecrets[sec.id]);
              return (
                <div
                  key={sec.id}
                  className="py-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                >
                  <div className="min-w-0 space-y-1">
                    <div className="flex items-center gap-2">
                      <span className="text-sm font-semibold">{sec.name}</span>
                      <span className="text-[11px] text-muted-foreground tabular-nums">
                        {formatDateTime(sec.createdAt)}
                      </span>
                    </div>
                    <code className="block text-xs font-mono text-muted-foreground break-all">
                      {revealed ? sec.value : "••••••••••••••••••••••••••••••••"}
                    </code>
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <ActionIconButton
                      label={revealed ? "隐藏" : "显示"}
                      onClick={() =>
                        setRevealedSecrets((prev) => ({
                          ...prev,
                          [sec.id]: !revealed,
                        }))
                      }
                    >
                      {revealed ? (
                        <EyeClosedBoldDuotone size={16} />
                      ) : (
                        <EyeBoldDuotone size={16} />
                      )}
                    </ActionIconButton>
                    <CopyButton value={sec.value} label="复制密钥" />
                    <ActionIconButton
                      label="删除"
                      onClick={() => deleteSecretMutation.mutate(sec.id)}
                    >
                      <TrashBin2BoldDuotone
                        size={16}
                        className="text-rose-500!"
                      />
                    </ActionIconButton>
                  </div>
                </div>
              );
            })}
            {secrets.length === 0 && (
              <p className="py-8 text-center text-xs text-muted-foreground">
                暂无密钥，点击上方「生成新密钥」。
              </p>
            )}
          </div>
        </div>
      )}

      {tab === "m2m_roles" && isM2M && (
        <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
          <div className="flex flex-col sm:flex-row sm:items-end gap-3">
            <div className="flex-1 space-y-1.5">
              <Label className="text-xs font-medium">分配 M2M 角色</Label>
              <Select
                value={selectedM2MRoleId}
                onValueChange={setSelectedM2MRoleId}
              >
                <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                  <SelectValue placeholder="选择 M2M 角色" />
                </SelectTrigger>
                <SelectContent>
                  {m2mRoles.map((r) => (
                    <SelectItem key={r.id} value={r.id}>
                      {r.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <LoadingButton
              size="sm"
              loading={addAppRoleMutation.isPending}
              disabled={!selectedM2MRoleId}
              onClick={() => addAppRoleMutation.mutate()}
              className="h-9 px-4 rounded-xl text-xs font-semibold gap-1.5"
            >
              <AddCircleLinear size={15} />
              <span>分配角色</span>
            </LoadingButton>
          </div>

          <div className="divide-y divide-border/40">
            {appRoles.map((r) => (
              <div
                key={r.id}
                className="py-3 flex items-center justify-between gap-3"
              >
                <div>
                  <div className="text-sm font-semibold">{r.name}</div>
                  <div className="text-xs text-muted-foreground">
                    {r.description || "M2M Role"}
                  </div>
                </div>
                <ActionIconButton
                  label="移除"
                  onClick={() => removeAppRoleMutation.mutate(r.id)}
                >
                  <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
                </ActionIconButton>
              </div>
            ))}
            {appRoles.length === 0 && (
              <p className="py-6 text-center text-xs text-muted-foreground">
                尚未绑定任何 M2M 角色。
              </p>
            )}
          </div>
        </div>
      )}

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="删除应用"
        message={`确认删除应用「${app.name}」？此操作不可撤销。`}
        confirmText="删除"
        variant="destructive"
        onClickYes={async () => {
          await deleteAppMutation.mutateAsync();
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>
    </div>
  );
}

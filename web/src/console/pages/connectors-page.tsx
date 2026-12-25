import { useMemo, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import {
  ActionIconButton,
  BaseDialog,
  Button,
  ConfirmDialog,
  Dialog,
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
  cn,
  getErrorMessage,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  PenBoldDuotone,
  TrashBin2BoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { ConnectorIcon } from "@/components/connector-icon";
import { CopyButton } from "@/components/copy-button";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import {
  isValidEmail,
  isValidHttpUrl,
  isValidSmtpHost,
  optionalHttpUrlSchema,
  optionalTrimmedMax,
  requiredEmailSchema,
  requiredTrimmed,
  slugSchema,
} from "@/lib/validation";
import { connectorsApi, type ConnectorView } from "../api";

const MASK = "••••••••";

const SOCIAL_PROVIDER_OPTIONS = [
  {
    key: "google",
    label: "Google",
    description: "OIDC + PKCE",
    defaultName: "Google",
    defaultSlug: "google",
  },
  {
    key: "github",
    label: "GitHub",
    description: "OAuth2",
    defaultName: "GitHub",
    defaultSlug: "github",
  },
  {
    key: "generic_oidc",
    label: "通用 OIDC",
    description: "自定义 Issuer",
    defaultName: "Custom OIDC",
    defaultSlug: "generic_oidc",
  },
  {
    key: "generic_oauth2",
    label: "通用 OAuth2",
    description: "自定义端点",
    defaultName: "Custom OAuth2",
    defaultSlug: "generic_oauth2",
  },
] as const;

function buildConnectorSchema(
  category: "social" | "email",
  isEditing: boolean,
) {
  return z
    .object({
      name: requiredTrimmed("请输入显示名称", 64),
      slug: isEditing ? z.string() : slugSchema,
      connectorKey: z.string(),
      enabled: z.boolean(),
      logoUrl: optionalHttpUrlSchema,
      darkLogoUrl: optionalHttpUrlSchema,
      clientId: z.string(),
      clientSecret: z.string(),
      issuerUri: z.string(),
      authorizationEndpoint: z.string(),
      tokenEndpoint: z.string(),
      userInfoEndpoint: z.string(),
      host: z.string(),
      port: z.string(),
      username: z.string(),
      password: z.string(),
      fromEmail: z.string(),
      fromName: optionalTrimmedMax(100, "发件人名称"),
      secure: z.boolean(),
    })
    .superRefine((values, ctx) => {
      if (category === "social") {
        if (!values.clientId.trim()) {
          ctx.addIssue({
            code: "custom",
            path: ["clientId"],
            message: "请输入 Client ID",
          });
        }
        if (!isEditing && !values.clientSecret.trim()) {
          ctx.addIssue({
            code: "custom",
            path: ["clientSecret"],
            message: "请输入 Client Secret",
          });
        }
        if (values.connectorKey === "generic_oidc") {
          if (!values.issuerUri.trim()) {
            ctx.addIssue({
              code: "custom",
              path: ["issuerUri"],
              message: "请输入 Issuer URI",
            });
          } else if (!isValidHttpUrl(values.issuerUri)) {
            ctx.addIssue({
              code: "custom",
              path: ["issuerUri"],
              message: "Issuer URI 需为有效的 http:// 或 https:// 地址",
            });
          }
        } else if (
          values.connectorKey === "google" &&
          values.issuerUri.trim() &&
          !isValidHttpUrl(values.issuerUri)
        ) {
          ctx.addIssue({
            code: "custom",
            path: ["issuerUri"],
            message: "Issuer URI 需为有效的 http:// 或 https:// 地址",
          });
        }
        if (values.connectorKey === "generic_oauth2") {
          const endpoints: Array<[keyof typeof values, string]> = [
            ["authorizationEndpoint", "Authorization Endpoint"],
            ["tokenEndpoint", "Token Endpoint"],
            ["userInfoEndpoint", "UserInfo Endpoint"],
          ];
          for (const [key, label] of endpoints) {
            const raw = String(values[key] ?? "").trim();
            if (!raw) {
              ctx.addIssue({
                code: "custom",
                path: [key],
                message: `请输入 ${label}`,
              });
            } else if (!isValidHttpUrl(raw)) {
              ctx.addIssue({
                code: "custom",
                path: [key],
                message: `${label} 需为有效的 http:// 或 https:// 地址`,
              });
            }
          }
        }
      } else {
        if (!values.host.trim()) {
          ctx.addIssue({
            code: "custom",
            path: ["host"],
            message: "请输入 SMTP Host",
          });
        } else if (!isValidSmtpHost(values.host)) {
          ctx.addIssue({
            code: "custom",
            path: ["host"],
            message: "请输入有效的主机名（不要包含 http:// 或路径）",
          });
        }
        const portTrimmed = values.port.trim();
        const portNum = Number(portTrimmed);
        if (
          !/^\d+$/.test(portTrimmed) ||
          !Number.isSafeInteger(portNum) ||
          portNum < 1 ||
          portNum > 65535
        ) {
          ctx.addIssue({
            code: "custom",
            path: ["port"],
            message: "SMTP 端口需为 1–65535 之间的整数",
          });
        }
        if (!values.fromEmail.trim()) {
          ctx.addIssue({
            code: "custom",
            path: ["fromEmail"],
            message: "请输入发件邮箱",
          });
        } else if (!isValidEmail(values.fromEmail)) {
          ctx.addIssue({
            code: "custom",
            path: ["fromEmail"],
            message: "请输入有效的发件邮箱地址",
          });
        }
      }
    });
}

type ConnectorFormValues = z.infer<ReturnType<typeof buildConnectorSchema>>;

const testEmailSchema = z.object({
  to: requiredEmailSchema,
});

type TestEmailFormValues = z.infer<typeof testEmailSchema>;

function makeDefaultValues(category: "social" | "email"): ConnectorFormValues {
  return {
    name: category === "social" ? "Google" : "SMTP",
    slug: category === "social" ? "google" : "smtp",
    connectorKey: category === "social" ? "google" : "smtp",
    enabled: true,
    logoUrl: "",
    darkLogoUrl: "",
    clientId: "",
    clientSecret: "",
    issuerUri: "",
    authorizationEndpoint: "",
    tokenEndpoint: "",
    userInfoEndpoint: "",
    host: "",
    port: "465",
    username: "",
    password: "",
    fromEmail: "",
    fromName: "Luix Passport",
    secure: true,
  };
}

function buildConfigPayload(
  category: "social" | "email",
  values: ConnectorFormValues,
): Record<string, unknown> {
  if (category === "social") {
    const cfg: Record<string, unknown> = {
      clientId: values.clientId.trim(),
      clientSecret: values.clientSecret,
    };
    if (
      values.connectorKey === "generic_oidc" ||
      values.connectorKey === "google"
    ) {
      if (values.issuerUri.trim()) {
        cfg.issuerUri = values.issuerUri.trim();
      }
    }
    if (values.connectorKey === "generic_oauth2") {
      cfg.authorizationEndpoint = values.authorizationEndpoint.trim();
      cfg.tokenEndpoint = values.tokenEndpoint.trim();
      cfg.userInfoEndpoint = values.userInfoEndpoint.trim();
    }
    return cfg;
  }
  return {
    host: values.host.trim(),
    port: Number(values.port.trim()),
    secure: values.secure,
    username: values.username.trim(),
    password: values.password,
    fromEmail: values.fromEmail.trim(),
    fromName: values.fromName.trim(),
  };
}

export function ConnectorsPage() {
  const qc = useQueryClient();
  const [category, setCategory] = useState<"social" | "email">("social");

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ConnectorView | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<ConnectorView | null>(null);
  const [testTarget, setTestTarget] = useState<ConnectorView | null>(null);

  const schema = useMemo(
    () => buildConnectorSchema(category, Boolean(editing)),
    [category, editing],
  );

  const form = useForm<ConnectorFormValues>({
    resolver: zodResolver(schema),
    mode: "onTouched",
    defaultValues: makeDefaultValues("social"),
  });

  const testEmailForm = useForm<TestEmailFormValues>({
    resolver: zodResolver(testEmailSchema),
    mode: "onTouched",
    defaultValues: { to: "" },
  });

  const connectorKey = form.watch("connectorKey");
  const watchedLogoUrl = form.watch("logoUrl");
  const watchedDarkLogoUrl = form.watch("darkLogoUrl");

  const { data: items = [], isLoading } = useQuery({
    queryKey: ["connectors", category],
    queryFn: () => connectorsApi.list(category),
  });

  const openCreate = () => {
    setEditing(null);
    form.reset(makeDefaultValues(category));
    setDialogOpen(true);
  };

  const openEdit = (item: ConnectorView) => {
    setEditing(item);
    form.reset({
      name: item.name,
      slug: item.slug,
      connectorKey: item.connectorKey,
      enabled: item.enabled,
      logoUrl: item.logoUrl || "",
      darkLogoUrl: item.darkLogoUrl || "",
      clientId: String(item.config.clientId || ""),
      clientSecret: String(item.config.clientSecret || ""),
      issuerUri: String(item.config.issuerUri || ""),
      authorizationEndpoint: String(item.config.authorizationEndpoint || ""),
      tokenEndpoint: String(item.config.tokenEndpoint || ""),
      userInfoEndpoint: String(item.config.userInfoEndpoint || ""),
      host: String(item.config.host || ""),
      port: String(item.config.port || 465),
      username: String(item.config.username || ""),
      password: String(item.config.password || ""),
      fromEmail: String(item.config.fromEmail || ""),
      fromName: String(item.config.fromName || ""),
      secure: Boolean(item.config.secure),
    });
    setDialogOpen(true);
  };

  const saveMutation = useMutation({
    mutationFn: (values: ConnectorFormValues) => {
      const payloadConfig = buildConfigPayload(category, values);
      const metadata =
        category === "social"
          ? {
              logoUrl: values.logoUrl.trim(),
              darkLogoUrl: values.darkLogoUrl.trim(),
            }
          : undefined;
      if (editing) {
        return connectorsApi.update(editing.id, {
          name: values.name.trim(),
          config: payloadConfig,
          enabled: values.enabled,
          sortOrder: editing.sortOrder,
          ...(metadata ? { metadata } : {}),
        });
      }
      return connectorsApi.create({
        slug: values.slug.trim().toLowerCase(),
        connectorKey: values.connectorKey,
        category,
        name: values.name.trim(),
        config: payloadConfig,
        enabled: values.enabled,
        ...(metadata ? { metadata } : {}),
      });
    },
    onSuccess: async () => {
      toast.success(editing ? "连接器已更新" : "连接器已创建");
      setDialogOpen(false);
      await qc.invalidateQueries({ queryKey: ["connectors"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => connectorsApi.remove(id),
    onSuccess: async () => {
      toast.success("连接器已删除");
      setDeleteTarget(null);
      await qc.invalidateQueries({ queryKey: ["connectors"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const testMailMutation = useMutation({
    mutationFn: (values: TestEmailFormValues) =>
      connectorsApi.sendTestEmail(testTarget!.id, values.to.trim()),
    onSuccess: () => {
      toast.success("测试邮件已发送");
      setTestTarget(null);
      testEmailForm.reset({ to: "" });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="连接器"
        description="配置社交登录（Google / GitHub / 通用 OIDC / OAuth2）与 SMTP 邮件连接器。"
        actions={
          <Button
            size="sm"
            onClick={openCreate}
            className="gap-1.5 rounded-xl"
          >
            <AddCircleLinear size={16} />
            <span>{category === "social" ? "添加社交连接器" : "添加 SMTP"}</span>
          </Button>
        }
      />

      <SegmentedTabs
        items={[
          { key: "social", label: "社交连接器" },
          { key: "email", label: "邮件 SMTP" },
        ]}
        value={category}
        onChange={setCategory}
      />

      {isLoading ? (
        <div className="py-16 flex justify-center">
          <InlineLoading text="正在加载连接器..." />
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-2xl bg-card border border-border/50 p-10 text-center text-xs text-muted-foreground">
          {category === "social"
            ? "尚未配置社交登录连接器。"
            : "尚未配置 SMTP 邮件连接器。"}
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {items.map((item) => {
            const callbackPath = `/callback/${item.slug}`;
            return (
              <div
                key={item.id}
                className="rounded-2xl bg-card border border-border/50 p-5 flex flex-col gap-4"
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="size-10 rounded-xl bg-muted/60 flex items-center justify-center shrink-0 text-foreground">
                      <ConnectorIcon
                        connectorKey={item.connectorKey}
                        category={item.category}
                        logoUrl={item.logoUrl}
                        darkLogoUrl={item.darkLogoUrl}
                        name={item.name}
                        size="md"
                      />
                    </div>
                    <div className="min-w-0 space-y-0.5">
                      <div className="flex items-center gap-2">
                        <span className="text-sm font-bold truncate">
                          {item.name}
                        </span>
                        <StatusBadge tone={item.enabled ? "emerald" : "neutral"}>
                          {item.enabled ? "启用" : "停用"}
                        </StatusBadge>
                      </div>
                      <div className="text-xs text-muted-foreground font-mono">
                        {item.connectorKey} · slug: {item.slug}
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <ActionIconButton
                      label="编辑"
                      onClick={() => openEdit(item)}
                    >
                      <PenBoldDuotone size={16} />
                    </ActionIconButton>
                    <ActionIconButton
                      label="删除"
                      onClick={() => setDeleteTarget(item)}
                    >
                      <TrashBin2BoldDuotone
                        size={16}
                        className="text-rose-500!"
                      />
                    </ActionIconButton>
                  </div>
                </div>

                {item.category === "social" ? (
                  <div className="rounded-xl bg-muted/40 px-3 py-2 flex items-center justify-between gap-2">
                    <div className="min-w-0">
                      <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                        回调路径
                      </div>
                      <code className="text-xs font-mono truncate block">
                        {callbackPath}
                      </code>
                    </div>
                    <CopyButton value={callbackPath} label="复制回调路径" />
                  </div>
                ) : (
                  <div className="flex items-center justify-between gap-2 pt-1">
                    <span className="text-xs text-muted-foreground truncate font-mono">
                      {String(item.config.host || "未设置 Host")}:
                      {String(item.config.port || "")}
                    </span>
                    <Button
                      variant="secondary"
                      size="sm"
                      className="rounded-xl text-xs h-8"
                      onClick={() => {
                        testEmailForm.reset({ to: "" });
                        setTestTarget(item);
                      }}
                    >
                      发送测试邮件
                    </Button>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* Create / edit connector dialog */}
      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <BaseDialog
          title={editing ? `编辑 ${editing.name}` : "添加连接器"}
          description="所有敏感密钥将通过 AES-256-GCM 加密存储；编辑时保留占位符不会覆盖原密钥。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => setDialogOpen(false)}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="connector-form"
                size="sm"
                loading={saveMutation.isPending}
                className="rounded-xl px-4"
              >
                保存
              </LoadingButton>
            </>
          }
        >
          <Form {...form}>
            <form
              id="connector-form"
              noValidate
              onSubmit={form.handleSubmit((values) =>
                saveMutation.mutate(values),
              )}
              className="space-y-4"
            >
              {!editing && category === "social" && (
                <FormField
                  control={form.control}
                  name="connectorKey"
                  render={({ field }) => (
                    <FormItem className="space-y-2">
                      <FormLabel className="text-xs font-medium">
                        连接器类型
                      </FormLabel>
                      <div className="grid grid-cols-2 gap-2.5">
                        {SOCIAL_PROVIDER_OPTIONS.map((opt) => {
                          const active = field.value === opt.key;
                          return (
                            <button
                              key={opt.key}
                              type="button"
                              aria-pressed={active}
                              onClick={() => {
                                field.onChange(opt.key);
                                form.setValue("slug", opt.defaultSlug);
                                form.setValue("name", opt.defaultName);
                                form.clearErrors([
                                  "issuerUri",
                                  "authorizationEndpoint",
                                  "tokenEndpoint",
                                  "userInfoEndpoint",
                                ]);
                              }}
                              className={cn(
                                "flex items-center gap-3 rounded-xl border p-2.5 text-left transition-colors cursor-pointer",
                                active
                                  ? "border-foreground/70 bg-accent text-accent-foreground"
                                  : "border-border/50 bg-muted/20 text-foreground hover:bg-accent/50",
                              )}
                            >
                              <span className="size-9 rounded-lg bg-background/80 flex items-center justify-center shrink-0">
                                <ConnectorIcon
                                  connectorKey={opt.key}
                                  size="md"
                                />
                              </span>
                              <span className="min-w-0">
                                <span className="block text-xs font-semibold truncate">
                                  {opt.label}
                                </span>
                                <span className="block text-[10px] text-muted-foreground truncate">
                                  {opt.description}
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
              )}

              <div className="grid gap-4 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="name"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        required
                        className="text-xs font-medium"
                      >
                        显示名称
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
                  name="slug"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        required
                        className="text-xs font-medium"
                      >
                        Slug 标识
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          disabled={Boolean(editing)}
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

              {category === "social" ? (
                <>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <FormField
                      control={form.control}
                      name="clientId"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            required
                            className="text-xs font-medium"
                          >
                            Client ID
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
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
                      name="clientSecret"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          {editing ? (
                            <FormLabel className="text-xs font-medium">
                              Client Secret
                            </FormLabel>
                          ) : (
                            <RequiredFormLabel
                              required
                              className="text-xs font-medium"
                            >
                              Client Secret
                            </RequiredFormLabel>
                          )}
                          <FormControl>
                            <Input
                              type="password"
                              placeholder={
                                editing ? `留空或 ${MASK} 保留原值` : ""
                              }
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

                  {(connectorKey === "generic_oidc" ||
                    connectorKey === "google") && (
                    <FormField
                      control={form.control}
                      name="issuerUri"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          {connectorKey === "generic_oidc" ? (
                            <RequiredFormLabel
                              required
                              className="text-xs font-medium"
                            >
                              Issuer URI
                            </RequiredFormLabel>
                          ) : (
                            <FormLabel className="text-xs font-medium">
                              Issuer URI（默认 Google）
                            </FormLabel>
                          )}
                          <FormControl>
                            <Input
                              placeholder={
                                connectorKey === "google"
                                  ? "https://accounts.google.com"
                                  : "https://idp.example.com"
                              }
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

                  {connectorKey === "generic_oauth2" && (
                    <div className="space-y-3">
                      <FormField
                        control={form.control}
                        name="authorizationEndpoint"
                        render={({ field, fieldState }) => (
                          <FormItem className="space-y-1.5">
                            <RequiredFormLabel
                              required
                              className="text-xs font-medium"
                            >
                              Authorization Endpoint
                            </RequiredFormLabel>
                            <FormControl>
                              <Input
                                placeholder="https://idp.example.com/authorize"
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
                        name="tokenEndpoint"
                        render={({ field, fieldState }) => (
                          <FormItem className="space-y-1.5">
                            <RequiredFormLabel
                              required
                              className="text-xs font-medium"
                            >
                              Token Endpoint
                            </RequiredFormLabel>
                            <FormControl>
                              <Input
                                placeholder="https://idp.example.com/token"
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
                        name="userInfoEndpoint"
                        render={({ field, fieldState }) => (
                          <FormItem className="space-y-1.5">
                            <RequiredFormLabel
                              required
                              className="text-xs font-medium"
                            >
                              UserInfo Endpoint
                            </RequiredFormLabel>
                            <FormControl>
                              <Input
                                placeholder="https://idp.example.com/userinfo"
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
                  )}
                </>
              ) : (
                <div className="space-y-4">
                  <div className="grid gap-4 sm:grid-cols-3">
                    <FormField
                      control={form.control}
                      name="host"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5 sm:col-span-2">
                          <RequiredFormLabel
                            required
                            className="text-xs font-medium"
                          >
                            SMTP Host
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              placeholder="smtp.resend.com"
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
                      name="port"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            required
                            className="text-xs font-medium"
                          >
                            端口
                          </RequiredFormLabel>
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
                  <div className="grid gap-4 sm:grid-cols-2">
                    <FormField
                      control={form.control}
                      name="username"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <FormLabel className="text-xs font-medium">
                            用户名
                          </FormLabel>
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
                      name="password"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <FormLabel className="text-xs font-medium">
                            密码 / API Key
                          </FormLabel>
                          <FormControl>
                            <Input
                              type="password"
                              placeholder={
                                editing ? `留空或 ${MASK} 保留原值` : ""
                              }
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
                  <div className="grid gap-4 sm:grid-cols-2">
                    <FormField
                      control={form.control}
                      name="fromEmail"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <RequiredFormLabel
                            required
                            className="text-xs font-medium"
                          >
                            发件邮箱
                          </RequiredFormLabel>
                          <FormControl>
                            <Input
                              placeholder="noreply@example.com"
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
                      name="fromName"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <FormLabel className="text-xs font-medium">
                            发件人名称
                          </FormLabel>
                          <FormControl>
                            <Input
                              placeholder="Luix Passport"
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
                  <FormField
                    control={form.control}
                    name="secure"
                    render={({ field }) => (
                      <div className="flex items-center justify-between">
                        <div>
                          <div className="text-sm font-medium">
                            隐式 TLS (465)
                          </div>
                          <p className="text-xs text-muted-foreground">
                            关闭时使用 STARTTLS（通常为 587 端口）。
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

              {category === "social" && (
                <div className="space-y-3 pt-2 border-t border-border/40">
                  <div className="flex items-center gap-3">
                    <div className="size-9 rounded-xl bg-muted/60 flex items-center justify-center shrink-0 text-foreground">
                      <ConnectorIcon
                        connectorKey={connectorKey}
                        logoUrl={watchedLogoUrl}
                        darkLogoUrl={watchedDarkLogoUrl}
                        size="md"
                      />
                    </div>
                    <div className="min-w-0">
                      <div className="text-xs font-medium">
                        自定义图标（可选）
                      </div>
                      <p className="text-[10px] text-muted-foreground">
                        留空时自动使用内置默认图标。
                      </p>
                    </div>
                  </div>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <FormField
                      control={form.control}
                      name="logoUrl"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <FormLabel className="text-xs font-medium">
                            浅色图标 URL
                          </FormLabel>
                          <FormControl>
                            <Input
                              placeholder="https://example.com/icon.svg"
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
                      name="darkLogoUrl"
                      render={({ field, fieldState }) => (
                        <FormItem className="space-y-1.5">
                          <FormLabel className="text-xs font-medium">
                            深色图标 URL
                          </FormLabel>
                          <FormControl>
                            <Input
                              placeholder="留空回退浅色或内置图标"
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

              <FormField
                control={form.control}
                name="enabled"
                render={({ field }) => (
                  <div className="flex items-center justify-between pt-2 border-t border-border/40">
                    <div className="text-sm font-medium">启用连接器</div>
                    <Switch
                      checked={field.value}
                      onCheckedChange={field.onChange}
                    />
                  </div>
                )}
              />
            </form>
          </Form>
        </BaseDialog>
      </Dialog>

      {/* Send test email */}
      <Dialog
        open={Boolean(testTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setTestTarget(null);
            testEmailForm.reset({ to: "" });
          }
        }}
      >
        {testTarget && (
          <BaseDialog
            title={`测试邮件 · ${testTarget.name}`}
            description="使用 Generic 模板发送一封测试邮件以验证 SMTP 连通性。"
            footer={
              <>
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  className="rounded-xl"
                  onClick={() => {
                    setTestTarget(null);
                    testEmailForm.reset({ to: "" });
                  }}
                >
                  取消
                </Button>
                <LoadingButton
                  type="submit"
                  form="test-email-form"
                  size="sm"
                  loading={testMailMutation.isPending}
                  className="rounded-xl px-4"
                >
                  发送测试
                </LoadingButton>
              </>
            }
          >
            <Form {...testEmailForm}>
              <form
                id="test-email-form"
                noValidate
                onSubmit={testEmailForm.handleSubmit((values) =>
                  testMailMutation.mutate(values),
                )}
              >
                <FormField
                  control={testEmailForm.control}
                  name="to"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        htmlFor="test-email-to"
                        required
                        className="text-xs font-medium"
                      >
                        收件人邮箱
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          id="test-email-to"
                          type="email"
                          placeholder="you@example.com"
                          aria-invalid={fieldState.invalid}
                          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </form>
            </Form>
          </BaseDialog>
        )}
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title="删除连接器"
        message={`确认删除连接器「${deleteTarget?.name ?? ""}」？`}
        confirmText="删除"
        variant="destructive"
        onClickYes={async () => {
          if (deleteTarget) {
            await deleteMutation.mutateAsync(deleteTarget.id);
          }
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>
    </div>
  );
}

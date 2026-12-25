import { useEffect, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import {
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
  SimpleTable,
  Switch,
  getErrorMessage,
  type SimpleColumn,
} from "@luixtech/ui";
import { AddCircleLinear, RefreshLinear } from "solar-icon-set";
import { toast } from "sonner";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import { formatDateTime } from "@/lib/format";
import {
  intStringSchema,
  optionalEmailSchema,
  usernameSchema,
} from "@/lib/validation";
import {
  settingsApi,
  type AdminView,
  type SigningKeyMetadata,
} from "../api";

type SettingsTab = "oidc" | "keys" | "admins";

const oidcSettingsSchema = z.object({
  sessionTtlDays: intStringSchema(1, 365, "会话有效期"),
});

type OIDCSettingsFormValues = z.infer<typeof oidcSettingsSchema>;

const createAdminSchema = z
  .object({
    username: usernameSchema,
    email: optionalEmailSchema,
    password: z
      .string()
      .min(6, "密码长度至少 6 位")
      .max(128, "密码长度不能超过 128 位"),
    confirmPassword: z.string().min(1, "请再次输入密码"),
  })
  .superRefine((values, ctx) => {
    if (values.confirmPassword !== values.password) {
      ctx.addIssue({
        code: "custom",
        path: ["confirmPassword"],
        message: "两次输入的密码不一致",
      });
    }
  });

type CreateAdminFormValues = z.infer<typeof createAdminSchema>;

const EMPTY_CREATE_ADMIN: CreateAdminFormValues = {
  username: "",
  email: "",
  password: "",
  confirmPassword: "",
};

const changePasswordSchema = z
  .object({
    password: z
      .string()
      .min(6, "密码长度至少 6 位")
      .max(128, "密码长度不能超过 128 位"),
    confirmPassword: z.string().min(1, "请再次输入新密码"),
  })
  .superRefine((values, ctx) => {
    if (values.confirmPassword !== values.password) {
      ctx.addIssue({
        code: "custom",
        path: ["confirmPassword"],
        message: "两次输入的密码不一致",
      });
    }
  });

type ChangePasswordFormValues = z.infer<typeof changePasswordSchema>;

export function SettingsPage() {
  const qc = useQueryClient();
  const [tab, setTab] = useState<SettingsTab>("oidc");
  const [rotateSigningOpen, setRotateSigningOpen] = useState(false);
  const [rotateCookieOpen, setRotateCookieOpen] = useState(false);

  const [createAdminOpen, setCreateAdminOpen] = useState(false);
  const [pwTarget, setPwTarget] = useState<AdminView | null>(null);

  const oidcForm = useForm<OIDCSettingsFormValues>({
    resolver: zodResolver(oidcSettingsSchema),
    mode: "onTouched",
    defaultValues: { sessionTtlDays: "14" },
  });

  const adminForm = useForm<CreateAdminFormValues>({
    resolver: zodResolver(createAdminSchema),
    mode: "onTouched",
    defaultValues: EMPTY_CREATE_ADMIN,
  });

  const pwForm = useForm<ChangePasswordFormValues>({
    resolver: zodResolver(changePasswordSchema),
    mode: "onTouched",
    defaultValues: { password: "", confirmPassword: "" },
  });

  const { data: oidcCfg, isLoading: oidcLoading } = useQuery({
    queryKey: ["settings", "oidc"],
    queryFn: settingsApi.getOIDC,
  });

  const { data: keys = [], isLoading: keysLoading } = useQuery({
    queryKey: ["settings", "signing-keys"],
    queryFn: settingsApi.listSigningKeys,
    enabled: tab === "keys",
  });

  const { data: admins = [], isLoading: adminsLoading } = useQuery({
    queryKey: ["settings", "admins"],
    queryFn: settingsApi.listAdmins,
    enabled: tab === "admins",
  });

  useEffect(() => {
    if (oidcCfg) {
      oidcForm.reset({ sessionTtlDays: String(oidcCfg.sessionTtlDays) });
    }
  }, [oidcCfg, oidcForm]);

  const saveOIDCMutation = useMutation({
    mutationFn: (values: OIDCSettingsFormValues) =>
      settingsApi.saveOIDC({
        sessionTtlDays: Number(values.sessionTtlDays.trim()),
      }),
    onSuccess: async () => {
      toast.success("OIDC 会话配置已保存");
      await qc.invalidateQueries({ queryKey: ["settings", "oidc"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const rotateSigningMutation = useMutation({
    mutationFn: settingsApi.rotateSigningKey,
    onSuccess: async () => {
      toast.success("已生成新 ES384 签名私钥，旧公钥保留于 JWKS");
      setRotateSigningOpen(false);
      await qc.invalidateQueries({ queryKey: ["settings", "signing-keys"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const rotateCookieMutation = useMutation({
    mutationFn: settingsApi.rotateCookieKey,
    onSuccess: () => {
      toast.success("Cookie 密钥已轮换");
      setRotateCookieOpen(false);
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const createAdminMutation = useMutation({
    mutationFn: (values: CreateAdminFormValues) =>
      settingsApi.createAdmin({
        username: values.username.trim(),
        email: values.email.trim() || undefined,
        password: values.password,
        role: "admin",
      }),
    onSuccess: async () => {
      toast.success("管理员已创建");
      setCreateAdminOpen(false);
      adminForm.reset(EMPTY_CREATE_ADMIN);
      await qc.invalidateQueries({ queryKey: ["settings", "admins"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const toggleAdminMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      settingsApi.setAdminEnabled(id, enabled),
    onSuccess: async () => {
      toast.success("管理员状态已更新");
      await qc.invalidateQueries({ queryKey: ["settings", "admins"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const changeAdminPwMutation = useMutation({
    mutationFn: (values: ChangePasswordFormValues) =>
      settingsApi.changeAdminPassword(pwTarget!.id, values.password),
    onSuccess: () => {
      toast.success("管理员密码已更新");
      setPwTarget(null);
      pwForm.reset({ password: "", confirmPassword: "" });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const keyColumns: SimpleColumn<SigningKeyMetadata>[] = [
    {
      key: "id",
      header: "Key ID (kid)",
      cell: (row) => <code className="text-xs font-mono">{row.id}</code>,
    },
    {
      key: "alg",
      header: "算法",
      cell: (row) => <StatusBadge tone="neutral">{row.alg}</StatusBadge>,
    },
    {
      key: "status",
      header: "状态",
      cell: (row) => (
        <StatusBadge tone={row.status === "active" ? "emerald" : "amber"}>
          {row.status === "active" ? "Active" : "Previous"}
        </StatusBadge>
      ),
    },
    {
      key: "createdAt",
      header: "创建时间",
      cell: (row) => (
        <span className="text-xs text-muted-foreground tabular-nums">
          {formatDateTime(row.createdAt)}
        </span>
      ),
    },
  ];

  const adminColumns: SimpleColumn<AdminView>[] = [
    {
      key: "username",
      header: "管理员",
      cell: (row) => (
        <div>
          <div className="text-sm font-semibold">{row.username}</div>
          <div className="text-xs text-muted-foreground">
            {row.email || row.role}
          </div>
        </div>
      ),
    },
    {
      key: "enabled",
      header: "启用",
      cell: (row) => (
        <Switch
          checked={row.enabled}
          disabled={toggleAdminMutation.isPending}
          onCheckedChange={(v) =>
            toggleAdminMutation.mutate({ id: row.id, enabled: v })
          }
        />
      ),
    },
    {
      key: "lastLoginAt",
      header: "最后登录",
      cell: (row) => (
        <span className="text-xs text-muted-foreground tabular-nums">
          {formatDateTime(row.lastLoginAt)}
        </span>
      ),
    },
    {
      key: "actions",
      header: "操作",
      align: "right",
      cell: (row) => (
        <Button
          variant="secondary"
          size="sm"
          className="h-8 rounded-xl text-xs"
          onClick={() => {
            pwForm.reset({ password: "", confirmPassword: "" });
            setPwTarget(row);
          }}
        >
          修改密码
        </Button>
      ),
    },
  ];

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="系统设置"
        description="管理全局 SSO 会话有效期、ES384 签名密钥零中断轮换与控制台管理员。"
      />

      <SegmentedTabs
        items={[
          { key: "oidc", label: "OIDC 会话" },
          { key: "keys", label: "签名与 Cookie 密钥" },
          { key: "admins", label: "控制台管理员" },
        ]}
        value={tab}
        onChange={setTab}
      />

      {tab === "oidc" &&
        (oidcLoading ? (
          <div className="py-12 flex justify-center">
            <InlineLoading text="正在加载 OIDC 设置..." />
          </div>
        ) : (
          <Form {...oidcForm}>
            <form
              noValidate
              onSubmit={oidcForm.handleSubmit((values) =>
                saveOIDCMutation.mutate(values),
              )}
              className="rounded-2xl bg-card border border-border/50 p-5 space-y-4 max-w-xl"
            >
              <FormField
                control={oidcForm.control}
                name="sessionTtlDays"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="session-ttl"
                      required
                      className="text-xs font-medium"
                    >
                      全局 SSO 会话最长有效期（天）
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="session-ttl"
                        type="number"
                        inputMode="numeric"
                        aria-invalid={fieldState.invalid}
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                    <p className="text-xs text-muted-foreground">
                      默认 14 天，对齐 Logto 默认行为。修改后对新建立的 SSO
                      会话生效。
                    </p>
                  </FormItem>
                )}
              />
              <LoadingButton
                type="submit"
                size="sm"
                loading={saveOIDCMutation.isPending}
                className="h-9 px-4 rounded-xl text-xs font-semibold"
              >
                保存设置
              </LoadingButton>
            </form>
          </Form>
        ))}

      {tab === "keys" && (
        <div className="space-y-4">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              size="sm"
              className="rounded-xl gap-1.5"
              onClick={() => setRotateSigningOpen(true)}
            >
              <RefreshLinear size={15} />
              <span>轮换 OIDC 签名密钥 (ES384)</span>
            </Button>
            <Button
              variant="secondary"
              size="sm"
              className="rounded-xl gap-1.5"
              onClick={() => setRotateCookieOpen(true)}
            >
              <RefreshLinear size={15} />
              <span>轮换 Cookie 密钥</span>
            </Button>
          </div>
          <SimpleTable
            columns={keyColumns}
            data={keys}
            loading={keysLoading}
            emptyText="暂无签名密钥。"
            rowKey={(row) => row.id}
            renderMobileCard={(row) => (
              <div className="space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <StatusBadge
                    tone={row.status === "active" ? "emerald" : "amber"}
                  >
                    {row.status}
                  </StatusBadge>
                  <StatusBadge tone="neutral">{row.alg}</StatusBadge>
                </div>
                <code className="block text-xs font-mono break-all">
                  {row.id}
                </code>
              </div>
            )}
          />
        </div>
      )}

      {tab === "admins" && (
        <div className="space-y-4">
          <div className="flex justify-end">
            <Button
              size="sm"
              className="rounded-xl gap-1.5"
              onClick={() => {
                adminForm.reset(EMPTY_CREATE_ADMIN);
                setCreateAdminOpen(true);
              }}
            >
              <AddCircleLinear size={16} />
              <span>添加管理员</span>
            </Button>
          </div>
          <SimpleTable
            columns={adminColumns}
            data={admins}
            loading={adminsLoading}
            emptyText="暂无控制台管理员。"
            rowKey={(row) => row.id}
            renderMobileCard={(row) => (
              <div className="flex items-center justify-between gap-3">
                <div>
                  <div className="text-sm font-semibold">{row.username}</div>
                  <div className="text-xs text-muted-foreground">
                    {row.email || row.role}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <Switch
                    checked={row.enabled}
                    onCheckedChange={(v) =>
                      toggleAdminMutation.mutate({ id: row.id, enabled: v })
                    }
                  />
                  <Button
                    variant="secondary"
                    size="sm"
                    className="h-8 rounded-xl text-xs"
                    onClick={() => {
                      pwForm.reset({ password: "", confirmPassword: "" });
                      setPwTarget(row);
                    }}
                  >
                    改密
                  </Button>
                </div>
              </div>
            )}
          />
        </div>
      )}

      <ConfirmDialog
        open={rotateSigningOpen}
        onOpenChange={setRotateSigningOpen}
        title="轮换 ES384 签名私钥"
        message="轮换后将立即启用新密钥签发 JWT，原公钥保留在 JWKS 中以确保已签发令牌零中断验签。"
        confirmText="确认轮换"
        onClickYes={async () => {
          await rotateSigningMutation.mutateAsync();
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>

      <ConfirmDialog
        open={rotateCookieOpen}
        onOpenChange={setRotateCookieOpen}
        title="轮换 Cookie 密钥"
        message="生成全新的高熵 Cookie 密钥并将旧密钥降级为 previous。"
        confirmText="确认轮换"
        onClickYes={async () => {
          await rotateCookieMutation.mutateAsync();
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>

      <Dialog
        open={createAdminOpen}
        onOpenChange={(open) => {
          setCreateAdminOpen(open);
          if (!open) adminForm.reset(EMPTY_CREATE_ADMIN);
        }}
      >
        <BaseDialog
          title="添加控制台管理员"
          description="管理员账号仅用于访问 :3012 管理控制台，与终端用户体系物理隔离。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => {
                  setCreateAdminOpen(false);
                  adminForm.reset(EMPTY_CREATE_ADMIN);
                }}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="create-admin-form"
                size="sm"
                loading={createAdminMutation.isPending}
                className="rounded-xl px-4"
              >
                创建
              </LoadingButton>
            </>
          }
        >
          <Form {...adminForm}>
            <form
              id="create-admin-form"
              noValidate
              onSubmit={adminForm.handleSubmit((values) =>
                createAdminMutation.mutate(values),
              )}
              className="space-y-4"
            >
              <FormField
                control={adminForm.control}
                name="username"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      用户名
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
                control={adminForm.control}
                name="email"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      邮箱（可选）
                    </FormLabel>
                    <FormControl>
                      <Input
                        type="email"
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
                control={adminForm.control}
                name="password"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      密码
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        type="password"
                        autoComplete="new-password"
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
                control={adminForm.control}
                name="confirmPassword"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      确认密码
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        type="password"
                        autoComplete="new-password"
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
      </Dialog>

      <Dialog
        open={Boolean(pwTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setPwTarget(null);
            pwForm.reset({ password: "", confirmPassword: "" });
          }
        }}
      >
        {pwTarget && (
          <BaseDialog
            title={`修改密码 · ${pwTarget.username}`}
            description="新密码需符合全局安全策略。"
            footer={
              <>
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  className="rounded-xl"
                  onClick={() => {
                    setPwTarget(null);
                    pwForm.reset({ password: "", confirmPassword: "" });
                  }}
                >
                  取消
                </Button>
                <LoadingButton
                  type="submit"
                  form="change-admin-pw-form"
                  size="sm"
                  loading={changeAdminPwMutation.isPending}
                  className="rounded-xl px-4"
                >
                  保存密码
                </LoadingButton>
              </>
            }
          >
            <Form {...pwForm}>
              <form
                id="change-admin-pw-form"
                noValidate
                onSubmit={pwForm.handleSubmit((values) =>
                  changeAdminPwMutation.mutate(values),
                )}
                className="space-y-4"
              >
                <FormField
                  control={pwForm.control}
                  name="password"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        required
                        className="text-xs font-medium"
                      >
                        新密码
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          type="password"
                          autoComplete="new-password"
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
                  control={pwForm.control}
                  name="confirmPassword"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <RequiredFormLabel
                        required
                        className="text-xs font-medium"
                      >
                        确认新密码
                      </RequiredFormLabel>
                      <FormControl>
                        <Input
                          type="password"
                          autoComplete="new-password"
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
    </div>
  );
}

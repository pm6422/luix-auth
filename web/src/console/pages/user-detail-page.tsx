import { useEffect, useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { useNavigate, useParams } from "react-router-dom";
import { z } from "zod";
import {
  ActionIconButton,
  BackButton,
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
  getErrorMessage,
} from "@luixtech/ui";
import { AddCircleLinear, TrashBin2BoldDuotone } from "solar-icon-set";
import { toast } from "sonner";
import { CopyButton } from "@/components/copy-button";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import { formatDateTime } from "@/lib/format";
import {
  optionalEmailSchema,
  optionalHttpUrlSchema,
  optionalPhoneSchema,
  optionalTrimmedMax,
  optionalUsernameSchema,
} from "@/lib/validation";
import { auditLogsApi, rbacApi, usersApi, type AuditLogView } from "../api";

function summarizeUserAgent(ua: string): string {
  if (!ua) return "未知设备";
  const lower = ua.toLowerCase();
  const browser = lower.includes("edg/")
    ? "Edge"
    : lower.includes("chrome/")
      ? "Chrome"
      : lower.includes("firefox/")
        ? "Firefox"
        : lower.includes("safari/")
          ? "Safari"
          : "浏览器";
  const os = lower.includes("iphone")
    ? "iPhone"
    : lower.includes("ipad")
      ? "iPad"
      : lower.includes("android")
        ? "Android"
        : lower.includes("mac os") || lower.includes("macintosh")
          ? "macOS"
          : lower.includes("windows")
            ? "Windows"
            : lower.includes("linux")
              ? "Linux"
              : "未知系统";
  return `${browser} · ${os}`;
}

const userProfileSchema = z
  .object({
    name: optionalTrimmedMax(100, "显示名称"),
    username: optionalUsernameSchema,
    email: optionalEmailSchema,
    emailVerified: z.boolean(),
    phone: optionalPhoneSchema,
    avatarUrl: optionalHttpUrlSchema,
  })
  .superRefine((values, ctx) => {
    if (
      !values.name.trim() &&
      !values.username.trim() &&
      !values.email.trim() &&
      !values.phone.trim()
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["name"],
        message: "显示名称、用户名、邮箱和手机号至少填写一项",
      });
    }
  });

type UserProfileFormValues = z.infer<typeof userProfileSchema>;

const EMPTY_PROFILE: UserProfileFormValues = {
  name: "",
  username: "",
  email: "",
  emailVerified: false,
  phone: "",
  avatarUrl: "",
};

const resetPasswordSchema = z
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

type ResetPasswordFormValues = z.infer<typeof resetPasswordSchema>;

export function UserDetailPage() {
  const { id = "" } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [activeTab, setActiveTab] = useState<
    "settings" | "mfa" | "sessions" | "logs"
  >("settings");
  const [selectedRoleId, setSelectedRoleId] = useState("");
  const [pwDialogOpen, setPwDialogOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [resetMFAOpen, setResetMFAOpen] = useState(false);
  const [revokeAllOpen, setRevokeAllOpen] = useState(false);
  const [selectedLog, setSelectedLog] = useState<AuditLogView | null>(null);

  const profileForm = useForm<UserProfileFormValues>({
    resolver: zodResolver(userProfileSchema),
    mode: "onTouched",
    defaultValues: EMPTY_PROFILE,
  });

  const pwForm = useForm<ResetPasswordFormValues>({
    resolver: zodResolver(resetPasswordSchema),
    mode: "onTouched",
    defaultValues: { password: "", confirmPassword: "" },
  });

  const { data: user, isLoading } = useQuery({
    queryKey: ["users", id],
    queryFn: () => usersApi.get(id),
    enabled: Boolean(id),
  });

  const { data: userRoles = [] } = useQuery({
    queryKey: ["users", id, "roles"],
    queryFn: () => usersApi.listRoles(id),
    enabled: Boolean(id),
  });

  const { data: allRoles = [] } = useQuery({
    queryKey: ["roles", "user"],
    queryFn: () => rbacApi.listRoles("user"),
  });

  const { data: identities = [] } = useQuery({
    queryKey: ["users", id, "identities"],
    queryFn: () => usersApi.listIdentities(id),
    enabled: Boolean(id),
  });

  const { data: mfaData, isLoading: mfaLoading } = useQuery({
    queryKey: ["users", id, "mfa"],
    queryFn: () => usersApi.listMFAFactors(id),
    enabled: Boolean(id) && activeTab === "mfa",
  });

  const { data: trustedDevices = [], isLoading: devicesLoading } = useQuery({
    queryKey: ["users", id, "trusted-devices"],
    queryFn: () => usersApi.listTrustedDevices(id),
    enabled: Boolean(id) && activeTab === "mfa",
  });

  const { data: sessions = [], isLoading: sessionsLoading } = useQuery({
    queryKey: ["users", id, "sessions"],
    queryFn: () => usersApi.listSessions(id),
    enabled: Boolean(id) && activeTab === "sessions",
  });

  const { data: userLogsData, isLoading: logsLoading } = useQuery({
    queryKey: ["audit-logs", "user", id],
    queryFn: () => auditLogsApi.list({ userId: id, limit: 30, offset: 0 }),
    enabled: Boolean(id) && activeTab === "logs",
  });

  useEffect(() => {
    if (!user) return;
    profileForm.reset({
      name: user.name || "",
      username: user.username || "",
      email: user.email || "",
      emailVerified: user.emailVerified,
      phone: user.phone || "",
      avatarUrl: user.avatarUrl || "",
    });
  }, [user, profileForm]);

  const saveMutation = useMutation({
    mutationFn: (values: UserProfileFormValues) =>
      usersApi.update(id, {
        name: values.name.trim(),
        username: values.username.trim(),
        email: values.email.trim(),
        emailVerified: Boolean(values.email.trim()) && values.emailVerified,
        phone: values.phone.trim(),
        avatarUrl: values.avatarUrl.trim(),
        mfaRequired: user?.mfaRequired ?? false,
      }),
    onSuccess: async () => {
      toast.success("用户资料已更新");
      await qc.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const suspendMutation = useMutation({
    mutationFn: (suspended: boolean) => usersApi.setSuspended(id, suspended),
    onSuccess: async (_d, suspended) => {
      toast.success(suspended ? "用户已禁用" : "用户已启用");
      await qc.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const pwMutation = useMutation({
    mutationFn: (values: ResetPasswordFormValues) =>
      usersApi.updatePassword(id, values.password),
    onSuccess: () => {
      setPwDialogOpen(false);
      pwForm.reset({ password: "", confirmPassword: "" });
      toast.success("密码已重置");
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const assignRoleMutation = useMutation({
    mutationFn: () => usersApi.assignRole(id, selectedRoleId),
    onSuccess: async () => {
      setSelectedRoleId("");
      toast.success("角色已分配");
      await qc.invalidateQueries({ queryKey: ["users", id, "roles"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const removeRoleMutation = useMutation({
    mutationFn: (roleId: string) => usersApi.removeRole(id, roleId),
    onSuccess: async () => {
      toast.success("角色已移除");
      await qc.invalidateQueries({ queryKey: ["users", id, "roles"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteIdentityMutation = useMutation({
    mutationFn: (identityId: string) => usersApi.deleteIdentity(id, identityId),
    onSuccess: async () => {
      toast.success("社交绑定已解除");
      await qc.invalidateQueries({ queryKey: ["users", id, "identities"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteUserMutation = useMutation({
    mutationFn: () => usersApi.remove(id),
    onSuccess: async () => {
      toast.success("用户已删除");
      await qc.invalidateQueries({ queryKey: ["users"] });
      navigate("/users");
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const toggleMFARequiredMutation = useMutation({
    mutationFn: (mfaRequired: boolean) =>
      usersApi.update(id, {
        name: user?.name || "",
        username: user?.username || "",
        email: user?.email || "",
        emailVerified: user?.emailVerified ?? false,
        phone: user?.phone || "",
        avatarUrl: user?.avatarUrl || "",
        mfaRequired,
      }),
    onSuccess: async (_d, mfaRequired) => {
      toast.success(mfaRequired ? "已强制该用户启用 MFA" : "已取消强制 MFA");
      await qc.invalidateQueries({ queryKey: ["users", id] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteMFAFactorMutation = useMutation({
    mutationFn: (factorId: string) => usersApi.deleteMFAFactor(id, factorId),
    onSuccess: async () => {
      toast.success("MFA 因素已移除");
      await qc.invalidateQueries({ queryKey: ["users", id, "mfa"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const resetMFAMutation = useMutation({
    mutationFn: () => usersApi.resetMFA(id),
    onSuccess: async () => {
      toast.success("已重置该用户全部 MFA 与可信设备");
      setResetMFAOpen(false);
      await qc.invalidateQueries({ queryKey: ["users", id, "mfa"] });
      await qc.invalidateQueries({ queryKey: ["users", id, "trusted-devices"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const revokeDeviceMutation = useMutation({
    mutationFn: (deviceId: string) =>
      usersApi.revokeTrustedDevice(id, deviceId),
    onSuccess: async () => {
      toast.success("可信设备已移除");
      await qc.invalidateQueries({ queryKey: ["users", id, "trusted-devices"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const revokeAllDevicesMutation = useMutation({
    mutationFn: () => usersApi.revokeAllTrustedDevices(id),
    onSuccess: async () => {
      toast.success("已清空全部可信设备");
      await qc.invalidateQueries({ queryKey: ["users", id, "trusted-devices"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const revokeSessionMutation = useMutation({
    mutationFn: (sessionId: string) => usersApi.revokeSession(id, sessionId),
    onSuccess: async () => {
      toast.success("会话已踢下线");
      await qc.invalidateQueries({ queryKey: ["users", id, "sessions"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const revokeAllSessionsMutation = useMutation({
    mutationFn: () => usersApi.revokeAllSessions(id),
    onSuccess: async () => {
      toast.success("已踢下线全部会话");
      setRevokeAllOpen(false);
      await qc.invalidateQueries({ queryKey: ["users", id, "sessions"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  if (isLoading || !user) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载用户详情..." />
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-8">
      <div className="space-y-3">
        <BackButton onClick={() => navigate("/users")} label="返回用户列表" />
        <PageHeader
          title={user.name || user.username || user.email || user.id}
          description={`User ID (sub): ${user.id}`}
          actions={
            <div className="flex flex-wrap items-center gap-2">
              <CopyButton value={user.id} label="复制 User ID" />
              <Button
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => {
                  pwForm.reset({ password: "", confirmPassword: "" });
                  setPwDialogOpen(true);
                }}
              >
                重置密码
              </Button>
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
                onClick={profileForm.handleSubmit((values) =>
                  saveMutation.mutate(values),
                )}
                className="h-9 px-4 rounded-xl text-xs font-semibold"
              >
                保存资料
              </LoadingButton>
            </div>
          }
        />
      </div>

      <SegmentedTabs
        items={[
          { key: "settings", label: "基本设置" },
          { key: "mfa", label: "MFA 与设备" },
          { key: "sessions", label: "活跃会话" },
          { key: "logs", label: "用户日志" },
        ]}
        value={activeTab}
        onChange={setActiveTab}
      />

      {activeTab === "settings" && (
        <>
      {/* Basic profile */}
      <Form {...profileForm}>
        <form
          noValidate
          onSubmit={profileForm.handleSubmit((values) =>
            saveMutation.mutate(values),
          )}
          className="rounded-2xl bg-card border border-border/50 p-5 space-y-5"
        >
          <div className="flex items-center justify-between gap-4">
            <div className="flex items-center gap-2">
              <h2 className="text-sm font-bold">基础档案与状态</h2>
              <StatusBadge tone={user.suspended ? "rose" : "emerald"}>
                {user.suspended ? "已禁用" : "正常"}
              </StatusBadge>
            </div>
            <div className="flex items-center gap-2">
              <span className="text-xs text-muted-foreground">禁用账号</span>
              <Switch
                checked={user.suspended}
                disabled={suspendMutation.isPending}
                onCheckedChange={(v) => suspendMutation.mutate(v)}
              />
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <FormField
              control={profileForm.control}
              name="name"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5">
                  <FormLabel className="text-xs font-medium">
                    显示名称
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
              control={profileForm.control}
              name="username"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5">
                  <FormLabel className="text-xs font-medium">用户名</FormLabel>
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
              control={profileForm.control}
              name="email"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5">
                  <FormLabel className="text-xs font-medium">邮箱</FormLabel>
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
              control={profileForm.control}
              name="phone"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5">
                  <FormLabel className="text-xs font-medium">手机号</FormLabel>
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
              control={profileForm.control}
              name="avatarUrl"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5 sm:col-span-2">
                  <FormLabel className="text-xs font-medium">
                    头像 URL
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
          </div>

          <FormField
            control={profileForm.control}
            name="emailVerified"
            render={({ field }) => (
              <div className="flex items-center justify-between pt-2 border-t border-border/40">
                <div>
                  <div className="text-sm font-medium">
                    邮箱已验证 (email_verified)
                  </div>
                  <p className="text-xs text-muted-foreground">
                    仅当本地与社交提供商同时标记已验证时才允许自动关联。
                  </p>
                </div>
                <Switch
                  checked={field.value}
                  onCheckedChange={field.onChange}
                />
              </div>
            )}
          />
        </form>
      </Form>

      {/* User roles */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <h2 className="text-sm font-bold">用户角色</h2>
        <div className="flex flex-col sm:flex-row sm:items-end gap-3">
          <div className="flex-1 space-y-1.5">
            <Label className="text-xs font-medium">分配角色</Label>
            <Select value={selectedRoleId} onValueChange={setSelectedRoleId}>
              <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                <SelectValue placeholder="选择用户角色" />
              </SelectTrigger>
              <SelectContent>
                {allRoles.map((r) => (
                  <SelectItem key={r.id} value={r.id}>
                    {r.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <LoadingButton
            size="sm"
            loading={assignRoleMutation.isPending}
            disabled={!selectedRoleId}
            onClick={() => assignRoleMutation.mutate()}
            className="h-9 px-4 rounded-xl text-xs font-semibold gap-1.5"
          >
            <AddCircleLinear size={15} />
            <span>分配</span>
          </LoadingButton>
        </div>

        <div className="divide-y divide-border/40">
          {userRoles.map((r) => (
            <div
              key={r.id}
              className="py-2.5 flex items-center justify-between gap-2"
            >
              <div>
                <div className="text-sm font-semibold">{r.name}</div>
                <div className="text-xs text-muted-foreground">
                  {r.description || "User Role"}
                </div>
              </div>
              <ActionIconButton
                label="移除角色"
                onClick={() => removeRoleMutation.mutate(r.id)}
              >
                <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
              </ActionIconButton>
            </div>
          ))}
          {userRoles.length === 0 && (
            <p className="py-4 text-center text-xs text-muted-foreground">
              暂未分配角色。
            </p>
          )}
        </div>
      </div>

      {/* Social identity bindings */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <h2 className="text-sm font-bold">已绑定的社交账号</h2>
        <div className="divide-y divide-border/40">
          {identities.map((ident) => (
            <div
              key={ident.id}
              className="py-2.5 flex items-center justify-between gap-2"
            >
              <div className="min-w-0">
                <div className="text-xs font-mono font-semibold truncate">
                  {ident.providerUserId}
                </div>
                <div className="text-[11px] text-muted-foreground tabular-nums">
                  Connector ID: {ident.connectorId} ·{" "}
                  {formatDateTime(ident.createdAt)}
                </div>
              </div>
              <ActionIconButton
                label="解绑"
                onClick={() => deleteIdentityMutation.mutate(ident.id)}
              >
                <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
              </ActionIconButton>
            </div>
          ))}
          {identities.length === 0 && (
            <p className="py-4 text-center text-xs text-muted-foreground">
              暂未绑定任何社交身份。
            </p>
          )}
        </div>
      </div>
        </>
      )}

      {activeTab === "mfa" && (
        <div className="space-y-4">
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div className="space-y-0.5">
                <div className="flex items-center gap-2">
                  <h2 className="text-sm font-bold">多因素认证（MFA）</h2>
                  <StatusBadge tone="neutral">
                    备用恢复码剩余：{mfaData?.unusedBackupCodes ?? 0}
                  </StatusBadge>
                </div>
                <p className="text-xs text-muted-foreground">
                  管理该用户已绑定的 TOTP 认证器与 Passkey 通行密钥。
                </p>
              </div>
              <div className="flex items-center gap-3">
                <div className="flex items-center gap-2">
                  <span className="text-xs text-muted-foreground">
                    强制启用 MFA
                  </span>
                  <Switch
                    checked={user.mfaRequired}
                    disabled={toggleMFARequiredMutation.isPending}
                    onCheckedChange={(v) => toggleMFARequiredMutation.mutate(v)}
                  />
                </div>
                {(mfaData?.items?.length ?? 0) > 0 && (
                  <Button
                    variant="destructive"
                    size="sm"
                    className="rounded-xl"
                    onClick={() => setResetMFAOpen(true)}
                  >
                    重置全部 MFA
                  </Button>
                )}
              </div>
            </div>

            {mfaLoading ? (
              <div className="py-8 flex justify-center">
                <InlineLoading text="正在加载 MFA 因素..." />
              </div>
            ) : (mfaData?.items ?? []).length === 0 ? (
              <p className="py-6 text-center text-xs text-muted-foreground">
                该用户尚未绑定任何 MFA 验证因素。
              </p>
            ) : (
              <div className="divide-y divide-border/40">
                {(mfaData?.items ?? []).map((f) => (
                  <div
                    key={f.id}
                    className="py-3 flex items-center justify-between gap-3"
                  >
                    <div className="min-w-0 space-y-0.5">
                      <div className="flex items-center gap-2">
                        <span className="text-xs font-semibold">{f.name}</span>
                        <StatusBadge tone="neutral">
                          {f.factorType.toUpperCase()}
                        </StatusBadge>
                      </div>
                      <div className="text-[11px] text-muted-foreground tabular-nums">
                        绑定时间：{formatDateTime(f.createdAt)}
                        {f.lastUsedAt
                          ? ` · 最近使用：${formatDateTime(f.lastUsedAt)}`
                          : ""}
                      </div>
                    </div>
                    <ActionIconButton
                      label="移除"
                      onClick={() => deleteMFAFactorMutation.mutate(f.id)}
                    >
                      <TrashBin2BoldDuotone
                        size={16}
                        className="text-rose-500!"
                      />
                    </ActionIconButton>
                  </div>
                ))}
              </div>
            )}
          </div>

          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-sm font-bold">可信设备</h2>
                <p className="text-xs text-muted-foreground">
                  在有效期内可免除重复二次验证的浏览器设备。
                </p>
              </div>
              {trustedDevices.length > 0 && (
                <Button
                  variant="secondary"
                  size="sm"
                  className="rounded-xl text-rose-600 dark:text-rose-400"
                  disabled={revokeAllDevicesMutation.isPending}
                  onClick={() => revokeAllDevicesMutation.mutate()}
                >
                  清空全部设备
                </Button>
              )}
            </div>

            {devicesLoading ? (
              <div className="py-8 flex justify-center">
                <InlineLoading text="正在加载可信设备..." />
              </div>
            ) : trustedDevices.length === 0 ? (
              <p className="py-6 text-center text-xs text-muted-foreground">
                暂无有效可信设备。
              </p>
            ) : (
              <div className="divide-y divide-border/40">
                {trustedDevices.map((dev) => (
                  <div
                    key={dev.id}
                    className="py-3 flex flex-wrap items-center justify-between gap-3"
                  >
                    <div className="min-w-0 space-y-0.5">
                      <div className="text-xs font-semibold">
                        {dev.deviceName || "可信浏览器"}
                      </div>
                      <div className="text-[11px] text-muted-foreground font-mono">
                        IP: {dev.ipAddress || "-"}
                      </div>
                      <div className="text-[11px] text-muted-foreground tabular-nums">
                        最近使用：{formatDateTime(dev.lastUsedAt)} · 过期时间：
                        {formatDateTime(dev.expiresAt)}
                      </div>
                    </div>
                    <Button
                      variant="secondary"
                      size="sm"
                      className="rounded-xl text-rose-600 dark:text-rose-400"
                      disabled={revokeDeviceMutation.isPending}
                      onClick={() => revokeDeviceMutation.mutate(dev.id)}
                    >
                      移除
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      )}

      {activeTab === "sessions" && (
        <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 className="text-sm font-bold">活跃 SSO 会话</h2>
              <p className="text-xs text-muted-foreground">
                踢下线后将同步吊销该会话关联的 OIDC 令牌。
              </p>
            </div>
            {sessions.length > 0 && (
              <Button
                variant="destructive"
                size="sm"
                className="rounded-xl"
                onClick={() => setRevokeAllOpen(true)}
              >
                全部踢下线
              </Button>
            )}
          </div>

          {sessionsLoading ? (
            <div className="py-10 flex justify-center">
              <InlineLoading text="正在加载活跃会话..." />
            </div>
          ) : sessions.length === 0 ? (
            <p className="py-8 text-center text-xs text-muted-foreground">
              当前没有活跃的登录会话。
            </p>
          ) : (
            <div className="divide-y divide-border/40">
              {sessions.map((sess) => (
                <div
                  key={sess.id}
                  className="py-3 flex flex-wrap items-center justify-between gap-3"
                >
                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-xs font-semibold">
                        {summarizeUserAgent(sess.userAgent)}
                      </span>
                      {sess.amr.map((method) => (
                        <StatusBadge key={method} tone="neutral">
                          {method}
                        </StatusBadge>
                      ))}
                    </div>
                    <div className="text-[11px] text-muted-foreground font-mono">
                      IP: {sess.ipAddress || "-"} · ID: {sess.id}
                    </div>
                    <div className="text-[11px] text-muted-foreground tabular-nums">
                      最近活跃：{formatDateTime(sess.lastActiveAt)} · 过期时间：
                      {formatDateTime(sess.expiresAt)}
                    </div>
                  </div>
                  <Button
                    variant="secondary"
                    size="sm"
                    className="rounded-xl text-rose-600 dark:text-rose-400"
                    disabled={revokeSessionMutation.isPending}
                    onClick={() => revokeSessionMutation.mutate(sess.id)}
                  >
                    踢下线
                  </Button>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {activeTab === "logs" && (
        <div className="rounded-2xl bg-card border border-border/50 overflow-hidden">
          {logsLoading ? (
            <div className="py-10 flex justify-center">
              <InlineLoading text="正在加载用户日志..." />
            </div>
          ) : (userLogsData?.items ?? []).length === 0 ? (
            <p className="py-8 text-center text-xs text-muted-foreground">
              暂无该用户的审计日志。
            </p>
          ) : (
            <div className="divide-y divide-border/40">
              {(userLogsData?.items ?? []).map((log) => (
                <div
                  key={log.id}
                  className="px-5 py-3 flex items-center justify-between gap-3 text-xs"
                >
                  <div className="min-w-0 space-y-0.5">
                    <div className="flex items-center gap-2">
                      <span className="font-mono font-semibold truncate">
                        {log.eventKey}
                      </span>
                      <StatusBadge
                        tone={log.result === "success" ? "emerald" : "rose"}
                      >
                        {log.result === "success" ? "成功" : "失败"}
                      </StatusBadge>
                    </div>
                    <div className="text-[11px] text-muted-foreground tabular-nums">
                      IP: {log.ipAddress || "-"} ·{" "}
                      {formatDateTime(log.createdAt)}
                    </div>
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="h-7 px-2.5 rounded-lg text-xs"
                    onClick={() => setSelectedLog(log)}
                  >
                    查看
                  </Button>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      <Dialog
        open={Boolean(selectedLog)}
        onOpenChange={(open) => {
          if (!open) setSelectedLog(null);
        }}
      >
        <BaseDialog
          title={selectedLog?.eventKey || "日志详情"}
          description={
            selectedLog ? formatDateTime(selectedLog.createdAt) : undefined
          }
          footer={
            <Button
              variant="secondary"
              size="sm"
              className="rounded-xl"
              onClick={() => setSelectedLog(null)}
            >
              关闭
            </Button>
          }
        >
          {selectedLog && (
            <pre className="rounded-xl bg-muted/40 p-3.5 text-xs font-mono overflow-x-auto max-h-64">
              <code>{JSON.stringify(selectedLog.payload, null, 2)}</code>
            </pre>
          )}
        </BaseDialog>
      </Dialog>

      <ConfirmDialog
        open={resetMFAOpen}
        onOpenChange={setResetMFAOpen}
        title="重置全部 MFA"
        message="确认删除该用户所有 MFA 因素、备用恢复码及可信设备？"
        confirmText="确认重置"
        variant="destructive"
        onClickYes={async () => {
          await resetMFAMutation.mutateAsync();
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>

      <ConfirmDialog
        open={revokeAllOpen}
        onOpenChange={setRevokeAllOpen}
        title="踢下线全部会话"
        message="确认踢下线该用户的所有活跃会话？所有关联的 OIDC 令牌将立即失效。"
        confirmText="全部踢下线"
        variant="destructive"
        onClickYes={async () => {
          await revokeAllSessionsMutation.mutateAsync();
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>

      <Dialog
        open={pwDialogOpen}
        onOpenChange={(open) => {
          setPwDialogOpen(open);
          if (!open) pwForm.reset({ password: "", confirmPassword: "" });
        }}
      >
        <BaseDialog
          title="重置用户密码"
          description="新密码需符合全局安全策略，并以 Argon2id 加密保存。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => {
                  setPwDialogOpen(false);
                  pwForm.reset({ password: "", confirmPassword: "" });
                }}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="reset-user-pw-form"
                size="sm"
                loading={pwMutation.isPending}
                className="rounded-xl px-4"
              >
                确认重置
              </LoadingButton>
            </>
          }
        >
          <Form {...pwForm}>
            <form
              id="reset-user-pw-form"
              noValidate
              onSubmit={pwForm.handleSubmit((values) =>
                pwMutation.mutate(values),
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
                        placeholder="输入符合策略的新密码"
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
                        placeholder="再次输入新密码"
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

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="删除用户"
        message="确认删除该用户？关联的角色与社交绑定将被同步清理。"
        confirmText="删除"
        variant="destructive"
        onClickYes={async () => {
          await deleteUserMutation.mutateAsync();
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>
    </div>
  );
}

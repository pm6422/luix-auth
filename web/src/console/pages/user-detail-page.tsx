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
import { StatusBadge } from "@/components/status-badge";
import { formatDateTime } from "@/lib/format";
import {
  optionalEmailSchema,
  optionalHttpUrlSchema,
  optionalPhoneSchema,
  optionalTrimmedMax,
  optionalUsernameSchema,
} from "@/lib/validation";
import { rbacApi, usersApi } from "../api";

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

  const [selectedRoleId, setSelectedRoleId] = useState("");
  const [pwDialogOpen, setPwDialogOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);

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

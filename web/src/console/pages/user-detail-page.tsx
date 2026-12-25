import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate, useParams } from "react-router-dom";
import {
  ActionIconButton,
  BackButton,
  BaseDialog,
  Button,
  ConfirmDialog,
  Dialog,
  InlineLoading,
  Input,
  Label,
  LoadingButton,
  PageHeader,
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
import { rbacApi, usersApi } from "../api";

export function UserDetailPage() {
  const { id = "" } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [name, setName] = useState("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [emailVerified, setEmailVerified] = useState(false);
  const [phone, setPhone] = useState("");
  const [avatarUrl, setAvatarUrl] = useState("");
  const [selectedRoleId, setSelectedRoleId] = useState("");

  const [pwDialogOpen, setPwDialogOpen] = useState(false);
  const [newPassword, setNewPassword] = useState("");
  const [deleteOpen, setDeleteOpen] = useState(false);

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
    setName(user.name || "");
    setUsername(user.username || "");
    setEmail(user.email || "");
    setEmailVerified(user.emailVerified);
    setPhone(user.phone || "");
    setAvatarUrl(user.avatarUrl || "");
  }, [user]);

  const saveMutation = useMutation({
    mutationFn: () =>
      usersApi.update(id, {
        name: name.trim(),
        username: username.trim(),
        email: email.trim(),
        emailVerified: Boolean(email.trim()) && emailVerified,
        phone: phone.trim(),
        avatarUrl: avatarUrl.trim(),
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
    mutationFn: () => usersApi.updatePassword(id, newPassword),
    onSuccess: () => {
      setPwDialogOpen(false);
      setNewPassword("");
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
                onClick={() => setPwDialogOpen(true)}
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
                onClick={() => saveMutation.mutate()}
                className="h-9 px-4 rounded-xl text-xs font-semibold"
              >
                保存资料
              </LoadingButton>
            </div>
          }
        />
      </div>

      {/* Basic profile */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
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
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">显示名称</Label>
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">用户名</Label>
            <Input
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">邮箱</Label>
            <Input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">手机号</Label>
            <Input
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5 sm:col-span-2">
            <Label className="text-xs font-medium">头像 URL</Label>
            <Input
              value={avatarUrl}
              onChange={(e) => setAvatarUrl(e.target.value)}
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
        </div>

        <div className="flex items-center justify-between pt-2 border-t border-border/40">
          <div>
            <div className="text-sm font-medium">邮箱已验证 (email_verified)</div>
            <p className="text-xs text-muted-foreground">
              仅当本地与社交提供商同时标记已验证时才允许自动关联。
            </p>
          </div>
          <Switch
            checked={emailVerified}
            onCheckedChange={setEmailVerified}
          />
        </div>
      </div>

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

      <Dialog open={pwDialogOpen} onOpenChange={setPwDialogOpen}>
        <BaseDialog
          title="重置用户密码"
          description="新密码需符合全局安全策略，并以 Argon2id 加密保存。"
          footer={
            <>
              <Button
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => setPwDialogOpen(false)}
              >
                取消
              </Button>
              <LoadingButton
                size="sm"
                loading={pwMutation.isPending}
                disabled={!newPassword}
                onClick={() => pwMutation.mutate()}
                className="rounded-xl px-4"
              >
                确认重置
              </LoadingButton>
            </>
          }
        >
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">新密码</Label>
            <Input
              type="password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder="输入符合策略的新密码"
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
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

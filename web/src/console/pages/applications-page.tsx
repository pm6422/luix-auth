import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import {
  ActionIconButton,
  BaseDialog,
  Button,
  ConfirmDialog,
  Dialog,
  Input,
  Label,
  LoadingButton,
  PageHeader,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  SimpleTable,
  Textarea,
  getErrorMessage,
  type SimpleColumn,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  PenBoldDuotone,
  ServerBoldDuotone,
  TrashBin2BoldDuotone,
  Widget2BoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { CopyButton } from "@/components/copy-button";
import { StatusBadge } from "@/components/status-badge";
import { appTypeLabel, formatDateTime, splitLines } from "@/lib/format";
import { appsApi, type Application, type ApplicationSecretView } from "../api";

export function ApplicationsPage() {
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [createOpen, setCreateOpen] = useState(false);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [type, setType] = useState<Application["type"]>("traditional_web");
  const [redirectText, setRedirectText] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<Application | null>(null);
  const [createdSecret, setCreatedSecret] =
    useState<ApplicationSecretView | null>(null);

  const { data: apps = [], isLoading } = useQuery({
    queryKey: ["applications"],
    queryFn: appsApi.list,
  });

  const createMutation = useMutation({
    mutationFn: () =>
      appsApi.create({
        name: name.trim(),
        description: description.trim(),
        type,
        redirectUris: type === "m2m" ? [] : splitLines(redirectText),
        postLogoutRedirectUris: [],
        corsAllowedOrigins: [],
        idTokenTtlSec: 3600,
        refreshTokenTtlSec: 1209600,
        rotateRefreshToken: true,
        alwaysIssueRefreshToken: false,
        backchannelLogoutSessionRequired: false,
        brandingEnabled: false,
        accessControlEnabled: false,
      }),
    onSuccess: async (res) => {
      toast.success("应用已创建");
      setCreateOpen(false);
      setName("");
      setDescription("");
      setRedirectText("");
      await qc.invalidateQueries({ queryKey: ["applications"] });
      if (res.defaultSecret) {
        setCreatedSecret(res.defaultSecret);
      } else {
        navigate(`/applications/${res.application.id}`);
      }
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => appsApi.remove(id),
    onSuccess: async () => {
      toast.success("应用已删除");
      setDeleteTarget(null);
      await qc.invalidateQueries({ queryKey: ["applications"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleCreate = (e: FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    createMutation.mutate();
  };

  const columns: SimpleColumn<Application>[] = [
    {
      key: "name",
      header: "应用",
      cell: (row) => (
        <div className="flex items-center gap-3 min-w-0">
          <div className="size-9 rounded-xl bg-muted/60 flex items-center justify-center shrink-0 text-foreground">
            {row.type === "m2m" ? (
              <ServerBoldDuotone size={18} />
            ) : (
              <Widget2BoldDuotone size={18} />
            )}
          </div>
          <div className="min-w-0">
            <button
              type="button"
              onClick={() => navigate(`/applications/${row.id}`)}
              className="text-sm font-semibold text-foreground hover:underline truncate block text-left"
            >
              {row.name}
            </button>
            <div className="text-xs text-muted-foreground truncate">
              {appTypeLabel(row.type)}
            </div>
          </div>
        </div>
      ),
    },
    {
      key: "id",
      header: "App ID",
      cell: (row) => (
        <div className="inline-flex items-center gap-1">
          <code className="text-xs font-mono text-muted-foreground">
            {row.id}
          </code>
          <CopyButton value={row.id} label="复制 App ID" />
        </div>
      ),
    },
    {
      key: "flags",
      header: "特性",
      cell: (row) => (
        <div className="flex flex-wrap items-center gap-1.5">
          {row.accessControlEnabled && (
            <StatusBadge tone="amber">访问控制</StatusBadge>
          )}
          {row.brandingEnabled && <StatusBadge tone="blue">独立品牌</StatusBadge>}
          {!row.accessControlEnabled && !row.brandingEnabled && (
            <StatusBadge tone="neutral">默认</StatusBadge>
          )}
        </div>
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
    {
      key: "actions",
      header: "操作",
      align: "right",
      cell: (row) => (
        <div className="flex items-center justify-end gap-1">
          <ActionIconButton
            label="编辑"
            onClick={() => navigate(`/applications/${row.id}`)}
          >
            <PenBoldDuotone size={16} />
          </ActionIconButton>
          <ActionIconButton label="删除" onClick={() => setDeleteTarget(row)}>
            <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
          </ActionIconButton>
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="全部应用"
        description="管理接入 OIDC 的 Web、SPA、原生及机器对机器 (M2M) 应用。"
        actions={
          <Button
            size="sm"
            onClick={() => setCreateOpen(true)}
            className="gap-1.5 rounded-xl"
          >
            <AddCircleLinear size={16} />
            <span>创建应用</span>
          </Button>
        }
      />

      <SimpleTable
        columns={columns}
        data={apps}
        loading={isLoading}
        emptyText="尚未创建任何应用，点击「创建应用」开始接入。"
        rowKey={(row) => row.id}
        renderMobileCard={(row) => (
          <div className="space-y-3">
            <div className="flex items-start justify-between gap-3">
              <button
                type="button"
                onClick={() => navigate(`/applications/${row.id}`)}
                className="min-w-0 text-left space-y-0.5"
              >
                <div className="text-sm font-semibold text-foreground truncate">
                  {row.name}
                </div>
                <div className="text-xs text-muted-foreground">
                  {appTypeLabel(row.type)}
                </div>
              </button>
              <div className="flex items-center gap-1 shrink-0">
                <ActionIconButton
                  label="编辑"
                  onClick={() => navigate(`/applications/${row.id}`)}
                >
                  <PenBoldDuotone size={16} />
                </ActionIconButton>
                <ActionIconButton
                  label="删除"
                  onClick={() => setDeleteTarget(row)}
                >
                  <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
                </ActionIconButton>
              </div>
            </div>
            <div className="flex items-center gap-1 text-xs font-mono text-muted-foreground">
              <span className="truncate">{row.id}</span>
              <CopyButton value={row.id} label="复制 App ID" />
            </div>
          </div>
        )}
      />

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <BaseDialog
          title="创建应用"
          description="选择应用类型后系统会自动生成唯一的 client_id。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => setCreateOpen(false)}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="create-app-form"
                size="sm"
                loading={createMutation.isPending}
                className="rounded-xl px-4"
              >
                创建
              </LoadingButton>
            </>
          }
        >
          <form
            id="create-app-form"
            onSubmit={handleCreate}
            className="space-y-4"
          >
            <div className="space-y-1.5">
              <Label htmlFor="app-name" className="text-xs font-medium">
                应用名称
              </Label>
              <Input
                id="app-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="例如：luix-read"
                required
                className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
              />
            </div>

            <div className="space-y-1.5">
              <Label className="text-xs font-medium">应用类型</Label>
              <Select
                value={type}
                onValueChange={(v) => setType(v as Application["type"])}
              >
                <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="traditional_web">
                    传统 Web 应用（机密客户端）
                  </SelectItem>
                  <SelectItem value="spa">单页应用 SPA（强制 PKCE）</SelectItem>
                  <SelectItem value="native">原生应用（强制 PKCE）</SelectItem>
                  <SelectItem value="m2m">机器对机器 M2M</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="app-desc" className="text-xs font-medium">
                描述（可选）
              </Label>
              <Input
                id="app-desc"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="简要说明用途"
                className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
              />
            </div>

            {type !== "m2m" && (
              <div className="space-y-1.5">
                <Label htmlFor="app-redirects" className="text-xs font-medium">
                  回调地址 Redirect URIs（每行一个）
                </Label>
                <Textarea
                  id="app-redirects"
                  rows={3}
                  value={redirectText}
                  onChange={(e) => setRedirectText(e.target.value)}
                  placeholder="https://read.example.com/callback"
                  className="rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                />
              </div>
            )}
          </form>
        </BaseDialog>
      </Dialog>

      <Dialog
        open={Boolean(createdSecret)}
        onOpenChange={(open) => {
          if (!open && createdSecret) {
            const appId = createdSecret.applicationId;
            setCreatedSecret(null);
            navigate(`/applications/${appId}`);
          }
        }}
      >
        {createdSecret && (
          <BaseDialog
            title="应用密钥已生成"
            description="请妥善保存以下 client_id 与初始 client_secret，稍后也可在应用详情中查看或轮换。"
            footer={
              <Button
                size="sm"
                className="rounded-xl px-4"
                onClick={() => {
                  const appId = createdSecret.applicationId;
                  setCreatedSecret(null);
                  navigate(`/applications/${appId}`);
                }}
              >
                前往应用详情
              </Button>
            }
          >
            <div className="space-y-3">
              <div className="rounded-xl bg-muted/40 p-3 flex items-center justify-between gap-2">
                <div className="min-w-0">
                  <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    App ID (client_id)
                  </div>
                  <code className="text-xs font-mono break-all">
                    {createdSecret.applicationId}
                  </code>
                </div>
                <CopyButton value={createdSecret.applicationId} />
              </div>
              <div className="rounded-xl bg-muted/40 p-3 flex items-center justify-between gap-2">
                <div className="min-w-0">
                  <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    App Secret (client_secret)
                  </div>
                  <code className="text-xs font-mono break-all">
                    {createdSecret.value}
                  </code>
                </div>
                <CopyButton value={createdSecret.value} />
              </div>
            </div>
          </BaseDialog>
        )}
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title="删除应用"
        message={`确认删除应用「${deleteTarget?.name ?? ""}」？相关密钥与访问规则将被移除，已注册用户不会被删除。`}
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

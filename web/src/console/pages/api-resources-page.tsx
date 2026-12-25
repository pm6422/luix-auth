import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ActionIconButton,
  BaseDialog,
  Button,
  ConfirmDialog,
  Dialog,
  InlineLoading,
  Input,
  Label,
  LoadingButton,
  PageHeader,
  getErrorMessage,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  KeyMinimalisticBoldDuotone,
  TrashBin2BoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { CopyButton } from "@/components/copy-button";
import { StatusBadge } from "@/components/status-badge";
import { rbacApi, type ApiResource } from "../api";

export function ApiResourcesPage() {
  const qc = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [name, setName] = useState("");
  const [indicator, setIndicator] = useState("");
  const [ttlSec, setTtlSec] = useState(3600);
  const [scopeTarget, setScopeTarget] = useState<ApiResource | null>(null);
  const [scopeName, setScopeName] = useState("");
  const [scopeDesc, setScopeDesc] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<ApiResource | null>(null);

  const { data: resources = [], isLoading } = useQuery({
    queryKey: ["resources"],
    queryFn: rbacApi.listResources,
  });

  const { data: scopes = [] } = useQuery({
    queryKey: ["resources", scopeTarget?.id, "scopes"],
    queryFn: () => rbacApi.listScopes(scopeTarget!.id),
    enabled: Boolean(scopeTarget),
  });

  const createResMutation = useMutation({
    mutationFn: () =>
      rbacApi.createResource({
        name: name.trim(),
        indicator: indicator.trim(),
        accessTokenTtlSec: ttlSec || 3600,
      }),
    onSuccess: async () => {
      toast.success("API 资源已创建");
      setCreateOpen(false);
      setName("");
      setIndicator("");
      await qc.invalidateQueries({ queryKey: ["resources"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteResMutation = useMutation({
    mutationFn: (id: string) => rbacApi.deleteResource(id),
    onSuccess: async () => {
      toast.success("API 资源已删除");
      setDeleteTarget(null);
      await qc.invalidateQueries({ queryKey: ["resources"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const createScopeMutation = useMutation({
    mutationFn: () =>
      rbacApi.createScope(scopeTarget!.id, {
        name: scopeName.trim(),
        description: scopeDesc.trim(),
      }),
    onSuccess: async () => {
      setScopeName("");
      setScopeDesc("");
      toast.success("权限点已添加");
      await qc.invalidateQueries({
        queryKey: ["resources", scopeTarget?.id, "scopes"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteScopeMutation = useMutation({
    mutationFn: (scopeId: string) =>
      rbacApi.deleteScope(scopeTarget!.id, scopeId),
    onSuccess: async () => {
      toast.success("权限点已删除");
      await qc.invalidateQueries({
        queryKey: ["resources", scopeTarget?.id, "scopes"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleCreate = (e: FormEvent) => {
    e.preventDefault();
    createResMutation.mutate();
  };

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="API 资源"
        description="管理受保护的 RFC 8707 资源标识符 (Indicator) 与权限点 (Scopes)。"
        actions={
          <Button
            size="sm"
            onClick={() => setCreateOpen(true)}
            className="gap-1.5 rounded-xl"
          >
            <AddCircleLinear size={16} />
            <span>创建 API 资源</span>
          </Button>
        }
      />

      {isLoading ? (
        <div className="py-16 flex justify-center">
          <InlineLoading text="正在加载 API 资源..." />
        </div>
      ) : (
        <div className="space-y-3">
          {resources.map((res) => (
            <div
              key={res.id}
              className="rounded-2xl bg-card border border-border/50 p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
            >
              <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-bold">{res.name}</span>
                  {res.isBuiltin && <StatusBadge tone="blue">内置</StatusBadge>}
                  <StatusBadge tone="neutral" className="tabular-nums">
                    TTL {res.accessTokenTtlSec}s
                  </StatusBadge>
                </div>
                <div className="inline-flex items-center gap-1 max-w-full">
                  <code className="text-xs font-mono text-muted-foreground truncate">
                    {res.indicator}
                  </code>
                  <CopyButton value={res.indicator} label="复制 Indicator" />
                </div>
              </div>

              <div className="flex items-center gap-2 shrink-0">
                <Button
                  variant="secondary"
                  size="sm"
                  className="rounded-xl text-xs gap-1.5 h-8"
                  onClick={() => setScopeTarget(res)}
                >
                  <KeyMinimalisticBoldDuotone size={14} />
                  <span>管理权限点</span>
                </Button>
                {!res.isBuiltin && (
                  <ActionIconButton
                    label="删除"
                    onClick={() => setDeleteTarget(res)}
                  >
                    <TrashBin2BoldDuotone
                      size={16}
                      className="text-rose-500!"
                    />
                  </ActionIconButton>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Create API resource */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <BaseDialog
          title="创建 API 资源"
          description="Indicator 需为全局唯一的 URI 标识符，M2M 令牌换取时通过 resource 参数指定。"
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
                form="create-resource-form"
                size="sm"
                loading={createResMutation.isPending}
                className="rounded-xl px-4"
              >
                创建
              </LoadingButton>
            </>
          }
        >
          <form
            id="create-resource-form"
            onSubmit={handleCreate}
            className="space-y-4"
          >
            <div className="space-y-1.5">
              <Label className="text-xs font-medium">资源名称</Label>
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="例如：Scheduler API"
                required
                className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs font-medium">Resource Indicator</Label>
              <Input
                value={indicator}
                onChange={(e) => setIndicator(e.target.value)}
                placeholder="https://api.example.com"
                required
                className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
              />
            </div>
            <div className="space-y-1.5">
              <Label className="text-xs font-medium">
                Access Token 有效期（秒）
              </Label>
              <Input
                type="number"
                min={60}
                value={ttlSec}
                onChange={(e) => setTtlSec(Number(e.target.value) || 3600)}
                className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
              />
            </div>
          </form>
        </BaseDialog>
      </Dialog>

      {/* Manage permissions */}
      <Dialog
        open={Boolean(scopeTarget)}
        onOpenChange={(open) => !open && setScopeTarget(null)}
      >
        {scopeTarget && (
          <BaseDialog
            title={`权限点 · ${scopeTarget.name}`}
            description={scopeTarget.indicator}
            footer={
              <Button
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => setScopeTarget(null)}
              >
                关闭
              </Button>
            }
          >
            <div className="space-y-4">
              <div className="grid gap-2 sm:grid-cols-[1fr_1fr_auto] items-end">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">Scope 名称</Label>
                  <Input
                    value={scopeName}
                    onChange={(e) => setScopeName(e.target.value)}
                    placeholder="read:jobs"
                    className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                  />
                </div>
                <div className="space-y-1">
                  <Label className="text-xs font-medium">描述</Label>
                  <Input
                    value={scopeDesc}
                    onChange={(e) => setScopeDesc(e.target.value)}
                    placeholder="读取任务列表"
                    className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                  />
                </div>
                <LoadingButton
                  size="sm"
                  loading={createScopeMutation.isPending}
                  disabled={!scopeName.trim()}
                  onClick={() => createScopeMutation.mutate()}
                  className="h-9 px-3 rounded-xl text-xs"
                >
                  添加
                </LoadingButton>
              </div>

              <div className="divide-y divide-border/40">
                {scopes.map((s) => (
                  <div
                    key={s.id}
                    className="py-2.5 flex items-center justify-between gap-2"
                  >
                    <div>
                      <code className="text-xs font-mono font-semibold">
                        {s.name}
                      </code>
                      <div className="text-[11px] text-muted-foreground">
                        {s.description || "无描述"}
                      </div>
                    </div>
                    <ActionIconButton
                      label="删除权限点"
                      onClick={() => deleteScopeMutation.mutate(s.id)}
                    >
                      <TrashBin2BoldDuotone
                        size={15}
                        className="text-rose-500!"
                      />
                    </ActionIconButton>
                  </div>
                ))}
                {scopes.length === 0 && (
                  <p className="py-6 text-center text-xs text-muted-foreground">
                    暂无权限点。
                  </p>
                )}
              </div>
            </div>
          </BaseDialog>
        )}
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title="删除 API 资源"
        message={`确认删除资源「${deleteTarget?.name ?? ""}」及其全部权限点？`}
        confirmText="删除"
        variant="destructive"
        onClickYes={async () => {
          if (deleteTarget) {
            await deleteResMutation.mutateAsync(deleteTarget.id);
          }
        }}
      >
        <span className="hidden" />
      </ConfirmDialog>
    </div>
  );
}

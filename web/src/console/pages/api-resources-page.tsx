import { useState } from "react";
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
import {
  intStringSchema,
  optionalTrimmedMax,
  requiredTrimmed,
  resourceIndicatorSchema,
  scopeNameSchema,
} from "@/lib/validation";
import { rbacApi, type ApiResource } from "../api";

const createResourceSchema = z.object({
  name: requiredTrimmed("请输入资源名称", 100),
  indicator: resourceIndicatorSchema,
  ttlSec: intStringSchema(60, 86400, "Access Token 有效期"),
});

type CreateResourceFormValues = z.infer<typeof createResourceSchema>;

const EMPTY_RESOURCE: CreateResourceFormValues = {
  name: "",
  indicator: "",
  ttlSec: "3600",
};

const createScopeSchema = z.object({
  name: scopeNameSchema,
  description: optionalTrimmedMax(200, "描述"),
});

type CreateScopeFormValues = z.infer<typeof createScopeSchema>;

const EMPTY_SCOPE: CreateScopeFormValues = {
  name: "",
  description: "",
};

export function ApiResourcesPage() {
  const qc = useQueryClient();
  const [createOpen, setCreateOpen] = useState(false);
  const [scopeTarget, setScopeTarget] = useState<ApiResource | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<ApiResource | null>(null);

  const resourceForm = useForm<CreateResourceFormValues>({
    resolver: zodResolver(createResourceSchema),
    mode: "onTouched",
    defaultValues: EMPTY_RESOURCE,
  });

  const scopeForm = useForm<CreateScopeFormValues>({
    resolver: zodResolver(createScopeSchema),
    mode: "onTouched",
    defaultValues: EMPTY_SCOPE,
  });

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
    mutationFn: (values: CreateResourceFormValues) =>
      rbacApi.createResource({
        name: values.name.trim(),
        indicator: values.indicator.trim(),
        accessTokenTtlSec: Number(values.ttlSec.trim()),
      }),
    onSuccess: async () => {
      toast.success("API 资源已创建");
      setCreateOpen(false);
      resourceForm.reset(EMPTY_RESOURCE);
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
    mutationFn: (values: CreateScopeFormValues) =>
      rbacApi.createScope(scopeTarget!.id, {
        name: values.name.trim(),
        description: values.description.trim(),
      }),
    onSuccess: async () => {
      scopeForm.reset(EMPTY_SCOPE);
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

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="API 资源"
        description="管理受保护的 RFC 8707 资源标识符 (Indicator) 与权限点 (Scopes)。"
        actions={
          <Button
            size="sm"
            onClick={() => {
              resourceForm.reset(EMPTY_RESOURCE);
              setCreateOpen(true);
            }}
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
                  onClick={() => {
                    scopeForm.reset(EMPTY_SCOPE);
                    setScopeTarget(res);
                  }}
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
      <Dialog
        open={createOpen}
        onOpenChange={(open) => {
          setCreateOpen(open);
          if (!open) resourceForm.reset(EMPTY_RESOURCE);
        }}
      >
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
                onClick={() => {
                  setCreateOpen(false);
                  resourceForm.reset(EMPTY_RESOURCE);
                }}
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
          <Form {...resourceForm}>
            <form
              id="create-resource-form"
              noValidate
              onSubmit={resourceForm.handleSubmit((values) =>
                createResMutation.mutate(values),
              )}
              className="space-y-4"
            >
              <FormField
                control={resourceForm.control}
                name="name"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      资源名称
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        placeholder="例如：Scheduler API"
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
                control={resourceForm.control}
                name="indicator"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      Resource Indicator
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        placeholder="https://api.example.com"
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
                control={resourceForm.control}
                name="ttlSec"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      Access Token 有效期（秒）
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
            </form>
          </Form>
        </BaseDialog>
      </Dialog>

      {/* Manage permissions */}
      <Dialog
        open={Boolean(scopeTarget)}
        onOpenChange={(open) => {
          if (!open) {
            setScopeTarget(null);
            scopeForm.reset(EMPTY_SCOPE);
          }
        }}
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
                onClick={() => {
                  setScopeTarget(null);
                  scopeForm.reset(EMPTY_SCOPE);
                }}
              >
                关闭
              </Button>
            }
          >
            <div className="space-y-4">
              <Form {...scopeForm}>
                <form
                  noValidate
                  onSubmit={scopeForm.handleSubmit((values) =>
                    createScopeMutation.mutate(values),
                  )}
                  className="grid gap-2 sm:grid-cols-[1fr_1fr_auto] items-start"
                >
                  <FormField
                    control={scopeForm.control}
                    name="name"
                    render={({ field, fieldState }) => (
                      <FormItem className="space-y-1">
                        <RequiredFormLabel
                          required
                          className="text-xs font-medium"
                        >
                          Scope 名称
                        </RequiredFormLabel>
                        <FormControl>
                          <Input
                            placeholder="read:jobs"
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
                    control={scopeForm.control}
                    name="description"
                    render={({ field, fieldState }) => (
                      <FormItem className="space-y-1">
                        <FormLabel className="text-xs font-medium">
                          描述
                        </FormLabel>
                        <FormControl>
                          <Input
                            placeholder="读取任务列表"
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
                    loading={createScopeMutation.isPending}
                    className="h-9 px-3 rounded-xl text-xs sm:mt-5"
                  >
                    添加
                  </LoadingButton>
                </form>
              </Form>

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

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
  SimpleTable,
  getErrorMessage,
  type SimpleColumn,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  KeyMinimalisticBoldDuotone,
  TrashBin2BoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import { formatDateTime } from "@/lib/format";
import { optionalTrimmedMax, roleNameSchema } from "@/lib/validation";
import { rbacApi, type Role } from "../api";

const createRoleSchema = z.object({
  type: z.enum(["user", "m2m"]),
  name: roleNameSchema,
  description: optionalTrimmedMax(200, "描述"),
});

type CreateRoleFormValues = z.infer<typeof createRoleSchema>;

const EMPTY_ROLE: CreateRoleFormValues = {
  type: "user",
  name: "",
  description: "",
};

export function RolesPage() {
  const qc = useQueryClient();
  const [filterType, setFilterType] = useState<"all" | "user" | "m2m">("all");
  const [createOpen, setCreateOpen] = useState(false);

  const [scopeRole, setScopeRole] = useState<Role | null>(null);
  const [selectedResId, setSelectedResId] = useState("");
  const [selectedScopeId, setSelectedScopeId] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<Role | null>(null);

  const form = useForm<CreateRoleFormValues>({
    resolver: zodResolver(createRoleSchema),
    mode: "onTouched",
    defaultValues: EMPTY_ROLE,
  });

  const { data: roles = [], isLoading } = useQuery({
    queryKey: ["roles", filterType],
    queryFn: () => rbacApi.listRoles(filterType === "all" ? "" : filterType),
  });

  const { data: resources = [] } = useQuery({
    queryKey: ["resources"],
    queryFn: rbacApi.listResources,
    enabled: Boolean(scopeRole),
  });

  const { data: availableScopes = [] } = useQuery({
    queryKey: ["resources", selectedResId, "scopes"],
    queryFn: () => rbacApi.listScopes(selectedResId),
    enabled: Boolean(scopeRole && selectedResId),
  });

  const { data: roleScopes = [] } = useQuery({
    queryKey: ["roles", scopeRole?.id, "scopes"],
    queryFn: () => rbacApi.listRoleScopes(scopeRole!.id),
    enabled: Boolean(scopeRole),
  });

  const createMutation = useMutation({
    mutationFn: (values: CreateRoleFormValues) =>
      rbacApi.createRole({
        name: values.name.trim(),
        description: values.description.trim(),
        type: values.type,
      }),
    onSuccess: async () => {
      toast.success("角色已创建");
      setCreateOpen(false);
      form.reset(EMPTY_ROLE);
      await qc.invalidateQueries({ queryKey: ["roles"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => rbacApi.deleteRole(id),
    onSuccess: async () => {
      toast.success("角色已删除");
      setDeleteTarget(null);
      await qc.invalidateQueries({ queryKey: ["roles"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const addScopeMutation = useMutation({
    mutationFn: () => rbacApi.addRoleScope(scopeRole!.id, selectedScopeId),
    onSuccess: async () => {
      setSelectedScopeId("");
      toast.success("权限已绑定");
      await qc.invalidateQueries({
        queryKey: ["roles", scopeRole?.id, "scopes"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const removeScopeMutation = useMutation({
    mutationFn: (scopeId: string) =>
      rbacApi.removeRoleScope(scopeRole!.id, scopeId),
    onSuccess: async () => {
      toast.success("权限已解绑");
      await qc.invalidateQueries({
        queryKey: ["roles", scopeRole?.id, "scopes"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const columns: SimpleColumn<Role>[] = [
    {
      key: "name",
      header: "角色名称",
      cell: (row) => (
        <div className="space-y-0.5">
          <div className="text-sm font-semibold">{row.name}</div>
          <div className="text-xs text-muted-foreground">
            {row.description || "无描述"}
          </div>
        </div>
      ),
    },
    {
      key: "type",
      header: "类型",
      cell: (row) => (
        <StatusBadge tone={row.type === "m2m" ? "blue" : "neutral"}>
          {row.type === "m2m" ? "M2M 角色" : "用户角色"}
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
    {
      key: "actions",
      header: "操作",
      align: "right",
      cell: (row) => (
        <div className="flex items-center justify-end gap-1.5">
          <Button
            variant="secondary"
            size="sm"
            className="h-8 rounded-xl text-xs gap-1"
            onClick={() => {
              setScopeRole(row);
              setSelectedResId("");
              setSelectedScopeId("");
            }}
          >
            <KeyMinimalisticBoldDuotone size={14} />
            <span>权限</span>
          </Button>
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
        title="角色"
        description="创建用户角色（如 dozzle_all）与 M2M 应用角色并绑定 API 权限点。"
        actions={
          <Button
            size="sm"
            onClick={() => {
              form.reset(EMPTY_ROLE);
              setCreateOpen(true);
            }}
            className="gap-1.5 rounded-xl"
          >
            <AddCircleLinear size={16} />
            <span>创建角色</span>
          </Button>
        }
      />

      <SegmentedTabs
        items={[
          { key: "all", label: "全部" },
          { key: "user", label: "用户角色" },
          { key: "m2m", label: "M2M 角色" },
        ]}
        value={filterType}
        onChange={setFilterType}
      />

      <SimpleTable
        columns={columns}
        data={roles}
        loading={isLoading}
        emptyText="暂无符合条件的角色。"
        rowKey={(row) => row.id}
        renderMobileCard={(row) => (
          <div className="space-y-3">
            <div className="flex items-start justify-between gap-2">
              <div>
                <div className="text-sm font-semibold">{row.name}</div>
                <div className="text-xs text-muted-foreground">
                  {row.description || "无描述"}
                </div>
              </div>
              <StatusBadge tone={row.type === "m2m" ? "blue" : "neutral"}>
                {row.type === "m2m" ? "M2M" : "用户"}
              </StatusBadge>
            </div>
            <div className="flex items-center justify-end gap-1.5 pt-2 border-t border-border/40">
              <Button
                variant="secondary"
                size="sm"
                className="h-8 rounded-xl text-xs"
                onClick={() => setScopeRole(row)}
              >
                管理权限
              </Button>
              <ActionIconButton
                label="删除"
                onClick={() => setDeleteTarget(row)}
              >
                <TrashBin2BoldDuotone size={16} className="text-rose-500!" />
              </ActionIconButton>
            </div>
          </div>
        )}
      />

      {/* Create role */}
      <Dialog
        open={createOpen}
        onOpenChange={(open) => {
          setCreateOpen(open);
          if (!open) form.reset(EMPTY_ROLE);
        }}
      >
        <BaseDialog
          title="创建角色"
          description="用户角色会注入 ID Token 的 roles 声明；M2M 角色用于授权 client_credentials。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => {
                  setCreateOpen(false);
                  form.reset(EMPTY_ROLE);
                }}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="create-role-form"
                size="sm"
                loading={createMutation.isPending}
                className="rounded-xl px-4"
              >
                创建
              </LoadingButton>
            </>
          }
        >
          <Form {...form}>
            <form
              id="create-role-form"
              noValidate
              onSubmit={form.handleSubmit((values) =>
                createMutation.mutate(values),
              )}
              className="space-y-4"
            >
              <FormField
                control={form.control}
                name="type"
                render={({ field }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      角色类型
                    </FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="user">用户角色</SelectItem>
                        <SelectItem value="m2m">M2M 角色</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="name"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      required
                      className="text-xs font-medium"
                    >
                      角色名称
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        placeholder="例如：dozzle_all"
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
                name="description"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      描述（可选）
                    </FormLabel>
                    <FormControl>
                      <Input
                        placeholder="角色说明"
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

      {/* Bind permissions */}
      <Dialog
        open={Boolean(scopeRole)}
        onOpenChange={(open) => !open && setScopeRole(null)}
      >
        {scopeRole && (
          <BaseDialog
            title={`角色权限 · ${scopeRole.name}`}
            description="为该角色绑定 API 资源下的权限点 (Scopes)。"
            footer={
              <Button
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => setScopeRole(null)}
              >
                关闭
              </Button>
            }
          >
            <div className="space-y-4">
              <div className="grid gap-2 sm:grid-cols-[1fr_1fr_auto] items-end">
                <div className="space-y-1">
                  <Label className="text-xs font-medium">API 资源</Label>
                  <Select
                    value={selectedResId}
                    onValueChange={(v) => {
                      setSelectedResId(v);
                      setSelectedScopeId("");
                    }}
                  >
                    <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                      <SelectValue placeholder="选择资源" />
                    </SelectTrigger>
                    <SelectContent>
                      {resources.map((r) => (
                        <SelectItem key={r.id} value={r.id}>
                          {r.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-1">
                  <Label className="text-xs font-medium">权限点</Label>
                  <Select
                    value={selectedScopeId}
                    onValueChange={setSelectedScopeId}
                    disabled={!selectedResId}
                  >
                    <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                      <SelectValue placeholder="选择 Scope" />
                    </SelectTrigger>
                    <SelectContent>
                      {availableScopes.map((s) => (
                        <SelectItem key={s.id} value={s.id}>
                          {s.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
                <LoadingButton
                  size="sm"
                  loading={addScopeMutation.isPending}
                  disabled={!selectedScopeId}
                  onClick={() => addScopeMutation.mutate()}
                  className="h-9 px-3 rounded-xl text-xs"
                >
                  绑定
                </LoadingButton>
              </div>

              <div className="divide-y divide-border/40">
                {roleScopes.map((rs) => (
                  <div
                    key={rs.id}
                    className="py-2.5 flex items-center justify-between gap-2"
                  >
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <code className="text-xs font-mono font-semibold">
                          {rs.name}
                        </code>
                        <StatusBadge tone="neutral">
                          {rs.resourceName}
                        </StatusBadge>
                      </div>
                      <div className="text-[11px] text-muted-foreground truncate">
                        {rs.resourceIndicator}
                      </div>
                    </div>
                    <ActionIconButton
                      label="解绑"
                      onClick={() => removeScopeMutation.mutate(rs.id)}
                    >
                      <TrashBin2BoldDuotone
                        size={15}
                        className="text-rose-500!"
                      />
                    </ActionIconButton>
                  </div>
                ))}
                {roleScopes.length === 0 && (
                  <p className="py-6 text-center text-xs text-muted-foreground">
                    尚未绑定任何权限点。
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
        title="删除角色"
        message={`确认删除角色「${deleteTarget?.name ?? ""}」？`}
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

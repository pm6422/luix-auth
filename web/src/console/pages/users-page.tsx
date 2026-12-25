import { useState, type FormEvent } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { useNavigate } from "react-router-dom";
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
  LoadingButton,
  PageHeader,
  SimpleTable,
  Switch,
  getErrorMessage,
  type SimpleColumn,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  PenBoldDuotone,
  TrashBin2BoldDuotone,
  UserBoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { StatusBadge } from "@/components/status-badge";
import { formatDateTime } from "@/lib/format";
import {
  optionalEmailSchema,
  optionalTrimmedMax,
  optionalUsernameSchema,
} from "@/lib/validation";
import { usersApi, type UserView } from "../api";

const createUserSchema = z
  .object({
    name: optionalTrimmedMax(100, "显示名称"),
    username: optionalUsernameSchema,
    email: optionalEmailSchema,
    emailVerified: z.boolean(),
    password: z
      .string()
      .refine(
        (v) => v.length === 0 || (v.length >= 6 && v.length <= 128),
        "密码长度需为 6–128 位字符",
      ),
  })
  .superRefine((values, ctx) => {
    if (
      !values.name.trim() &&
      !values.username.trim() &&
      !values.email.trim()
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["name"],
        message: "显示名称、用户名和邮箱至少填写一项",
      });
    }
  });

type CreateUserFormValues = z.infer<typeof createUserSchema>;

const EMPTY_CREATE_USER: CreateUserFormValues = {
  name: "",
  username: "",
  email: "",
  emailVerified: true,
  password: "",
};

export function UsersPage() {
  const navigate = useNavigate();
  const qc = useQueryClient();

  const [searchInput, setSearchInput] = useState("");
  const [query, setQuery] = useState("");
  const [offset, setOffset] = useState(0);
  const limit = 20;

  const [createOpen, setCreateOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<UserView | null>(null);

  const form = useForm<CreateUserFormValues>({
    resolver: zodResolver(createUserSchema),
    mode: "onTouched",
    defaultValues: EMPTY_CREATE_USER,
  });

  const { data, isLoading } = useQuery({
    queryKey: ["users", query, limit, offset],
    queryFn: () => usersApi.list(query, limit, offset),
  });

  const users = data?.items ?? [];
  const total = data?.total ?? 0;

  const createMutation = useMutation({
    mutationFn: (values: CreateUserFormValues) =>
      usersApi.create({
        name: values.name.trim() || undefined,
        username: values.username.trim() || undefined,
        email: values.email.trim() || undefined,
        emailVerified: Boolean(values.email.trim()) && values.emailVerified,
        password: values.password || undefined,
      }),
    onSuccess: async (u) => {
      toast.success("用户已创建");
      setCreateOpen(false);
      form.reset(EMPTY_CREATE_USER);
      await qc.invalidateQueries({ queryKey: ["users"] });
      navigate(`/users/${u.id}`);
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => usersApi.remove(id),
    onSuccess: async () => {
      toast.success("用户已删除");
      setDeleteTarget(null);
      await qc.invalidateQueries({ queryKey: ["users"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const columns: SimpleColumn<UserView>[] = [
    {
      key: "user",
      header: "用户",
      cell: (row) => (
        <div className="flex items-center gap-3 min-w-0">
          {row.avatarUrl ? (
            <img
              src={row.avatarUrl}
              alt=""
              referrerPolicy="no-referrer"
              className="size-9 rounded-full object-cover shrink-0"
            />
          ) : (
            <div className="size-9 rounded-full bg-muted flex items-center justify-center shrink-0 text-muted-foreground">
              <UserBoldDuotone size={18} />
            </div>
          )}
          <div className="min-w-0">
            <button
              type="button"
              onClick={() => navigate(`/users/${row.id}`)}
              className="text-sm font-semibold text-foreground hover:underline truncate block text-left"
            >
              {row.name || row.username || row.email || row.id}
            </button>
            <div className="text-xs text-muted-foreground truncate">
              {row.email || row.username || row.id}
            </div>
          </div>
        </div>
      ),
    },
    {
      key: "status",
      header: "状态",
      cell: (row) => (
        <div className="flex flex-wrap items-center gap-1.5">
          <StatusBadge tone={row.suspended ? "rose" : "emerald"}>
            {row.suspended ? "已禁用" : "正常"}
          </StatusBadge>
          {row.email && (
            <StatusBadge tone={row.emailVerified ? "blue" : "amber"}>
              {row.emailVerified ? "邮箱已验" : "邮箱未验"}
            </StatusBadge>
          )}
        </div>
      ),
    },
    {
      key: "lastSignInAt",
      header: "最后登录",
      cell: (row) => (
        <span className="text-xs text-muted-foreground tabular-nums">
          {formatDateTime(row.lastSignInAt)}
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
            onClick={() => navigate(`/users/${row.id}`)}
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

  const handleSearch = (e: FormEvent) => {
    e.preventDefault();
    setOffset(0);
    setQuery(searchInput.trim());
  };

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="用户管理"
        description={`共 ${total} 位终端用户，支持预建已验证邮箱账号以便首次社交登录自动关联。`}
        actions={
          <Button
            size="sm"
            onClick={() => {
              form.reset(EMPTY_CREATE_USER);
              setCreateOpen(true);
            }}
            className="gap-1.5 rounded-xl"
          >
            <AddCircleLinear size={16} />
            <span>添加用户</span>
          </Button>
        }
      />

      <form
        noValidate
        onSubmit={handleSearch}
        className="flex items-center gap-2 max-w-md"
      >
        <Input
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          placeholder="按姓名、邮箱、用户名或 ID 搜索"
          className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
        />
        <Button
          type="submit"
          variant="secondary"
          size="sm"
          className="rounded-xl h-9 px-4"
        >
          搜索
        </Button>
      </form>

      <SimpleTable
        columns={columns}
        data={users}
        loading={isLoading}
        emptyText="未找到匹配的用户。"
        rowKey={(row) => row.id}
        renderMobileCard={(row) => (
          <div className="space-y-3">
            <div className="flex items-start justify-between gap-2">
              <button
                type="button"
                onClick={() => navigate(`/users/${row.id}`)}
                className="min-w-0 text-left space-y-0.5"
              >
                <div className="text-sm font-semibold truncate">
                  {row.name || row.username || row.email || row.id}
                </div>
                <div className="text-xs text-muted-foreground truncate">
                  {row.email || row.username || row.id}
                </div>
              </button>
              <StatusBadge tone={row.suspended ? "rose" : "emerald"}>
                {row.suspended ? "禁用" : "正常"}
              </StatusBadge>
            </div>
            <div className="flex items-center justify-between pt-2 border-t border-border/40">
              <span className="text-[11px] text-muted-foreground tabular-nums">
                {formatDateTime(row.lastSignInAt)}
              </span>
              <div className="flex items-center gap-1">
                <ActionIconButton
                  label="编辑"
                  onClick={() => navigate(`/users/${row.id}`)}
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
          </div>
        )}
      />

      {total > limit && (
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <span className="tabular-nums">
            第 {offset + 1}–{Math.min(offset + limit, total)} 条 / 共 {total} 条
          </span>
          <div className="flex items-center gap-2">
            <Button
              variant="secondary"
              size="sm"
              className="rounded-xl h-8"
              disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - limit))}
            >
              上一页
            </Button>
            <Button
              variant="secondary"
              size="sm"
              className="rounded-xl h-8"
              disabled={offset + limit >= total}
              onClick={() => setOffset(offset + limit)}
            >
              下一页
            </Button>
          </div>
        </div>
      )}

      {/* Create user */}
      <Dialog
        open={createOpen}
        onOpenChange={(open) => {
          setCreateOpen(open);
          if (!open) form.reset(EMPTY_CREATE_USER);
        }}
      >
        <BaseDialog
          title="添加用户"
          description="预建账号时勾选「标记邮箱已验证」，可让用户首次 Google 登录时自动关联。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => {
                  setCreateOpen(false);
                  form.reset(EMPTY_CREATE_USER);
                }}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="create-user-form"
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
              id="create-user-form"
              noValidate
              onSubmit={form.handleSubmit((values) =>
                createMutation.mutate(values),
              )}
              className="space-y-4"
            >
              <div className="grid gap-4 sm:grid-cols-2">
                <FormField
                  control={form.control}
                  name="name"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        显示名称
                      </FormLabel>
                      <FormControl>
                        <Input
                          placeholder="例如：Alice"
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
                  name="username"
                  render={({ field, fieldState }) => (
                    <FormItem className="space-y-1.5">
                      <FormLabel className="text-xs font-medium">
                        用户名（可选）
                      </FormLabel>
                      <FormControl>
                        <Input
                          placeholder="alice"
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
                name="email"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      邮箱（可选）
                    </FormLabel>
                    <FormControl>
                      <Input
                        type="email"
                        placeholder="alice@example.com"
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
                name="emailVerified"
                render={({ field }) => (
                  <div className="flex items-center justify-between gap-4">
                    <div>
                      <div className="text-sm font-medium">标记邮箱已验证</div>
                      <p className="text-xs text-muted-foreground">
                        仅当确认邮箱归属真实可信时开启。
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
                name="password"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <FormLabel className="text-xs font-medium">
                      初始密码（可选，留空仅允许社交登录）
                    </FormLabel>
                    <FormControl>
                      <Input
                        type="password"
                        placeholder="留空或输入至少 6 位密码"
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
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title="删除用户"
        message={`确认删除用户「${deleteTarget?.name || deleteTarget?.email || deleteTarget?.id || ""}」？此操作不可撤销。`}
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

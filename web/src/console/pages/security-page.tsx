import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { z } from "zod";
import {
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
  Textarea,
  getErrorMessage,
} from "@luixtech/ui";
import { toast } from "sonner";
import { joinLines, splitLines } from "@/lib/format";
import { intStringSchema } from "@/lib/validation";
import { settingsApi, type SecurityPolicy } from "../api";

const securityPolicySchema = z
  .object({
    minLength: intStringSchema(6, 64, "最小长度"),
    maxLength: intStringSchema(16, 256, "最大长度"),
    minCharTypes: intStringSchema(1, 4, "最少字符类别数"),
    rejectRepetition: z.boolean(),
    rejectSequential: z.boolean(),
    rejectUserInfo: z.boolean(),
    bannedText: z.string(),
    maxFailedAttempts: intStringSchema(1, 100, "单 IP 最大失败次数"),
    maxIdentifierFailures: intStringSchema(1, 500, "全局单账号失败上限"),
    lockoutDurationMinutes: intStringSchema(1, 1440, "锁定时长"),
  })
  .superRefine((values, ctx) => {
    const minLen = Number(values.minLength.trim());
    const maxLen = Number(values.maxLength.trim());
    if (
      Number.isSafeInteger(minLen) &&
      Number.isSafeInteger(maxLen) &&
      maxLen < minLen
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["maxLength"],
        message: "最大长度不能小于最小长度",
      });
    }
    const maxIp = Number(values.maxFailedAttempts.trim());
    const maxGlobal = Number(values.maxIdentifierFailures.trim());
    if (
      Number.isSafeInteger(maxIp) &&
      Number.isSafeInteger(maxGlobal) &&
      maxGlobal < maxIp
    ) {
      ctx.addIssue({
        code: "custom",
        path: ["maxIdentifierFailures"],
        message: "全局单账号失败上限不能小于单 IP 最大失败次数",
      });
    }
  });

type SecurityPolicyFormValues = z.infer<typeof securityPolicySchema>;

const EMPTY_SECURITY: SecurityPolicyFormValues = {
  minLength: "8",
  maxLength: "128",
  minCharTypes: "3",
  rejectRepetition: true,
  rejectSequential: true,
  rejectUserInfo: true,
  bannedText: "",
  maxFailedAttempts: "5",
  maxIdentifierFailures: "20",
  lockoutDurationMinutes: "15",
};

export function SecurityPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "security"],
    queryFn: settingsApi.getSecurity,
  });

  const form = useForm<SecurityPolicyFormValues>({
    resolver: zodResolver(securityPolicySchema),
    mode: "onTouched",
    defaultValues: EMPTY_SECURITY,
  });

  useEffect(() => {
    if (data) {
      form.reset({
        minLength: String(data.password.minLength),
        maxLength: String(data.password.maxLength),
        minCharTypes: String(data.password.minCharTypes),
        rejectRepetition: data.password.rejectRepetition,
        rejectSequential: data.password.rejectSequential,
        rejectUserInfo: data.password.rejectUserInfo,
        bannedText: joinLines(data.password.bannedWords),
        maxFailedAttempts: String(data.maxFailedAttempts),
        maxIdentifierFailures: String(data.maxIdentifierFailures),
        lockoutDurationMinutes: String(data.lockoutDurationMinutes),
      });
    }
  }, [data, form]);

  const saveMutation = useMutation({
    mutationFn: (payload: SecurityPolicy) => settingsApi.saveSecurity(payload),
    onSuccess: async () => {
      toast.success("安全策略已保存");
      await qc.invalidateQueries({ queryKey: ["settings", "security"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleSave = (values: SecurityPolicyFormValues) => {
    saveMutation.mutate({
      password: {
        minLength: Number(values.minLength.trim()),
        maxLength: Number(values.maxLength.trim()),
        minCharTypes: Number(values.minCharTypes.trim()),
        rejectRepetition: values.rejectRepetition,
        rejectSequential: values.rejectSequential,
        rejectUserInfo: values.rejectUserInfo,
        bannedWords: splitLines(values.bannedText),
      },
      maxFailedAttempts: Number(values.maxFailedAttempts.trim()),
      maxIdentifierFailures: Number(values.maxIdentifierFailures.trim()),
      lockoutDurationMinutes: Number(values.lockoutDurationMinutes.trim()),
    });
  };

  if (isLoading || !data) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载安全策略..." />
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="安全"
        description="配置全局 Argon2id 密码复杂度规则与登录防爆破锁定阈值。"
        actions={
          <LoadingButton
            size="sm"
            loading={saveMutation.isPending}
            onClick={form.handleSubmit(handleSave)}
            className="h-9 px-4 rounded-xl text-xs font-semibold"
          >
            保存策略
          </LoadingButton>
        }
      />

      <Form {...form}>
        <form
          noValidate
          onSubmit={form.handleSubmit(handleSave)}
          className="space-y-6"
        >
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
            <div className="space-y-0.5">
              <h2 className="text-sm font-bold text-foreground">密码策略</h2>
              <p className="text-xs text-muted-foreground">
                作用于所有新建用户、管理员账号及密码重置流程。
              </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-3">
              <FormField
                control={form.control}
                name="minLength"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="pw-min-len"
                      required
                      className="text-xs font-medium"
                    >
                      最小长度
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="pw-min-len"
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
              <FormField
                control={form.control}
                name="maxLength"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="pw-max-len"
                      required
                      className="text-xs font-medium"
                    >
                      最大长度
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="pw-max-len"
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
              <FormField
                control={form.control}
                name="minCharTypes"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="pw-char-types"
                      required
                      className="text-xs font-medium"
                    >
                      最少字符类别数 (1–4)
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="pw-char-types"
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

            <div className="divide-y divide-border/40">
              {(
                [
                  {
                    key: "rejectRepetition",
                    title: "拒绝连续重复字符",
                    desc: "禁止出现如 aaa、111 等连续相同字符。",
                  },
                  {
                    key: "rejectSequential",
                    title: "拒绝连续递增/递减序列",
                    desc: "禁止出现如 1234、abcd 等弱序列。",
                  },
                  {
                    key: "rejectUserInfo",
                    title: "拒绝包含账号信息",
                    desc: "禁止密码包含用户名、邮箱前缀或手机号片段。",
                  },
                ] as const
              ).map((item) => (
                <FormField
                  key={item.key}
                  control={form.control}
                  name={item.key}
                  render={({ field }) => (
                    <div className="flex items-center justify-between gap-4 py-3.5 first:pt-1 last:pb-0">
                      <div className="space-y-0.5">
                        <div className="text-sm font-medium text-foreground">
                          {item.title}
                        </div>
                        <p className="text-xs text-muted-foreground">
                          {item.desc}
                        </p>
                      </div>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </div>
                  )}
                />
              ))}
            </div>

            <FormField
              control={form.control}
              name="bannedText"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5">
                  <FormLabel htmlFor="pw-banned" className="text-xs font-medium">
                    禁用弱词列表（每行一个）
                  </FormLabel>
                  <FormControl>
                    <Textarea
                      id="pw-banned"
                      rows={4}
                      placeholder="password&#10;12345678"
                      aria-invalid={fieldState.invalid}
                      className="rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <div className="space-y-0.5">
              <h2 className="text-sm font-bold text-foreground">防爆破锁定</h2>
              <p className="text-xs text-muted-foreground">
                同时按「标识 + IP」与「全局单标识」双层计数，防止暴力破解与恶意锁号。
              </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-3">
              <FormField
                control={form.control}
                name="maxFailedAttempts"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="max-failed"
                      required
                      className="text-xs font-medium"
                    >
                      单 IP 最大失败次数
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="max-failed"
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
              <FormField
                control={form.control}
                name="maxIdentifierFailures"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="max-id-failed"
                      required
                      className="text-xs font-medium"
                    >
                      全局单账号失败上限
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="max-id-failed"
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
              <FormField
                control={form.control}
                name="lockoutDurationMinutes"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="lock-minutes"
                      required
                      className="text-xs font-medium"
                    >
                      锁定时长（分钟）
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="lock-minutes"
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
          </div>
        </form>
      </Form>
    </div>
  );
}

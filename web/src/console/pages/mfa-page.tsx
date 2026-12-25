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
  FormMessage,
  InlineLoading,
  Input,
  LoadingButton,
  PageHeader,
  RequiredFormLabel,
  Switch,
  cn,
  getErrorMessage,
} from "@luixtech/ui";
import { toast } from "sonner";
import { intStringSchema } from "@/lib/validation";
import { settingsApi, type MFAPolicy } from "../api";

const mfaPolicySchema = z.object({
  policy: z.enum(["user_controlled", "optional", "mandatory"]),
  totpEnabled: z.boolean(),
  webAuthnEnabled: z.boolean(),
  emailEnabled: z.boolean(),
  backupCodesEnabled: z.boolean(),
  trustedDeviceEnabled: z.boolean(),
  trustedDeviceTtlDays: intStringSchema(1, 180, "可信设备有效期"),
});

type MFAPolicyFormValues = z.infer<typeof mfaPolicySchema>;

const EMPTY_MFA: MFAPolicyFormValues = {
  policy: "user_controlled",
  totpEnabled: true,
  webAuthnEnabled: true,
  emailEnabled: false,
  backupCodesEnabled: true,
  trustedDeviceEnabled: true,
  trustedDeviceTtlDays: "30",
};

const POLICY_OPTIONS: Array<{
  value: MFAPolicy["policy"];
  title: string;
  desc: string;
}> = [
  {
    value: "user_controlled",
    title: "用户自主开启",
    desc: "已绑定 MFA 的用户登录时触发校验，未绑定的用户可继续登录。",
  },
  {
    value: "optional",
    title: "引导可选",
    desc: "允许用户按需启用 MFA，管理员可在用户详情页对单用户强制开启。",
  },
  {
    value: "mandatory",
    title: "全局强制",
    desc: "所有未绑定 MFA 的用户在登录时必须先完成绑定。",
  },
];

export function MFAPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "mfa"],
    queryFn: settingsApi.getMFA,
  });

  const form = useForm<MFAPolicyFormValues>({
    resolver: zodResolver(mfaPolicySchema),
    mode: "onTouched",
    defaultValues: EMPTY_MFA,
  });

  useEffect(() => {
    if (data) {
      form.reset({
        policy: data.policy || "user_controlled",
        totpEnabled: Boolean(data.totpEnabled),
        webAuthnEnabled: Boolean(data.webAuthnEnabled),
        emailEnabled: Boolean(data.emailEnabled),
        backupCodesEnabled: Boolean(data.backupCodesEnabled),
        trustedDeviceEnabled: Boolean(data.trustedDeviceEnabled),
        trustedDeviceTtlDays: String(data.trustedDeviceTtlDays || 30),
      });
    }
  }, [data, form]);

  const saveMutation = useMutation({
    mutationFn: (payload: MFAPolicy) => settingsApi.saveMFA(payload),
    onSuccess: async () => {
      toast.success("MFA 策略已保存");
      await qc.invalidateQueries({ queryKey: ["settings", "mfa"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const handleSave = (values: MFAPolicyFormValues) => {
    saveMutation.mutate({
      policy: values.policy,
      totpEnabled: values.totpEnabled,
      webAuthnEnabled: values.webAuthnEnabled,
      emailEnabled: values.emailEnabled,
      backupCodesEnabled: values.backupCodesEnabled,
      trustedDeviceEnabled: values.trustedDeviceEnabled,
      trustedDeviceTtlDays: Number(values.trustedDeviceTtlDays.trim()),
    });
  };

  if (isLoading || !data) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载 MFA 配置..." />
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="多因素认证"
        description="配置 TOTP 认证器、WebAuthn Passkeys、邮件验证码、备用恢复码及可信设备策略。"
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
          {/* Factor switches */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <h2 className="text-sm font-bold">验证因素</h2>
            <div className="divide-y divide-border/40">
              {(
                [
                  {
                    key: "totpEnabled",
                    title: "认证器应用（TOTP）",
                    desc: "支持 Google Authenticator、1Password、Bitwarden 等 RFC 6238 应用。",
                  },
                  {
                    key: "webAuthnEnabled",
                    title: "通行密钥（WebAuthn / Passkeys）",
                    desc: "支持 Touch ID、Face ID、Windows Hello 与硬件安全密钥。",
                  },
                  {
                    key: "emailEnabled",
                    title: "邮箱一次性验证码",
                    desc: "作为二次验证手段发送至用户已验证邮箱（需先启用 SMTP 连接器）。",
                  },
                  {
                    key: "backupCodesEnabled",
                    title: "一次性备用恢复码",
                    desc: "用户首次绑定 MFA 时自动生成 10 个一次性恢复码。",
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
                        <div className="text-sm font-medium">{item.title}</div>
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
          </div>

          {/* Enforcement policy */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <h2 className="text-sm font-bold">执行策略</h2>
            <FormField
              control={form.control}
              name="policy"
              render={({ field }) => (
                <div className="grid gap-3 sm:grid-cols-3">
                  {POLICY_OPTIONS.map((opt) => {
                    const active = field.value === opt.value;
                    return (
                      <button
                        key={opt.value}
                        type="button"
                        onClick={() => field.onChange(opt.value)}
                        className={cn(
                          "rounded-xl border p-4 text-left transition-colors cursor-pointer space-y-1",
                          active
                            ? "border-foreground/70 bg-accent text-accent-foreground"
                            : "border-border/50 bg-muted/20 text-foreground hover:bg-accent/50",
                        )}
                      >
                        <div className="text-xs font-bold">{opt.title}</div>
                        <p className="text-[10px] text-muted-foreground leading-relaxed">
                          {opt.desc}
                        </p>
                      </button>
                    );
                  })}
                </div>
              )}
            />
          </div>

          {/* Trusted devices */}
          <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
            <div className="flex items-center justify-between gap-4">
              <div className="space-y-0.5">
                <h2 className="text-sm font-bold">可信设备</h2>
                <p className="text-xs text-muted-foreground">
                  允许用户勾选「信任此设备」，在有效期内免除重复二次验证。
                </p>
              </div>
              <FormField
                control={form.control}
                name="trustedDeviceEnabled"
                render={({ field }) => (
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="trustedDeviceTtlDays"
              render={({ field, fieldState }) => (
                <FormItem className="space-y-1.5 max-w-xs">
                  <RequiredFormLabel
                    htmlFor="trusted-ttl"
                    required
                    className="text-xs font-medium"
                  >
                    可信设备有效期（天）
                  </RequiredFormLabel>
                  <FormControl>
                    <Input
                      id="trusted-ttl"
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
        </form>
      </Form>
    </div>
  );
}

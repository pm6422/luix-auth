import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  InlineLoading,
  Input,
  Label,
  LoadingButton,
  PageHeader,
  Switch,
  Textarea,
  getErrorMessage,
} from "@luixtech/ui";
import { toast } from "sonner";
import { joinLines, splitLines } from "@/lib/format";
import { settingsApi, type SecurityPolicy } from "../api";

export function SecurityPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "security"],
    queryFn: settingsApi.getSecurity,
  });

  const [draft, setDraft] = useState<SecurityPolicy | null>(null);
  const [bannedText, setBannedText] = useState("");

  useEffect(() => {
    if (data) {
      setDraft(data);
      setBannedText(joinLines(data.password.bannedWords));
    }
  }, [data]);

  const saveMutation = useMutation({
    mutationFn: (payload: SecurityPolicy) => settingsApi.saveSecurity(payload),
    onSuccess: async () => {
      toast.success("安全策略已保存");
      await qc.invalidateQueries({ queryKey: ["settings", "security"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  if (isLoading || !draft) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载安全策略..." />
      </div>
    );
  }

  const handleSave = () => {
    saveMutation.mutate({
      ...draft,
      password: {
        ...draft.password,
        bannedWords: splitLines(bannedText),
      },
    });
  };

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="安全"
        description="配置全局 Argon2id 密码复杂度规则与登录防爆破锁定阈值。"
        actions={
          <LoadingButton
            size="sm"
            loading={saveMutation.isPending}
            onClick={handleSave}
            className="h-9 px-4 rounded-xl text-xs font-semibold"
          >
            保存策略
          </LoadingButton>
        }
      />

      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-5">
        <div className="space-y-0.5">
          <h2 className="text-sm font-bold text-foreground">密码策略</h2>
          <p className="text-xs text-muted-foreground">
            作用于所有新建用户、管理员账号及密码重置流程。
          </p>
        </div>

        <div className="grid gap-4 sm:grid-cols-3">
          <div className="space-y-1.5">
            <Label htmlFor="pw-min-len" className="text-xs font-medium">
              最小长度
            </Label>
            <Input
              id="pw-min-len"
              type="number"
              min={6}
              max={64}
              value={draft.password.minLength}
              onChange={(e) =>
                setDraft({
                  ...draft,
                  password: {
                    ...draft.password,
                    minLength: Number(e.target.value) || 8,
                  },
                })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="pw-max-len" className="text-xs font-medium">
              最大长度
            </Label>
            <Input
              id="pw-max-len"
              type="number"
              min={16}
              max={256}
              value={draft.password.maxLength}
              onChange={(e) =>
                setDraft({
                  ...draft,
                  password: {
                    ...draft.password,
                    maxLength: Number(e.target.value) || 128,
                  },
                })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="pw-char-types" className="text-xs font-medium">
              最少字符类别数 (1–4)
            </Label>
            <Input
              id="pw-char-types"
              type="number"
              min={1}
              max={4}
              value={draft.password.minCharTypes}
              onChange={(e) =>
                setDraft({
                  ...draft,
                  password: {
                    ...draft.password,
                    minCharTypes: Number(e.target.value) || 3,
                  },
                })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
            />
          </div>
        </div>

        <div className="divide-y divide-border/40">
          {[
            {
              key: "rejectRepetition" as const,
              title: "拒绝连续重复字符",
              desc: "禁止出现如 aaa、111 等连续相同字符。",
            },
            {
              key: "rejectSequential" as const,
              title: "拒绝连续递增/递减序列",
              desc: "禁止出现如 1234、abcd 等弱序列。",
            },
            {
              key: "rejectUserInfo" as const,
              title: "拒绝包含账号信息",
              desc: "禁止密码包含用户名、邮箱前缀或手机号片段。",
            },
          ].map((item) => (
            <div
              key={item.key}
              className="flex items-center justify-between gap-4 py-3.5 first:pt-1 last:pb-0"
            >
              <div className="space-y-0.5">
                <div className="text-sm font-medium text-foreground">
                  {item.title}
                </div>
                <p className="text-xs text-muted-foreground">{item.desc}</p>
              </div>
              <Switch
                checked={draft.password[item.key]}
                onCheckedChange={(v) =>
                  setDraft({
                    ...draft,
                    password: { ...draft.password, [item.key]: v },
                  })
                }
              />
            </div>
          ))}
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="pw-banned" className="text-xs font-medium">
            禁用弱词列表（每行一个）
          </Label>
          <Textarea
            id="pw-banned"
            rows={4}
            value={bannedText}
            onChange={(e) => setBannedText(e.target.value)}
            placeholder="password&#10;12345678"
            className="rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
          />
        </div>
      </div>

      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <div className="space-y-0.5">
          <h2 className="text-sm font-bold text-foreground">防爆破锁定</h2>
          <p className="text-xs text-muted-foreground">
            同时按「标识 + IP」与「全局单标识」双层计数，防止暴力破解与恶意锁号。
          </p>
        </div>

        <div className="grid gap-4 sm:grid-cols-3">
          <div className="space-y-1.5">
            <Label htmlFor="max-failed" className="text-xs font-medium">
              单 IP 最大失败次数
            </Label>
            <Input
              id="max-failed"
              type="number"
              min={1}
              value={draft.maxFailedAttempts}
              onChange={(e) =>
                setDraft({
                  ...draft,
                  maxFailedAttempts: Number(e.target.value) || 5,
                })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="max-id-failed" className="text-xs font-medium">
              全局单账号失败上限
            </Label>
            <Input
              id="max-id-failed"
              type="number"
              min={1}
              value={draft.maxIdentifierFailures}
              onChange={(e) =>
                setDraft({
                  ...draft,
                  maxIdentifierFailures: Number(e.target.value) || 20,
                })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
            />
          </div>
          <div className="space-y-1.5">
            <Label htmlFor="lock-minutes" className="text-xs font-medium">
              锁定时长（分钟）
            </Label>
            <Input
              id="lock-minutes"
              type="number"
              min={1}
              value={draft.lockoutDurationMinutes}
              onChange={(e) =>
                setDraft({
                  ...draft,
                  lockoutDurationMinutes: Number(e.target.value) || 15,
                })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
            />
          </div>
        </div>
      </div>
    </div>
  );
}

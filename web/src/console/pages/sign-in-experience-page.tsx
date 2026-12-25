import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  InlineLoading,
  Input,
  Label,
  LoadingButton,
  PageHeader,
  Switch,
  getErrorMessage,
} from "@luixtech/ui";
import { toast } from "sonner";
import { settingsApi, type SignInExperience } from "../api";

export function SignInExperiencePage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "sign-in-experience"],
    queryFn: settingsApi.getSignInExperience,
  });

  const [draft, setDraft] = useState<SignInExperience | null>(null);

  useEffect(() => {
    if (data) setDraft(data);
  }, [data]);

  const saveMutation = useMutation({
    mutationFn: (payload: SignInExperience) =>
      settingsApi.saveSignInExperience(payload),
    onSuccess: async () => {
      toast.success("登录与账户体验配置已保存");
      await qc.invalidateQueries({
        queryKey: ["settings", "sign-in-experience"],
      });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  if (isLoading || !draft) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载登录体验配置..." />
      </div>
    );
  }

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="登录与账户"
        description="配置全局品牌外观、注册/登录方式及社交邮箱自动关联策略。"
        actions={
          <LoadingButton
            size="sm"
            loading={saveMutation.isPending}
            onClick={() => saveMutation.mutate(draft)}
            className="h-9 px-4 rounded-xl text-xs font-semibold"
          >
            保存配置
          </LoadingButton>
        }
      />

      {/* Brand appearance */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <h2 className="text-sm font-bold">全局品牌外观</h2>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-1.5 sm:col-span-2">
            <Label className="text-xs font-medium">站点名称</Label>
            <Input
              value={draft.siteName}
              onChange={(e) => setDraft({ ...draft, siteName: e.target.value })}
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">浅色模式 Logo URL</Label>
            <Input
              value={draft.logoUrl}
              onChange={(e) => setDraft({ ...draft, logoUrl: e.target.value })}
              placeholder="留空使用内置 Luix Passport 徽标"
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">深色模式 Logo URL</Label>
            <Input
              value={draft.darkLogoUrl}
              onChange={(e) =>
                setDraft({ ...draft, darkLogoUrl: e.target.value })
              }
              placeholder="留空回退浅色 Logo"
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">浅色品牌主色</Label>
            <Input
              value={draft.brandColorLight}
              onChange={(e) =>
                setDraft({ ...draft, brandColorLight: e.target.value })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">深色品牌主色</Label>
            <Input
              value={draft.brandColorDark}
              onChange={(e) =>
                setDraft({ ...draft, brandColorDark: e.target.value })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
            />
          </div>
        </div>
      </div>

      {/* Sign-in and registration policy */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <h2 className="text-sm font-bold">登录与注册策略</h2>
        <div className="divide-y divide-border/40">
          {[
            {
              key: "passwordSignIn" as const,
              title: "允许用户名 / 邮箱 + 密码登录",
              desc: "开启后登录页展示账密登录表单。",
            },
            {
              key: "allowPublicSignUp" as const,
              title: "开放自助注册",
              desc: "关闭后仅允许管理员创建或已关联的用户登录。",
            },
            {
              key: "usernameSignUp" as const,
              title: "允许用户名自助注册",
              desc: "Phase 1 尚未开启邮箱验证码，自助注册仅开放社交登录与「用户名 + 密码」。",
            },
            {
              key: "autoLinkByVerifiedEmail" as const,
              title: "双验证邮箱自动关联社交账号",
              desc: "仅当社交平台与本地账号 email_verified 均为 true 时自动绑定，防止账号接管。",
            },
          ].map((item) => (
            <div
              key={item.key}
              className="flex items-center justify-between gap-4 py-3.5 first:pt-1 last:pb-0"
            >
              <div className="space-y-0.5">
                <div className="text-sm font-medium">{item.title}</div>
                <p className="text-xs text-muted-foreground">{item.desc}</p>
              </div>
              <Switch
                checked={draft[item.key]}
                onCheckedChange={(v) => setDraft({ ...draft, [item.key]: v })}
              />
            </div>
          ))}
        </div>
      </div>

      {/* Legal and support */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <h2 className="text-sm font-bold">法律链接与语言</h2>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">服务条款 URL</Label>
            <Input
              value={draft.termsOfUseUrl}
              onChange={(e) =>
                setDraft({ ...draft, termsOfUseUrl: e.target.value })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">隐私政策 URL</Label>
            <Input
              value={draft.privacyPolicyUrl}
              onChange={(e) =>
                setDraft({ ...draft, privacyPolicyUrl: e.target.value })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">支持邮箱</Label>
            <Input
              value={draft.supportEmail}
              onChange={(e) =>
                setDraft({ ...draft, supportEmail: e.target.value })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
          <div className="space-y-1.5">
            <Label className="text-xs font-medium">默认语言</Label>
            <Input
              value={draft.defaultLocale}
              onChange={(e) =>
                setDraft({ ...draft, defaultLocale: e.target.value })
              }
              className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
            />
          </div>
        </div>
      </div>
    </div>
  );
}

import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  InlineLoading,
  LoadingButton,
  PageHeader,
  Switch,
  getErrorMessage,
} from "@luixtech/ui";
import { toast } from "sonner";
import { StatusBadge } from "@/components/status-badge";
import { settingsApi, type CustomJWTConfig } from "../api";

export function CustomJWTPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["settings", "custom-jwt"],
    queryFn: settingsApi.getCustomJWT,
  });

  const [draft, setDraft] = useState<CustomJWTConfig | null>(null);

  useEffect(() => {
    if (data) setDraft(data);
  }, [data]);

  const saveMutation = useMutation({
    mutationFn: (payload: CustomJWTConfig) => settingsApi.saveCustomJWT(payload),
    onSuccess: async () => {
      toast.success("自定义 JWT 配置已保存");
      await qc.invalidateQueries({ queryKey: ["settings", "custom-jwt"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  if (isLoading || !draft) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载自定义 JWT 配置..." />
      </div>
    );
  }

  const toggle = (key: keyof CustomJWTConfig["idToken"], value: boolean) => {
    setDraft((prev) =>
      prev ? { ...prev, idToken: { ...prev.idToken, [key]: value } } : prev,
    );
  };

  const rows: Array<{
    key: keyof CustomJWTConfig["idToken"];
    title: string;
    scope: string;
    description: string;
    disabled?: boolean;
    phaseTag?: string;
  }> = [
    {
      key: "roles",
      title: "用户角色 (roles)",
      scope: "roles",
      description:
        "向 ID Token / UserInfo 注入用户的角色名列表（例如 dozzle_all）。",
    },
    {
      key: "customData",
      title: "自定义数据 (custom_data)",
      scope: "custom_data",
      description: "当客户端请求 custom_data scope 时注入用户的 JSON 自定义属性。",
    },
    {
      key: "identities",
      title: "社交身份 (identities)",
      scope: "identities",
      description: "当客户端请求 identities scope 时注入已绑定的第三方连接器档案。",
    },
    {
      key: "organizations",
      title: "所属组织 (organizations)",
      scope: "urn:logto:scope:organizations",
      description: "随 Phase 4 多租户组织模型一起开放。",
      disabled: true,
      phaseTag: "Phase 4",
    },
    {
      key: "organizationRoles",
      title: "组织角色 (organization_roles)",
      scope: "urn:logto:scope:organization_roles",
      description: "随 Phase 4 多租户组织模型一起开放。",
      disabled: true,
      phaseTag: "Phase 4",
    },
  ];

  return (
    <div className="space-y-6 pb-8">
      <PageHeader
        title="自定义 JWT"
        description="控制允许写入 ID Token 与 UserInfo 响应的扩展声明开关。"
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

      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <div className="space-y-0.5">
          <h2 className="text-sm font-bold text-foreground">
            ID Token 扩展声明
          </h2>
          <p className="text-xs text-muted-foreground">
            仅当客户端在授权请求中声明了对应 scope 且此处开启时才会返回。
          </p>
        </div>

        <div className="divide-y divide-border/40">
          {rows.map((row) => (
            <div
              key={row.key}
              className="flex items-center justify-between gap-4 py-3.5 first:pt-1 last:pb-0"
            >
              <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm font-medium text-foreground">
                    {row.title}
                  </span>
                  <StatusBadge tone="neutral">{row.scope}</StatusBadge>
                  {row.phaseTag && (
                    <StatusBadge tone="amber">{row.phaseTag}</StatusBadge>
                  )}
                </div>
                <p className="text-xs text-muted-foreground leading-relaxed">
                  {row.description}
                </p>
              </div>
              <Switch
                aria-label={row.title}
                checked={draft.idToken[row.key]}
                disabled={row.disabled}
                onCheckedChange={(v) => toggle(row.key, v)}
              />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

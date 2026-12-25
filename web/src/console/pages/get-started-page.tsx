import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { InlineLoading, PageHeader } from "@luixtech/ui";
import {
  KeyMinimalisticBoldDuotone,
  LinkSquareBoldDuotone,
  ShieldCheckBoldDuotone,
  Widget2BoldDuotone,
} from "solar-icon-set";
import { CopyButton } from "@/components/copy-button";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { metaApi } from "../api";

type GuideTab = "go" | "spring" | "react" | "oauth2-proxy" | "dozzle";

export function GetStartedPage() {
  const [tab, setTab] = useState<GuideTab>("go");
  const { data: meta, isLoading } = useQuery({
    queryKey: ["system", "meta"],
    queryFn: metaApi.get,
  });

  if (isLoading || !meta) {
    return (
      <div className="py-16 flex justify-center">
        <InlineLoading text="正在加载端点信息..." />
      </div>
    );
  }

  const discovery = `${meta.issuer}/.well-known/openid-configuration`;
  const jwks = `${meta.issuer}/jwks`;

  const snippets: Record<GuideTab, { title: string; code: string }> = {
    go: {
      title: "Go (coreos/go-oidc/v3)",
      code: `provider, err := oidc.NewProvider(ctx, "${meta.issuer}")
if err != nil {
    return err
}
oauth2Config := oauth2.Config{
    ClientID:     os.Getenv("OIDC_CLIENT_ID"),
    ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
    Endpoint:     provider.Endpoint(),
    RedirectURL:  "https://app.example.com/callback",
    Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
}`,
    },
    spring: {
      title: "Spring Boot (application.yml)",
      code: `spring:
  security:
    oauth2:
      client:
        registration:
          passport:
            client-id: \${OIDC_CLIENT_ID}
            client-secret: \${OIDC_CLIENT_SECRET}
            scope: openid,profile,email
        provider:
          passport:
            issuer-uri: ${meta.issuer}
      resourceserver:
        jwt:
          issuer-uri: ${meta.issuer}
          jws-algorithms: ES384`,
    },
    react: {
      title: "React SPA (PKCE S256)",
      code: `const config = {
  authority: "${meta.issuer}",
  client_id: "<YOUR_SPA_CLIENT_ID>",
  redirect_uri: window.location.origin + "/callback",
  post_logout_redirect_uri: window.location.origin,
  response_type: "code",
  scope: "openid profile email offline_access",
};`,
    },
    "oauth2-proxy": {
      title: "oauth2-proxy",
      code: `OAUTH2_PROXY_PROVIDER=oidc
OAUTH2_PROXY_OIDC_ISSUER_URL=${meta.issuer}
OAUTH2_PROXY_CLIENT_ID=<YOUR_CLIENT_ID>
OAUTH2_PROXY_CLIENT_SECRET=<YOUR_CLIENT_SECRET>
OAUTH2_PROXY_REDIRECT_URL=https://app.example.com/oauth2/callback
OAUTH2_PROXY_SCOPE="openid email profile"`,
    },
    dozzle: {
      title: "Dozzle (roles scope)",
      code: `# Request the custom "roles" scope so ID Token & UserInfo include the roles array
OIDC_ISSUER_URL=${meta.issuer}
OIDC_CLIENT_ID=<YOUR_DOZZLE_CLIENT_ID>
OIDC_CLIENT_SECRET=<YOUR_DOZZLE_CLIENT_SECRET>
OIDC_SCOPES="openid profile email roles"`,
    },
  };

  const quickLinks = [
    {
      title: "创建或管理应用",
      desc: "配置 Traditional Web / SPA / Native / M2M 客户端与回调地址。",
      to: "/applications",
      icon: <Widget2BoldDuotone size={18} />,
    },
    {
      title: "配置登录与账户",
      desc: "定制品牌 Logo、注册登录方式与全局品牌色。",
      to: "/sign-in-experience",
      icon: <KeyMinimalisticBoldDuotone size={18} />,
    },
    {
      title: "接入社交与 SMTP",
      desc: "配置 Google / GitHub / 通用 OIDC 以及 SMTP 邮件发送。",
      to: "/connectors",
      icon: <LinkSquareBoldDuotone size={18} />,
    },
    {
      title: "加固安全策略",
      desc: "设置密码复杂度、防爆破锁定与人机验证。",
      to: "/security",
      icon: <ShieldCheckBoldDuotone size={18} />,
    },
  ];

  const endpoints = [
    { label: "Issuer URI", value: meta.issuer },
    { label: "Discovery URL", value: discovery },
    { label: "JWKS URI", value: jwks },
    { label: "Management API Resource", value: meta.managementApiIndicator },
  ];

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="开始上手"
        description="快速获取 OIDC 核心端点并接入你的业务应用。"
      />

      {/* Core endpoints */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-3">
        <h2 className="text-sm font-bold">核心 OIDC 端点</h2>
        <div className="grid gap-3 sm:grid-cols-2">
          {endpoints.map((ep) => (
            <div
              key={ep.label}
              className="rounded-xl bg-muted/40 px-3.5 py-2.5 flex items-center justify-between gap-2"
            >
              <div className="min-w-0">
                <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                  {ep.label}
                </div>
                <code className="text-xs font-mono truncate block">
                  {ep.value}
                </code>
              </div>
              <CopyButton value={ep.value} label={`复制 ${ep.label}`} />
            </div>
          ))}
        </div>
      </div>

      {/* Quick setup cards */}
      <div className="grid gap-4 sm:grid-cols-2">
        {quickLinks.map((item) => (
          <Link
            key={item.to}
            to={item.to}
            className="rounded-2xl bg-card border border-border/50 p-5 flex items-start gap-3 hover:bg-accent/40 transition-colors"
          >
            <div className="size-10 rounded-xl bg-muted/60 flex items-center justify-center shrink-0 text-foreground">
              {item.icon}
            </div>
            <div className="space-y-1 min-w-0">
              <div className="text-sm font-bold">{item.title}</div>
              <p className="text-xs text-muted-foreground">{item.desc}</p>
            </div>
          </Link>
        ))}
      </div>

      {/* Integration snippets */}
      <div className="rounded-2xl bg-card border border-border/50 p-5 space-y-4">
        <div className="space-y-1">
          <h2 className="text-sm font-bold">快速接入示例</h2>
          <p className="text-xs text-muted-foreground">
            选择你的技术栈，复制配置即可接入 Luix Passport（默认签名算法{" "}
            <code className="font-mono">ES384</code>）。
          </p>
        </div>

        <SegmentedTabs
          items={[
            { key: "go", label: "Go" },
            { key: "spring", label: "Spring Boot" },
            { key: "react", label: "React SPA" },
            { key: "oauth2-proxy", label: "oauth2-proxy" },
            { key: "dozzle", label: "Dozzle" },
          ]}
          value={tab}
          onChange={setTab}
        />

        <div className="rounded-xl border border-border/60 bg-muted/30 overflow-hidden">
          <div className="flex items-center justify-between px-4 py-2 border-b border-border/40">
            <span className="text-xs font-semibold">{snippets[tab].title}</span>
            <CopyButton
              value={snippets[tab].code}
              label={`复制 ${snippets[tab].title} 代码`}
            />
          </div>
          <pre className="p-4 text-xs font-mono overflow-x-auto leading-relaxed">
            <code>{snippets[tab].code}</code>
          </pre>
        </div>
      </div>
    </div>
  );
}

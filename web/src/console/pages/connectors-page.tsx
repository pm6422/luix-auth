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
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Switch,
  getErrorMessage,
} from "@luixtech/ui";
import {
  AddCircleLinear,
  LetterBoldDuotone,
  LinkSquareBoldDuotone,
  PenBoldDuotone,
  TrashBin2BoldDuotone,
} from "solar-icon-set";
import { toast } from "sonner";
import { CopyButton } from "@/components/copy-button";
import { SegmentedTabs } from "@/components/segmented-tabs";
import { StatusBadge } from "@/components/status-badge";
import { connectorsApi, type ConnectorView } from "../api";

const MASK = "••••••••";

export function ConnectorsPage() {
  const qc = useQueryClient();
  const [category, setCategory] = useState<"social" | "email">("social");

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ConnectorView | null>(null);
  const [slug, setSlug] = useState("google");
  const [connectorKey, setConnectorKey] = useState("google");
  const [name, setName] = useState("Google");
  const [enabled, setEnabled] = useState(true);
  const [config, setConfig] = useState<Record<string, unknown>>({});

  const [deleteTarget, setDeleteTarget] = useState<ConnectorView | null>(null);
  const [testTarget, setTestTarget] = useState<ConnectorView | null>(null);
  const [testEmailTo, setTestEmailTo] = useState("");

  const { data: items = [], isLoading } = useQuery({
    queryKey: ["connectors", category],
    queryFn: () => connectorsApi.list(category),
  });

  const openCreate = () => {
    setEditing(null);
    if (category === "social") {
      setSlug("google");
      setConnectorKey("google");
      setName("Google");
      setConfig({ clientId: "", clientSecret: "" });
    } else {
      setSlug("smtp");
      setConnectorKey("smtp");
      setName("SMTP");
      setConfig({
        host: "",
        port: 465,
        secure: true,
        username: "",
        password: "",
        fromEmail: "",
        fromName: "Luix Passport",
      });
    }
    setEnabled(true);
    setDialogOpen(true);
  };

  const openEdit = (item: ConnectorView) => {
    setEditing(item);
    setSlug(item.slug);
    setConnectorKey(item.connectorKey);
    setName(item.name);
    setEnabled(item.enabled);
    setConfig({ ...item.config });
    setDialogOpen(true);
  };

  const saveMutation = useMutation({
    mutationFn: () => {
      if (editing) {
        return connectorsApi.update(editing.id, {
          name: name.trim(),
          config,
          enabled,
          sortOrder: editing.sortOrder,
        });
      }
      return connectorsApi.create({
        slug: slug.trim().toLowerCase(),
        connectorKey,
        category,
        name: name.trim(),
        config,
        enabled,
      });
    },
    onSuccess: async () => {
      toast.success(editing ? "连接器已更新" : "连接器已创建");
      setDialogOpen(false);
      await qc.invalidateQueries({ queryKey: ["connectors"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => connectorsApi.remove(id),
    onSuccess: async () => {
      toast.success("连接器已删除");
      setDeleteTarget(null);
      await qc.invalidateQueries({ queryKey: ["connectors"] });
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const testMailMutation = useMutation({
    mutationFn: () =>
      connectorsApi.sendTestEmail(testTarget!.id, testEmailTo.trim()),
    onSuccess: () => {
      toast.success("测试邮件已发送");
      setTestTarget(null);
      setTestEmailTo("");
    },
    onError: (err) => toast.error(getErrorMessage(err)),
  });

  const setCfg = (key: string, value: unknown) => {
    setConfig((prev) => ({ ...prev, [key]: value }));
  };

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    saveMutation.mutate();
  };

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="连接器"
        description="配置社交登录（Google / GitHub / 通用 OIDC / OAuth2）与 SMTP 邮件连接器。"
        actions={
          <Button
            size="sm"
            onClick={openCreate}
            className="gap-1.5 rounded-xl"
          >
            <AddCircleLinear size={16} />
            <span>{category === "social" ? "添加社交连接器" : "添加 SMTP"}</span>
          </Button>
        }
      />

      <SegmentedTabs
        items={[
          { key: "social", label: "社交连接器" },
          { key: "email", label: "邮件 SMTP" },
        ]}
        value={category}
        onChange={setCategory}
      />

      {isLoading ? (
        <div className="py-16 flex justify-center">
          <InlineLoading text="正在加载连接器..." />
        </div>
      ) : items.length === 0 ? (
        <div className="rounded-2xl bg-card border border-border/50 p-10 text-center text-xs text-muted-foreground">
          {category === "social"
            ? "尚未配置社交登录连接器。"
            : "尚未配置 SMTP 邮件连接器。"}
        </div>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {items.map((item) => {
            const callbackPath = `/callback/${item.slug}`;
            return (
              <div
                key={item.id}
                className="rounded-2xl bg-card border border-border/50 p-5 flex flex-col gap-4"
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="size-10 rounded-xl bg-muted/60 flex items-center justify-center shrink-0 text-foreground">
                      {item.category === "email" ? (
                        <LetterBoldDuotone size={20} />
                      ) : (
                        <LinkSquareBoldDuotone size={20} />
                      )}
                    </div>
                    <div className="min-w-0 space-y-0.5">
                      <div className="flex items-center gap-2">
                        <span className="text-sm font-bold truncate">
                          {item.name}
                        </span>
                        <StatusBadge tone={item.enabled ? "emerald" : "neutral"}>
                          {item.enabled ? "启用" : "停用"}
                        </StatusBadge>
                      </div>
                      <div className="text-xs text-muted-foreground font-mono">
                        {item.connectorKey} · slug: {item.slug}
                      </div>
                    </div>
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <ActionIconButton
                      label="编辑"
                      onClick={() => openEdit(item)}
                    >
                      <PenBoldDuotone size={16} />
                    </ActionIconButton>
                    <ActionIconButton
                      label="删除"
                      onClick={() => setDeleteTarget(item)}
                    >
                      <TrashBin2BoldDuotone
                        size={16}
                        className="text-rose-500!"
                      />
                    </ActionIconButton>
                  </div>
                </div>

                {item.category === "social" ? (
                  <div className="rounded-xl bg-muted/40 px-3 py-2 flex items-center justify-between gap-2">
                    <div className="min-w-0">
                      <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                        回调路径
                      </div>
                      <code className="text-xs font-mono truncate block">
                        {callbackPath}
                      </code>
                    </div>
                    <CopyButton value={callbackPath} label="复制回调路径" />
                  </div>
                ) : (
                  <div className="flex items-center justify-between gap-2 pt-1">
                    <span className="text-xs text-muted-foreground truncate font-mono">
                      {String(item.config.host || "未设置 Host")}:
                      {String(item.config.port || "")}
                    </span>
                    <Button
                      variant="secondary"
                      size="sm"
                      className="rounded-xl text-xs h-8"
                      onClick={() => setTestTarget(item)}
                    >
                      发送测试邮件
                    </Button>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* Create / edit connector dialog */}
      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <BaseDialog
          title={editing ? `编辑 ${editing.name}` : "添加连接器"}
          description="所有敏感密钥将通过 AES-256-GCM 加密存储；编辑时保留占位符不会覆盖原密钥。"
          footer={
            <>
              <Button
                type="button"
                variant="secondary"
                size="sm"
                className="rounded-xl"
                onClick={() => setDialogOpen(false)}
              >
                取消
              </Button>
              <LoadingButton
                type="submit"
                form="connector-form"
                size="sm"
                loading={saveMutation.isPending}
                className="rounded-xl px-4"
              >
                保存
              </LoadingButton>
            </>
          }
        >
          <form id="connector-form" onSubmit={handleSubmit} className="space-y-4">
            {!editing && category === "social" && (
              <div className="space-y-1.5">
                <Label className="text-xs font-medium">连接器类型</Label>
                <Select
                  value={connectorKey}
                  onValueChange={(v) => {
                    setConnectorKey(v);
                    setSlug(v);
                    setName(
                      v === "google"
                        ? "Google"
                        : v === "github"
                          ? "GitHub"
                          : v === "generic_oidc"
                            ? "Custom OIDC"
                            : "Custom OAuth2",
                    );
                  }}
                >
                  <SelectTrigger className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="google">Google (OIDC + PKCE)</SelectItem>
                    <SelectItem value="github">GitHub (OAuth2)</SelectItem>
                    <SelectItem value="generic_oidc">通用 OIDC</SelectItem>
                    <SelectItem value="generic_oauth2">通用 OAuth2</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1.5">
                <Label className="text-xs font-medium">显示名称</Label>
                <Input
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                  className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                />
              </div>
              <div className="space-y-1.5">
                <Label className="text-xs font-medium">Slug 标识</Label>
                <Input
                  value={slug}
                  disabled={Boolean(editing)}
                  onChange={(e) => setSlug(e.target.value)}
                  required
                  className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                />
              </div>
            </div>

            {category === "social" ? (
              <>
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">Client ID</Label>
                    <Input
                      value={String(config.clientId || "")}
                      onChange={(e) => setCfg("clientId", e.target.value)}
                      required
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">Client Secret</Label>
                    <Input
                      type="password"
                      value={String(config.clientSecret || "")}
                      onChange={(e) => setCfg("clientSecret", e.target.value)}
                      placeholder={editing ? `留空或 ${MASK} 保留原值` : ""}
                      required={!editing}
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                    />
                  </div>
                </div>

                {(connectorKey === "generic_oidc" ||
                  connectorKey === "google") && (
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">
                      Issuer URI
                      {connectorKey === "google" ? "（默认 Google）" : ""}
                    </Label>
                    <Input
                      value={String(config.issuerUri || "")}
                      onChange={(e) => setCfg("issuerUri", e.target.value)}
                      placeholder={
                        connectorKey === "google"
                          ? "https://accounts.google.com"
                          : "https://idp.example.com"
                      }
                      required={connectorKey === "generic_oidc"}
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                    />
                  </div>
                )}

                {connectorKey === "generic_oauth2" && (
                  <div className="space-y-3">
                    <div className="space-y-1.5">
                      <Label className="text-xs font-medium">
                        Authorization Endpoint
                      </Label>
                      <Input
                        value={String(config.authorizationEndpoint || "")}
                        onChange={(e) =>
                          setCfg("authorizationEndpoint", e.target.value)
                        }
                        required
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                      />
                    </div>
                    <div className="space-y-1.5">
                      <Label className="text-xs font-medium">
                        Token Endpoint
                      </Label>
                      <Input
                        value={String(config.tokenEndpoint || "")}
                        onChange={(e) =>
                          setCfg("tokenEndpoint", e.target.value)
                        }
                        required
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                      />
                    </div>
                    <div className="space-y-1.5">
                      <Label className="text-xs font-medium">
                        UserInfo Endpoint
                      </Label>
                      <Input
                        value={String(config.userInfoEndpoint || "")}
                        onChange={(e) =>
                          setCfg("userInfoEndpoint", e.target.value)
                        }
                        required
                        className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                      />
                    </div>
                  </div>
                )}
              </>
            ) : (
              <div className="space-y-4">
                <div className="grid gap-4 sm:grid-cols-3">
                  <div className="space-y-1.5 sm:col-span-2">
                    <Label className="text-xs font-medium">SMTP Host</Label>
                    <Input
                      value={String(config.host || "")}
                      onChange={(e) => setCfg("host", e.target.value)}
                      placeholder="smtp.resend.com"
                      required
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">端口</Label>
                    <Input
                      type="number"
                      value={Number(config.port || 465)}
                      onChange={(e) => setCfg("port", Number(e.target.value))}
                      required
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs tabular-nums"
                    />
                  </div>
                </div>
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">用户名</Label>
                    <Input
                      value={String(config.username || "")}
                      onChange={(e) => setCfg("username", e.target.value)}
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">密码 / API Key</Label>
                    <Input
                      type="password"
                      value={String(config.password || "")}
                      onChange={(e) => setCfg("password", e.target.value)}
                      placeholder={editing ? `留空或 ${MASK} 保留原值` : ""}
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs font-mono"
                    />
                  </div>
                </div>
                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">发件邮箱</Label>
                    <Input
                      value={String(config.fromEmail || "")}
                      onChange={(e) => setCfg("fromEmail", e.target.value)}
                      placeholder="noreply@example.com"
                      required
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label className="text-xs font-medium">发件人名称</Label>
                    <Input
                      value={String(config.fromName || "")}
                      onChange={(e) => setCfg("fromName", e.target.value)}
                      placeholder="Luix Passport"
                      className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
                    />
                  </div>
                </div>
                <div className="flex items-center justify-between">
                  <div>
                    <div className="text-sm font-medium">隐式 TLS (465)</div>
                    <p className="text-xs text-muted-foreground">
                      关闭时使用 STARTTLS（通常为 587 端口）。
                    </p>
                  </div>
                  <Switch
                    checked={Boolean(config.secure)}
                    onCheckedChange={(v) => setCfg("secure", v)}
                  />
                </div>
              </div>
            )}

            <div className="flex items-center justify-between pt-2 border-t border-border/40">
              <div className="text-sm font-medium">启用连接器</div>
              <Switch checked={enabled} onCheckedChange={setEnabled} />
            </div>
          </form>
        </BaseDialog>
      </Dialog>

      {/* Send test email */}
      <Dialog
        open={Boolean(testTarget)}
        onOpenChange={(open) => !open && setTestTarget(null)}
      >
        {testTarget && (
          <BaseDialog
            title={`测试邮件 · ${testTarget.name}`}
            description="使用 Generic 模板发送一封测试邮件以验证 SMTP 连通性。"
            footer={
              <>
                <Button
                  variant="secondary"
                  size="sm"
                  className="rounded-xl"
                  onClick={() => setTestTarget(null)}
                >
                  取消
                </Button>
                <LoadingButton
                  size="sm"
                  loading={testMailMutation.isPending}
                  disabled={!testEmailTo.trim()}
                  onClick={() => testMailMutation.mutate()}
                  className="rounded-xl px-4"
                >
                  发送测试
                </LoadingButton>
              </>
            }
          >
            <div className="space-y-1.5">
              <Label className="text-xs font-medium">收件人邮箱</Label>
              <Input
                type="email"
                value={testEmailTo}
                onChange={(e) => setTestEmailTo(e.target.value)}
                placeholder="you@example.com"
                className="h-9 rounded-xl border-border/60 bg-muted/20 text-xs"
              />
            </div>
          </BaseDialog>
        )}
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title="删除连接器"
        message={`确认删除连接器「${deleteTarget?.name ?? ""}」？`}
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

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import {
  BaseDialog,
  Button,
  Dialog,
  InlineLoading,
  PageHeader,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@luixtech/ui";
import { CopyButton } from "@/components/copy-button";
import { StatusBadge } from "@/components/status-badge";
import { formatDateTime } from "@/lib/format";
import { appsApi, auditLogsApi, type AuditLogView } from "../api";

const PAGE_SIZE = 20;

const EVENT_OPTIONS = [
  { value: "__all__", label: "全部事件" },
  { value: "Interaction.SignIn.Password", label: "密码登录" },
  { value: "Interaction.SignIn.Social", label: "社交登录" },
  { value: "Interaction.SignIn.SSO", label: "SSO 免登" },
  { value: "Interaction.Register.Username", label: "用户名注册" },
  { value: "Interaction.Register.Social", label: "社交注册" },
  { value: "Interaction.AccessDenied", label: "应用访问拒绝" },
  { value: "Admin.SignIn", label: "管理员登录" },
  { value: "Management.User.Create", label: "创建用户" },
  { value: "Management.User.Update", label: "更新用户" },
  { value: "Management.User.Delete", label: "删除用户" },
  { value: "Management.User.ResetPassword", label: "重置用户密码" },
  { value: "Management.User.Suspend", label: "变更禁用状态" },
  { value: "Management.User.RevokeSession", label: "踢出用户会话" },
  { value: "Management.Application.Create", label: "创建应用" },
  { value: "Management.Application.Delete", label: "删除应用" },
  { value: "Management.Key.Rotate", label: "轮换密钥" },
  { value: "Management.Settings.Update", label: "更新系统设置" },
];

const EVENT_LABELS: Record<string, string> = Object.fromEntries(
  EVENT_OPTIONS.filter((o) => o.value !== "__all__").map((o) => [
    o.value,
    o.label,
  ]),
);

export function AuditLogsPage() {
  const [eventKey, setEventKey] = useState("__all__");
  const [result, setResult] = useState("__all__");
  const [appId, setAppId] = useState("__all__");
  const [offset, setOffset] = useState(0);
  const [selected, setSelected] = useState<AuditLogView | null>(null);

  const { data: apps = [] } = useQuery({
    queryKey: ["applications"],
    queryFn: appsApi.list,
  });

  const { data, isLoading } = useQuery({
    queryKey: ["audit-logs", eventKey, result, appId, offset],
    queryFn: () =>
      auditLogsApi.list({
        eventKey: eventKey === "__all__" ? undefined : eventKey,
        result: result === "__all__" ? undefined : result,
        applicationId: appId === "__all__" ? undefined : appId,
        limit: PAGE_SIZE,
        offset,
      }),
  });

  const items = data?.items ?? [];
  const total = data?.total ?? 0;

  const resetFilters = () => {
    setEventKey("__all__");
    setResult("__all__");
    setAppId("__all__");
    setOffset(0);
  };

  return (
    <div className="space-y-5 pb-8">
      <PageHeader
        title="审计日志"
        description="记录登录、注册、访问拒绝与关键管理操作（敏感字段已自动脱敏）。"
      />

      {/* Filter bar */}
      <div className="rounded-2xl bg-card border border-border/50 p-4 flex flex-wrap items-center gap-3">
        <Select
          value={eventKey}
          onValueChange={(v) => {
            setEventKey(v);
            setOffset(0);
          }}
        >
          <SelectTrigger className="h-9 w-44 rounded-xl border-border/60 bg-muted/20 text-xs">
            <SelectValue placeholder="事件类型" />
          </SelectTrigger>
          <SelectContent>
            {EVENT_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <Select
          value={result}
          onValueChange={(v) => {
            setResult(v);
            setOffset(0);
          }}
        >
          <SelectTrigger className="h-9 w-32 rounded-xl border-border/60 bg-muted/20 text-xs">
            <SelectValue placeholder="结果" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">全部结果</SelectItem>
            <SelectItem value="success">成功</SelectItem>
            <SelectItem value="failed">失败</SelectItem>
          </SelectContent>
        </Select>

        <Select
          value={appId}
          onValueChange={(v) => {
            setAppId(v);
            setOffset(0);
          }}
        >
          <SelectTrigger className="h-9 w-44 rounded-xl border-border/60 bg-muted/20 text-xs">
            <SelectValue placeholder="全部应用" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">全部应用</SelectItem>
            {apps.map((app) => (
              <SelectItem key={app.id} value={app.id}>
                {app.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <Button
          variant="secondary"
          size="sm"
          className="rounded-xl ml-auto"
          onClick={resetFilters}
        >
          重置筛选
        </Button>
      </div>

      {/* Log table */}
      <div className="rounded-2xl bg-card border border-border/50 overflow-hidden">
        {isLoading ? (
          <div className="py-16 flex justify-center">
            <InlineLoading text="正在加载审计日志..." />
          </div>
        ) : items.length === 0 ? (
          <div className="py-14 text-center text-xs text-muted-foreground">
            未找到符合条件的审计日志。
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse">
              <thead>
                <tr className="border-b border-border/40 bg-muted/20 text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                  <th className="px-4 py-3">事件</th>
                  <th className="px-4 py-3">状态</th>
                  <th className="px-4 py-3">用户</th>
                  <th className="px-4 py-3">IP 地址</th>
                  <th className="px-4 py-3">时间</th>
                  <th className="px-4 py-3 text-right">详情</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border/40 text-xs">
                {items.map((log) => (
                  <tr
                    key={log.id}
                    className="hover:bg-accent/30 transition-colors"
                  >
                    <td className="px-4 py-3">
                      <div className="font-semibold">
                        {EVENT_LABELS[log.eventKey] || log.eventKey}
                      </div>
                      <div className="text-[10px] font-mono text-muted-foreground">
                        {log.eventKey}
                      </div>
                    </td>
                    <td className="px-4 py-3">
                      <StatusBadge
                        tone={log.result === "success" ? "emerald" : "rose"}
                      >
                        {log.result === "success" ? "成功" : "失败"}
                      </StatusBadge>
                    </td>
                    <td className="px-4 py-3 font-mono">
                      {log.userId ? (
                        <Link
                          to={`/users/${log.userId}`}
                          className="underline-offset-4 hover:underline"
                        >
                          {log.userId}
                        </Link>
                      ) : (
                        <span className="text-muted-foreground">
                          {log.actorType === "admin"
                            ? `admin:${log.actorId || "-"}`
                            : "-"}
                        </span>
                      )}
                    </td>
                    <td className="px-4 py-3 font-mono text-muted-foreground">
                      {log.ipAddress || "-"}
                    </td>
                    <td className="px-4 py-3 tabular-nums text-muted-foreground whitespace-nowrap">
                      {formatDateTime(log.createdAt)}
                    </td>
                    <td className="px-4 py-3 text-right">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="h-7 px-2.5 rounded-lg text-xs"
                        onClick={() => setSelected(log)}
                      >
                        查看
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {total > PAGE_SIZE && (
          <div className="flex items-center justify-between px-4 py-3 border-t border-border/40 text-xs text-muted-foreground">
            <span className="tabular-nums">共 {total} 条记录</span>
            <div className="flex items-center gap-2">
              <Button
                variant="secondary"
                size="sm"
                className="h-8 rounded-lg"
                disabled={offset === 0}
                onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
              >
                上一页
              </Button>
              <Button
                variant="secondary"
                size="sm"
                className="h-8 rounded-lg"
                disabled={offset + PAGE_SIZE >= total}
                onClick={() => setOffset(offset + PAGE_SIZE)}
              >
                下一页
              </Button>
            </div>
          </div>
        )}
      </div>

      {/* Log detail dialog */}
      <Dialog
        open={Boolean(selected)}
        onOpenChange={(open) => {
          if (!open) setSelected(null);
        }}
      >
        <BaseDialog
          title={
            selected
              ? EVENT_LABELS[selected.eventKey] || selected.eventKey
              : "日志详情"
          }
          description={selected?.eventKey}
          footer={
            <Button
              variant="secondary"
              size="sm"
              className="rounded-xl"
              onClick={() => setSelected(null)}
            >
              关闭
            </Button>
          }
        >
          {selected && (
            <div className="space-y-4 text-xs">
              <div className="grid gap-3 sm:grid-cols-2 rounded-xl bg-muted/30 p-3.5">
                <div>
                  <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    结果
                  </div>
                  <StatusBadge
                    tone={selected.result === "success" ? "emerald" : "rose"}
                    className="mt-1"
                  >
                    {selected.result === "success" ? "成功" : "失败"}
                  </StatusBadge>
                </div>
                <div>
                  <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    时间
                  </div>
                  <div className="mt-1 tabular-nums">
                    {formatDateTime(selected.createdAt)}
                  </div>
                </div>
                <div>
                  <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    操作者
                  </div>
                  <div className="mt-1 font-mono">
                    {selected.actorType}
                    {selected.actorId ? ` · ${selected.actorId}` : ""}
                  </div>
                </div>
                <div>
                  <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    IP 地址
                  </div>
                  <div className="mt-1 font-mono">
                    {selected.ipAddress || "-"}
                  </div>
                </div>
                {selected.userAgent && (
                  <div className="sm:col-span-2">
                    <div className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                      User Agent
                    </div>
                    <div className="mt-1 font-mono break-all text-muted-foreground">
                      {selected.userAgent}
                    </div>
                  </div>
                )}
              </div>

              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <span className="text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                    Payload (JSON)
                  </span>
                  <CopyButton
                    value={JSON.stringify(selected.payload, null, 2)}
                    label="复制 Payload"
                  />
                </div>
                <pre className="rounded-xl bg-muted/40 p-3.5 text-xs font-mono overflow-x-auto max-h-64">
                  <code>{JSON.stringify(selected.payload, null, 2)}</code>
                </pre>
              </div>
            </div>
          )}
        </BaseDialog>
      </Dialog>
    </div>
  );
}

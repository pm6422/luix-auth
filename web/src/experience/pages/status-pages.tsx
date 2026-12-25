import { useSearchParams } from "react-router-dom";
import { Button } from "@luixtech/ui";
import { DangerTriangleBoldDuotone, ShieldCrossBoldDuotone } from "solar-icon-set";
import { PassportLogo } from "@/components/passport-logo";

export function AccessDeniedPage() {
  const [searchParams] = useSearchParams();
  const appName = searchParams.get("app") || "目标应用";

  return (
    <div className="min-h-svh flex items-center justify-center bg-background text-foreground px-4 py-10">
      <div className="w-full max-w-md rounded-2xl bg-card border border-border/50 p-6 sm:p-8 shadow-sm text-center space-y-5">
        <div className="flex justify-center">
          <PassportLogo size="sm" />
        </div>
        <div className="mx-auto size-14 rounded-2xl bg-rose-500/10 flex items-center justify-center text-rose-500">
          <ShieldCrossBoldDuotone size={30} />
        </div>
        <div className="space-y-1.5">
          <h1 className="text-xl font-black tracking-tight">无权访问</h1>
          <p className="text-xs text-muted-foreground leading-relaxed">
            您的当前账号未被授予访问「<span className="text-foreground font-semibold">{appName}</span>」的权限。如需开通，请联系系统管理员。
          </p>
        </div>
        <div className="pt-2">
          <Button
            variant="secondary"
            className="w-full h-10 rounded-xl text-xs font-semibold"
            onClick={() => window.history.back()}
          >
            返回上一页
          </Button>
        </div>
      </div>
    </div>
  );
}

export function ErrorPage() {
  const [searchParams] = useSearchParams();
  const code = searchParams.get("error") || "UNKNOWN_ERROR";
  const message =
    searchParams.get("message") || "认证过程中发生异常，请返回业务应用重试。";

  return (
    <div className="min-h-svh flex items-center justify-center bg-background text-foreground px-4 py-10">
      <div className="w-full max-w-md rounded-2xl bg-card border border-border/50 p-6 sm:p-8 shadow-sm text-center space-y-5">
        <div className="flex justify-center">
          <PassportLogo size="sm" />
        </div>
        <div className="mx-auto size-14 rounded-2xl bg-amber-500/10 flex items-center justify-center text-amber-500">
          <DangerTriangleBoldDuotone size={30} />
        </div>
        <div className="space-y-1.5">
          <h1 className="text-xl font-black tracking-tight">请求无法完成</h1>
          <p className="text-xs text-muted-foreground leading-relaxed">
            {message}
          </p>
          <p className="text-[10px] font-mono text-muted-foreground/70 pt-1">
            {code}
          </p>
        </div>
        <div className="pt-2">
          <Button
            variant="secondary"
            className="w-full h-10 rounded-xl text-xs font-semibold"
            onClick={() => window.history.back()}
          >
            返回上一页
          </Button>
        </div>
      </div>
    </div>
  );
}

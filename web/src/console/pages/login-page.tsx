import { useState, type FormEvent } from "react";
import { Input, Label, LoadingButton, getErrorMessage } from "@luixtech/ui";
import { PassportLogo } from "@/components/passport-logo";
import { adminAuthApi, type AdminView } from "../api";

interface LoginPageProps {
  onSuccess: (admin: AdminView) => void;
}

export function LoginPage({ onSuccess }: LoginPageProps) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const admin = await adminAuthApi.login(username.trim(), password);
      onSuccess(admin);
    } catch (err) {
      setError(getErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="relative min-h-svh flex flex-col bg-background text-foreground overflow-hidden">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 bg-[radial-gradient(#cbd5e1_1px,transparent_1px)] dark:bg-[radial-gradient(rgba(255,255,255,0.06)_1px,transparent_1px)] [background-size:24px_24px] [mask-image:radial-gradient(ellipse_75%_65%_at_50%_46%,#000_25%,transparent_100%)]"
      />

      <main className="relative z-10 flex-1 flex items-center justify-center px-4 py-10">
        <div className="w-full max-w-md rounded-2xl bg-card/95 backdrop-blur-md border border-border/50 p-6 sm:p-8 shadow-sm space-y-6">
          <div className="flex flex-col items-center text-center gap-3">
            <PassportLogo size="lg" showText={false} />
            <div className="space-y-1">
              <h1 className="text-xl font-black tracking-tight">
                Luix Passport 控制台
              </h1>
              <p className="text-xs text-muted-foreground">
                使用管理员账号登录以管理应用、用户与密钥
              </p>
            </div>
          </div>

          {error && (
            <div className="rounded-xl border border-rose-500/30 bg-rose-500/10 px-3.5 py-2.5 text-xs text-rose-600 dark:text-rose-300">
              {error}
            </div>
          )}

          <form onSubmit={(e) => void handleSubmit(e)} className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="admin-username" className="text-xs font-medium">
                管理员用户名
              </Label>
              <Input
                id="admin-username"
                autoComplete="username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="admin"
                required
                className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="admin-password" className="text-xs font-medium">
                密码
              </Label>
              <Input
                id="admin-password"
                type="password"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="请输入管理员密码"
                required
                className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
              />
            </div>

            <LoadingButton
              type="submit"
              loading={submitting}
              className="w-full h-11 rounded-xl text-sm font-semibold"
            >
              登录控制台
            </LoadingButton>
          </form>
        </div>
      </main>

      <footer className="relative z-10 py-4 text-center text-xs text-muted-foreground">
        © 2026 Luix Passport Console
      </footer>
    </div>
  );
}

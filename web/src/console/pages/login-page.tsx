import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { z } from "zod";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormMessage,
  Input,
  LoadingButton,
  RequiredFormLabel,
  getErrorMessage,
} from "@luixtech/ui";
import { PassportLogo } from "@/components/passport-logo";
import { requiredTrimmed } from "@/lib/validation";
import { adminAuthApi, type AdminView } from "../api";

const loginSchema = z.object({
  username: requiredTrimmed("请输入管理员用户名"),
  password: z.string().min(1, "请输入管理员密码"),
});

type LoginFormValues = z.infer<typeof loginSchema>;

interface LoginPageProps {
  onSuccess: (admin: AdminView) => void;
}

export function LoginPage({ onSuccess }: LoginPageProps) {
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const form = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    mode: "onTouched",
    defaultValues: { username: "", password: "" },
  });

  const handleSubmit = async (values: LoginFormValues) => {
    setError(null);
    setSubmitting(true);
    try {
      const admin = await adminAuthApi.login(
        values.username.trim(),
        values.password,
      );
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

          <Form {...form}>
            <form
              noValidate
              onSubmit={form.handleSubmit(handleSubmit)}
              className="space-y-4"
            >
              <FormField
                control={form.control}
                name="username"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="admin-username"
                      required
                      className="text-xs font-medium"
                    >
                      管理员用户名
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="admin-username"
                        autoComplete="username"
                        placeholder="admin"
                        aria-invalid={fieldState.invalid}
                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="password"
                render={({ field, fieldState }) => (
                  <FormItem className="space-y-1.5">
                    <RequiredFormLabel
                      htmlFor="admin-password"
                      required
                      className="text-xs font-medium"
                    >
                      密码
                    </RequiredFormLabel>
                    <FormControl>
                      <Input
                        id="admin-password"
                        type="password"
                        autoComplete="current-password"
                        placeholder="请输入管理员密码"
                        aria-invalid={fieldState.invalid}
                        className="h-10 rounded-xl border-border/60 bg-muted/20 text-sm"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <LoadingButton
                type="submit"
                loading={submitting}
                className="w-full h-11 rounded-xl text-sm font-semibold"
              >
                登录控制台
              </LoadingButton>
            </form>
          </Form>
        </div>
      </main>

      <footer className="relative z-10 py-4 text-center text-xs text-muted-foreground">
        © 2026 Luix Passport Console
      </footer>
    </div>
  );
}

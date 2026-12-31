import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useNavigate } from "react-router-dom";
import {
  Form,
  FormErrors,
  FormFieldInput,
  getErrorMessage,
  LoadingButton,
  Notice,
  SideNavSection,
} from "@luixtech/ui";
import { toast } from "sonner";
import { z } from "zod";
import { accountApi } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

const schema = z
  .object({
    currentPassword: z.string().min(1, "Enter your current password"),
    newPassword: z
      .string()
      .min(8, "The new password needs at least 8 characters"),
    confirmation: z.string(),
  })
  .refine((values) => values.newPassword === values.confirmation, {
    path: ["confirmation"],
    message: "The new passwords are different",
  });

type PasswordForm = z.infer<typeof schema>;

export function AccountPasswordView() {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [saving, setSaving] = useState(false);
  const form = useForm<PasswordForm>({
    resolver: zodResolver(schema),
    defaultValues: { currentPassword: "", newPassword: "", confirmation: "" },
  });

  const save = async ({ currentPassword, newPassword }: PasswordForm) => {
    setSaving(true);
    try {
      await accountApi.changePassword({ currentPassword, newPassword });
      form.reset();
      toast.success("Password changed");
    } catch (err) {
      toast.error(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <SideNavSection
      title="Password"
      description="A new password signs you out in other browsers and in all applications."
      onBack={() => navigate("/account")}
    >
      {user?.hasPassword ? (
        <Form {...form}>
          <form
            noValidate
            onSubmit={form.handleSubmit(save)}
            className="flex max-w-md flex-col gap-4"
          >
            <FormErrors form={form} />
            {/* For password managers */}
            <input
              type="text"
              name="username"
              autoComplete="username"
              value={user.username}
              readOnly
              hidden
            />
            <FormFieldInput
              control={form.control}
              name="currentPassword"
              type="password"
              label="Current Password"
              required
            />
            <FormFieldInput
              control={form.control}
              name="newPassword"
              type="password"
              label="New Password"
              required
            />
            <FormFieldInput
              control={form.control}
              name="confirmation"
              type="password"
              label="Repeat New Password"
              required
            />
            <LoadingButton type="submit" loading={saving} className="self-start">
              Change Password
            </LoadingButton>
          </form>
        </Form>
      ) : (
        <Notice title="No password">
          You sign in with Google or GitHub. An administrator can set a password
          for you.
        </Notice>
      )}
    </SideNavSection>
  );
}

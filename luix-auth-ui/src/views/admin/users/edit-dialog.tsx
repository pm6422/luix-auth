import { useEffect, useState, type ReactNode } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import {
  Dialog,
  DialogTrigger,
  FormDialog,
  FormFieldInput,
  FormFieldSelect,
  FormFieldSwitch,
} from "@luixtech/ui";
import { z } from "zod";
import { usersApi, type User, type UserRequest } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

export const ROLE_OPTIONS = [
  { label: "Administrator", value: "ROLE_ADMIN" },
  { label: "User", value: "ROLE_USER" },
];

const schema = z.object({
  username: z
    .string()
    .trim()
    .regex(
      /^[a-z0-9][a-z0-9._-]{1,63}$/i,
      "The username needs 2 to 64 letters, digits, dots, underscores or hyphens",
    ),
  name: z.string().trim().max(100, "The name can have up to 100 characters"),
  email: z
    .string()
    .trim()
    .refine(
      (value) => value === "" || z.email().safeParse(value).success,
      "The email address is not valid",
    ),
  password: z
    .string()
    .refine(
      (value) => value === "" || value.length >= 8,
      "The password needs at least 8 characters",
    ),
  role: z.enum(["ROLE_ADMIN", "ROLE_USER"]),
  enabled: z.boolean(),
});

type UserForm = z.infer<typeof schema>;

function toForm(user?: User): UserForm {
  return {
    username: user?.username ?? "",
    // The server answers the username when there is no name.
    name: user && user.name !== user.username ? user.name : "",
    email: user?.email ?? "",
    password: "",
    role: user?.roleIds[0] ?? "ROLE_USER",
    enabled: user?.enabled ?? true,
  };
}

interface EditUserDialogProps {
  children: ReactNode;
  /** Left out for a new user. */
  user?: User;
  onSaved: () => void;
}

export function EditUserDialog({ children, user, onSaved }: EditUserDialogProps) {
  const { user: currentUser, refetch } = useAuth();
  const [open, setOpen] = useState(false);
  const isSelf = user !== undefined && user.id === currentUser?.id;
  const form = useForm<UserForm>({
    resolver: zodResolver(schema),
    defaultValues: toForm(user),
  });

  useEffect(() => {
    if (open) form.reset(toForm(user));
  }, [form, open, user]);

  const save = async ({ password, ...values }: UserForm) => {
    const body: UserRequest = password ? { ...values, password } : values;
    await (user ? usersApi.update(user.id, body) : usersApi.create(body));
    onSaved();
    if (isSelf) refetch();
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>{children}</DialogTrigger>
      <FormDialog
        entityName="user"
        id={user?.id}
        form={form}
        save={save}
        setOpen={setOpen}
      >
        <FormFieldInput
          control={form.control}
          name="username"
          label="Username"
          required
        />
        <FormFieldInput control={form.control} name="name" label="Name" />
        <FormFieldInput
          control={form.control}
          name="email"
          type="email"
          label="Email"
          description="Applications treat it as verified. Google and GitHub accounts with this address can sign in as this user."
        />
        {!isSelf && (
          <>
            <FormFieldInput
              control={form.control}
              name="password"
              type="password"
              label={user ? "New Password" : "Password"}
              description={
                user
                  ? "Leave it empty to keep the current one. A new password signs the user out everywhere."
                  : "Leave it empty if the user only signs in with Google or GitHub."
              }
            />
            <FormFieldSelect
              control={form.control}
              name="role"
              label="Role"
              options={ROLE_OPTIONS}
              required
            />
            <FormFieldSwitch
              control={form.control}
              name="enabled"
              label="Enabled"
              description="Disabled users cannot sign in to any application."
            />
          </>
        )}
      </FormDialog>
    </Dialog>
  );
}

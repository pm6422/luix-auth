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
import {
  applicationsApi,
  type Application,
  type ApplicationSecret,
} from "@/lib/api";

export const TYPE_OPTIONS = [
  { label: "Web application", value: "WEB" },
  { label: "Single-page application", value: "SPA" },
  { label: "Machine to machine", value: "M2M" },
];

const TYPE_HINTS = {
  WEB: "Has a server that keeps the client secret.",
  SPA: "Runs only in the browser: no secret and no refresh tokens, but PKCE.",
  M2M: "Calls APIs as itself, without a user.",
};

const schema = z
  .object({
    name: z
      .string()
      .trim()
      .min(1, "The name is required")
      .max(100, "The name can have up to 100 characters"),
    description: z
      .string()
      .trim()
      .max(500, "The description can have up to 500 characters"),
    type: z.enum(["WEB", "SPA", "M2M"]),
    redirectUris: z.string(),
    postLogoutRedirectUris: z.string(),
    apiResources: z.string(),
    enabled: z.boolean(),
  })
  .refine(
    (values) => values.type === "M2M" || toLines(values.redirectUris).length > 0,
    {
      path: ["redirectUris"],
      message: "At least one redirect address is required",
    },
  );

type ApplicationForm = z.infer<typeof schema>;

function toLines(value: string): string[] {
  return value
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);
}

function toForm(application?: Application): ApplicationForm {
  return {
    name: application?.name ?? "",
    description: application?.description ?? "",
    type: application?.type ?? "WEB",
    redirectUris: application?.redirectUris.join("\n") ?? "",
    postLogoutRedirectUris: application?.postLogoutRedirectUris.join("\n") ?? "",
    apiResources: application?.apiResources.join("\n") ?? "",
    enabled: application?.enabled ?? true,
  };
}

interface EditApplicationDialogProps {
  children: ReactNode;
  /** Left out for a new application. */
  application?: Application;
  onSaved: () => void;
  onCreated?: (secret: ApplicationSecret) => void;
}

export function EditApplicationDialog({
  children,
  application,
  onSaved,
  onCreated,
}: EditApplicationDialogProps) {
  const [open, setOpen] = useState(false);
  const form = useForm<ApplicationForm>({
    resolver: zodResolver(schema),
    defaultValues: toForm(application),
  });
  const type = form.watch("type");

  useEffect(() => {
    if (open) form.reset(toForm(application));
  }, [application, form, open]);

  const save = async (values: ApplicationForm) => {
    const body = {
      ...values,
      redirectUris: toLines(values.redirectUris),
      postLogoutRedirectUris: toLines(values.postLogoutRedirectUris),
      apiResources: toLines(values.apiResources),
    };
    if (application) {
      await applicationsApi.update(application.id, body);
    } else {
      onCreated?.(await applicationsApi.create(body));
    }
    onSaved();
  };

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>{children}</DialogTrigger>
      <FormDialog
        entityName="application"
        id={application?.id}
        form={form}
        save={save}
        setOpen={setOpen}
      >
        <FormFieldInput
          control={form.control}
          name="name"
          label="Name"
          description="Shown on the sign-in page."
          required
        />
        <FormFieldInput
          control={form.control}
          name="description"
          label="Description"
        />
        <FormFieldSelect
          control={form.control}
          name="type"
          label="Type"
          options={TYPE_OPTIONS}
          description={TYPE_HINTS[type]}
          disabled={application !== undefined}
          required
        />
        {type !== "M2M" && (
          <>
            <FormFieldInput
              control={form.control}
              name="redirectUris"
              type="textarea"
              label="Redirect Addresses"
              placeholder="https://app.example.com/callback"
              description="Where users return to after signing in, one per line. They must match exactly."
              required
            />
            <FormFieldInput
              control={form.control}
              name="postLogoutRedirectUris"
              type="textarea"
              label="Addresses After Sign-Out"
              placeholder="https://app.example.com/"
              description="One per line."
            />
          </>
        )}
        <FormFieldInput
          control={form.control}
          name="apiResources"
          type="textarea"
          label="API Resources"
          placeholder="https://api.example.com"
          description="The audience of the access tokens, one per line. Without one it is the client ID."
        />
        <FormFieldSwitch
          control={form.control}
          name="enabled"
          label="Enabled"
          description="Nobody can sign in to a disabled application."
        />
      </FormDialog>
    </Dialog>
  );
}

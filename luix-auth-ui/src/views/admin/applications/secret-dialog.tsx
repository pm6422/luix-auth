import {
  BaseDialog,
  Button,
  CopyButton,
  Dialog,
  DialogClose,
  Notice,
} from "@luixtech/ui";
import type { ApplicationSecret } from "@/lib/api";

function CopyRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="space-y-1">
      <div className="text-xs font-medium text-muted-foreground">{label}</div>
      <div className="flex items-center gap-2 rounded-lg bg-muted/50 px-3 py-2">
        <code className="min-w-0 flex-1 font-mono text-xs break-all">
          {value}
        </code>
        <CopyButton value={value} label={`Copy ${label.toLowerCase()}`} />
      </div>
    </div>
  );
}

interface SecretDialogProps {
  secret: ApplicationSecret | null;
  onClose: () => void;
}

/** What has to be entered in the application. */
export function SecretDialog({ secret, onClose }: SecretDialogProps) {
  return (
    <Dialog open={secret !== null} onOpenChange={(open) => !open && onClose()}>
      {secret && (
        <BaseDialog
          title="Connect the Application"
          closeOnOutsideClick={false}
          contentClassName="flex flex-col gap-4 p-4 md:p-6"
          footer={
            <DialogClose asChild>
              <Button type="button">Done</Button>
            </DialogClose>
          }
        >
          {secret.clientSecret && (
            <Notice tone="amber" title="Copy the client secret now">
              It is not shown again. A lost secret can only be replaced.
            </Notice>
          )}
          <CopyRow label="Issuer" value={window.location.origin} />
          <CopyRow label="Client ID" value={secret.clientId} />
          {secret.clientSecret && (
            <CopyRow label="Client Secret" value={secret.clientSecret} />
          )}
        </BaseDialog>
      )}
    </Dialog>
  );
}
